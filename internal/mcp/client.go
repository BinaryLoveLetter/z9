package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	"github.com/alaric-ai/alaric/internal/safego"
)

// ============================================================================
// MCPClient — MCP 客户端
// 连接到外部 MCP Server（如其他 AI Agent、IDE 等）
// 参考: Codex rmcp-client
// ============================================================================

// Client MCP 客户端
type Client struct {
	name        string
	info        ClientInfo
	cmd         *exec.Cmd
	stdin       io.WriteCloser
	stdout      *bufio.Reader
	nextID      int
	mu          sync.Mutex
	initialized bool
	serverInfo  *ServerInfo
	tools       []ToolDef
	resources   []Resource
	prompts     []Prompt
}

// ClientConfig 客户端配置
type ClientConfig struct {
	Name    string
	Version string
	Command string
	Args    []string
	Env     map[string]string
}

// NewClient 创建 MCP 客户端
func NewClient(cfg ClientConfig) *Client {
	return &Client{
		name: cfg.Command,
		info: ClientInfo{Name: cfg.Name, Version: cfg.Version},
	}
}

// ============================================================================
// Connect — 启动子进程并初始化
// ============================================================================

// Connect 启动 MCP 服务进程并握手
func (c *Client) Connect(ctx context.Context, cfg ClientConfig) error {
	c.cmd = exec.Command(cfg.Command, cfg.Args...)
	if len(cfg.Env) > 0 {
		c.cmd.Env = append([]string(nil), c.cmd.Environ()...)
		for key, val := range cfg.Env {
			key = strings.TrimSpace(key)
			if key == "" {
				continue
			}
			c.cmd.Env = append(c.cmd.Env, key+"="+val)
		}
	}

	var err error
	c.stdin, err = c.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("创建 stdin 管道失败: %w", err)
	}

	stdout, err := c.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建 stdout 管道失败: %w", err)
	}
	c.stdout = bufio.NewReader(stdout)

	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("启动 MCP 进程失败: %w", err)
	}
	startupDone := make(chan struct{})
	safego.Go("mcp.startup_cancel", func() {
		select {
		case <-ctx.Done():
			if c.cmd != nil && c.cmd.Process != nil {
				_ = c.cmd.Process.Kill()
			}
		case <-startupDone:
		}
	})
	defer close(startupDone)

	// 发送 initialize 请求
	result, err := c.sendRequest(ctx, MethodInitialize, InitializeParams{
		ProtocolVersion: "2024-11-05",
		ClientInfo:      c.info,
		Capabilities:    Capabilities{Tools: &ToolsCapability{}},
	})
	if err != nil {
		c.cmd.Process.Kill()
		return fmt.Errorf("MCP 初始化失败: %w", err)
	}

	var initResult InitializeResult
	if err := json.Unmarshal(result, &initResult); err != nil {
		c.cmd.Process.Kill()
		return fmt.Errorf("解析初始化结果失败: %w", err)
	}

	c.serverInfo = &initResult.ServerInfo
	c.initialized = true

	// 发送 initialized 通知
	c.sendNotification(ctx, MethodInitialized, nil)

	// 获取工具列表
	if initResult.Capabilities.Tools != nil {
		c.refreshTools(ctx)
	}
	if initResult.Capabilities.Resources != nil {
		c.refreshResources(ctx)
	}
	if initResult.Capabilities.Prompts != nil {
		c.refreshPrompts(ctx)
	}

	return nil
}

// ============================================================================
// ListTools — 获取远程工具列表
// ============================================================================

func (c *Client) refreshTools(ctx context.Context) error {
	result, err := c.sendRequest(ctx, MethodListTools, nil)
	if err != nil {
		return err
	}

	var listResult struct {
		Tools []ToolDef `json:"tools"`
	}
	if err := json.Unmarshal(result, &listResult); err != nil {
		return err
	}

	c.tools = listResult.Tools
	return nil
}

// Tools 返回已获取的工具列表
func (c *Client) Tools() []ToolDef {
	return c.tools
}

// ============================================================================
// ListResources — 获取远程资源列表
// ============================================================================

func (c *Client) refreshResources(ctx context.Context) error {
	result, err := c.sendRequest(ctx, MethodListResources, nil)
	if err != nil {
		return err
	}
	var listResult struct {
		Resources []Resource `json:"resources"`
	}
	if err := json.Unmarshal(result, &listResult); err != nil {
		return err
	}
	c.resources = listResult.Resources
	return nil
}

// Resources 返回已获取的资源列表。
func (c *Client) Resources() []Resource {
	return c.resources
}

// ============================================================================
// ListPrompts — 获取远程提示词列表
// ============================================================================

func (c *Client) refreshPrompts(ctx context.Context) error {
	result, err := c.sendRequest(ctx, MethodListPrompts, nil)
	if err != nil {
		return err
	}
	var listResult struct {
		Prompts []Prompt `json:"prompts"`
	}
	if err := json.Unmarshal(result, &listResult); err != nil {
		return err
	}
	c.prompts = listResult.Prompts
	return nil
}

// Prompts 返回已获取的提示词模板列表。
func (c *Client) Prompts() []Prompt {
	return c.prompts
}

// GetPrompt 获取一个命名提示词模板的执行结果。
func (c *Client) GetPrompt(ctx context.Context, name string, args map[string]string) (*GetPromptResult, error) {
	params := GetPromptParams{Name: name, Arguments: args}
	paramsJSON, _ := json.Marshal(params)
	result, err := c.sendRequest(ctx, MethodGetPrompt, json.RawMessage(paramsJSON))
	if err != nil {
		return nil, err
	}
	var promptResult GetPromptResult
	if err := json.Unmarshal(result, &promptResult); err != nil {
		return nil, fmt.Errorf("解析提示词结果失败: %w", err)
	}
	return &promptResult, nil
}

// ============================================================================
// CallTool — 调用远程工具
// ============================================================================

// CallTool 调用远程 MCP 工具
func (c *Client) CallTool(ctx context.Context, name string, arguments map[string]any) (*CallToolResult, error) {
	argsJSON, _ := json.Marshal(arguments)
	params := CallToolParams{Name: name, Arguments: argsJSON}
	paramsJSON, _ := json.Marshal(params)

	result, err := c.sendRequest(ctx, MethodCallTool, json.RawMessage(paramsJSON))
	if err != nil {
		return nil, fmt.Errorf("调用工具 %s 失败: %w", name, err)
	}

	var toolResult CallToolResult
	if err := json.Unmarshal(result, &toolResult); err != nil {
		return nil, fmt.Errorf("解析工具结果失败: %w", err)
	}
	return &toolResult, nil
}

// ============================================================================
// sendRequest / sendNotification
// ============================================================================

func (c *Client) sendRequest(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	c.mu.Unlock()

	req := Request{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
	}

	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		req.Params = data
	}

	body, _ := json.Marshal(req)

	// 写入请求
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	if _, err := c.stdin.Write([]byte(header)); err != nil {
		return nil, fmt.Errorf("写入请求失败: %w", err)
	}
	if _, err := c.stdin.Write(body); err != nil {
		return nil, fmt.Errorf("写入请求体失败: %w", err)
	}

	// 读取响应
	raw, err := readMessage(c.stdout)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var resp Response
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("MCP 错误 (%d): %s", resp.Error.Code, resp.Error.Message)
	}

	return resp.Result, nil
}

func (c *Client) sendNotification(ctx context.Context, method string, params any) error {
	notif := Notification{
		JSONRPC: "2.0",
		Method:  method,
	}
	if params != nil {
		data, _ := json.Marshal(params)
		notif.Params = data
	}

	body, _ := json.Marshal(notif)
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	if _, err := c.stdin.Write([]byte(header)); err != nil {
		return err
	}
	_, err := c.stdin.Write(body)
	return err
}

// ============================================================================
// Close — 关闭客户端
// ============================================================================

// Close 关闭客户端
func (c *Client) Close() error {
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Kill()
	}
	return nil
}

// ServerInfo 返回服务端信息
func (c *Client) GetServerInfo() *ServerInfo {
	return c.serverInfo
}

// IsConnected 是否已连接
func (c *Client) IsConnected() bool {
	return c.initialized
}

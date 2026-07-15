package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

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
	writeMu     sync.Mutex // 保护 stdin 写入的互斥锁
	doneOnce    sync.Once
	waitOnce    sync.Once
	waitErr     error
	pending     map[int]chan *Response
	done        chan struct{}
	readErr     error
	initialized bool
	framing     string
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
	// Framing selects the stdio message framing. JSONL is the MCP standard and
	// the default; content_length is retained for legacy Alaric servers.
	Framing string
	// InheritEnv defaults to false. Only an explicit true inherits the complete
	// parent environment; otherwise a small platform allowlist is inherited.
	InheritEnv *bool
}

// NewClient 创建 MCP 客户端
func NewClient(cfg ClientConfig) *Client {
	return &Client{
		name:    cfg.Command,
		info:    ClientInfo{Name: cfg.Name, Version: cfg.Version},
		framing: normalizeClientStdioFraming(cfg.Framing),
		pending: make(map[int]chan *Response),
		done:    make(chan struct{}),
	}
}

const mcpClientCommandWaitDelay = 500 * time.Millisecond

const maxMCPJSONLMessageBytes = 16 * 1024 * 1024

const (
	stdioFramingJSONL         = "jsonl"
	stdioFramingContentLength = "content_length"
)

// ============================================================================
// Connect — 启动子进程并初始化
// ============================================================================

// Connect 启动 MCP 服务进程并握手
func (c *Client) Connect(ctx context.Context, cfg ClientConfig) error {
	c.cmd = exec.Command(cfg.Command, cfg.Args...) // #nosec G204 -- MCP server command is explicit user configuration and is executed without a shell.
	c.framing = normalizeClientStdioFraming(cfg.Framing)
	baseEnv := inheritedMCPClientCommandEnv(c.cmd.Environ(), cfg.InheritEnv)
	c.cmd.Env = mcpClientCommandEnv(baseEnv, cfg.Env)
	c.cmd.WaitDelay = mcpClientCommandWaitDelay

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

	// 启动后台读取协程，持续读取服务端响应并分发到 pending map
	safego.Go("mcp.read_loop", c.readLoop)

	startupDone := make(chan struct{})
	safego.Go("mcp.startup_cancel", func() {
		select {
		case <-startupDone:
			return
		case <-ctx.Done():
			select {
			case <-startupDone:
				return
			default:
			}
			_ = c.killAndWait()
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
		_ = c.killAndWait()
		return fmt.Errorf("MCP 初始化失败: %w", err)
	}

	var initResult InitializeResult
	if err := json.Unmarshal(result, &initResult); err != nil {
		_ = c.killAndWait()
		return fmt.Errorf("解析初始化结果失败: %w", err)
	}

	c.serverInfo = &initResult.ServerInfo
	c.initialized = true

	// 发送 initialized 通知
	if err := c.sendNotification(ctx, MethodInitialized, nil); err != nil {
		_ = c.killAndWait()
		return fmt.Errorf("send initialized notification: %w", err)
	}

	handleDiscoveryError := func(capability string, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			c.initialized = false
			_ = c.killAndWait()
			return fmt.Errorf("MCP %s discovery failed: %w", capability, ctxErr)
		}
		slog.Warn("refresh MCP capability failed", "name", c.name, "capability", capability, "error", err)
		return nil
	}

	// 获取工具列表
	if initResult.Capabilities.Tools != nil {
		if err := c.refreshTools(ctx); err != nil {
			if err := handleDiscoveryError("tools", err); err != nil {
				return err
			}
		}
	}
	if initResult.Capabilities.Resources != nil {
		if err := c.refreshResources(ctx); err != nil {
			if err := handleDiscoveryError("resources", err); err != nil {
				return err
			}
		}
	}
	if initResult.Capabilities.Prompts != nil {
		if err := c.refreshPrompts(ctx); err != nil {
			if err := handleDiscoveryError("prompts", err); err != nil {
				return err
			}
		}
	}

	return nil
}

func mcpClientCommandEnv(base []string, extra map[string]string) []string {
	env := append([]string(nil), base...)
	for key, val := range extra {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		env = upsertMCPClientCommandEnv(env, key, val)
	}
	for key, value := range map[string]string{
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"PAGER":               "cat",
		"TERM":                "dumb",
		"NO_COLOR":            "1",
	} {
		env = upsertMCPClientCommandEnv(env, key, value)
	}
	return env
}

func inheritedMCPClientCommandEnv(base []string, inheritEnv *bool) []string {
	if inheritEnv != nil && *inheritEnv {
		return append([]string(nil), base...)
	}
	restricted := make([]string, 0, len(base))
	for _, item := range base {
		key, _, ok := strings.Cut(item, "=")
		if !ok || !isAllowedMCPInheritedEnv(key) {
			continue
		}
		restricted = append(restricted, item)
	}
	return restricted
}

func isAllowedMCPInheritedEnv(key string) bool {
	if runtime.GOOS == "windows" {
		switch strings.ToUpper(strings.TrimSpace(key)) {
		case "PATH", "PATHEXT", "SYSTEMROOT", "WINDIR", "COMSPEC", "TEMP", "TMP",
			"USERPROFILE", "HOME", "APPDATA", "LOCALAPPDATA", "PROGRAMFILES",
			"PROGRAMFILES(X86)", "PROGRAMDATA":
			return true
		default:
			return false
		}
	}
	key = strings.TrimSpace(key)
	switch key {
	case "PATH", "HOME", "TMPDIR", "LANG":
		return true
	default:
		return strings.HasPrefix(key, "LC_")
	}
}

func normalizeClientStdioFraming(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), stdioFramingContentLength) {
		return stdioFramingContentLength
	}
	return stdioFramingJSONL
}

func upsertMCPClientCommandEnv(env []string, key, value string) []string {
	prefix := strings.ToUpper(key) + "="
	item := key + "=" + value
	for i, existing := range env {
		if strings.HasPrefix(strings.ToUpper(existing), prefix) {
			env[i] = item
			return env
		}
	}
	return append(env, item)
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
	ch := make(chan *Response, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	req := Request{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
	}

	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			c.removePending(id)
			return nil, err
		}
		req.Params = data
	}

	body, _ := json.Marshal(req)

	// 写入请求（使用 writeMu 保护并发写入）
	c.writeMu.Lock()
	if err := writeClientMessage(c.stdin, body, c.framing); err != nil {
		c.writeMu.Unlock()
		c.removePending(id)
		return nil, fmt.Errorf("写入请求失败: %w", err)
	}
	c.writeMu.Unlock()

	// 等待响应、context 取消或连接关闭
	select {
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("MCP 错误 (%d): %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	case <-ctx.Done():
		c.removePending(id)
		return nil, ctx.Err()
	case <-c.done:
		c.removePending(id)
		if c.readErr != nil {
			return nil, fmt.Errorf("MCP 连接已关闭: %w", c.readErr)
		}
		return nil, fmt.Errorf("MCP 连接已关闭")
	}
}

func (c *Client) removePending(id int) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

// readLoop 后台持续读取服务端消息并分发到对应的 pending channel
func (c *Client) readLoop() {
	for {
		raw, err := readClientMessage(c.stdout, c.framing)
		if err != nil {
			if err == io.EOF {
				c.closeDone(fmt.Errorf("MCP connection closed"))
				return
			}
			c.closeDone(err)
			return
		}

		var resp Response
		if err := json.Unmarshal(raw, &resp); err != nil {
			slog.Warn("mcp.client.parse_response_failed", "error", err)
			continue
		}

		// 分发响应到等待的 sendRequest
		// JSON 数字默认解析为 float64，需要转换为 int
		var id int
		switch v := resp.ID.(type) {
		case float64:
			id = int(v)
		case int:
			id = v
		default:
			slog.Warn("mcp.client.unexpected_id_type", "id", resp.ID, "type", fmt.Sprintf("%T", resp.ID))
			continue
		}
		c.mu.Lock()
		ch, ok := c.pending[id]
		if ok {
			delete(c.pending, id)
		}
		c.mu.Unlock()
		if ok {
			ch <- &resp
		}
	}
}

// failPending 通知所有等待中的请求连接已断开
func (c *Client) failPending(err error) {
	c.mu.Lock()
	c.readErr = err
	pending := c.pending
	c.pending = make(map[int]chan *Response)
	c.mu.Unlock()
	for _, ch := range pending {
		ch <- &Response{Error: &Error{Code: -32000, Message: err.Error()}}
	}
}

func (c *Client) closeDone(err error) {
	c.doneOnce.Do(func() {
		c.failPending(err)
		close(c.done)
	})
}

func (c *Client) sendNotification(ctx context.Context, method string, params any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	notif := Notification{
		JSONRPC: "2.0",
		Method:  method,
	}
	if params != nil {
		data, _ := json.Marshal(params)
		notif.Params = data
	}

	body, _ := json.Marshal(notif)
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return writeClientMessage(c.stdin, body, c.framing)
}

func readClientMessage(reader *bufio.Reader, framing string) ([]byte, error) {
	if normalizeClientStdioFraming(framing) == stdioFramingContentLength {
		return readMessage(reader)
	}
	for {
		message, err := readJSONLMessage(reader)
		if err != nil {
			return nil, err
		}
		if len(message) > 0 {
			return message, nil
		}
	}
}

func readJSONLMessage(reader *bufio.Reader) ([]byte, error) {
	message := make([]byte, 0, 4096)
	for {
		fragment, err := reader.ReadSlice('\n')
		if len(message)+len(fragment) > maxMCPJSONLMessageBytes {
			return nil, fmt.Errorf("MCP JSONL message exceeds %d bytes", maxMCPJSONLMessageBytes)
		}
		message = append(message, fragment...)
		switch err {
		case nil:
			return bytesTrimLineEnding(message), nil
		case bufio.ErrBufferFull:
			continue
		case io.EOF:
			if len(message) == 0 {
				return nil, io.EOF
			}
			return bytesTrimLineEnding(message), nil
		default:
			return nil, err
		}
	}
}

func bytesTrimLineEnding(message []byte) []byte {
	message = bytesTrimSuffix(message, '\n')
	message = bytesTrimSuffix(message, '\r')
	return message
}

func bytesTrimSuffix(message []byte, suffix byte) []byte {
	if len(message) > 0 && message[len(message)-1] == suffix {
		return message[:len(message)-1]
	}
	return message
}

func writeClientMessage(writer io.Writer, body []byte, framing string) error {
	if normalizeClientStdioFraming(framing) == stdioFramingContentLength {
		header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
		if _, err := writer.Write([]byte(header)); err != nil {
			return err
		}
		_, err := writer.Write(body)
		return err
	}
	payload := make([]byte, len(body)+1)
	copy(payload, body)
	payload[len(body)] = '\n'
	_, err := writer.Write(payload)
	return err
}

// ============================================================================
// Close — 关闭客户端
// ============================================================================

// Close 关闭客户端
func (c *Client) Close() error {
	// 通知所有等待中的请求
	c.closeDone(fmt.Errorf("MCP client closed"))
	// 先关闭 stdin 通知子进程输入结束，再 Kill 进程
	if c.stdin != nil {
		_ = c.stdin.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		return c.killAndWait()
	}
	return nil
}

func (c *Client) killAndWait() error {
	if c.cmd == nil || c.cmd.Process == nil {
		return nil
	}
	killErr := c.cmd.Process.Kill()
	if errors.Is(killErr, os.ErrProcessDone) {
		killErr = nil
	}
	c.waitOnce.Do(func() {
		c.waitErr = c.cmd.Wait()
	})
	if killErr != nil {
		return killErr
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

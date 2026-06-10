package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// StreamableHTTP — MCP Streamable HTTP transport
// 参考: Model Context Protocol Streamable HTTP spec (2025-03-26)
// POST /mcp → JSON-RPC request, response is JSON or SSE stream
// ============================================================================

// StreamableHTTPClient MCP 客户端（Streamable HTTP 传输）
type StreamableHTTPClient struct {
	name        string
	info        ClientInfo
	baseURL     string
	httpClient  *http.Client
	sessionID   string
	nextID      int
	mu          sync.Mutex
	initialized bool
	serverInfo  *ServerInfo
	tools       []ToolDef
	resources   []Resource
	prompts     []Prompt
	headers     map[string]string
}

// NewStreamableHTTPClient 创建 HTTP 传输的 MCP 客户端
func NewStreamableHTTPClient(name, baseURL string, headers map[string]string) *StreamableHTTPClient {
	return &StreamableHTTPClient{
		name:    name,
		info:    ClientInfo{Name: "alaric", Version: "0.6.2"},
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		headers: headers,
	}
}

// Connect 初始化连接
func (c *StreamableHTTPClient) Connect(ctx context.Context) error {
	result, err := c.sendRequest(ctx, MethodInitialize, InitializeParams{
		ProtocolVersion: "2024-11-05",
		ClientInfo:      c.info,
		Capabilities:    Capabilities{Tools: &ToolsCapability{}},
	})
	if err != nil {
		return fmt.Errorf("MCP HTTP 初始化失败: %w", err)
	}

	var initResult InitializeResult
	if err := json.Unmarshal(result, &initResult); err != nil {
		return fmt.Errorf("解析初始化结果失败: %w", err)
	}

	c.serverInfo = &initResult.ServerInfo
	c.initialized = true

	// Send initialized notification
	_ = c.sendNotification(ctx, MethodInitialized, nil)

	// Refresh capabilities
	if initResult.Capabilities.Tools != nil {
		if err := c.refreshTools(ctx); err != nil {
			slog.Warn("refresh MCP HTTP tools failed", "name", c.name, "error", err)
		}
	}
	if initResult.Capabilities.Resources != nil {
		if err := c.refreshResources(ctx); err != nil {
			slog.Warn("refresh MCP HTTP resources failed", "name", c.name, "error", err)
		}
	}
	if initResult.Capabilities.Prompts != nil {
		if err := c.refreshPrompts(ctx); err != nil {
			slog.Warn("refresh MCP HTTP prompts failed", "name", c.name, "error", err)
		}
	}

	return nil
}

func (c *StreamableHTTPClient) refreshTools(ctx context.Context) error {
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

func (c *StreamableHTTPClient) refreshResources(ctx context.Context) error {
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

func (c *StreamableHTTPClient) refreshPrompts(ctx context.Context) error {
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

func (c *StreamableHTTPClient) Tools() []ToolDef           { return c.tools }
func (c *StreamableHTTPClient) Resources() []Resource      { return c.resources }
func (c *StreamableHTTPClient) Prompts() []Prompt          { return c.prompts }
func (c *StreamableHTTPClient) ServerInfo() *ServerInfo    { return c.serverInfo }
func (c *StreamableHTTPClient) GetServerInfo() *ServerInfo { return c.serverInfo }
func (c *StreamableHTTPClient) Initialized() bool          { return c.initialized }
func (c *StreamableHTTPClient) Close() error               { return c.Shutdown(context.Background()) }

// CallTool 调用远程 MCP 工具
func (c *StreamableHTTPClient) CallTool(ctx context.Context, name string, arguments map[string]any) (*CallToolResult, error) {
	params := map[string]any{"name": name, "arguments": arguments}
	result, err := c.sendRequest(ctx, MethodCallTool, params)
	if err != nil {
		return nil, err
	}
	var toolResult CallToolResult
	if err := json.Unmarshal(result, &toolResult); err != nil {
		return nil, fmt.Errorf("解析工具结果失败: %w", err)
	}
	return &toolResult, nil
}

// Shutdown 关闭连接
func (c *StreamableHTTPClient) Shutdown(_ context.Context) error {
	c.initialized = false
	return nil
}

// ============================================================================
// sendRequest / sendNotification — HTTP POST + SSE parsing
// ============================================================================

func (c *StreamableHTTPClient) sendRequest(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	c.mu.Unlock()

	req := Request{JSONRPC: "2.0", ID: id, Method: method}
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		req.Params = data
	}

	body, _ := json.Marshal(req)
	resp, err := c.doHTTPRequest(ctx, body)
	if err != nil {
		return nil, err
	}

	var rpcResp Response
	if err := json.Unmarshal(resp, &rpcResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("MCP 错误 (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	return rpcResp.Result, nil
}

func (c *StreamableHTTPClient) sendNotification(ctx context.Context, method string, params any) error {
	notif := Notification{JSONRPC: "2.0", Method: method}
	if params != nil {
		data, _ := json.Marshal(params)
		notif.Params = data
	}
	body, _ := json.Marshal(notif)
	_, err := c.doHTTPRequest(ctx, body)
	return err
}

func (c *StreamableHTTPClient) doHTTPRequest(ctx context.Context, body []byte) (json.RawMessage, error) {
	url := c.baseURL + "/mcp"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", c.sessionID)
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP 请求失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Capture session ID from response
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		c.sessionID = sid
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(errBody))
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "text/event-stream") {
		return c.parseSSEResponse(resp.Body)
	}

	// JSON response
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	return json.RawMessage(raw), nil
}

// parseSSEResponse 从 SSE 流中提取最后一个 JSON-RPC response
func (c *StreamableHTTPClient) parseSSEResponse(body io.Reader) (json.RawMessage, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var lastData string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data: ") {
			lastData = strings.TrimPrefix(line, "data: ")
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("SSE 读取失败: %w", err)
	}
	if lastData == "" {
		return nil, fmt.Errorf("SSE 流中无数据")
	}
	return json.RawMessage(lastData), nil
}

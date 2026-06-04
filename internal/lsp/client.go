package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/vault"
)

// ============================================================================
// LSP Client — 语言服务器协议客户端
// 参考: OpenCode internal/lsp/ (client.go + transport.go + protocol.go)
// ============================================================================

// Client LSP 客户端
type Client struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  *bufio.Reader
	mu      sync.Mutex
	writeMu sync.Mutex
	nextID  int
	pending map[int]chan jsonRPCResponse
	done    chan struct{}
	readErr error

	// 诊断缓存
	diagnostics  map[string][]Diagnostic
	diagMu       sync.RWMutex
	fileVersions map[string]int

	// 服务端状态
	initialized        bool
	serverCapabilities ServerCapabilities
}

// ServerCapabilities LSP 服务端能力
type ServerCapabilities struct {
	CompletionProvider  bool `json:"completion_provider"`
	HoverProvider       bool `json:"hover_provider"`
	DefinitionProvider  bool `json:"definition_provider"`
	ReferencesProvider  bool `json:"references_provider"`
	DiagnosticsProvider bool `json:"diagnostics_provider"`
}

// Diagnostic 诊断信息
type Diagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Message  string `json:"message"`
	Severity int    `json:"severity"` // 1=Error, 2=Warning, 3=Info, 4=Hint
}

// ============================================================================
// NewClient — 启动 LSP 服务器
// ============================================================================

// NewClient 创建并初始化 LSP 客户端
func NewClient(ctx context.Context, command string, args []string, workingDir string) (*Client, error) {
	cmd := exec.CommandContext(ctx, command, args...) // #nosec G204 -- LSP command comes from project configuration and is executed without a shell.
	cmd.Dir = workingDir

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("创建 stdin 管道失败: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("创建 stdout 管道失败: %w", err)
	}

	c := &Client{
		cmd:          cmd,
		stdin:        stdin,
		stdout:       bufio.NewReader(stdout),
		pending:      make(map[int]chan jsonRPCResponse),
		done:         make(chan struct{}),
		diagnostics:  make(map[string][]Diagnostic),
		fileVersions: make(map[string]int),
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 LSP 服务失败: %w", err)
	}
	safego.Go("lsp.read_loop", c.readLoop)

	// 发送 initialize 请求
	if err := c.initialize(ctx, workingDir); err != nil {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("LSP 初始化失败: %w", err)
	}

	return c, nil
}

// ============================================================================
// initialize — LSP 握手
// ============================================================================

func (c *Client) initialize(ctx context.Context, rootPath string) error {
	params := map[string]any{
		"processId": nil,
		"rootPath":  rootPath,
		"rootUri":   pathToURI(rootPath),
		"capabilities": map[string]any{
			"textDocument": map[string]any{
				"diagnostic": map[string]any{"dynamicRegistration": true},
			},
		},
		"workspaceFolders": []map[string]any{
			{"uri": pathToURI(rootPath), "name": rootPath},
		},
	}

	resp, err := c.sendRequest(ctx, "initialize", params)
	if err != nil {
		return err
	}

	var result struct {
		Capabilities struct {
			CompletionProvider any `json:"completionProvider"`
			HoverProvider      any `json:"hoverProvider"`
			DefinitionProvider any `json:"definitionProvider"`
			ReferencesProvider any `json:"referencesProvider"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(resp, &result); err == nil {
		c.serverCapabilities = ServerCapabilities{
			CompletionProvider:  result.Capabilities.CompletionProvider != nil,
			HoverProvider:       result.Capabilities.HoverProvider != nil,
			DefinitionProvider:  result.Capabilities.DefinitionProvider != nil,
			ReferencesProvider:  result.Capabilities.ReferencesProvider != nil,
			DiagnosticsProvider: true,
		}
	}

	// 发送 initialized 通知
	if err := c.sendNotification("initialized", map[string]any{}); err != nil {
		return err
	}
	c.initialized = true

	return nil
}

// ============================================================================
// sendRequest / sendNotification — JSON-RPC 2.0 通信
// ============================================================================

type jsonRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *Client) sendRequest(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	ch := make(chan jsonRPCResponse, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	req := jsonRPCRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params}
	if err := c.writeJSON(req); err != nil {
		c.removePending(id)
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}

	select {
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("LSP 错误: %s (code %d)", resp.Error.Message, resp.Error.Code)
		}
		return resp.Result, nil
	case <-ctx.Done():
		c.removePending(id)
		return nil, ctx.Err()
	case <-c.done:
		c.removePending(id)
		if c.readErr != nil {
			return nil, fmt.Errorf("LSP 连接已关闭: %w", c.readErr)
		}
		return nil, fmt.Errorf("LSP 连接已关闭")
	}
}

func (c *Client) sendNotification(method string, params any) error {
	notif := jsonRPCNotification{JSONRPC: "2.0", Method: method, Params: params}
	return c.writeJSON(notif)
}

func (c *Client) writeJSON(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(data))
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if _, err := c.stdin.Write([]byte(header)); err != nil {
		return err
	}
	if _, err := c.stdin.Write(data); err != nil {
		return err
	}
	return nil
}

func (c *Client) readLoop() {
	defer close(c.done)
	for {
		body, err := readLSPMessage(c.stdout)
		if err != nil {
			c.failPending(err)
			return
		}
		var envelope struct {
			ID     *int            `json:"id,omitempty"`
			Method string          `json:"method,omitempty"`
			Params json.RawMessage `json:"params,omitempty"`
		}
		if err := json.Unmarshal(body, &envelope); err != nil {
			continue
		}
		if envelope.ID != nil {
			var resp jsonRPCResponse
			if err := json.Unmarshal(body, &resp); err != nil {
				continue
			}
			c.deliverResponse(resp)
			continue
		}
		if envelope.Method != "" {
			c.handleNotification(jsonRPCNotification{
				JSONRPC: "2.0",
				Method:  envelope.Method,
				Params:  envelope.Params,
			})
		}
	}
}

func (c *Client) deliverResponse(resp jsonRPCResponse) {
	c.mu.Lock()
	ch, ok := c.pending[resp.ID]
	if ok {
		delete(c.pending, resp.ID)
	}
	c.mu.Unlock()
	if ok {
		ch <- resp
	}
}

func (c *Client) failPending(err error) {
	c.mu.Lock()
	c.readErr = err
	pending := c.pending
	c.pending = make(map[int]chan jsonRPCResponse)
	c.mu.Unlock()
	for _, ch := range pending {
		ch <- jsonRPCResponse{
			Error: &jsonRPCError{Code: -32000, Message: vault.ScrubSecrets(err.Error())},
		}
	}
}

func (c *Client) removePending(id int) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

func readLSPMessage(r *bufio.Reader) ([]byte, error) {
	contentLength := 0
	for {
		headerLine, err := r.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("读取响应头失败: %w", err)
		}
		headerLine = strings.TrimRight(headerLine, "\r\n")
		if headerLine == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(headerLine), "content-length:") {
			_, _ = fmt.Sscanf(headerLine, "Content-Length: %d", &contentLength)
			if contentLength == 0 {
				_, _ = fmt.Sscanf(headerLine, "content-length: %d", &contentLength)
			}
		}
	}
	if contentLength <= 0 {
		return nil, fmt.Errorf("无效 LSP Content-Length")
	}
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}
	return body, nil
}

func (c *Client) handleNotification(notif jsonRPCNotification) {
	if notif.Method != "textDocument/publishDiagnostics" {
		return
	}
	var params struct {
		URI         string `json:"uri"`
		Diagnostics []struct {
			Range struct {
				Start struct {
					Line      int `json:"line"`
					Character int `json:"character"`
				} `json:"start"`
			} `json:"range"`
			Severity int    `json:"severity"`
			Message  string `json:"message"`
		} `json:"diagnostics"`
	}
	raw, _ := json.Marshal(notif.Params)
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return
	}
	filePath := uriToPath(params.URI)
	diagnostics := make([]Diagnostic, 0, len(params.Diagnostics))
	for _, item := range params.Diagnostics {
		diagnostics = append(diagnostics, Diagnostic{
			File:     filePath,
			Line:     item.Range.Start.Line,
			Column:   item.Range.Start.Character,
			Message:  item.Message,
			Severity: item.Severity,
		})
	}
	c.diagMu.Lock()
	c.diagnostics[filePath] = diagnostics
	c.diagMu.Unlock()
}

// ============================================================================
// OpenFile — 打开文件并通知 LSP
// ============================================================================

// OpenFile 打开文件通知
func (c *Client) OpenFile(ctx context.Context, filePath, languageID, content string) error {
	c.mu.Lock()
	c.fileVersions[filePath] = 1
	c.mu.Unlock()
	return c.sendNotification("textDocument/didOpen", map[string]any{
		"textDocument": map[string]any{
			"uri":        pathToURI(filePath),
			"languageId": languageID,
			"text":       content,
			"version":    1,
		},
	})
}

// NotifyChange 通知文件内容变更
func (c *Client) NotifyChange(ctx context.Context, filePath, content string) error {
	c.mu.Lock()
	version := c.fileVersions[filePath] + 1
	if version <= 1 {
		version = 2
	}
	c.fileVersions[filePath] = version
	c.mu.Unlock()
	return c.sendNotification("textDocument/didChange", map[string]any{
		"textDocument": map[string]any{
			"uri":     pathToURI(filePath),
			"version": version,
		},
		"contentChanges": []map[string]any{
			{"text": content},
		},
	})
}

// CloseFile 关闭文件通知
func (c *Client) CloseFile(ctx context.Context, filePath string) error {
	c.mu.Lock()
	delete(c.fileVersions, filePath)
	c.mu.Unlock()
	return c.sendNotification("textDocument/didClose", map[string]any{
		"textDocument": map[string]any{
			"uri": pathToURI(filePath),
		},
	})
}

// ============================================================================
// 公开的 LSP 能力
// ============================================================================

// GetDiagnostics 获取文件诊断信息
func (c *Client) GetDiagnostics(filePath string) []Diagnostic {
	c.diagMu.RLock()
	defer c.diagMu.RUnlock()
	return c.diagnostics[filePath]
}

// GetAllDiagnostics 获取所有诊断信息
func (c *Client) GetAllDiagnostics() map[string][]Diagnostic {
	c.diagMu.RLock()
	defer c.diagMu.RUnlock()
	result := make(map[string][]Diagnostic)
	for k, v := range c.diagnostics {
		result[k] = append([]Diagnostic(nil), v...)
	}
	return result
}

// GetDefinition 获取符号定义位置
func (c *Client) GetDefinition(ctx context.Context, filePath string, line, column int) (string, int, int, error) {
	if !c.serverCapabilities.DefinitionProvider {
		return "", 0, 0, fmt.Errorf("LSP 服务端不支持 definition")
	}
	result, err := c.sendRequest(ctx, "textDocument/definition", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(filePath)},
		"position":     map[string]int{"line": line, "character": column},
	})
	if err != nil {
		return "", 0, 0, err
	}
	// 简单解析 URI + position
	var location struct {
		URI   string `json:"uri"`
		Range struct {
			Start struct {
				Line      int `json:"line"`
				Character int `json:"character"`
			} `json:"start"`
		} `json:"range"`
	}
	if err := json.Unmarshal(result, &location); err != nil {
		return "", 0, 0, fmt.Errorf("解析 definition 结果失败: %w", err)
	}
	return uriToPath(location.URI), location.Range.Start.Line, location.Range.Start.Character, nil
}

// GetHover 获取悬停信息
func (c *Client) GetHover(ctx context.Context, filePath string, line, column int) (string, error) {
	if !c.serverCapabilities.HoverProvider {
		return "", fmt.Errorf("LSP 服务端不支持 hover")
	}
	result, err := c.sendRequest(ctx, "textDocument/hover", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(filePath)},
		"position":     map[string]int{"line": line, "character": column},
	})
	if err != nil {
		return "", err
	}
	var hover struct {
		Contents any `json:"contents"`
	}
	if err := json.Unmarshal(result, &hover); err != nil {
		return "", fmt.Errorf("解析 hover 结果失败: %w", err)
	}
	return fmt.Sprintf("%v", hover.Contents), nil
}

// GetReferences 获取引用列表
func (c *Client) GetReferences(ctx context.Context, filePath string, line, column int) ([]string, error) {
	if !c.serverCapabilities.ReferencesProvider {
		return nil, fmt.Errorf("LSP 服务端不支持 references")
	}
	result, err := c.sendRequest(ctx, "textDocument/references", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(filePath)},
		"position":     map[string]int{"line": line, "character": column},
		"context":      map[string]bool{"includeDeclaration": true},
	})
	if err != nil {
		return nil, err
	}
	var locations []struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(result, &locations); err != nil {
		return nil, fmt.Errorf("解析 references 结果失败: %w", err)
	}
	var refs []string
	for _, loc := range locations {
		refs = append(refs, uriToPath(loc.URI))
	}
	return refs, nil
}

// ============================================================================
// Shutdown — 关闭 LSP 客户端
// ============================================================================

// Shutdown 优雅关闭
func (c *Client) Shutdown(ctx context.Context) error {
	if _, err := c.sendRequest(ctx, "shutdown", nil); err != nil {
		_ = err // 忽略关闭错误
	}
	_ = c.sendNotification("exit", nil)
	// 先关闭 stdin 通知子进程输入结束，再 Kill 进程
	if c.stdin != nil {
		_ = c.stdin.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Kill()
	}
	return nil
}

// ============================================================================
// LSP 服务器自动发现
// ============================================================================

// ServerConfig LSP 服务器配置
type ServerConfig struct {
	Name         string   `json:"name,omitempty"`
	LanguageID   string   `json:"language_id"`
	Command      string   `json:"command"`
	Args         []string `json:"args"`
	FilePatterns []string `json:"file_patterns"`
	Enabled      bool     `json:"enabled"`
	Source       string   `json:"source,omitempty"`
}

// DefaultServerConfigs 默认 LSP 服务器配置
func DefaultServerConfigs() []ServerConfig {
	return []ServerConfig{
		{Name: "gopls", LanguageID: "go", Command: "gopls", FilePatterns: []string{"*.go"}, Enabled: true, Source: "default"},
		{Name: "typescript", LanguageID: "typescript", Command: "typescript-language-server", Args: []string{"--stdio"}, FilePatterns: []string{"*.ts", "*.tsx"}, Enabled: true, Source: "default"},
		{Name: "rust-analyzer", LanguageID: "rust", Command: "rust-analyzer", FilePatterns: []string{"*.rs"}, Enabled: true, Source: "default"},
		{Name: "pyright", LanguageID: "python", Command: "pyright-langserver", Args: []string{"--stdio"}, FilePatterns: []string{"*.py"}, Enabled: true, Source: "default"},
	}
}

// ============================================================================
// 辅助函数
// ============================================================================

func pathToURI(path string) string {
	return "file:///" + strings.ReplaceAll(filepath.ToSlash(path), " ", "%20")
}

func uriToPath(uri string) string {
	return strings.TrimPrefix(strings.ReplaceAll(uri, "%20", " "), "file:///")
}

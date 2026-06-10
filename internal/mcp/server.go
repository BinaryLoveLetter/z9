package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// MCPServer — MCP 服务端
// 将 Alaric 的工具暴露为 MCP 标准协议工具，供外部 AI 调用
// 参考: Codex mcp-server
// ============================================================================

// Server MCP 服务端
type Server struct {
	info     ServerInfo
	tools    []tools.Tool
	executor *tools.ToolExecutor
	mu       sync.Mutex
	running  bool
}

// NewServer 创建 MCP 服务端
func NewServer(name, version string, tls []tools.Tool) *Server {
	return &Server{
		info:     ServerInfo{Name: name, Version: version},
		tools:    tls,
		executor: tools.NewToolExecutor(tls),
	}
}

// ============================================================================
// Handle — 处理单个 JSON-RPC 请求/通知
// ============================================================================

// Handle 处理 JSON-RPC 消息
func (s *Server) Handle(ctx context.Context, raw []byte) (*Response, error) {
	// 尝试解析为 Request
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return newErrorResponse(nil, ErrParseError, "无法解析请求"), nil
	}

	// 通知（无 ID）
	if req.ID == nil {
		s.handleNotification(ctx, &req)
		return nil, nil
	}

	return s.handleRequest(ctx, &req), nil
}

func (s *Server) handleRequest(ctx context.Context, req *Request) *Response {
	switch req.Method {
	case MethodInitialize:
		return s.handleInitialize(req)

	case MethodListTools:
		return s.handleListTools(req)

	case MethodCallTool:
		return s.handleCallTool(ctx, req)

	default:
		return newErrorResponse(req.ID, ErrMethodNotFound,
			fmt.Sprintf("未知方法: %s", req.Method))
	}
}

func (s *Server) handleNotification(ctx context.Context, req *Request) {
	switch req.Method {
	case MethodInitialized:
		// 客户端确认初始化完成
	}
}

// ============================================================================
// initialize — 握手
// ============================================================================

func (s *Server) handleInitialize(req *Request) *Response {
	return newResult(req.ID, InitializeResult{
		ProtocolVersion: "2024-11-05",
		ServerInfo:      s.info,
		Capabilities: Capabilities{
			Tools: &ToolsCapability{},
		},
	})
}

// ============================================================================
// tools/list — 返回工具列表
// ============================================================================

func (s *Server) handleListTools(req *Request) *Response {
	type listResult struct {
		Tools []ToolDef `json:"tools"`
	}

	defs := make([]ToolDef, len(s.tools))
	for i, t := range s.tools {
		info := t.Info()
		props := make(map[string]Property)
		required := make([]string, 0)

		for _, f := range info.Parameters {
			props[f.Name] = Property{
				Type:        string(f.Type),
				Description: f.Description,
				Enum:        f.Enum,
			}
			if f.Required {
				required = append(required, f.Name)
			}
		}

		defs[i] = ToolDef{
			Name:        info.Name,
			Description: info.Description,
			InputSchema: JSONSchema{
				Type:       "object",
				Properties: props,
				Required:   required,
			},
		}
	}

	return newResult(req.ID, listResult{Tools: defs})
}

// ============================================================================
// tools/call — 执行工具
// ============================================================================

func (s *Server) handleCallTool(ctx context.Context, req *Request) *Response {
	var params CallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return newErrorResponse(req.ID, ErrInvalidParams, "无法解析参数")
	}

	tool, ok := s.executor.Get(params.Name)
	if !ok {
		return newErrorResponse(req.ID, ErrMethodNotFound,
			fmt.Sprintf("未知工具: %s", params.Name))
	}

	var input map[string]any
	if err := json.Unmarshal(params.Arguments, &input); err != nil {
		input = map[string]any{}
	}

	result, err := tools.ExecuteTool(ctx, tool, input, types.ToolContext{})
	if err != nil {
		return newResult(req.ID, CallToolResult{
			Content: []ContentBlock{
				{Type: "text", Text: fmt.Sprintf("工具执行错误: %v", err)},
			},
			IsError: true,
		})
	}

	if result.IsError {
		return newResult(req.ID, CallToolResult{
			Content: []ContentBlock{
				{Type: "text", Text: result.Error},
			},
			IsError: true,
		})
	}

	return newResult(req.ID, CallToolResult{
		Content: []ContentBlock{
			{Type: "text", Text: result.Content},
		},
	})
}

// ============================================================================
// ServeStdio — 通过 stdio 运行 MCP 服务
// ============================================================================

// ServeStdio 启动 stdio 传输的服务
func (s *Server) ServeStdio(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("MCP 服务已在运行")
	}
	s.running = true
	s.mu.Unlock()

	reader := bufio.NewReader(os.Stdin)
	writer := os.Stdout

	type readResult struct {
		raw []byte
		err error
	}

	for {
		// 在独立 goroutine 中阻塞读取，主循环可响应 context 取消
		ch := make(chan readResult, 1)
		go func() {
			raw, err := readMessage(reader)
			ch <- readResult{raw: raw, err: err}
		}()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case result := <-ch:
			if result.err != nil {
				if result.err == io.EOF {
					return nil
				}
				return fmt.Errorf("读取消息失败: %w", result.err)
			}

			resp, err := s.Handle(ctx, result.raw)
			if err != nil {
				errResp := newErrorResponse(nil, ErrInternalError, err.Error())
				if err := writeMessage(writer, errResp); err != nil {
					return fmt.Errorf("write error response: %w", err)
				}
				continue
			}

			if resp != nil {
				if err := writeMessage(writer, resp); err != nil {
					return fmt.Errorf("写入响应失败: %w", err)
				}
			}
		}
	}
}

// ============================================================================
// Transport — stdio 传输
// ============================================================================

// StdioTransport stdio 传输实现
type StdioTransport struct {
	reader *bufio.Reader
	writer io.Writer
}

// NewStdioTransport 创建 stdio 传输
func NewStdioTransport() *StdioTransport {
	return &StdioTransport{
		reader: bufio.NewReader(os.Stdin),
		writer: os.Stdout,
	}
}

func (t *StdioTransport) Read() ([]byte, error) {
	return readMessage(t.reader)
}

func (t *StdioTransport) Write(data []byte) error {
	_, err := t.writer.Write(data)
	return err
}

func (t *StdioTransport) Close() error { return nil }

// ============================================================================
// 消息读写
// ============================================================================

func readMessage(reader *bufio.Reader) ([]byte, error) {
	// 读取 Content-Length 头
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	var contentLength int
	if _, err := fmt.Sscanf(line, "Content-Length: %d", &contentLength); err != nil {
		return nil, fmt.Errorf("invalid content length header: %w", err)
	}
	if contentLength < 0 {
		return nil, fmt.Errorf("invalid negative content length: %d", contentLength)
	}

	// 跳过空行
	if _, err := reader.ReadString('\n'); err != nil {
		return nil, fmt.Errorf("read header terminator: %w", err)
	}

	// 读取 body
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, fmt.Errorf("读取消息体失败: %w", err)
	}

	return body, nil
}

func writeMessage(w io.Writer, resp *Response) error {
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(data))
	if _, err := w.Write([]byte(header)); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// 确保导入无未使用
var _ schema.Field

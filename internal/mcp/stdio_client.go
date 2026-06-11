package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
)

// StdioClient connects to an MCP server via stdio (subprocess).
type StdioClient struct {
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	stdout    io.ReadCloser
	mu        sync.Mutex
	idSeq     int
	pending   map[int]chan json.RawMessage
	closeOnce sync.Once
	closeErr  error
}

// StdioServerConfig describes how to launch an MCP server subprocess.
type StdioServerConfig struct {
	Command string
	Args    []string
	Env     map[string]string
}

// NewStdioClient starts the MCP server subprocess and performs initialization.
func NewStdioClient(ctx context.Context, cfg StdioServerConfig) (*StdioClient, error) {
	cmd := exec.CommandContext(ctx, cfg.Command, cfg.Args...) // #nosec G204 -- MCP server command is explicit user configuration and is executed without a shell.
	for k, v := range cfg.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}
	cmd.WaitDelay = 500 * time.Millisecond

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", cfg.Command, err)
	}

	client := &StdioClient{
		cmd:     cmd,
		stdin:   stdin,
		stdout:  stdout,
		pending: make(map[int]chan json.RawMessage),
	}

	// Read stderr for diagnostics
	safego.Go("mcp.stdio_stderr", func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			// Log stderr as diagnostic
			_ = scanner.Text()
		}
	})

	// Read responses
	safego.Go("mcp.stdio_read_loop", client.readLoop)

	// Initialize
	if _, err := client.call(ctx, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]string{
			"name":    "z9",
			"version": "0.4.0",
		},
	}); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("initialize: %w", err)
	}

	return client, nil
}

// ListTools returns the tools available from this MCP server.
func (c *StdioClient) ListTools(ctx context.Context) ([]map[string]any, error) {
	result, err := c.call(ctx, "tools/list", nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Tools []map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("parse tools: %w", err)
	}
	return resp.Tools, nil
}

// CallTool invokes a tool on the MCP server.
func (c *StdioClient) CallTool(ctx context.Context, name string, args map[string]any) (string, error) {
	result, err := c.call(ctx, "tools/call", map[string]any{
		"name":      name,
		"arguments": args,
	})
	if err != nil {
		return "", err
	}
	return string(result), nil
}

// Close stops the subprocess.
func (c *StdioClient) Close() error {
	if c == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		if c.cmd == nil || c.cmd.Process == nil {
			return
		}
		_ = c.stdin.Close()
		done := make(chan error, 1)
		safego.Go("mcp.stdio_wait", func() {
			done <- c.cmd.Wait()
		})
		select {
		case err := <-done:
			c.closeErr = err
		case <-time.After(2 * time.Second):
			if err := c.cmd.Process.Kill(); err != nil {
				c.closeErr = err
			}
			if err := <-done; c.closeErr == nil {
				c.closeErr = err
			}
		}
		_ = c.stdout.Close()
	})
	return c.closeErr
}

type jsonrpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type jsonrpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonrpcError   `json:"error,omitempty"`
}

type jsonrpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *StdioClient) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	c.idSeq++
	id := c.idSeq
	ch := make(chan json.RawMessage, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	req := jsonrpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}
	data, _ := json.Marshal(req)
	data = append(data, '\n')
	if _, err := c.stdin.Write(data); err != nil {
		return nil, err
	}

	select {
	case result := <-ch:
		return result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *StdioClient) readLoop() {
	scanner := bufio.NewScanner(c.stdout)
	// Increase buffer for large responses
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		var resp jsonrpcResponse
		if err := json.Unmarshal(line, &resp); err != nil {
			continue
		}
		c.mu.Lock()
		ch, ok := c.pending[resp.ID]
		c.mu.Unlock()
		if ok {
			ch <- resp.Result
		}
	}
}

package mcp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// jsonrpcEcho is a simple Go program that echoes JSON-RPC responses.
// It reads one request line, then writes the expected response.
// Used as a subprocess for testing StdioClient.
const jsonrpcEchoSrc = `
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var req struct {
			JSONRPC string ` + "`json:\"jsonrpc\"`" + `
			ID      int    ` + "`json:\"id\"`" + `
			Method  string ` + "`json:\"method\"`" + `
		}
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			continue
		}

		var result any
		switch req.Method {
		case "initialize":
			result = map[string]any{
				"capabilities": map[string]any{},
				"serverInfo": map[string]any{
					"name":    "test-server",
					"version": "1.0.0",
				},
			}
		case "tools/list":
			result = map[string]any{
				"tools": []map[string]any{
					{"name": "echo", "description": "Echoes input"},
					{"name": "add", "description": "Adds two numbers"},
				},
			}
		case "tools/call":
			result = map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": "tool result: ok"},
				},
			}
		default:
			result = map[string]any{"ok": true}
		}

		resp := map[string]any{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result":  result,
		}
		data, _ := json.Marshal(resp)
		fmt.Println(string(data))
	}
}
`

var jsonrpcEchoBinary string

func TestMain(m *testing.M) {
	if os.Getenv("Z9_MCP_FAKE_SERVER") == "1" || os.Getenv("Z9_MCP_JSONL_FAKE_SERVER") == "1" {
		os.Exit(m.Run())
	}

	dir, err := os.MkdirTemp("", "alaric-mcp-echo-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "create echo helper dir: %v\n", err)
		os.Exit(1)
	}
	jsonrpcEchoBinary = filepath.Join(dir, "echo")
	if isWindowsTest() {
		jsonrpcEchoBinary += ".exe"
	}
	if err := buildEchoBinary(dir, jsonrpcEchoBinary); err != nil {
		_ = os.RemoveAll(dir)
		fmt.Fprintf(os.Stderr, "build echo helper: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	if err := removeEchoHelperDir(dir); err != nil && code == 0 {
		fmt.Fprintf(os.Stderr, "remove echo helper dir: %v\n", err)
		code = 1
	}
	os.Exit(code)
}

func removeEchoHelperDir(dir string) error {
	var err error
	for i := 0; i < 5; i++ {
		err = os.RemoveAll(dir)
		if err == nil {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return err
}

// buildEchoBinary compiles the JSON-RPC echo helper once for this test package.
func buildEchoBinary(dir, bin string) error {
	src := filepath.Join(dir, "echo.go")
	if err := os.WriteFile(src, []byte(jsonrpcEchoSrc), 0644); err != nil {
		return fmt.Errorf("write echo source: %w", err)
	}
	cmd := exec.Command("go", "build", "-o", bin, src)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, out)
	}
	return nil
}

func echoBinaryForTest(t *testing.T) string {
	t.Helper()
	if jsonrpcEchoBinary == "" {
		t.Fatal("echo helper binary was not built")
	}
	return jsonrpcEchoBinary
}

func isWindowsTest() bool {
	return os.PathSeparator == '\\'
}

const stdioClientTestTimeout = 30 * time.Second

func TestStdioClientInitialize(t *testing.T) {
	bin := echoBinaryForTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), stdioClientTestTimeout)
	defer cancel()

	client, err := NewStdioClient(ctx, StdioServerConfig{
		Command: bin,
	})
	if err != nil {
		t.Fatalf("NewStdioClient: %v", err)
	}
	defer client.Close()

	// Verify client was created
	if client.cmd == nil {
		t.Fatal("expected non-nil cmd")
	}
	if client.cmd.Process == nil {
		t.Fatal("expected running process")
	}
}

func TestStdioClientUsesBoundedNonInteractiveCommand(t *testing.T) {
	bin := echoBinaryForTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), stdioClientTestTimeout)
	defer cancel()

	client, err := NewStdioClient(ctx, StdioServerConfig{
		Command: bin,
		Env: map[string]string{
			"Z9_MCP_TEST_ENV":     "kept",
			"GIT_TERMINAL_PROMPT": "1",
			"NO_COLOR":            "0",
		},
	})
	if err != nil {
		t.Fatalf("NewStdioClient: %v", err)
	}
	defer client.Close()

	if client.cmd.WaitDelay != mcpClientCommandWaitDelay {
		t.Fatalf("WaitDelay = %s, want %s", client.cmd.WaitDelay, mcpClientCommandWaitDelay)
	}
	for key, want := range map[string]string{
		"Z9_MCP_TEST_ENV":     "kept",
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"PAGER":               "cat",
		"TERM":                "dumb",
		"NO_COLOR":            "1",
	} {
		if got := commandEnvValue(client.cmd.Env, key); got != want {
			t.Fatalf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestStdioClientListTools(t *testing.T) {
	bin := echoBinaryForTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), stdioClientTestTimeout)
	defer cancel()

	client, err := NewStdioClient(ctx, StdioServerConfig{
		Command: bin,
	})
	if err != nil {
		t.Fatalf("NewStdioClient: %v", err)
	}
	defer client.Close()

	tools, err := client.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}
	if tools[0]["name"] != "echo" {
		t.Errorf("tool[0].name = %v, want echo", tools[0]["name"])
	}
	if tools[1]["name"] != "add" {
		t.Errorf("tool[1].name = %v, want add", tools[1]["name"])
	}
}

func TestStdioClientCallTool(t *testing.T) {
	bin := echoBinaryForTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), stdioClientTestTimeout)
	defer cancel()

	client, err := NewStdioClient(ctx, StdioServerConfig{
		Command: bin,
	})
	if err != nil {
		t.Fatalf("NewStdioClient: %v", err)
	}
	defer client.Close()

	result, err := client.CallTool(ctx, "echo", map[string]any{"message": "hello"})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if result == "" {
		t.Error("expected non-empty result")
	}
	if !strings.Contains(result, "tool result") && !strings.Contains(result, "ok") {
		t.Logf("result: %s", result)
	}
}

func TestStdioClientNoProcess(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := NewStdioClient(ctx, StdioServerConfig{
		Command: "/nonexistent/binary/that/does/not/exist_12345",
	})
	if err == nil {
		t.Error("expected error for nonexistent binary")
	}
}

func TestStdioClientContextCancel(t *testing.T) {
	bin := echoBinaryForTest(t)
	ctx, cancel := context.WithCancel(context.Background())

	client, err := NewStdioClient(ctx, StdioServerConfig{
		Command: bin,
	})
	if err != nil {
		t.Fatalf("NewStdioClient: %v", err)
	}

	// Cancel context, then try to call
	cancel()
	_, err = client.CallTool(ctx, "echo", nil)
	if err == nil {
		t.Error("expected error after context cancel")
	}
	client.Close()
}

func TestStdioServerConfigDefaults(t *testing.T) {
	cfg := StdioServerConfig{
		Command: "npx",
		Args:    []string{"-y", "@anthropic/mcp-server-postgres"},
	}
	if cfg.Command != "npx" {
		t.Error("command mismatch")
	}
	if len(cfg.Args) != 2 {
		t.Error("args count mismatch")
	}
}

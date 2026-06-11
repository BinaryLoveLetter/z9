package mcp

import (
	"context"
	"os"
	"os/exec"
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

// buildEchoBinary compiles the JSON-RPC echo helper.
func buildEchoBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	src := dir + "/echo.go"
	if err := os.WriteFile(src, []byte(jsonrpcEchoSrc), 0644); err != nil {
		t.Fatalf("write echo source: %v", err)
	}
	bin := dir + "/echo"
	if isWindowsTest() {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, src)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build echo binary: %v\n%s", err, out)
	}
	return bin
}

func isWindowsTest() bool {
	return os.PathSeparator == '\\'
}

const stdioClientTestTimeout = 30 * time.Second

func TestStdioClientInitialize(t *testing.T) {
	bin := buildEchoBinary(t)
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

func TestStdioClientListTools(t *testing.T) {
	bin := buildEchoBinary(t)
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
	bin := buildEchoBinary(t)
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
	bin := buildEchoBinary(t)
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

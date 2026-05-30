package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alaric-ai/alaric/internal/config"
)

func TestStreamableHTTPConnect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Mcp-Session-Id", "test-session-123")
		// Respond to initialize
		json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": "test-server", "version": "1.0"},
				"capabilities":    map[string]any{"tools": map[string]any{}},
			},
		})
	}))
	defer server.Close()

	client := NewStreamableHTTPClient("test", server.URL, nil)
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if !client.Initialized() {
		t.Fatal("client should be initialized")
	}
	info := client.GetServerInfo()
	if info == nil || info.Name != "test-server" {
		t.Fatalf("server info = %v, want test-server", info)
	}
}

func TestStreamableHTTPConnectError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, "server error")
	}))
	defer server.Close()

	client := NewStreamableHTTPClient("test", server.URL, nil)
	err := client.Connect(context.Background())
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
}

func TestStreamableHTTPCallTool(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		if callCount == 1 {
			// Initialize response
			json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": map[string]any{
					"protocolVersion": "2024-11-05",
					"serverInfo":      map[string]any{"name": "test", "version": "1.0"},
					"capabilities":    map[string]any{"tools": map[string]any{}},
				},
			})
			return
		}
		if callCount == 2 {
			// Initialized notification - no response body needed
			w.WriteHeader(http.StatusOK)
			return
		}
		// Tool call response
		json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      2,
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": "tool result"}},
			},
		})
	}))
	defer server.Close()

	client := NewStreamableHTTPClient("test", server.URL, nil)
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	result, err := client.CallTool(context.Background(), "test-tool", map[string]any{"arg": "value"})
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if result == nil {
		t.Fatal("result is nil")
	}
}

func TestStreamableHTTPSSE(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, ok := w.(http.Flusher)
		if !ok {
			return
		}
		io.WriteString(w, "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"protocolVersion\":\"2024-11-05\",\"serverInfo\":{\"name\":\"sse-server\",\"version\":\"1.0\"},\"capabilities\":{\"tools\":{}}}}\n\n")
		flusher.Flush()
	}))
	defer server.Close()

	client := NewStreamableHTTPClient("test", server.URL, nil)
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if !client.Initialized() {
		t.Fatal("client should be initialized via SSE")
	}
	if client.GetServerInfo().Name != "sse-server" {
		t.Fatalf("server name = %q, want sse-server", client.GetServerInfo().Name)
	}
}

func TestStreamableHTTPSessionID(t *testing.T) {
	var capturedSessionID string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedSessionID = r.Header.Get("Mcp-Session-Id")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Mcp-Session-Id", "session-abc")
		json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": "test", "version": "1.0"},
				"capabilities":    map[string]any{},
			},
		})
	}))
	defer server.Close()

	client := NewStreamableHTTPClient("test", server.URL, nil)
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	// After connect, session ID should be captured
	if client.sessionID != "session-abc" {
		t.Fatalf("sessionID = %q, want session-abc", client.sessionID)
	}

	// Subsequent requests should include the session ID
	if capturedSessionID == "" {
		t.Fatal("initial request should not have session ID, but subsequent should")
	}
}

func TestStreamableHTTPCustomHeaders(t *testing.T) {
	var authHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": "test", "version": "1.0"},
				"capabilities":    map[string]any{},
			},
		})
	}))
	defer server.Close()

	headers := map[string]string{"Authorization": "Bearer test-token-123"}
	client := NewStreamableHTTPClient("test", server.URL, headers)
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if authHeader != "Bearer test-token-123" {
		t.Fatalf("authHeader = %q, want Bearer test-token-123", authHeader)
	}
}

func TestStreamableHTTPClose(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": "test", "version": "1.0"},
				"capabilities":    map[string]any{},
			},
		})
	}))
	defer server.Close()

	client := NewStreamableHTTPClient("test", server.URL, nil)
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if client.Initialized() {
		t.Fatal("client should not be initialized after close")
	}
}

func TestStreamableHTTPManagerIntegration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Parse the request to determine what to respond with
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		method, _ := req["method"].(string)
		id := req["id"]

		switch method {
		case "initialize":
			json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": id,
				"result": map[string]any{
					"protocolVersion": "2024-11-05",
					"serverInfo":      map[string]any{"name": "integration-test", "version": "1.0"},
					"capabilities":    map[string]any{"tools": map[string]any{}},
				},
			})
		case "notifications/initialized":
			w.WriteHeader(http.StatusOK)
		case "tools/list":
			json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": id,
				"result": map[string]any{
					"tools": []map[string]any{
						{"name": "echo", "description": "Echo tool", "inputSchema": map[string]any{"type": "object"}},
					},
				},
			})
		default:
			json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": id,
				"result": map[string]any{},
			})
		}
	}))
	defer server.Close()

	enabled := true
	cfg := map[string]config.MCPServerConfig{
		"test-server": {
			URL:     server.URL,
			Enabled: &enabled,
		},
	}
	mgr := NewManager(context.Background(), cfg)
	if mgr == nil {
		t.Fatal("manager is nil")
	}
	tools := mgr.Tools()
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(tools))
	}
}

package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestFakeMCPServerHelper(t *testing.T) {
	if os.Getenv("Z9_MCP_JSONL_FAKE_SERVER") == "1" {
		if err := serveFakeJSONLMCPServer(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		os.Exit(0)
	}
	if os.Getenv("Z9_MCP_FAKE_SERVER") != "1" {
		return
	}
	server := NewServer("fake-server", "1.0.0", []tools.Tool{newTestTool()})
	if err := server.ServeStdio(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(0)
}

func serveFakeJSONLMCPServer() error {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	encoder := json.NewEncoder(os.Stdout)
	initialized := false
	for scanner.Scan() {
		var req struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      any             `json:"id,omitempty"`
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params,omitempty"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			return fmt.Errorf("decode JSONL request: %w", err)
		}
		if req.ID == nil {
			if req.Method == MethodInitialized {
				initialized = true
			}
			continue
		}

		var result any
		switch req.Method {
		case MethodInitialize:
			if rawDelay := os.Getenv("Z9_MCP_JSONL_INIT_DELAY"); rawDelay != "" {
				delay, err := time.ParseDuration(rawDelay)
				if err != nil {
					return fmt.Errorf("parse JSONL init delay: %w", err)
				}
				time.Sleep(delay)
			}
			result = map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "jsonl-test-server", "version": "1.0.0"},
			}
		case MethodListTools:
			if !initialized {
				return fmt.Errorf("tools/list received before initialized notification")
			}
			if rawDelay := os.Getenv("Z9_MCP_JSONL_TOOLS_DELAY"); rawDelay != "" {
				delay, err := time.ParseDuration(rawDelay)
				if err != nil {
					return fmt.Errorf("parse JSONL tools delay: %w", err)
				}
				time.Sleep(delay)
			}
			result = map[string]any{"tools": []map[string]any{{
				"name":        "echo",
				"description": "Echo JSONL input",
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"message": map[string]any{"type": "string"},
					},
					"required": []string{"message"},
				},
			}}}
		case MethodCallTool:
			result = map[string]any{
				"content": []map[string]any{{"type": "text", "text": "jsonl echo ok"}},
			}
		default:
			return fmt.Errorf("unexpected JSONL method %q", req.Method)
		}
		if err := encoder.Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result":  result,
		}); err != nil {
			return fmt.Errorf("encode JSONL response: %w", err)
		}
	}
	return scanner.Err()
}

func TestManagerStartsServerAndExposesTool(t *testing.T) {
	manager := NewManager(context.Background(), map[string]config.MCPServerConfig{
		"fake server": {
			Command:      os.Args[0],
			Args:         []string{"-test.run=TestFakeMCPServerHelper"},
			StdioFraming: config.MCPStdioFramingContentLength,
			Env: map[string]string{
				"Z9_MCP_FAKE_SERVER": "1",
				"Z9_MCP_TEST_ENV":    "private-value-must-not-leak",
			},
		},
	})
	defer manager.Close()

	status := manager.Status()
	if status.Configured != 1 || status.Connected != 1 || status.ToolCount != 1 {
		t.Fatalf("unexpected manager status: %#v", status)
	}
	if strings.Contains(fmt.Sprintf("%#v", status), "private-value-must-not-leak") {
		t.Fatalf("status leaked env value: %#v", status)
	}

	tls := manager.Tools()
	if len(tls) != 1 {
		t.Fatalf("expected one remote tool, got %d", len(tls))
	}
	if tls[0].Info().Name != "mcp_fake_server_test_tool" {
		t.Fatalf("unexpected tool name: %s", tls[0].Info().Name)
	}

	decision := tls[0].CheckPermissions(map[string]any{"message": "hello"}, types.ToolContext{})
	if decision.Behavior != "ask" {
		t.Fatalf("default MCP permission should ask, got %#v", decision)
	}
	decision = tls[0].CheckPermissions(map[string]any{"message": "hello"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits},
	})
	if decision.Behavior != "ask" {
		t.Fatalf("accept_edits should not auto-allow remote MCP tools, got %#v", decision)
	}
	decision = tls[0].CheckPermissions(map[string]any{"message": "hello"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModePlan},
	})
	if decision.Behavior != "deny" {
		t.Fatalf("plan mode should deny remote MCP tools, got %#v", decision)
	}
	decision = tls[0].CheckPermissions(map[string]any{"message": "hello"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeDontAsk},
	})
	if decision.Behavior != "deny" {
		t.Fatalf("dont_ask should deny remote MCP tools, got %#v", decision)
	}
	decision = tls[0].CheckPermissions(map[string]any{"message": "hello"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeBypass},
	})
	if decision.Behavior != "allow" {
		t.Fatalf("bypass_permissions should allow remote MCP tools, got %#v", decision)
	}
	result, err := tools.ExecuteTool(context.Background(), tls[0], map[string]any{"message": "hello"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeBypass},
	})
	if err != nil {
		t.Fatalf("ExecuteTool failed: %v", err)
	}
	if result.IsError || !strings.Contains(result.Content, "hello") {
		t.Fatalf("unexpected remote result: %#v", result)
	}
}

func TestManagerStartsJSONLServerByDefault(t *testing.T) {
	inheritEnv := false
	manager := NewManager(context.Background(), map[string]config.MCPServerConfig{
		"jsonl": {
			Command:        os.Args[0],
			Args:           []string{"-test.run=TestFakeMCPServerHelper"},
			StartupTimeout: "5s",
			InheritEnv:     &inheritEnv,
			Env: map[string]string{
				"Z9_MCP_JSONL_FAKE_SERVER": "1",
			},
		},
	})
	defer manager.Close()

	status := manager.Status()
	if status.Connected != 1 || status.ToolCount != 1 {
		t.Fatalf("unexpected JSONL manager status: %#v", status)
	}
	tls := manager.Tools()
	if len(tls) != 1 || tls[0].Info().Name != "mcp_jsonl_echo" {
		t.Fatalf("unexpected JSONL tools: %#v", tls)
	}
	result, err := tools.ExecuteTool(context.Background(), tls[0], map[string]any{"message": "hello"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeBypass},
	})
	if err != nil {
		t.Fatalf("ExecuteTool failed: %v", err)
	}
	if result.IsError || !strings.Contains(result.Content, "jsonl echo ok") {
		t.Fatalf("unexpected JSONL tool result: %#v", result)
	}
}

func TestManagerUsesConfiguredStartupTimeout(t *testing.T) {
	inheritEnv := false
	startedAt := time.Now()
	manager := NewManager(context.Background(), map[string]config.MCPServerConfig{
		"slow-jsonl": {
			Command:        os.Args[0],
			Args:           []string{"-test.run=TestFakeMCPServerHelper"},
			StartupTimeout: "250ms",
			InheritEnv:     &inheritEnv,
			Env: map[string]string{
				"Z9_MCP_JSONL_FAKE_SERVER": "1",
				"Z9_MCP_JSONL_INIT_DELAY":  "5s",
			},
		},
	})
	defer manager.Close()

	status := manager.Status()
	if status.Connected != 0 || status.LastError == "" {
		t.Fatalf("expected startup timeout failure, got %#v", status)
	}
	if elapsed := time.Since(startedAt); elapsed >= 3*time.Second {
		t.Fatalf("configured startup timeout was not applied; elapsed=%s", elapsed)
	}
}

func TestManagerDoesNotConnectWhenToolDiscoveryTimesOut(t *testing.T) {
	startedAt := time.Now()
	manager := NewManager(context.Background(), map[string]config.MCPServerConfig{
		"slow-tools": {
			Command:        os.Args[0],
			Args:           []string{"-test.run=TestFakeMCPServerHelper"},
			StartupTimeout: "3s",
			Env: map[string]string{
				"Z9_MCP_JSONL_FAKE_SERVER": "1",
				"Z9_MCP_JSONL_TOOLS_DELAY": "10s",
			},
		},
	})
	defer manager.Close()

	status := manager.Status()
	if status.Connected != 0 || status.ToolCount != 0 {
		t.Fatalf("timed out discovery must not be connected: %#v", status)
	}
	if status.LastError == "" {
		t.Fatalf("timed out discovery must report an error: %#v", status)
	}
	if !strings.Contains(strings.ToLower(status.LastError), "deadline") &&
		!strings.Contains(strings.ToLower(status.LastError), "canceled") {
		t.Fatalf("timed out discovery error = %q, want context cancellation", status.LastError)
	}
	if len(status.Servers) != 1 || status.Servers[0].Connected {
		t.Fatalf("server status incorrectly marked connected: %#v", status.Servers)
	}
	if elapsed := time.Since(startedAt); elapsed >= 6*time.Second {
		t.Fatalf("tools discovery timeout was not applied; elapsed=%s", elapsed)
	}
}

func TestClientConnectUsesBoundedNonInteractiveCommand(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	clientCfg := ClientConfig{
		Name:    "z9",
		Version: "test",
		Command: os.Args[0],
		Args:    []string{"-test.run=TestFakeMCPServerHelper"},
		Framing: config.MCPStdioFramingContentLength,
		Env: map[string]string{
			"Z9_MCP_FAKE_SERVER":  "1",
			"Z9_MCP_TEST_ENV":     "kept",
			"GIT_TERMINAL_PROMPT": "1",
			"NO_COLOR":            "0",
		},
	}
	client := NewClient(clientCfg)
	if err := client.Connect(ctx, clientCfg); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer client.Close()

	if client.cmd == nil {
		t.Fatal("expected MCP client command to be retained")
	}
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

func TestRestrictedMCPClientEnvironmentDropsProviderKeysAndAllowsExplicitOverrides(t *testing.T) {
	inheritEnv := false
	base := []string{
		"PATH=base-path",
		"OPENAI_API_KEY=test-value",
	}
	restricted := inheritedMCPClientCommandEnv(base, &inheritEnv)
	if got := commandEnvValue(restricted, "PATH"); got != "base-path" {
		t.Fatalf("restricted PATH = %q, want base-path", got)
	}
	if got := commandEnvValue(restricted, "OPENAI_API_KEY"); got != "" {
		t.Fatalf("restricted environment inherited provider key: %q", got)
	}

	combined := mcpClientCommandEnv(restricted, map[string]string{
		"PATH":           "explicit-path",
		"OPENAI_API_KEY": "explicit-provider-value",
		"MCP_EXPLICIT":   "kept",
	})
	for key, want := range map[string]string{
		"PATH":           "explicit-path",
		"OPENAI_API_KEY": "explicit-provider-value",
		"MCP_EXPLICIT":   "kept",
	} {
		if got := commandEnvValue(combined, key); got != want {
			t.Fatalf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestDefaultMCPClientEnvironmentDoesNotInheritProviderKeys(t *testing.T) {
	platformKey := "LC_ALL"
	platformValue := "C.UTF-8"
	if runtime.GOOS == "windows" {
		platformKey = "SYSTEMROOT"
		platformValue = `C:\Windows`
	}
	base := []string{
		"PATH=base-path",
		platformKey + "=" + platformValue,
		"OPENAI_API_KEY=provider-secret",
	}

	got := inheritedMCPClientCommandEnv(base, nil)
	if value := commandEnvValue(got, "OPENAI_API_KEY"); value != "" {
		t.Fatalf("default environment inherited provider key: %q", value)
	}
	for key, want := range map[string]string{
		"PATH":      "base-path",
		platformKey: platformValue,
	} {
		if value := commandEnvValue(got, key); value != want {
			t.Fatalf("default environment %s = %q, want %q", key, value, want)
		}
	}

	inheritAll := true
	full := inheritedMCPClientCommandEnv(base, &inheritAll)
	if value := commandEnvValue(full, "OPENAI_API_KEY"); value != "provider-secret" {
		t.Fatalf("explicit inherit_env=true provider key = %q, want full inheritance", value)
	}
}

func TestRemoteToolPermissionRequestRedactsInput(t *testing.T) {
	runtime := &recordingRemoteToolRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}
	tool := &remoteTool{
		server: "filesystem",
		remote: "write_file",
		def: tools.ToolDef{
			Name: "mcp_filesystem_write_file",
		},
	}

	result, err := tools.ExecuteTool(context.Background(), tool, map[string]any{
		"token": "demo-value",
		"path":  "private/path",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied remote MCP tool call to return an error")
	}
	if runtime.requestCalls != 1 {
		t.Fatalf("expected one permission request, got %d", runtime.requestCalls)
	}
	if runtime.lastRequest.Rule != "filesystem/write_file" {
		t.Fatalf("permission rule should keep server/tool only, got %#v", runtime.lastRequest)
	}
	gotArguments := fmt.Sprintf("%v", runtime.lastRequest.Input["arguments"])
	if gotArguments != "<redacted>" {
		t.Fatalf("permission request should redact remote MCP arguments, got %q", gotArguments)
	}
	gotInput := fmt.Sprintf("%v", runtime.lastRequest.Input)
	if strings.Contains(gotInput, "demo-value") || strings.Contains(gotInput, "private/path") || strings.Contains(gotInput, "token") {
		t.Fatalf("permission request leaked raw remote MCP input: %q", gotInput)
	}
}

func TestRemoteToolExecuteRedactsReturnedText(t *testing.T) {
	tool := &remoteTool{
		server: "filesystem",
		remote: "read_secret",
		client: &recordingMCPClient{
			result: &CallToolResult{
				Content: []ContentBlock{
					{Type: "text", Text: "api_key=demo-value\nsafe line"},
				},
				IsError: true,
			},
		},
		def: tools.ToolDef{
			Name: "mcp_filesystem_read_secret",
		},
	}

	result, err := tool.Execute(context.Background(), map[string]any{"path": "safe.txt"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("Execute returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected remote MCP error result to stay marked as error")
	}
	for label, text := range map[string]string{"content": result.Content, "error": result.Error} {
		if strings.Contains(text, "demo-value") {
			t.Fatalf("%s leaked remote MCP secret value: %q", label, text)
		}
		if !strings.Contains(text, "api_key=<redacted>") || !strings.Contains(text, "safe line") {
			t.Fatalf("%s should scrub secret and keep safe text, got %q", label, text)
		}
	}
}

func TestRemoteBrowserSnapshotRetriesStaleRefWithoutTargetOnce(t *testing.T) {
	client := &sequenceMCPClient{results: []*CallToolResult{
		remoteToolTextResult(true, "Ref e31 not found in the current page snapshot. Try capturing new snapshot."),
		remoteToolTextResult(false, "- Page URL: https://example.test/account\n- creator works loaded"),
	}}
	tool := newRemoteTool("playwright", client, ToolDef{Name: "browser_snapshot"})
	input := map[string]any{"target": "e31", "depth": 4, "boxes": true, "filename": "snapshot.md"}

	result, err := tool.Execute(context.Background(), input, types.ToolContext{CallID: "snapshot-call"})
	if err != nil || result.IsError {
		t.Fatalf("stale snapshot ref was not recovered: result=%#v err=%v", result, err)
	}
	if len(client.calls) != 2 {
		t.Fatalf("snapshot call count = %d, want 2", len(client.calls))
	}
	if _, ok := client.calls[1]["target"]; ok {
		t.Fatalf("recovery retry kept stale target: %#v", client.calls[1])
	}
	for key, want := range map[string]any{"depth": 4, "boxes": true} {
		if got := client.calls[1][key]; got != want {
			t.Fatalf("recovery changed %s: got %#v want %#v", key, got, want)
		}
	}
	for index, call := range client.calls {
		if _, ok := call["filename"]; ok {
			t.Fatalf("snapshot call %d forwarded filename and may write into the workspace: %#v", index+1, call)
		}
	}
	if input["target"] != "e31" {
		t.Fatalf("recovery mutated original input: %#v", input)
	}
	if input["filename"] != "snapshot.md" {
		t.Fatalf("snapshot sanitization mutated original input: %#v", input)
	}
	if !strings.Contains(result.Content, "browser recovery: stale_snapshot_ref") {
		t.Fatalf("recovered result lost audit marker: %q", result.Content)
	}
}

func TestRemoteBrowserSnapshotNeverForwardsFilename(t *testing.T) {
	client := &sequenceMCPClient{results: []*CallToolResult{
		remoteToolTextResult(false, "- Page URL: https://example.test/account\n- creator works loaded inline"),
	}}
	tool := newRemoteTool("playwright", client, ToolDef{Name: "browser_snapshot"})
	input := map[string]any{"filename": "snapshot-full.md", "depth": 5, "boxes": true}

	result, err := tool.Execute(context.Background(), input, types.ToolContext{CallID: "snapshot-inline"})
	if err != nil || result.IsError {
		t.Fatalf("inline snapshot failed: result=%#v err=%v", result, err)
	}
	if len(client.calls) != 1 {
		t.Fatalf("snapshot call count = %d, want 1", len(client.calls))
	}
	if _, ok := client.calls[0]["filename"]; ok {
		t.Fatalf("snapshot forwarded filename and may write into the workspace: %#v", client.calls[0])
	}
	for key, want := range map[string]any{"depth": 5, "boxes": true} {
		if got := client.calls[0][key]; got != want {
			t.Fatalf("snapshot sanitization changed %s: got %#v want %#v", key, got, want)
		}
	}
	if input["filename"] != "snapshot-full.md" {
		t.Fatalf("snapshot sanitization mutated original input: %#v", input)
	}
	if !strings.Contains(result.Content, "creator works loaded inline") {
		t.Fatalf("snapshot content was not returned inline: %q", result.Content)
	}
}

func TestRemoteBrowserSnapshotRecoveryIsBounded(t *testing.T) {
	client := &sequenceMCPClient{results: []*CallToolResult{
		remoteToolTextResult(true, "Ref e31 not found in the current page snapshot. Try capturing new snapshot."),
		remoteToolTextResult(true, "Ref e31 not found in the current page snapshot. Try capturing new snapshot."),
		remoteToolTextResult(false, "must not be called"),
	}}
	tool := newRemoteTool("playwright", client, ToolDef{Name: "browser_snapshot"})
	result, err := tool.Execute(context.Background(), map[string]any{"target": "e31"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("bounded recovery returned execution error: %v", err)
	}
	if !result.IsError || len(client.calls) != 2 {
		t.Fatalf("stale recovery was not bounded to one retry: result=%#v calls=%d", result, len(client.calls))
	}
}

func TestRemoteBrowserMutationNeverRetriesStaleRef(t *testing.T) {
	client := &sequenceMCPClient{results: []*CallToolResult{
		remoteToolTextResult(true, "Ref e31 not found in the current page snapshot. Try capturing new snapshot."),
		remoteToolTextResult(false, "must not be called"),
	}}
	tool := newRemoteTool("playwright", client, ToolDef{Name: "browser_click"})
	result, err := tool.Execute(context.Background(), map[string]any{"target": "e31"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("mutation returned execution error: %v", err)
	}
	if !result.IsError || len(client.calls) != 1 {
		t.Fatalf("mutating browser tool was replayed: result=%#v calls=%d", result, len(client.calls))
	}
}

func TestRemoteBrowserSnapshotDoesNotRetryAccessChallenge(t *testing.T) {
	client := &sequenceMCPClient{results: []*CallToolResult{
		remoteToolTextResult(true, "captcha verification required; Ref e31 not found in the current page snapshot. Try capturing new snapshot."),
		remoteToolTextResult(false, "must not be called"),
	}}
	tool := newRemoteTool("playwright", client, ToolDef{Name: "browser_snapshot"})
	result, err := tool.Execute(context.Background(), map[string]any{"target": "e31"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("access challenge returned execution error: %v", err)
	}
	if !result.IsError || len(client.calls) != 1 {
		t.Fatalf("access challenge was replayed: result=%#v calls=%d", result, len(client.calls))
	}
}

func TestRemoteBrowserSnapshotDoesNotRetryClosedContextOrExpiredSession(t *testing.T) {
	tests := []struct {
		name      string
		errorText string
	}{
		{
			name:      "closed browser context",
			errorText: "Target page, context or browser has been closed; Ref e31 not found in the current page snapshot. Try capturing new snapshot.",
		},
		{
			name:      "expired MCP session",
			errorText: "HTTP 404: session not found; Ref e31 not found in the current page snapshot. Try capturing new snapshot.",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := &sequenceMCPClient{results: []*CallToolResult{
				remoteToolTextResult(true, test.errorText),
				remoteToolTextResult(false, "must not be called"),
			}}
			tool := newRemoteTool("playwright", client, ToolDef{Name: "browser_snapshot"})
			result, err := tool.Execute(context.Background(), map[string]any{"target": "e31"}, types.ToolContext{})
			if err != nil {
				t.Fatalf("non-replayable browser failure returned execution error: %v", err)
			}
			if !result.IsError || len(client.calls) != 1 {
				t.Fatalf("non-replayable browser failure was retried: result=%#v calls=%d", result, len(client.calls))
			}
		})
	}
}

type sequenceMCPClient struct {
	results []*CallToolResult
	calls   []map[string]any
}

func (client *sequenceMCPClient) CallTool(_ context.Context, _ string, arguments map[string]any) (*CallToolResult, error) {
	copyArguments := make(map[string]any, len(arguments))
	for key, value := range arguments {
		copyArguments[key] = value
	}
	client.calls = append(client.calls, copyArguments)
	index := len(client.calls) - 1
	if index >= len(client.results) {
		return &CallToolResult{}, nil
	}
	return client.results[index], nil
}

func (client *sequenceMCPClient) GetServerInfo() *ServerInfo { return nil }
func (client *sequenceMCPClient) Tools() []ToolDef           { return nil }
func (client *sequenceMCPClient) Resources() []Resource      { return nil }
func (client *sequenceMCPClient) Prompts() []Prompt          { return nil }
func (client *sequenceMCPClient) Close() error               { return nil }

func remoteToolTextResult(isError bool, text string) *CallToolResult {
	return &CallToolResult{IsError: isError, Content: []ContentBlock{{Type: "text", Text: text}}}
}

func TestSafeMCPStatusCommandRedactsURLCredentialsAndQuery(t *testing.T) {
	got := safeMCPStatusCommand("https://user:secret-token@example.com/mcp?api_key=demo-value#token-fragment")
	if got != "https://example.com/mcp" {
		t.Fatalf("safeMCPStatusCommand URL = %q", got)
	}
	if strings.Contains(got, "secret-token") || strings.Contains(got, "demo-value") || strings.Contains(got, "token-fragment") {
		t.Fatalf("status command leaked URL secret material: %q", got)
	}

	got = safeMCPStatusCommand("node ./server.js --header 'bearer local-example-value'")
	if strings.Contains(got, "local-example-value") {
		t.Fatalf("status command leaked token-shaped command text: %q", got)
	}
}

func commandEnvValue(env []string, key string) string {
	prefix := strings.ToUpper(key) + "="
	for _, item := range env {
		if strings.HasPrefix(strings.ToUpper(item), prefix) {
			return strings.TrimPrefix(item, item[:len(prefix)])
		}
	}
	return ""
}

type recordingRemoteToolRuntime struct {
	requestDecision types.PermissionDecision
	requestCalls    int
	lastRequest     types.PermissionRequestData
}

func (r *recordingRemoteToolRuntime) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	r.requestCalls++
	r.lastRequest = data
	if r.requestDecision.Behavior != "" {
		return r.requestDecision
	}
	return types.PermissionDecision{Behavior: "deny", Reason: "test runtime denied"}
}

func (r *recordingRemoteToolRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	return cmd, nil
}

func (r *recordingRemoteToolRuntime) CleanupCommand(cmd *exec.Cmd) {}

func (r *recordingRemoteToolRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	return types.HookDecision{Outcome: "allow"}
}

func (r *recordingRemoteToolRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
}

type recordingMCPClient struct {
	result *CallToolResult
	err    error
}

func (c *recordingMCPClient) CallTool(ctx context.Context, name string, arguments map[string]any) (*CallToolResult, error) {
	if c.err != nil {
		return nil, c.err
	}
	if c.result == nil {
		return &CallToolResult{}, nil
	}
	return c.result, nil
}

func (c *recordingMCPClient) GetServerInfo() *ServerInfo { return nil }
func (c *recordingMCPClient) Tools() []ToolDef           { return nil }
func (c *recordingMCPClient) Resources() []Resource      { return nil }
func (c *recordingMCPClient) Prompts() []Prompt          { return nil }
func (c *recordingMCPClient) Close() error               { return nil }

func TestManagerRecordsDisabledAndFailedServers(t *testing.T) {
	disabled := false
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	manager := NewManager(ctx, map[string]config.MCPServerConfig{
		"disabled": {
			Command: "unused",
			Enabled: &disabled,
		},
		"bad": {
			Command: "definitely-missing-alaric-mcp-server",
			Env: map[string]string{
				"Z9_MCP_HIDDEN_ENV": "hidden-value",
			},
		},
	})
	defer manager.Close()

	status := manager.Status()
	if status.Configured != 2 || status.Connected != 0 || status.ToolCount != 0 {
		t.Fatalf("unexpected status: %#v", status)
	}
	if status.LastError == "" {
		t.Fatalf("expected failed server error: %#v", status)
	}
	text := fmt.Sprintf("%#v", status)
	if strings.Contains(text, "hidden-value") {
		t.Fatalf("status leaked env value: %#v", status)
	}
	if len(status.Servers) != 2 || status.Servers[0].Name != "bad" || status.Servers[1].Name != "disabled" {
		t.Fatalf("servers should be sorted and complete: %#v", status.Servers)
	}
}

func TestSchemaFieldsFromJSONSchema(t *testing.T) {
	fields := schemaFieldsFromJSONSchema(JSONSchema{
		Properties: map[string]Property{
			"enabled": {Type: "boolean", Description: "toggle"},
			"count":   {Type: "integer"},
			"mode":    {Type: "string", Enum: []string{"fast", "safe"}},
		},
		Required: []string{"mode"},
	})
	if len(fields) != 3 {
		t.Fatalf("fields = %#v", fields)
	}
	if fields[0].Name != "count" || fields[0].Type != schema.TypeNumber {
		t.Fatalf("unexpected count field: %#v", fields[0])
	}
	if fields[1].Name != "enabled" || fields[1].Type != schema.TypeBoolean {
		t.Fatalf("unexpected enabled field: %#v", fields[1])
	}
	if fields[2].Name != "mode" || !fields[2].Required || len(fields[2].Enum) != 2 {
		t.Fatalf("unexpected mode field: %#v", fields[2])
	}
}

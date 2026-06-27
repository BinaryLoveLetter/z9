package mcp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestFakeMCPServerHelper(t *testing.T) {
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

func TestManagerStartsServerAndExposesTool(t *testing.T) {
	manager := NewManager(context.Background(), map[string]config.MCPServerConfig{
		"fake server": {
			Command: os.Args[0],
			Args:    []string{"-test.run=TestFakeMCPServerHelper"},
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

func TestClientConnectUsesBoundedNonInteractiveCommand(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	clientCfg := ClientConfig{
		Name:    "z9",
		Version: "test",
		Command: os.Args[0],
		Args:    []string{"-test.run=TestFakeMCPServerHelper"},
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

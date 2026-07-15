package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

type recordingRuntime struct {
	preDecision     types.HookDecision
	requestDecision types.PermissionDecision
	prepareErr      error
	preCalls        int
	postCalls       int
	requestCalls    int
	lastPost        types.ToolResult
	lastPre         types.ToolHookData
	lastPostData    types.ToolHookData
	lastRequest     types.PermissionRequestData
	lastCommand     *exec.Cmd
}

type fixedPermissionChecker struct {
	decision types.PermissionDecision
}

func (c fixedPermissionChecker) Check(toolName string, input string, toolCtx types.ToolContext) types.PermissionDecision {
	return c.decision
}

func (r *recordingRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	r.lastCommand = cmd
	if r.prepareErr != nil {
		return nil, r.prepareErr
	}
	return cmd, nil
}

func (r *recordingRuntime) CleanupCommand(cmd *exec.Cmd) {}

func (r *recordingRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	r.preCalls++
	r.lastPre = data
	if r.preDecision.Outcome != "" {
		return r.preDecision
	}
	return types.HookDecision{Outcome: "allow"}
}

func (r *recordingRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
	r.postCalls++
	r.lastPostData = data
	r.lastPost = result
}

func (r *recordingRuntime) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	r.requestCalls++
	r.lastRequest = data
	if r.requestDecision.Behavior != "" {
		return r.requestDecision
	}
	return types.PermissionDecision{Behavior: "deny", Reason: "test runtime denied"}
}

func TestExecuteTool_AskWithoutRuntimeDenies(t *testing.T) {
	root := t.TempDir()
	tool := NewWriteTool(root)

	result, err := ExecuteTool(context.Background(), tool, map[string]any{
		"file_path": "blocked.txt",
		"content":   "blocked",
	}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "requires user approval") {
		t.Fatalf("expected approval error, got %#v", result)
	}
	if _, err := os.Stat(root + "/blocked.txt"); !os.IsNotExist(err) {
		t.Fatalf("write should not have happened, stat error: %v", err)
	}
}

func TestExecuteTool_RedactsPermissionAndHookMessages(t *testing.T) {
	root := t.TempDir()

	denyResult, err := ExecuteTool(context.Background(), NewWriteTool(root), map[string]any{
		"file_path": "blocked.txt",
		"content":   "safe",
	}, types.ToolContext{
		PermChecker: fixedPermissionChecker{decision: types.PermissionDecision{
			Behavior: "deny",
			Reason:   "blocked api_key=demo-value",
			Rule:     "token=demo-value",
		}},
	})
	if err != nil {
		t.Fatalf("deny ExecuteTool returned unexpected error: %v", err)
	}
	if !denyResult.IsError {
		t.Fatalf("expected deny to fail, got %#v", denyResult)
	}
	if strings.Contains(denyResult.Error, "demo-value") {
		t.Fatalf("permission deny error leaked sensitive reason: %q", denyResult.Error)
	}
	if !strings.Contains(denyResult.Error, "redacted") {
		t.Fatalf("permission deny error should include redacted marker, got %q", denyResult.Error)
	}

	askResult, err := ExecuteTool(context.Background(), NewWriteTool(root), map[string]any{
		"file_path": "ask.txt",
		"content":   "safe",
	}, types.ToolContext{
		PermChecker: fixedPermissionChecker{decision: types.PermissionDecision{
			Behavior: "ask",
			Reason:   "needs approval token=demo-value",
		}},
	})
	if err != nil {
		t.Fatalf("ask ExecuteTool returned unexpected error: %v", err)
	}
	if !askResult.IsError || strings.Contains(askResult.Error, "demo-value") {
		t.Fatalf("requires approval error should redact sensitive reason, got %#v", askResult)
	}

	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "user denied secret=demo-value"},
	}
	approvalResult, err := ExecuteTool(context.Background(), NewWriteTool(root), map[string]any{
		"file_path": "runtime.txt",
		"content":   "safe",
	}, types.ToolContext{
		Runtime: runtime,
		PermChecker: fixedPermissionChecker{decision: types.PermissionDecision{
			Behavior: "ask",
			Reason:   "approval reason token=demo-value",
			Rule:     "write token=demo-value",
		}},
	})
	if err != nil {
		t.Fatalf("runtime approval ExecuteTool returned unexpected error: %v", err)
	}
	if !approvalResult.IsError {
		t.Fatalf("expected runtime denial to fail, got %#v", approvalResult)
	}
	for label, text := range map[string]string{
		"request reason": runtime.lastRequest.Reason,
		"request rule":   runtime.lastRequest.Rule,
		"result error":   approvalResult.Error,
	} {
		if strings.Contains(text, "demo-value") {
			t.Fatalf("%s leaked sensitive approval text: %q", label, text)
		}
		if !strings.Contains(text, "redacted") {
			t.Fatalf("%s should include redacted marker, got %q", label, text)
		}
	}

	hookRuntime := &recordingRuntime{
		preDecision: types.HookDecision{Outcome: "deny", Message: "hook blocked password=demo"},
	}
	hookResult, err := ExecuteTool(context.Background(), NewExplainTool(), map[string]any{
		"content": "safe",
	}, types.ToolContext{Runtime: hookRuntime})
	if err != nil {
		t.Fatalf("hook ExecuteTool returned unexpected error: %v", err)
	}
	if !hookResult.IsError || strings.Contains(hookResult.Error, "password=demo") {
		t.Fatalf("hook denial should redact sensitive message, got %#v", hookResult)
	}
	if !strings.Contains(hookResult.Error, "redacted") {
		t.Fatalf("hook denial should include redacted marker, got %q", hookResult.Error)
	}

	combinedRuntime := &recordingRuntime{
		preDecision:     types.HookDecision{Outcome: "ask", Message: "hook approval password=demo"},
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "user denied"},
	}
	combinedResult, err := ExecuteTool(context.Background(), NewWriteTool(root), map[string]any{
		"file_path": "combined-ask.txt",
		"content":   "safe",
	}, types.ToolContext{
		Runtime: combinedRuntime,
		PermChecker: fixedPermissionChecker{decision: types.PermissionDecision{
			Behavior: "ask",
			Reason:   "tool approval token=demo-value",
			Rule:     "write token=demo-value",
		}},
	})
	if err != nil {
		t.Fatalf("combined ask ExecuteTool returned unexpected error: %v", err)
	}
	if !combinedResult.IsError || combinedRuntime.requestCalls != 1 {
		t.Fatalf("combined ask should produce one denied approval, result=%#v calls=%d", combinedResult, combinedRuntime.requestCalls)
	}
	for label, text := range map[string]string{
		"combined reason": combinedRuntime.lastRequest.Reason,
		"combined rule":   combinedRuntime.lastRequest.Rule,
	} {
		if strings.Contains(text, "demo-value") || strings.Contains(text, "password=demo") {
			t.Fatalf("%s leaked sensitive approval text: %q", label, text)
		}
		if !strings.Contains(text, "redacted") {
			t.Fatalf("%s should include redacted marker, got %q", label, text)
		}
	}
}

func TestExecuteTool_GenericRuntimeInputRedactsSensitiveShapes(t *testing.T) {
	root := t.TempDir()
	privateDir := filepath.Join(root, "private")
	if err := os.MkdirAll(privateDir, 0o755); err != nil {
		t.Fatalf("create private dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(privateDir, "token=demo-value.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	runtime := &recordingRuntime{}
	result, err := ExecuteTool(context.Background(), NewReadTool(root), map[string]any{
		"file_path": "private/token=demo-value.txt",
	}, types.ToolContext{Runtime: runtime})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected read to succeed, got %#v", result)
	}
	for label, input := range map[string]map[string]any{
		"pre":  runtime.lastPre.Input,
		"post": runtime.lastPostData.Input,
	} {
		got := fmt.Sprintf("%v", input["file_path"])
		if strings.Contains(got, "demo-value") {
			t.Fatalf("%s read runtime input leaked sensitive path: %q", label, got)
		}
		if !strings.Contains(got, "token=<redacted>") {
			t.Fatalf("%s read runtime input should keep redacted marker, got %q", label, got)
		}
	}

	safe := safeToolRuntimeInput("format_json", map[string]any{
		"data":   "password=demo",
		"indent": 2,
	})
	got := fmt.Sprintf("%v", safe["data"])
	if strings.Contains(got, "password=demo") {
		t.Fatalf("generic runtime input redaction leaked password-shaped data: %q", got)
	}
	if !strings.Contains(got, "redacted") {
		t.Fatalf("generic runtime input redaction should keep redacted marker, got %q", got)
	}
	if safe["indent"] != 2 {
		t.Fatalf("generic runtime input redaction should preserve unchanged values, got %#v", safe)
	}
}

func TestExecuteTool_AskRuntimeAllowExecutes(t *testing.T) {
	root := t.TempDir()
	tool := NewWriteTool(root)
	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "allow", Reason: "approved"},
	}

	result, err := ExecuteTool(context.Background(), tool, map[string]any{
		"file_path": "approved.txt",
		"content":   "approved",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
		SessionID:   "session-1",
		CallID:      "call-1",
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected write to succeed, got %#v", result)
	}
	if runtime.requestCalls != 1 {
		t.Fatalf("expected one permission request, got %d", runtime.requestCalls)
	}
	if runtime.preCalls != 1 || runtime.postCalls != 1 {
		t.Fatalf("expected hooks after approval, got pre=%d post=%d", runtime.preCalls, runtime.postCalls)
	}
	if runtime.lastRequest.ToolName != "write" || runtime.lastRequest.CallID != "call-1" {
		t.Fatalf("unexpected permission request data: %#v", runtime.lastRequest)
	}
	content, err := os.ReadFile(root + "/approved.txt")
	if err != nil {
		t.Fatalf("expected approved file to exist: %v", err)
	}
	if string(content) != "approved" {
		t.Fatalf("unexpected file content: %q", content)
	}
}

func TestExecuteTool_DoubleAskMergesIntoSingleApproval(t *testing.T) {
	root := t.TempDir()
	runtime := &recordingRuntime{
		preDecision:     types.HookDecision{Outcome: "ask", Message: "sensitive path requires approval"},
		requestDecision: types.PermissionDecision{Behavior: "allow", Reason: "approved"},
	}

	result, err := ExecuteTool(context.Background(), NewWriteTool(root), map[string]any{
		"file_path": "approved-once.txt",
		"content":   "approved",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("approved tool call should succeed, got %#v", result)
	}
	if runtime.requestCalls != 1 {
		t.Fatalf("tool and pre-tool asks should produce one combined prompt, got %d requests", runtime.requestCalls)
	}
	for _, expected := range []string{"no matching permission rule", "sensitive path requires approval"} {
		if !strings.Contains(runtime.lastRequest.Reason, expected) {
			t.Fatalf("combined approval reason %q does not contain %q", runtime.lastRequest.Reason, expected)
		}
	}
	if got := fmt.Sprintf("%v", runtime.lastRequest.Input["content"]); !strings.HasPrefix(got, "<redacted") {
		t.Fatalf("combined approval must keep tool input redacted, got %q", got)
	}
	if runtime.preCalls != 1 || runtime.postCalls != 1 {
		t.Fatalf("expected normal hook lifecycle, got pre=%d post=%d", runtime.preCalls, runtime.postCalls)
	}
}

func TestExecuteTool_HookDenyBlocksBeforeInteractiveApproval(t *testing.T) {
	root := t.TempDir()
	runtime := &recordingRuntime{
		preDecision:     types.HookDecision{Outcome: "deny", Message: "hook policy denied this write"},
		requestDecision: types.PermissionDecision{Behavior: "allow", Reason: "unexpected approval"},
	}

	result, err := ExecuteTool(context.Background(), NewWriteTool(root), map[string]any{
		"file_path": "blocked-by-hook.txt",
		"content":   "must not be written",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "hook policy denied this write") {
		t.Fatalf("hook deny should block the tool call, got %#v", result)
	}
	if runtime.requestCalls != 0 {
		t.Fatalf("hook deny must win before interactive approval, got %d requests", runtime.requestCalls)
	}
	if _, statErr := os.Stat(filepath.Join(root, "blocked-by-hook.txt")); !os.IsNotExist(statErr) {
		t.Fatalf("hook-denied write should not create a file, stat error: %v", statErr)
	}
}

func TestExecuteTool_NetworkPermissionRequestRedactsSensitiveInput(t *testing.T) {
	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}

	result, err := ExecuteTool(context.Background(), NewWebFetchTool(), map[string]any{
		"url": "https://example.com/private/path?page=demo-value",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied web_fetch to return an error")
	}
	if runtime.requestCalls != 1 {
		t.Fatalf("expected one permission request, got %d", runtime.requestCalls)
	}
	gotURL := fmt.Sprintf("%v", runtime.lastRequest.Input["url"])
	if gotURL != "https://example.com" {
		t.Fatalf("permission request should keep only web_fetch origin, got %q", gotURL)
	}
	if strings.Contains(gotURL, "demo-value") || strings.Contains(gotURL, "page") || strings.Contains(gotURL, "private/path") {
		t.Fatalf("permission request leaked sensitive URL parts: %q", gotURL)
	}

	runtime = &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}
	result, err = ExecuteTool(context.Background(), NewWebSearchTool(), map[string]any{
		"query": "token=demo-value",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied web_search to return an error")
	}
	gotQuery := fmt.Sprintf("%v", runtime.lastRequest.Input["query"])
	if gotQuery != "<redacted>" {
		t.Fatalf("permission request should redact web_search query, got %q", gotQuery)
	}
}

func TestSafeToolRuntimeInput_RedactsBrowserAndDesktopFields(t *testing.T) {
	browserInput := safeToolRuntimeInput("browser", map[string]any{
		"action":   "type",
		"url":      "https://example.com/private/path?page=demo-value",
		"text":     "private browser text",
		"selector": "#private-field",
		"prompt":   "describe private browser state",
		"query":    "private browser query",
		"keys":     "private-key-sequence",
		"x":        12,
		"amount":   300,
	})
	if browserInput["action"] != "type" || browserInput["x"] != 12 || browserInput["amount"] != 300 {
		t.Fatalf("browser runtime input should keep low-risk audit fields, got %#v", browserInput)
	}
	if gotURL := fmt.Sprintf("%v", browserInput["url"]); gotURL != "https://example.com" {
		t.Fatalf("browser runtime URL should keep only origin, got %q", gotURL)
	}
	for _, key := range []string{"text", "selector", "prompt", "query", "keys"} {
		got := fmt.Sprintf("%v", browserInput[key])
		if !strings.HasPrefix(got, "<redacted") {
			t.Fatalf("browser %s should be redacted, got %q in %#v", key, got, browserInput)
		}
	}
	if gotInput := fmt.Sprintf("%v", browserInput); strings.Contains(gotInput, "private") || strings.Contains(gotInput, "demo-value") {
		t.Fatalf("browser runtime input leaked sensitive text: %q", gotInput)
	}

	browserBackInput := safeToolRuntimeInput("browser", map[string]any{
		"action": "back",
		"url":    "back",
	})
	if gotURL := fmt.Sprintf("%v", browserBackInput["url"]); gotURL != "back" {
		t.Fatalf("browser back URL should remain auditable, got %q", gotURL)
	}

	desktopInput := safeToolRuntimeInput("desktop", map[string]any{
		"action":         "type_text",
		"handle":         "0x1",
		"text":           "private desktop text",
		"keys":           "private desktop keys",
		"prompt":         "describe private desktop state",
		"observe_prompt": "verify private desktop state",
		"x":              7,
		"y":              9,
	})
	if desktopInput["action"] != "type_text" || desktopInput["handle"] != "0x1" || desktopInput["x"] != 7 || desktopInput["y"] != 9 {
		t.Fatalf("desktop runtime input should keep low-risk audit fields, got %#v", desktopInput)
	}
	for _, key := range []string{"text", "keys", "prompt", "observe_prompt"} {
		got := fmt.Sprintf("%v", desktopInput[key])
		if !strings.HasPrefix(got, "<redacted") {
			t.Fatalf("desktop %s should be redacted, got %q in %#v", key, got, desktopInput)
		}
	}
	if gotInput := fmt.Sprintf("%v", desktopInput); strings.Contains(gotInput, "private") {
		t.Fatalf("desktop runtime input leaked sensitive text: %q", gotInput)
	}
}

func TestSafeToolRuntimeInput_RemoteBrowserNavigateKeepsOnlyHTTPOrigin(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		wantURL string
	}{
		{
			name:    "creator origin with port",
			rawURL:  "https://creator.douyin.com:8443/private/account?session=private-token#details",
			wantURL: "https://creator.douyin.com:8443",
		},
		{
			name:    "public origin",
			rawURL:  "https://www.douyin.com/private/video?source=another-token#comments",
			wantURL: "https://www.douyin.com",
		},
	}

	origins := make([]string, 0, len(tests))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			safe := safeToolRuntimeInput("mcp_playwright_browser_navigate", map[string]any{
				"url":          tt.rawURL,
				"private_note": "token=must-not-leak",
			})
			if len(safe) != 1 {
				t.Fatalf("remote browser navigate approval input should keep only URL origin, got %#v", safe)
			}
			gotURL := fmt.Sprintf("%v", safe["url"])
			if gotURL != tt.wantURL {
				t.Fatalf("remote browser navigate URL = %q, want %q", gotURL, tt.wantURL)
			}
			for _, forbidden := range []string{"private", "token", "session", "source", "account", "video", "details", "comments"} {
				if strings.Contains(fmt.Sprintf("%v", safe), forbidden) {
					t.Fatalf("remote browser navigate approval input leaked %q: %#v", forbidden, safe)
				}
			}
			origins = append(origins, gotURL)
		})
	}
	if len(origins) != 2 || origins[0] == origins[1] {
		t.Fatalf("different navigation origins must produce different approval inputs, got %v", origins)
	}

	invalid := safeToolRuntimeInput("mcp_playwright_browser_navigate", map[string]any{
		"url": "file:///C:/private/token.txt",
	})
	if gotURL := fmt.Sprintf("%v", invalid["url"]); gotURL != "<redacted>" {
		t.Fatalf("non-HTTP remote browser target should stay redacted, got %q", gotURL)
	}

	otherMCP := safeToolRuntimeInput("mcp_playwright_browser_click", map[string]any{
		"ref": "private-button",
	})
	if len(otherMCP) != 1 || otherMCP["arguments"] != "<redacted>" {
		t.Fatalf("non-navigation MCP input should remain fully redacted, got %#v", otherMCP)
	}
}

func TestExecuteTool_BashPermissionRequestRedactsSensitiveCommand(t *testing.T) {
	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}

	result, err := ExecuteTool(context.Background(), NewBashTool(t.TempDir()), map[string]any{
		"command":     `curl -H "Authorization: Bearer abc123demo" "https://example.com/?api_key=demo-value"`,
		"description": "verify redaction",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied bash command to return an error")
	}
	gotCommand := fmt.Sprintf("%v", runtime.lastRequest.Input["command"])
	if strings.Contains(gotCommand, "abc123demo") || strings.Contains(gotCommand, "demo-value") {
		t.Fatalf("permission request leaked sensitive command value: %q", gotCommand)
	}
	if !strings.Contains(gotCommand, "Bearer <redacted>") || !strings.Contains(gotCommand, "api_key=<redacted>") {
		t.Fatalf("permission request did not keep redacted markers: %q", gotCommand)
	}
}

func TestExecuteTool_MCPPermissionRequestRedactsArguments(t *testing.T) {
	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}

	result, err := ExecuteTool(context.Background(), NewMCPCallToolTool(), map[string]any{
		"server_name": "filesystem",
		"tool_name":   "write_file",
		"arguments": map[string]any{
			"token": "demo-value",
			"path":  "private/path",
		},
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied MCP tool call to return an error")
	}
	if runtime.requestCalls != 1 {
		t.Fatalf("expected one permission request, got %d", runtime.requestCalls)
	}
	if runtime.lastRequest.Input["server_name"] != "filesystem" || runtime.lastRequest.Input["tool_name"] != "write_file" {
		t.Fatalf("permission request should keep server/tool names, got %#v", runtime.lastRequest.Input)
	}
	gotArguments := fmt.Sprintf("%v", runtime.lastRequest.Input["arguments"])
	if gotArguments != "<redacted>" {
		t.Fatalf("permission request should redact MCP arguments, got %q", gotArguments)
	}
	gotInput := fmt.Sprintf("%v", runtime.lastRequest.Input)
	if strings.Contains(gotInput, "demo-value") || strings.Contains(gotInput, "private/path") || strings.Contains(gotInput, "token") {
		t.Fatalf("permission request leaked raw MCP arguments: %q", gotInput)
	}
}

func TestExecuteTool_MCPReadResourceRuntimeInputAndOutputRedactsURI(t *testing.T) {
	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "allow", Reason: "approved"},
	}

	result, err := ExecuteTool(context.Background(), NewMCPReadResourceTool(), map[string]any{
		"server_name":  "filesystem",
		"resource_uri": "file:///private/path?access_token" + "=demo-value",
	}, types.ToolContext{
		Runtime: runtime,
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected MCP read resource placeholder to succeed, got %#v", result)
	}
	if runtime.requestCalls != 1 || runtime.preCalls != 1 || runtime.postCalls != 1 {
		t.Fatalf("unexpected runtime calls: request=%d pre=%d post=%d", runtime.requestCalls, runtime.preCalls, runtime.postCalls)
	}
	for label, input := range map[string]map[string]any{
		"request": runtime.lastRequest.Input,
		"pre":     runtime.lastPre.Input,
		"post":    runtime.lastPostData.Input,
	} {
		gotURI := fmt.Sprintf("%v", input["resource_uri"])
		if !strings.HasPrefix(gotURI, "<redacted") {
			t.Fatalf("%s resource_uri should be redacted, got %q in %#v", label, gotURI, input)
		}
		gotInput := fmt.Sprintf("%v", input)
		if strings.Contains(gotInput, "private/path") || strings.Contains(gotInput, "demo-value") || strings.Contains(gotInput, "access_token") {
			t.Fatalf("%s input leaked raw MCP resource URI: %q", label, gotInput)
		}
	}
	if runtime.lastRequest.Rule != "filesystem" {
		t.Fatalf("permission request rule should keep only server name, got %q", runtime.lastRequest.Rule)
	}
	if strings.Contains(runtime.lastRequest.Rule, "private/path") || strings.Contains(runtime.lastRequest.Rule, "demo-value") || strings.Contains(runtime.lastRequest.Rule, "access_token") {
		t.Fatalf("permission request rule leaked raw MCP resource URI: %q", runtime.lastRequest.Rule)
	}
	if strings.Contains(result.Content, "private/path") || strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "access_token") {
		t.Fatalf("MCP read resource output leaked raw URI: %q", result.Content)
	}
	if !strings.Contains(result.Content, "<redacted") {
		t.Fatalf("MCP read resource output should include redacted URI summary, got %q", result.Content)
	}
}

func TestExecuteTool_FileMutationPermissionRequestRedactsContent(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name         string
		tool         Tool
		input        map[string]any
		pathKey      string
		redactedKeys []string
		leakedValues []string
	}{
		{
			name: "write_content",
			tool: NewWriteTool(root),
			input: map[string]any{
				"file_path": "safe.txt",
				"content":   "api_key=demo-value",
			},
			pathKey:      "file_path",
			redactedKeys: []string{"content"},
			leakedValues: []string{"demo-value"},
		},
		{
			name: "export_to_file_content",
			tool: NewExportToFileTool(root),
			input: map[string]any{
				"file_path": "safe-export.txt",
				"content":   "api_key=demo-value",
			},
			pathKey:      "file_path",
			redactedKeys: []string{"content"},
			leakedValues: []string{"demo-value"},
		},
		{
			name: "edit_strings",
			tool: NewEditTool(root),
			input: map[string]any{
				"file_path":  "safe.txt",
				"old_string": "old-secret-value",
				"new_string": "new-secret-value",
			},
			pathKey:      "file_path",
			redactedKeys: []string{"old_string", "new_string"},
			leakedValues: []string{"old-secret-value", "new-secret-value"},
		},
		{
			name: "patch_lines",
			tool: NewPatchTool(root),
			input: map[string]any{
				"file_path":      "safe.txt",
				"change_context": "context-secret-value",
				"old_lines":      []any{"old-line-secret"},
				"new_lines":      []any{"new-line-secret"},
			},
			pathKey:      "file_path",
			redactedKeys: []string{"change_context", "old_lines", "new_lines"},
			leakedValues: []string{"context-secret-value", "old-line-secret", "new-line-secret"},
		},
		{
			name: "search_replace_text",
			tool: NewSearchReplaceTool(root),
			input: map[string]any{
				"file_path": "safe.txt",
				"old_text":  "old-text-secret",
				"new_text":  "new-text-secret",
			},
			pathKey:      "file_path",
			redactedKeys: []string{"old_text", "new_text"},
			leakedValues: []string{"old-text-secret", "new-text-secret"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runtime := &recordingRuntime{
				requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
			}
			result, err := ExecuteTool(context.Background(), tc.tool, tc.input, types.ToolContext{
				Runtime:     runtime,
				Permissions: &types.PermissionContext{Mode: types.ModeDefault},
			})
			if err != nil {
				t.Fatalf("ExecuteTool returned unexpected error: %v", err)
			}
			if !result.IsError {
				t.Fatal("expected denied file mutation to return an error")
			}
			if runtime.requestCalls != 1 {
				t.Fatalf("expected one permission request, got %d", runtime.requestCalls)
			}
			if runtime.lastRequest.Input[tc.pathKey] != tc.input[tc.pathKey] {
				t.Fatalf("permission request should keep file path, got %#v", runtime.lastRequest.Input)
			}
			for _, key := range tc.redactedKeys {
				got := fmt.Sprintf("%v", runtime.lastRequest.Input[key])
				if !strings.HasPrefix(got, "<redacted") {
					t.Fatalf("%s should be redacted, got %q in %#v", key, got, runtime.lastRequest.Input)
				}
			}
			gotInput := fmt.Sprintf("%v", runtime.lastRequest.Input)
			for _, leaked := range tc.leakedValues {
				if strings.Contains(gotInput, leaked) {
					t.Fatalf("permission request leaked %q in %q", leaked, gotInput)
				}
			}
		})
	}
}

func TestExecuteTool_GitPermissionRequestRedactsSensitiveInput(t *testing.T) {
	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}

	result, err := ExecuteTool(context.Background(), NewGitCommitTool(t.TempDir()), map[string]any{
		"message": "commit api_key=demo-value",
		"add_all": true,
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied git commit to return an error")
	}
	if runtime.lastRequest.Rule != "git_commit:commit --add-all" {
		t.Fatalf("git commit permission rule should not include commit message, got %#v", runtime.lastRequest)
	}
	gotMessage := fmt.Sprintf("%v", runtime.lastRequest.Input["message"])
	if !strings.HasPrefix(gotMessage, "<redacted") {
		t.Fatalf("git commit message should be redacted, got %q", gotMessage)
	}
	if strings.Contains(fmt.Sprintf("%v", runtime.lastRequest), "demo-value") {
		t.Fatalf("git commit permission request leaked sensitive message: %#v", runtime.lastRequest)
	}

	runtime = &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}
	result, err = ExecuteTool(context.Background(), NewGitSmartPushTool(t.TempDir()), map[string]any{
		"remote": "origin?token=demo-value",
		"branch": "feature/token=demo-value",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied git smart push to return an error")
	}
	gotRequest := fmt.Sprintf("%v", runtime.lastRequest)
	if strings.Contains(gotRequest, "demo-value") {
		t.Fatalf("git push permission request leaked sensitive target: %q", gotRequest)
	}
	if !strings.Contains(gotRequest, "token=<redacted>") {
		t.Fatalf("git push permission request should keep redacted marker, got %q", gotRequest)
	}
}

func TestExecuteTool_GitRuntimeInputsRedactSensitivePaths(t *testing.T) {
	runtime := &recordingRuntime{}
	result, err := ExecuteTool(context.Background(), NewGitAnalyzeChangeTool(t.TempDir()), map[string]any{
		"files": []any{"safe.go", "private/token=demo-value.go"},
	}, types.ToolContext{Runtime: runtime})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected git_analyze_change to succeed, got %#v", result)
	}
	for label, input := range map[string]map[string]any{
		"pre":  runtime.lastPre.Input,
		"post": runtime.lastPostData.Input,
	} {
		got := fmt.Sprintf("%v", input["files"])
		if strings.Contains(got, "demo-value") {
			t.Fatalf("%s git_analyze_change runtime input leaked file path: %q", label, got)
		}
		if !strings.Contains(got, "token=<redacted>") {
			t.Fatalf("%s git_analyze_change runtime input should keep redacted marker, got %q", label, got)
		}
	}

	runtime = &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}
	result, err = ExecuteTool(context.Background(), NewGitConflictResolverTool(t.TempDir()), map[string]any{
		"file_path": "private/token=demo-value.go",
		"strategy":  "manual api_key=demo-value",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected denied git_conflict_resolver to return an error")
	}
	got := fmt.Sprintf("%v", runtime.lastRequest.Input["file_path"])
	if strings.Contains(got, "demo-value") {
		t.Fatalf("git_conflict_resolver permission request leaked file path: %q", got)
	}
	if !strings.Contains(got, "token=<redacted>") {
		t.Fatalf("git_conflict_resolver permission request should keep redacted marker, got %q", got)
	}
	gotStrategy := fmt.Sprintf("%v", runtime.lastRequest.Input["strategy"])
	if strings.Contains(gotStrategy, "demo-value") {
		t.Fatalf("git_conflict_resolver permission request leaked strategy: %q", gotStrategy)
	}
	if !strings.Contains(gotStrategy, "redacted") {
		t.Fatalf("git_conflict_resolver permission request should redact strategy, got %q", gotStrategy)
	}
	gotRequest := fmt.Sprintf("%v", runtime.lastRequest)
	if strings.Contains(gotRequest, "demo-value") {
		t.Fatalf("git_conflict_resolver permission request leaked sensitive input: %q", gotRequest)
	}
}

func TestExecuteTool_AgentRuntimeInputAndPlaceholderOutputRedactsSensitiveText(t *testing.T) {
	cases := []struct {
		name        string
		tool        Tool
		input       map[string]any
		redactedKey string
	}{
		{
			name: "agent_spawn_prompt",
			tool: NewAgentSpawnTool(),
			input: map[string]any{
				"prompt":    "review this change with api_key=demo-value and private/path",
				"label":     "reviewer",
				"model":     "local",
				"max_turns": 3,
			},
			redactedKey: "prompt",
		},
		{
			name: "agent_send_message",
			tool: NewAgentSendMessageTool(),
			input: map[string]any{
				"agent_id": "agent-1",
				"message":  "continue with token=demo-value from private/path",
			},
			redactedKey: "message",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runtime := &recordingRuntime{
				requestDecision: types.PermissionDecision{Behavior: "allow", Reason: "approved"},
			}
			result, err := ExecuteTool(context.Background(), tc.tool, tc.input, types.ToolContext{
				Runtime:     runtime,
				Permissions: &types.PermissionContext{Mode: types.ModeDefault},
			})
			if err != nil {
				t.Fatalf("ExecuteTool returned unexpected error: %v", err)
			}
			if result.IsError {
				t.Fatalf("expected agent tool to succeed, got %#v", result)
			}
			if runtime.requestCalls != 1 || runtime.preCalls != 1 || runtime.postCalls != 1 {
				t.Fatalf("expected permission and hooks, got request=%d pre=%d post=%d", runtime.requestCalls, runtime.preCalls, runtime.postCalls)
			}
			for label, input := range map[string]map[string]any{
				"permission": runtime.lastRequest.Input,
				"pre":        runtime.lastPre.Input,
				"post":       runtime.lastPostData.Input,
			} {
				got := fmt.Sprintf("%v", input[tc.redactedKey])
				if !strings.HasPrefix(got, "<redacted") {
					t.Fatalf("%s %s should be redacted, got %q in %#v", label, tc.redactedKey, got, input)
				}
				gotInput := fmt.Sprintf("%v", input)
				if strings.Contains(gotInput, "demo-value") || strings.Contains(gotInput, "private/path") {
					t.Fatalf("%s input leaked sensitive text: %q", label, gotInput)
				}
			}
			if strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "private/path") {
				t.Fatalf("agent placeholder output leaked sensitive text: %q", result.Content)
			}
			if !strings.Contains(result.Content, "redacted") {
				t.Fatalf("agent placeholder output should include redacted summary, got %q", result.Content)
			}
		})
	}
}

func TestAuxiliaryToolPlaceholderOutputsRedactSensitiveInputs(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name  string
		tool  Tool
		input map[string]any
	}{
		{name: "explain", tool: NewExplainTool(), input: map[string]any{"content": "explain api_key=demo-value"}},
		{name: "summarize", tool: NewSummarizeTool(), input: map[string]any{"content": "summarize api_key=demo-value"}},
		{name: "test_generate", tool: NewTestGenerateTool(), input: map[string]any{"file_path": "token=demo-value.go"}},
		{
			name: "code_complete",
			tool: NewCodeCompleteTool(root),
			input: map[string]any{
				"file_path": "token=demo-value.go",
				"context":   "complete api_key=demo-value",
			},
		},
		{
			name: "refactor",
			tool: NewRefactorTool(root),
			input: map[string]any{
				"file_path": "token=demo-value.go",
				"function":  "handler_token=demo-value",
			},
		},
		{
			name: "secret_scan",
			tool: NewSecretScanTool(root),
			input: map[string]any{
				"file_path": "token=demo-value.go",
				"content":   "api_key=demo-value",
			},
		},
		{name: "sql_injection", tool: NewSQLInjectionTool(root), input: map[string]any{"file_path": "token=demo-value.go"}},
		{name: "xss_detection", tool: NewXSSDetectionTool(root), input: map[string]any{"file_path": "token=demo-value.go"}},
		{name: "path_traversal", tool: NewPathTraversalTool(root), input: map[string]any{"file_path": "token=demo-value.go"}},
		{name: "command_injection", tool: NewCommandInjectionTool(root), input: map[string]any{"file_path": "token=demo-value.go"}},
		{name: "dependency_vuln", tool: NewDependencyVulnTool(root), input: map[string]any{"file_path": "token=demo-value.go"}},
		{
			name: "security_fix",
			tool: NewSecurityFixTool(root),
			input: map[string]any{
				"vulnerability": map[string]any{"code": "api_key=demo-value"},
				"language":      "go",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.tool.Execute(context.Background(), tc.input, types.ToolContext{})
			if err != nil {
				t.Fatalf("unexpected execute error: %v", err)
			}
			if result.IsError {
				t.Fatalf("expected success, got %#v", result)
			}
			if strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "api_key") {
				t.Fatalf("%s placeholder output leaked sensitive input: %q", tc.name, result.Content)
			}
			if !strings.Contains(result.Content, "redacted") {
				t.Fatalf("%s placeholder output should include redacted marker, got %q", tc.name, result.Content)
			}
		})
	}
}

func TestExecuteTool_AuxiliaryRuntimeInputsRedactSensitiveInputs(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name  string
		tool  Tool
		input map[string]any
	}{
		{name: "explain", tool: NewExplainTool(), input: map[string]any{"content": "explain api_key=demo-value"}},
		{
			name: "code_complete",
			tool: NewCodeCompleteTool(root),
			input: map[string]any{
				"file_path": "token=demo-value.go",
				"context":   "complete api_key=demo-value",
			},
		},
		{
			name: "refactor",
			tool: NewRefactorTool(root),
			input: map[string]any{
				"file_path": "token=demo-value.go",
				"function":  "handler_token=demo-value",
			},
		},
		{
			name: "secret_scan",
			tool: NewSecretScanTool(root),
			input: map[string]any{
				"file_path": "token=demo-value.go",
				"content":   "api_key=demo-value",
			},
		},
		{name: "dependency_vuln", tool: NewDependencyVulnTool(root), input: map[string]any{"file_path": "token=demo-value.go"}},
		{
			name: "security_report",
			tool: NewSecurityReportTool(root),
			input: map[string]any{
				"scan_results": map[string]any{"code": "api_key=demo-value"},
				"format":       "json",
			},
		},
		{
			name: "security_fix",
			tool: NewSecurityFixTool(root),
			input: map[string]any{
				"vulnerability": map[string]any{"code": "api_key=demo-value"},
				"language":      "go",
			},
		},
		{name: "test_generate", tool: NewTestGenerateTool(), input: map[string]any{"file_path": "token=demo-value.go"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runtime := &recordingRuntime{
				requestDecision: types.PermissionDecision{Behavior: "allow", Reason: "approved"},
			}
			result, err := ExecuteTool(context.Background(), tc.tool, tc.input, types.ToolContext{
				Runtime:     runtime,
				Permissions: &types.PermissionContext{Mode: types.ModeBypass},
			})
			if err != nil {
				t.Fatalf("ExecuteTool returned unexpected error: %v", err)
			}
			if result.IsError {
				t.Fatalf("expected tool to succeed, got %#v", result)
			}
			for label, input := range map[string]map[string]any{
				"pre":  runtime.lastPre.Input,
				"post": runtime.lastPostData.Input,
			} {
				got := fmt.Sprintf("%v", input)
				if strings.Contains(got, "demo-value") || strings.Contains(got, "api_key") {
					t.Fatalf("%s %s runtime input leaked sensitive input: %q", tc.name, label, got)
				}
				if !strings.Contains(got, "redacted") {
					t.Fatalf("%s %s runtime input should include redacted marker, got %q", tc.name, label, got)
				}
			}
		})
	}
}

func TestExecuteTool_PlanningRuntimeInputAndPlaceholderOutputRedactsSensitiveText(t *testing.T) {
	cases := []struct {
		name         string
		tool         Tool
		input        map[string]any
		redactedKeys []string
		asks         bool
	}{
		{
			name: "think",
			tool: NewThinkTool(),
			input: map[string]any{
				"thought": "reason about api_key=demo-value in private/path",
			},
			redactedKeys: []string{"thought"},
		},
		{
			name: "task_create",
			tool: NewTaskCreateTool(),
			input: map[string]any{
				"subject":     "review api_key=demo-value",
				"description": "private/path should stay private",
				"active_form": "handling token=demo-value",
			},
			redactedKeys: []string{"subject", "description", "active_form"},
			asks:         true,
		},
		{
			name: "task_update",
			tool: NewTaskUpdateTool(),
			input: map[string]any{
				"task_id":     "task-1",
				"status":      "in_progress",
				"subject":     "update api_key=demo-value",
				"description": "private/path should stay private",
				"owner":       "owner-token=demo-value",
			},
			redactedKeys: []string{"subject", "description", "owner"},
			asks:         true,
		},
		{
			name: "todo_create",
			tool: NewTodoTool(),
			input: map[string]any{
				"action": "create",
				"title":  "todo token=demo-value private/path",
			},
			redactedKeys: []string{"title"},
			asks:         true,
		},
		{
			name: "tool_combo",
			tool: NewToolComboTool(t.TempDir()),
			input: map[string]any{
				"task":         "review api_key=demo-value private/path",
				"auto_execute": false,
			},
			redactedKeys: []string{"task"},
			asks:         true,
		},
		{
			name: "tool_recommend",
			tool: NewToolRecommendTool(t.TempDir()),
			input: map[string]any{
				"task":     "recommend for token=demo-value private/path",
				"language": "go",
			},
			redactedKeys: []string{"task"},
		},
		{
			name: "workflow_run_params",
			tool: NewWorkflowRunTool(t.TempDir()),
			input: map[string]any{
				"workflow_name": "code_review",
				"params": map[string]any{
					"token": "demo-value",
					"path":  "private/path",
				},
			},
			redactedKeys: []string{"params"},
			asks:         true,
		},
		{
			name: "workflow_search_keyword",
			tool: NewWorkflowSearchTool(t.TempDir()),
			input: map[string]any{
				"keyword": "token=demo-value private/path",
			},
			redactedKeys: []string{"keyword"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runtime := &recordingRuntime{
				requestDecision: types.PermissionDecision{Behavior: "allow", Reason: "approved"},
			}
			result, err := ExecuteTool(context.Background(), tc.tool, tc.input, types.ToolContext{
				Runtime:     runtime,
				Permissions: &types.PermissionContext{Mode: types.ModeDefault},
			})
			if err != nil {
				t.Fatalf("ExecuteTool returned unexpected error: %v", err)
			}
			if result.IsError {
				t.Fatalf("expected planning tool to succeed, got %#v", result)
			}
			wantRequests := 0
			if tc.asks {
				wantRequests = 1
			}
			if runtime.requestCalls != wantRequests || runtime.preCalls != 1 || runtime.postCalls != 1 {
				t.Fatalf("unexpected runtime calls: request=%d want=%d pre=%d post=%d", runtime.requestCalls, wantRequests, runtime.preCalls, runtime.postCalls)
			}
			inputs := map[string]map[string]any{
				"pre":  runtime.lastPre.Input,
				"post": runtime.lastPostData.Input,
			}
			if tc.asks {
				inputs["permission"] = runtime.lastRequest.Input
			}
			for label, input := range inputs {
				for _, key := range tc.redactedKeys {
					got := fmt.Sprintf("%v", input[key])
					if !strings.HasPrefix(got, "<redacted") {
						t.Fatalf("%s %s should be redacted, got %q in %#v", label, key, got, input)
					}
				}
				gotInput := fmt.Sprintf("%v", input)
				if strings.Contains(gotInput, "demo-value") || strings.Contains(gotInput, "private/path") {
					t.Fatalf("%s input leaked sensitive text: %q", label, gotInput)
				}
			}
			if strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "private/path") {
				t.Fatalf("planning placeholder output leaked sensitive text: %q", result.Content)
			}
			if !strings.Contains(result.Content, "redacted") {
				t.Fatalf("planning placeholder output should include redacted summary, got %q", result.Content)
			}
		})
	}
}

func TestExecuteTool_AskRuntimeDenyBlocksExecution(t *testing.T) {
	root := t.TempDir()
	tool := NewWriteTool(root)
	runtime := &recordingRuntime{
		requestDecision: types.PermissionDecision{Behavior: "deny", Reason: "not approved"},
	}

	result, err := ExecuteTool(context.Background(), tool, map[string]any{
		"file_path": "denied.txt",
		"content":   "denied",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "not approved") {
		t.Fatalf("expected denial error, got %#v", result)
	}
	if runtime.requestCalls != 1 || runtime.preCalls != 1 || runtime.postCalls != 0 {
		t.Fatalf("pre-hook should run before the denied approval and post-hook must not run, got request=%d pre=%d post=%d", runtime.requestCalls, runtime.preCalls, runtime.postCalls)
	}
	if _, err := os.Stat(root + "/denied.txt"); !os.IsNotExist(err) {
		t.Fatalf("write should not have happened, stat error: %v", err)
	}
}

func TestExecuteTool_PreHookDenyBlocksExecution(t *testing.T) {
	root := t.TempDir()
	tool := NewReadTool(root)
	runtime := &recordingRuntime{
		preDecision: types.HookDecision{Outcome: "deny", Message: "blocked"},
	}

	result, err := ExecuteTool(context.Background(), tool, map[string]any{"file_path": "missing.txt"}, types.ToolContext{
		Runtime: runtime,
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "blocked by hook") {
		t.Fatalf("expected hook denial error, got %#v", result)
	}
	if runtime.preCalls != 1 {
		t.Fatalf("expected one pre hook call, got %d", runtime.preCalls)
	}
	if runtime.postCalls != 0 {
		t.Fatalf("post hook should not run after pre hook denial, got %d", runtime.postCalls)
	}
}

func TestExecuteTool_PostHookRunsAfterExecution(t *testing.T) {
	root := t.TempDir()
	tool := NewBashTool(root)
	runtime := &recordingRuntime{}

	result, err := ExecuteTool(context.Background(), tool, map[string]any{
		"command":     "go version",
		"description": "print go version",
	}, types.ToolContext{
		Runtime:     runtime,
		Permissions: &types.PermissionContext{Mode: types.ModeBypass},
	})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected bash command to succeed, got %#v", result)
	}
	if runtime.preCalls != 1 {
		t.Fatalf("expected one pre hook call, got %d", runtime.preCalls)
	}
	if runtime.postCalls != 1 {
		t.Fatalf("expected one post hook call, got %d", runtime.postCalls)
	}
	if runtime.lastPost.Content == "" {
		t.Fatal("post hook should receive the tool output")
	}
}

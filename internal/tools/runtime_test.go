package tools

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

type recordingRuntime struct {
	preDecision     types.HookDecision
	requestDecision types.PermissionDecision
	preCalls        int
	postCalls       int
	requestCalls    int
	lastPost        types.ToolResult
	lastRequest     types.PermissionRequestData
}

func (r *recordingRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	return cmd, nil
}

func (r *recordingRuntime) CleanupCommand(cmd *exec.Cmd) {}

func (r *recordingRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	r.preCalls++
	if r.preDecision.Outcome != "" {
		return r.preDecision
	}
	return types.HookDecision{Outcome: "allow"}
}

func (r *recordingRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
	r.postCalls++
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
	if runtime.preCalls != 0 || runtime.postCalls != 0 {
		t.Fatalf("hooks should not run after permission denial, got pre=%d post=%d", runtime.preCalls, runtime.postCalls)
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

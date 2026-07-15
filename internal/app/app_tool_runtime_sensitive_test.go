package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/safety"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// mockFileChecker 是 FileChecker 接口的 mock 实现
type mockFileChecker struct{}

func (m *mockFileChecker) IsSensitivePath(path string) bool {
	return strings.Contains(path, "/etc/") || strings.Contains(path, "/root/")
}

type sensitiveReadPermissionRequester struct {
	decision types.PermissionDecision
	calls    int
	last     types.PermissionRequestData
}

func (r *sensitiveReadPermissionRequester) RequestPermission(_ context.Context, data types.PermissionRequestData) types.PermissionDecision {
	r.calls++
	r.last = data
	return r.decision
}

func TestSensitiveReadPermissionDenialPreventsFileRead(t *testing.T) {
	root := t.TempDir()
	tests := []struct {
		name string
		path string
	}{
		{name: "environment file", path: ".env"},
		{name: "private key", path: ".ssh/id_rsa"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fullPath := filepath.Join(root, filepath.FromSlash(tt.path))
			if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
				t.Fatalf("create sensitive fixture directory: %v", err)
			}
			const fixtureContent = "test-value"
			if err := os.WriteFile(fullPath, []byte(fixtureContent), 0o600); err != nil {
				t.Fatalf("write sensitive fixture: %v", err)
			}

			requester := &sensitiveReadPermissionRequester{
				decision: types.PermissionDecision{Behavior: "deny", Reason: "sensitive read rejected"},
			}
			runtime := &ToolRuntime{
				FileChecker: safety.DefaultFileChecker(),
				Permission:  requester,
			}
			result, err := tools.ExecuteTool(context.Background(), tools.NewReadTool(root), map[string]any{
				"file_path": tt.path,
			}, types.ToolContext{Runtime: runtime, SessionID: "session-sensitive", CallID: "call-sensitive"})
			if err != nil {
				t.Fatalf("ExecuteTool returned unexpected error: %v", err)
			}
			if !result.IsError || !strings.Contains(result.Error, "permission denied") {
				t.Fatalf("sensitive read should stop at permission denial, got %#v", result)
			}
			if result.Content != "" || strings.Contains(result.Content, fixtureContent) || strings.Contains(result.Error, fixtureContent) {
				t.Fatalf("sensitive file content escaped after denial: %#v", result)
			}
			if requester.calls != 1 {
				t.Fatalf("sensitive read should issue exactly one permission request, got %d", requester.calls)
			}
			if requester.last.ToolName != "read" || requester.last.SessionID != "session-sensitive" || requester.last.CallID != "call-sensitive" {
				t.Fatalf("unexpected permission request metadata: %#v", requester.last)
			}
		})
	}
}

func TestSensitiveDiffComparePermissionDenialPreventsFileRead(t *testing.T) {
	tests := []struct {
		name          string
		sensitiveKey  string
		sensitivePath string
		ordinaryKey   string
	}{
		{name: "environment file as file1", sensitiveKey: "file1", sensitivePath: ".env", ordinaryKey: "file2"},
		{name: "private key as file2", sensitiveKey: "file2", sensitivePath: ".ssh/id_rsa", ordinaryKey: "file1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			fullPath := filepath.Join(root, filepath.FromSlash(tt.sensitivePath))
			if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
				t.Fatalf("create sensitive fixture directory: %v", err)
			}
			const sensitiveContent = "sensitive-diff-fixture-content"
			if err := os.WriteFile(fullPath, []byte(sensitiveContent), 0o600); err != nil {
				t.Fatalf("write sensitive fixture: %v", err)
			}
			if err := os.WriteFile(filepath.Join(root, "ordinary.txt"), []byte("ordinary-project-content"), 0o600); err != nil {
				t.Fatalf("write ordinary fixture: %v", err)
			}

			requester := &sensitiveReadPermissionRequester{
				decision: types.PermissionDecision{Behavior: "deny", Reason: "sensitive diff rejected"},
			}
			runtime := &ToolRuntime{
				FileChecker: safety.DefaultFileChecker(),
				Permission:  requester,
			}
			input := map[string]any{
				tt.sensitiveKey: tt.sensitivePath,
				tt.ordinaryKey:  "ordinary.txt",
			}
			result, err := tools.ExecuteTool(context.Background(), tools.NewDiffCompareTool(root), input, types.ToolContext{
				Runtime:   runtime,
				SessionID: "session-sensitive-diff",
				CallID:    "call-sensitive-diff",
			})
			if err != nil {
				t.Fatalf("ExecuteTool returned unexpected error: %v", err)
			}
			if !result.IsError || !strings.Contains(result.Error, "permission denied") {
				t.Fatalf("sensitive diff should stop at permission denial, got %#v", result)
			}
			if result.Content != "" || strings.Contains(result.Content, sensitiveContent) || strings.Contains(result.Error, sensitiveContent) {
				t.Fatalf("sensitive file content escaped after denial: %#v", result)
			}
			if requester.calls != 1 {
				t.Fatalf("sensitive diff should issue exactly one permission request, got %d", requester.calls)
			}
			if requester.last.ToolName != "diff_compare" || requester.last.SessionID != "session-sensitive-diff" || requester.last.CallID != "call-sensitive-diff" {
				t.Fatalf("unexpected permission request metadata: %#v", requester.last)
			}
		})
	}
}

func TestSensitiveGitDiffPermissionDenialPreventsExecution(t *testing.T) {
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...) // #nosec G204 -- fixed executable and test-controlled arguments.
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	runGit("init", "--quiet")

	const sensitiveContent = "sensitive-git-diff-fixture-content"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(sensitiveContent), 0o600); err != nil {
		t.Fatalf("write sensitive fixture: %v", err)
	}
	runGit("add", "-f", ".env")

	requester := &sensitiveReadPermissionRequester{
		decision: types.PermissionDecision{Behavior: "deny", Reason: "sensitive git diff rejected"},
	}
	runtime := &ToolRuntime{
		FileChecker: safety.DefaultFileChecker(),
		Permission:  requester,
	}
	result, err := tools.ExecuteTool(context.Background(), tools.NewGitDiffTool(root), map[string]any{
		"staged": true,
		"file":   ".env",
	}, types.ToolContext{Runtime: runtime, SessionID: "session-sensitive-git-diff", CallID: "call-sensitive-git-diff"})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "permission denied") {
		t.Fatalf("sensitive git diff should stop at permission denial, got %#v", result)
	}
	if result.Content != "" || strings.Contains(result.Content, sensitiveContent) || strings.Contains(result.Error, sensitiveContent) {
		t.Fatalf("sensitive file content escaped after denial: %#v", result)
	}
	if requester.calls != 1 {
		t.Fatalf("sensitive git diff should issue exactly one permission request, got %d", requester.calls)
	}
	if requester.last.ToolName != "git_diff" || requester.last.SessionID != "session-sensitive-git-diff" || requester.last.CallID != "call-sensitive-git-diff" {
		t.Fatalf("unexpected permission request metadata: %#v", requester.last)
	}
}

func TestSensitiveGrepGlobPermissionDenialPreventsFileRead(t *testing.T) {
	root := t.TempDir()
	const sensitiveContent = "sensitive-grep-selector-fixture"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(sensitiveContent), 0o600); err != nil {
		t.Fatalf("write sensitive fixture: %v", err)
	}

	requester := &sensitiveReadPermissionRequester{
		decision: types.PermissionDecision{Behavior: "deny", Reason: "sensitive grep selector rejected"},
	}
	runtime := &ToolRuntime{
		FileChecker: safety.DefaultFileChecker(),
		Permission:  requester,
	}
	result, err := tools.ExecuteTool(context.Background(), tools.NewGrepTool(root), map[string]any{
		"pattern": sensitiveContent,
		"path":    ".",
		"glob":    ".env",
	}, types.ToolContext{Runtime: runtime, SessionID: "session-sensitive-grep", CallID: "call-sensitive-grep"})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "permission denied") {
		t.Fatalf("sensitive grep selector should stop at permission denial, got %#v", result)
	}
	if result.Content != "" || strings.Contains(result.Content, sensitiveContent) || strings.Contains(result.Error, sensitiveContent) {
		t.Fatalf("sensitive file content escaped after denial: %#v", result)
	}
	if requester.calls != 1 {
		t.Fatalf("sensitive grep selector should issue exactly one permission request, got %d", requester.calls)
	}
	if requester.last.ToolName != "grep" || requester.last.SessionID != "session-sensitive-grep" || requester.last.CallID != "call-sensitive-grep" {
		t.Fatalf("unexpected permission request metadata: %#v", requester.last)
	}
}

func TestSensitiveGlobPatternPermissionDenialPreventsFileSelection(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("sensitive-glob-selector-fixture"), 0o600); err != nil {
		t.Fatalf("write sensitive fixture: %v", err)
	}

	requester := &sensitiveReadPermissionRequester{
		decision: types.PermissionDecision{Behavior: "deny", Reason: "sensitive glob selector rejected"},
	}
	runtime := &ToolRuntime{
		FileChecker: safety.DefaultFileChecker(),
		Permission:  requester,
	}
	result, err := tools.ExecuteTool(context.Background(), tools.NewGlobTool(root), map[string]any{
		"pattern": ".env",
		"path":    ".",
	}, types.ToolContext{Runtime: runtime, SessionID: "session-sensitive-glob", CallID: "call-sensitive-glob"})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "permission denied") {
		t.Fatalf("sensitive glob selector should stop at permission denial, got %#v", result)
	}
	if result.Content != "" || strings.Contains(result.Content, ".env") {
		t.Fatalf("sensitive file selection escaped after denial: %#v", result)
	}
	if requester.calls != 1 {
		t.Fatalf("sensitive glob selector should issue exactly one permission request, got %d", requester.calls)
	}
	if requester.last.ToolName != "glob" || requester.last.SessionID != "session-sensitive-glob" || requester.last.CallID != "call-sensitive-glob" {
		t.Fatalf("unexpected permission request metadata: %#v", requester.last)
	}
}

func TestOrdinaryGrepPatternDoesNotRequestSensitivePathPermission(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.txt"), []byte("use .env.example for local development"), 0o600); err != nil {
		t.Fatalf("write ordinary fixture: %v", err)
	}

	requester := &sensitiveReadPermissionRequester{
		decision: types.PermissionDecision{Behavior: "deny", Reason: "unexpected permission request"},
	}
	runtime := &ToolRuntime{
		FileChecker: safety.DefaultFileChecker(),
		Permission:  requester,
	}
	result, err := tools.ExecuteTool(context.Background(), tools.NewGrepTool(root), map[string]any{
		"pattern": `\.env`,
		"path":    ".",
		"glob":    "README.txt",
	}, types.ToolContext{Runtime: runtime})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError || !strings.Contains(result.Content, "README.txt") {
		t.Fatalf("ordinary grep content pattern should execute unchanged, got %#v", result)
	}
	if requester.calls != 0 {
		t.Fatalf("ordinary grep content pattern should not request permission, got %d requests", requester.calls)
	}
}

func TestSafeReadDoesNotRequestPermission(t *testing.T) {
	root := t.TempDir()
	const content = "ordinary project content"
	if err := os.WriteFile(filepath.Join(root, "README.txt"), []byte(content), 0o600); err != nil {
		t.Fatalf("write safe fixture: %v", err)
	}

	requester := &sensitiveReadPermissionRequester{
		decision: types.PermissionDecision{Behavior: "deny", Reason: "unexpected permission request"},
	}
	runtime := &ToolRuntime{
		FileChecker: safety.DefaultFileChecker(),
		Permission:  requester,
	}
	result, err := tools.ExecuteTool(context.Background(), tools.NewReadTool(root), map[string]any{
		"file_path": "README.txt",
	}, types.ToolContext{Runtime: runtime})
	if err != nil {
		t.Fatalf("ExecuteTool returned unexpected error: %v", err)
	}
	if result.IsError || result.Content != content {
		t.Fatalf("safe read should succeed unchanged, got %#v", result)
	}
	if requester.calls != 0 {
		t.Fatalf("safe read should not request permission, got %d requests", requester.calls)
	}
}

func TestPreToolHookDecisionHelper(t *testing.T) {
	decision := os.Getenv("ALARIC_TEST_PRE_TOOL_HOOK_DECISION")
	if decision == "" {
		return
	}
	_, _ = fmt.Fprint(os.Stdout, decision)
	os.Exit(0)
}

func TestToolRuntimeSensitivePathStillHonorsHookDeny(t *testing.T) {
	hookEngine := hooks.NewEngine()
	hookEngine.Register(hooks.Handler{
		EventName: string(hooks.EventPreToolUse),
		Command:   os.Args[0] + " -test.run=^TestPreToolHookDecisionHelper$",
		Env: map[string]string{
			"ALARIC_TEST_PRE_TOOL_HOOK_DECISION": `{"outcome":"deny","message":"hook policy denied sensitive read"}`,
		},
	})
	runtime := &ToolRuntime{
		FileChecker: safety.DefaultFileChecker(),
		HookEngine:  hookEngine,
	}

	decision := runtime.PreToolUse(context.Background(), types.ToolHookData{
		ToolName: "read",
		Input:    map[string]any{"file_path": ".env"},
	})

	if decision.Outcome != "deny" || !strings.Contains(decision.Message, "hook policy denied sensitive read") {
		t.Fatalf("hook deny must outrank the sensitive-path ask, got %#v", decision)
	}
}

func TestToolRuntimeMergesSensitivePathAndHookAskReasons(t *testing.T) {
	hookEngine := hooks.NewEngine()
	hookEngine.Register(hooks.Handler{
		EventName: string(hooks.EventPreToolUse),
		Command:   os.Args[0] + " -test.run=^TestPreToolHookDecisionHelper$",
		Env: map[string]string{
			"ALARIC_TEST_PRE_TOOL_HOOK_DECISION": `{"outcome":"ask","message":"workspace policy requires approval"}`,
		},
	})
	runtime := &ToolRuntime{
		FileChecker: safety.DefaultFileChecker(),
		HookEngine:  hookEngine,
	}

	decision := runtime.PreToolUse(context.Background(), types.ToolHookData{
		ToolName: "read",
		Input:    map[string]any{"file_path": ".env"},
	})

	if decision.Outcome != "ask" {
		t.Fatalf("combined sensitive-path and hook asks should still ask, got %#v", decision)
	}
	for _, expected := range []string{"目标路径可能敏感", "workspace policy requires approval"} {
		if !strings.Contains(decision.Message, expected) {
			t.Fatalf("combined pre-tool reason %q does not contain %q", decision.Message, expected)
		}
	}
}

func TestCheckSensitivePaths_NilFileChecker(t *testing.T) {
	r := &ToolRuntime{FileChecker: nil}
	input := map[string]any{"path": "/etc/passwd"}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("FileChecker 为 nil 时应返回空字符串，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitivePath(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"path": "/etc/passwd"}
	got := r.checkSensitivePaths(input)
	if got != "/etc/passwd" {
		t.Fatalf("input[\"path\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveFilePath(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"file_path": "/etc/shadow"}
	got := r.checkSensitivePaths(input)
	if got != "/etc/shadow" {
		t.Fatalf("input[\"file_path\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveSource(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"source": "/root/.ssh/id_rsa"}
	got := r.checkSensitivePaths(input)
	if got != "/root/.ssh/id_rsa" {
		t.Fatalf("input[\"source\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveDestination(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{"destination": "/root/.bashrc"}
	got := r.checkSensitivePaths(input)
	if got != "/root/.bashrc" {
		t.Fatalf("input[\"destination\"] 为敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_SensitiveFilesArray(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"files": []any{"/home/user/code.txt", "/etc/hosts"},
	}
	got := r.checkSensitivePaths(input)
	if got != "/etc/hosts" {
		t.Fatalf("input[\"files\"] 包含敏感路径时应返回该路径，got=%q", got)
	}
}

func TestCheckSensitivePaths_NonSensitivePath(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"path":        "/home/user/project/main.go",
		"file_path":   "/tmp/build.log",
		"source":      "/var/log/app.log",
		"destination": "/home/user/output",
	}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("所有路径都不是敏感路径时应返回空字符串，got=%q", got)
	}
}

func TestCheckSensitivePaths_EmptyInput(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("input 为空 map 时应返回空字符串，got=%q", got)
	}
}

func TestCheckSensitivePaths_NonStringFilesElement(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"files": []any{123, true, nil, "/home/user/safe.txt"},
	}
	got := r.checkSensitivePaths(input)
	if got != "" {
		t.Fatalf("input[\"files\"] 包含非字符串元素时应安全跳过，got=%q", got)
	}
}

func TestCheckSensitivePaths_FirstSensitiveWins(t *testing.T) {
	r := &ToolRuntime{FileChecker: &mockFileChecker{}}
	input := map[string]any{
		"path":        "/etc/fstab",
		"destination": "/root/.ssh/authorized_keys",
	}
	got := r.checkSensitivePaths(input)
	// pathKeys 顺序为 ["path", "file_path", "source", "destination", "files"]
	// "path" 先于 "destination" 被检查，应返回 "path" 对应的敏感路径
	if got != "/etc/fstab" {
		t.Fatalf("多个敏感路径时应返回第一个匹配，got=%q", got)
	}
}

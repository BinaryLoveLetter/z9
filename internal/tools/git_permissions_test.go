package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestGitSideEffectToolsRequireConfirmationInAcceptEdits(t *testing.T) {
	ctx := types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits}}
	cases := []struct {
		name string
		tool interface {
			CheckPermissions(map[string]any, types.ToolContext) types.PermissionDecision
		}
		input map[string]any
	}{
		{name: "git_commit", tool: NewGitCommitTool(t.TempDir()), input: map[string]any{"message": "test"}},
		{name: "git_auto_commit", tool: NewGitAutoCommitTool(t.TempDir()), input: map[string]any{"auto_push": true}},
		{name: "git_smart_push", tool: NewGitSmartPushTool(t.TempDir()), input: map[string]any{"remote": "origin", "branch": "main"}},
		{name: "git_smart_pull", tool: NewGitSmartPullTool(t.TempDir()), input: map[string]any{"remote": "origin", "branch": "main"}},
		{name: "git_conflict_resolver", tool: NewGitConflictResolverTool(t.TempDir()), input: map[string]any{"file_path": "a.go", "strategy": "ours"}},
		{name: "git_branch_create", tool: NewGitBranchTool(t.TempDir()), input: map[string]any{"action": "create", "name": "feature/test"}},
		{name: "git_branch_switch", tool: NewGitBranchTool(t.TempDir()), input: map[string]any{"action": "switch", "name": "feature/test"}},
		{name: "git_branch_delete", tool: NewGitBranchTool(t.TempDir()), input: map[string]any{"action": "delete", "name": "feature/test"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decision := tc.tool.CheckPermissions(tc.input, ctx)
			if decision.Behavior != "ask" {
				t.Fatalf("expected ask, got %#v", decision)
			}
			if decision.Rule == "" {
				t.Fatalf("expected audit rule for %s, got %#v", tc.name, decision)
			}
		})
	}
}

func TestGitSideEffectPermissionsRespectDontAskAndBypass(t *testing.T) {
	tool := NewGitSmartPushTool(t.TempDir())
	input := map[string]any{"remote": "origin", "branch": "main"}

	deny := tool.CheckPermissions(input, types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeDontAsk}})
	if deny.Behavior != "deny" {
		t.Fatalf("dont_ask should deny git side effect, got %#v", deny)
	}

	allow := tool.CheckPermissions(input, types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeBypass}})
	if allow.Behavior != "allow" {
		t.Fatalf("bypass_permissions should allow git side effect, got %#v", allow)
	}
}

func TestNewToolGitCommandUsesNonInteractiveEnvironment(t *testing.T) {
	cmd, err := newToolGitCommand(context.Background(), t.TempDir(), "status", "--short")
	if err != nil {
		t.Fatalf("newToolGitCommand returned error: %v", err)
	}
	if cmd.Dir == "" {
		t.Fatal("expected git command to bind a working directory")
	}
	if cmd.WaitDelay != bashCommandWaitDelay {
		t.Fatalf("expected WaitDelay %s, got %s", bashCommandWaitDelay, cmd.WaitDelay)
	}

	env := strings.Join(cmd.Env, "\n")
	for _, want := range []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("expected git command env to contain %q, got %q", want, env)
		}
	}
}

func TestToolGitCommandContextAddsDefaultTimeout(t *testing.T) {
	ctx, cancel := toolGitCommandContext(context.Background())
	defer cancel()

	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("expected git command context to add a deadline")
	}
	remaining := time.Until(deadline)
	if remaining <= 0 || remaining > toolGitCommandTimeout {
		t.Fatalf("unexpected default git command timeout remaining=%s limit=%s", remaining, toolGitCommandTimeout)
	}
}

func TestToolGitCommandContextKeepsExistingDeadline(t *testing.T) {
	parent, parentCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer parentCancel()
	parentDeadline, _ := parent.Deadline()

	ctx, cancel := toolGitCommandContext(parent)
	defer cancel()

	gotDeadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("expected existing deadline to be preserved")
	}
	if !gotDeadline.Equal(parentDeadline) {
		t.Fatalf("expected parent deadline %s, got %s", parentDeadline, gotDeadline)
	}
}

func TestGitBranchListIsReadOnlyButMutatingActionsAreNot(t *testing.T) {
	tool := NewGitBranchTool(t.TempDir())
	if tool.Info().IsReadOnly {
		t.Fatal("git_branch must not be globally marked read-only because create/switch/delete mutate repository state")
	}

	list := tool.CheckPermissions(map[string]any{"action": "list"}, types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeDontAsk}})
	if list.Behavior != "allow" {
		t.Fatalf("git branch list should be allowed as read-only, got %#v", list)
	}

	create := tool.CheckPermissions(map[string]any{"action": "create", "name": "feature/test"}, types.ToolContext{Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits}})
	if create.Behavior != "ask" {
		t.Fatalf("git branch create should require confirmation, got %#v", create)
	}

	unknown := tool.CheckPermissions(map[string]any{"action": "rename"}, types.ToolContext{})
	if unknown.Behavior != "deny" {
		t.Fatalf("unknown git branch action should be denied before permission prompt, got %#v", unknown)
	}
}

func TestGitBranchToolExecutesCreateSwitchDeleteWithValidatedBranchName(t *testing.T) {
	dir := initGitBranchTestRepo(t)
	initial := strings.TrimSpace(runGitBranchTestCommand(t, dir, "branch", "--show-current"))
	if initial == "" {
		t.Fatal("expected initial branch name")
	}

	tool := NewGitBranchTool(dir)
	result, err := tool.Execute(context.Background(), map[string]any{"action": "create", "name": "feature/test"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("create branch returned error: %v", err)
	}
	if result.IsError {
		t.Fatalf("create branch failed: %#v", result)
	}
	if current := strings.TrimSpace(runGitBranchTestCommand(t, dir, "branch", "--show-current")); current != "feature/test" {
		t.Fatalf("expected create to switch to feature/test, got %q", current)
	}

	result, err = tool.Execute(context.Background(), map[string]any{"action": "switch", "name": initial}, types.ToolContext{})
	if err != nil {
		t.Fatalf("switch branch returned error: %v", err)
	}
	if result.IsError {
		t.Fatalf("switch branch failed: %#v", result)
	}
	if current := strings.TrimSpace(runGitBranchTestCommand(t, dir, "branch", "--show-current")); current != initial {
		t.Fatalf("expected switch to return to %q, got %q", initial, current)
	}

	result, err = tool.Execute(context.Background(), map[string]any{"action": "delete", "name": "feature/test"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("delete branch returned error: %v", err)
	}
	if result.IsError {
		t.Fatalf("delete branch failed: %#v", result)
	}
	if branches := strings.TrimSpace(runGitBranchTestCommand(t, dir, "branch", "--list", "feature/test")); branches != "" {
		t.Fatalf("expected feature/test branch to be deleted, got %q", branches)
	}
}

func TestGitBranchToolRejectsInvalidBranchNameBeforeMutation(t *testing.T) {
	dir := initGitBranchTestRepo(t)
	initial := strings.TrimSpace(runGitBranchTestCommand(t, dir, "branch", "--show-current"))
	tool := NewGitBranchTool(dir)

	cases := []struct {
		action string
		name   string
	}{
		{action: "create", name: "bad..name"},
		{action: "switch", name: "bad..name"},
		{action: "delete", name: "-bad"},
	}
	for _, tc := range cases {
		t.Run(tc.action, func(t *testing.T) {
			result, err := tool.Execute(context.Background(), map[string]any{"action": tc.action, "name": tc.name}, types.ToolContext{})
			if err != nil {
				t.Fatalf("%s branch returned error: %v", tc.action, err)
			}
			if !result.IsError {
				t.Fatalf("expected invalid branch name to be rejected, got %#v", result)
			}
			if !strings.Contains(result.Error, "invalid branch name") {
				t.Fatalf("unexpected invalid branch error: %#v", result)
			}
			if strings.Contains(result.Error, tc.name) {
				t.Fatalf("invalid branch error leaked input branch name: %#v", result)
			}
			if current := strings.TrimSpace(runGitBranchTestCommand(t, dir, "branch", "--show-current")); current != initial {
				t.Fatalf("invalid branch action mutated current branch: got %q want %q", current, initial)
			}
		})
	}
}

func TestGitBranchToolRejectsUnknownActionWithoutLeakingInput(t *testing.T) {
	tool := NewGitBranchTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "rename api_key=demo-value",
		"name":   "feature/test",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unknown action returned error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("expected unknown action to be rejected, got %#v", result)
	}
	if strings.Contains(result.Error, "demo-value") {
		t.Fatalf("unknown action error leaked sensitive input: %q", result.Error)
	}
	if !strings.Contains(result.Error, "redacted") {
		t.Fatalf("unknown action error should keep redacted marker, got %q", result.Error)
	}
}

func initGitBranchTestRepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	runGitBranchTestCommand(t, dir, "init")
	runGitBranchTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runGitBranchTestCommand(t, dir, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("ok\n"), 0o644); err != nil {
		t.Fatalf("write README.md: %v", err)
	}
	runGitBranchTestCommand(t, dir, "add", "README.md")
	runGitBranchTestCommand(t, dir, "commit", "-m", "init")
	return dir
}

func runGitBranchTestCommand(t *testing.T, dir string, args ...string) string {
	t.Helper()

	out, err := runToolGitCommand(context.Background(), dir, args...)
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, redactCommandOutput(string(out)))
	}
	return string(out)
}

func TestGitPermissionRulesAndPlaceholderOutputsRedactSensitiveInputs(t *testing.T) {
	commit := NewGitCommitTool(t.TempDir())
	decision := commit.CheckPermissions(map[string]any{
		"message": "commit api_key=demo-value",
		"add_all": true,
	}, types.ToolContext{})
	if decision.Rule != "git_commit:commit --add-all" {
		t.Fatalf("git commit rule should not include message, got %#v", decision)
	}
	if strings.Contains(decision.Rule, "demo-value") {
		t.Fatalf("git commit rule leaked message: %#v", decision)
	}

	push := NewGitSmartPushTool(t.TempDir())
	decision = push.CheckPermissions(map[string]any{
		"remote": "origin?token=demo-value",
		"branch": "feature/token=demo-value",
	}, types.ToolContext{})
	if strings.Contains(decision.Rule, "demo-value") {
		t.Fatalf("git smart push rule leaked target: %#v", decision)
	}
	if !strings.Contains(decision.Rule, "token=<redacted>") {
		t.Fatalf("git smart push rule should keep redacted marker, got %#v", decision)
	}

	autoCommit := NewGitAutoCommitTool(t.TempDir())
	result, err := autoCommit.Execute(context.Background(), map[string]any{
		"message": "commit api_key=demo-value",
		"files":   []any{"private/path"},
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("git_auto_commit Execute returned unexpected error: %v", err)
	}
	if strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "private/path") {
		t.Fatalf("git_auto_commit placeholder output leaked sensitive input: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") {
		t.Fatalf("git_auto_commit placeholder output should include redacted summary, got %q", result.Content)
	}
}

func TestGitAnalyzeAndConflictOutputsRedactSensitivePaths(t *testing.T) {
	analyze := NewGitAnalyzeChangeTool(t.TempDir())
	result, err := analyze.Execute(context.Background(), map[string]any{
		"files": []any{"safe.go", "private/token=demo-value.go"},
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("git_analyze_change Execute returned unexpected error: %v", err)
	}
	if strings.Contains(result.Content, "demo-value") {
		t.Fatalf("git_analyze_change output leaked sensitive path: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") {
		t.Fatalf("git_analyze_change output should include redacted marker, got %q", result.Content)
	}

	conflict := NewGitConflictResolverTool(t.TempDir())
	result, err = conflict.Execute(context.Background(), map[string]any{
		"file_path": "private/token=demo-value.go",
		"strategy":  "manual",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("git_conflict_resolver Execute returned unexpected error: %v", err)
	}
	if strings.Contains(result.Content, "demo-value") {
		t.Fatalf("git_conflict_resolver output leaked sensitive path: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") {
		t.Fatalf("git_conflict_resolver output should include redacted marker, got %q", result.Content)
	}

	result, err = conflict.Execute(context.Background(), map[string]any{
		"file_path": "conflict.go",
		"strategy":  "manual api_key=demo-value",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("git_conflict_resolver strategy Execute returned unexpected error: %v", err)
	}
	if strings.Contains(result.Content, "demo-value") {
		t.Fatalf("git_conflict_resolver output leaked sensitive strategy: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") {
		t.Fatalf("git_conflict_resolver strategy output should include redacted marker, got %q", result.Content)
	}
}

func TestGitChangeAnalysisFormattingRedactsSensitivePaths(t *testing.T) {
	analysis := &GitChangeAnalysis{
		Files: []FileChange{{
			Path:      "private/token=demo-value.go",
			Status:    "modified",
			Additions: 1,
			Deletions: 2,
		}},
		Suggestions: []string{"review private/token=demo-value.go"},
	}

	text := FormatChangeAnalysis(analysis)
	jsonText := ChangeAnalysisToJSON(analysis)
	for label, got := range map[string]string{"text": text, "json": jsonText} {
		if strings.Contains(got, "demo-value") {
			t.Fatalf("%s change analysis leaked sensitive path: %q", label, got)
		}
		if !strings.Contains(got, "redacted") {
			t.Fatalf("%s change analysis should include redacted marker, got %q", label, got)
		}
	}
	if analysis.Files[0].Path != "private/token=demo-value.go" {
		t.Fatalf("redaction should not mutate original analysis, got %#v", analysis.Files[0])
	}
}

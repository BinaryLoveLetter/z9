package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

const toolGitCommandTimeout = 120 * time.Second

// ============================================================================
// GitStatusTool — Git 状态工具
// ============================================================================

type GitStatusTool struct {
	BaseTool
	workingDir string
}

func NewGitStatusTool(workingDir string) *GitStatusTool {
	return &GitStatusTool{
		BaseTool: NewBaseTool("git_status", GetToolDescription("git_status"), true, true, []schema.Field{
			{Name: "short", Type: schema.TypeBoolean, Description: "Use short format"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitStatusTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	short := getBool(input, "short")

	args := []string{"status"}
	if short {
		args = append(args, "--short")
	}

	out, err := runToolGitCommand(ctx, t.workingDir, args...)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git status failed: %v\n%s", err, redactCommandOutput(string(out))), IsError: true}, nil
	}

	return types.ToolResult{
		Content:    redactCommandOutput(string(out)),
		ToolCallID: toolCtx.CallID,
	}, nil
}

// ============================================================================
// GitDiffTool — Git diff 工具
// ============================================================================

type GitDiffTool struct {
	BaseTool
	workingDir string
}

func NewGitDiffTool(workingDir string) *GitDiffTool {
	return &GitDiffTool{
		BaseTool: NewBaseTool("git_diff", GetToolDescription("git_diff"), true, true, []schema.Field{
			{Name: "staged", Type: schema.TypeBoolean, Description: "Show staged changes"},
			{Name: "file", Type: schema.TypeString, Description: "Specific file to diff"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitDiffTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	staged := getBool(input, "staged")
	file := getString(input, "file")

	args := []string{"diff"}
	if staged {
		args = append(args, "--cached")
	}
	if file != "" {
		args = append(args, "--", file)
	}

	out, err := runToolGitCommand(ctx, t.workingDir, args...)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git diff failed: %v\n%s", err, redactCommandOutput(string(out))), IsError: true}, nil
	}

	content := redactCommandOutput(string(out))
	if content == "" {
		content = "No changes"
	}

	return types.ToolResult{
		Content:    content,
		ToolCallID: toolCtx.CallID,
	}, nil
}

// ============================================================================
// GitCommitTool — Git commit 工具
// ============================================================================

type GitCommitTool struct {
	BaseTool
	workingDir string
}

func NewGitCommitTool(workingDir string) *GitCommitTool {
	return &GitCommitTool{
		BaseTool: NewBaseTool("git_commit", GetToolDescription("git_commit"), false, false, []schema.Field{
			{Name: "message", Type: schema.TypeString, Description: "Commit message", Required: true},
			{Name: "add_all", Type: schema.TypeBoolean, Description: "Stage all changes before commit"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitCommitTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	message := getString(input, "message")
	addAll := getBool(input, "add_all")

	if message == "" {
		return types.ToolResult{Error: "commit message is required", IsError: true}, nil
	}

	// Stage all if requested
	if addAll {
		if out, err := runToolGitCommand(ctx, t.workingDir, "add", "-A"); err != nil {
			return types.ToolResult{Error: fmt.Sprintf("git add failed: %v\n%s", err, redactCommandOutput(string(out))), IsError: true}, nil
		}
	}

	// Commit
	out, err := runToolGitCommand(ctx, t.workingDir, "commit", "-m", message)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git commit failed: %v\n%s", err, redactCommandOutput(string(out))), IsError: true}, nil
	}

	return types.ToolResult{
		Content:    redactCommandOutput(string(out)),
		ToolCallID: toolCtx.CallID,
	}, nil
}

func (t *GitCommitTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	operation := "commit"
	if getBool(input, "add_all") {
		operation += " --add-all"
	}
	return checkGitSideEffectPermission("git_commit", operation, ctx)
}

// ============================================================================
// GitLogTool — Git log 工具
// ============================================================================

type GitLogTool struct {
	BaseTool
	workingDir string
}

func NewGitLogTool(workingDir string) *GitLogTool {
	return &GitLogTool{
		BaseTool: NewBaseTool("git_log", GetToolDescription("git_log"), true, true, []schema.Field{
			{Name: "limit", Type: schema.TypeNumber, Description: "Number of commits to show (default 10)"},
			{Name: "oneline", Type: schema.TypeBoolean, Description: "Use one-line format"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitLogTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	limit := getInt(input, "limit")
	oneline := getBool(input, "oneline")

	if limit <= 0 {
		limit = 10
	}

	args := []string{"log", fmt.Sprintf("-%d", limit)}
	if oneline {
		args = append(args, "--oneline")
	} else {
		args = append(args, "--format=%h %s (%an, %ar)")
	}

	out, err := runToolGitCommand(ctx, t.workingDir, args...)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git log failed: %v\n%s", err, redactCommandOutput(string(out))), IsError: true}, nil
	}

	content := redactCommandOutput(string(out))
	if content == "" {
		content = "No commits yet"
	}

	return types.ToolResult{
		Content:    content,
		ToolCallID: toolCtx.CallID,
	}, nil
}

// ============================================================================
// GitBranchTool — Git branch 工具
// ============================================================================

type GitBranchTool struct {
	BaseTool
	workingDir string
}

func NewGitBranchTool(workingDir string) *GitBranchTool {
	return &GitBranchTool{
		BaseTool: NewBaseTool("git_branch", GetToolDescription("git_branch"), false, false, []schema.Field{
			{Name: "action", Type: schema.TypeString, Description: "Action: list, create, switch, delete"},
			{Name: "name", Type: schema.TypeString, Description: "Branch name (for create/switch/delete)"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitBranchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	action := strings.ToLower(strings.TrimSpace(getString(input, "action")))
	name := strings.TrimSpace(getString(input, "name"))

	if action == "" {
		action = "list"
	}

	var args []string
	switch action {
	case "list":
		args = []string{"branch", "-a"}
	case "create":
		if result, blocked := validateGitBranchNameForAction(ctx, t.workingDir, action, name); blocked {
			return result, nil
		}
		args = []string{"checkout", "-b", name}
	case "switch":
		if result, blocked := validateGitBranchNameForAction(ctx, t.workingDir, action, name); blocked {
			return result, nil
		}
		args = []string{"checkout", name}
	case "delete":
		if result, blocked := validateGitBranchNameForAction(ctx, t.workingDir, action, name); blocked {
			return result, nil
		}
		args = []string{"branch", "-d", name}
	default:
		return types.ToolResult{Error: redactedToolMessage("unknown action: %s", action), IsError: true}, nil
	}

	out, err := runToolGitCommand(ctx, t.workingDir, args...)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git branch failed: %v\n%s", err, redactCommandOutput(string(out))), IsError: true}, nil
	}

	content := redactCommandOutput(string(out))
	if content == "" {
		content = fmt.Sprintf("Action '%s' completed successfully", action)
	}

	return types.ToolResult{
		Content:    content,
		ToolCallID: toolCtx.CallID,
	}, nil
}

func (t *GitBranchTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	action := strings.ToLower(strings.TrimSpace(getString(input, "action")))
	if action == "" || action == "list" {
		return types.PermissionDecision{Behavior: "allow", Reason: "git branch list is read-only"}
	}
	switch action {
	case "create", "switch", "delete":
	default:
		return types.PermissionDecision{Behavior: "deny", Reason: "unknown git branch action", Rule: "git_branch"}
	}
	name := strings.TrimSpace(getString(input, "name"))
	operation := action
	if name != "" {
		operation += " " + name
	}
	return checkGitSideEffectPermission("git_branch", operation, ctx)
}

func validateGitBranchNameForAction(ctx context.Context, workingDir, action, name string) (types.ToolResult, bool) {
	if name == "" {
		return types.ToolResult{Error: fmt.Sprintf("branch name is required for %s", action), IsError: true}, true
	}
	if err := validateGitBranchName(ctx, workingDir, name); err != nil {
		return types.ToolResult{Error: fmt.Sprintf("invalid branch name for %s", action), IsError: true}, true
	}
	return types.ToolResult{}, false
}

func validateGitBranchName(ctx context.Context, workingDir, name string) error {
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("invalid branch name")
	}
	if _, err := runToolGitCommand(ctx, workingDir, "check-ref-format", "--branch", name); err != nil {
		return fmt.Errorf("invalid branch name")
	}
	return nil
}

func newToolGitCommand(ctx context.Context, workingDir string, args ...string) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "git", args...) // #nosec G204 -- fixed git executable; args are built from tool-controlled options.
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

func runToolGitCommand(ctx context.Context, workingDir string, args ...string) ([]byte, error) {
	cmdCtx, cancel := toolGitCommandContext(ctx)
	defer cancel()

	cmd, err := newToolGitCommand(cmdCtx, workingDir, args...)
	if err != nil {
		return nil, err
	}
	return cmd.CombinedOutput()
}

func toolGitCommandContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, toolGitCommandTimeout)
}

package tools

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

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

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = t.workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git status failed: %v\n%s", err, out), IsError: true}, nil
	}

	return types.ToolResult{
		Content:    string(out),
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

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = t.workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git diff failed: %v\n%s", err, out), IsError: true}, nil
	}

	content := string(out)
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
		cmd := exec.CommandContext(ctx, "git", "add", "-A")
		cmd.Dir = t.workingDir
		if out, err := cmd.CombinedOutput(); err != nil {
			return types.ToolResult{Error: fmt.Sprintf("git add failed: %v\n%s", err, out), IsError: true}, nil
		}
	}

	// Commit
	cmd := exec.CommandContext(ctx, "git", "commit", "-m", message) // #nosec G204 -- fixed git executable; commit message is passed as an argument, not through a shell.
	cmd.Dir = t.workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git commit failed: %v\n%s", err, out), IsError: true}, nil
	}

	return types.ToolResult{
		Content:    string(out),
		ToolCallID: toolCtx.CallID,
	}, nil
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

	cmd := exec.CommandContext(ctx, "git", args...) // #nosec G204 -- fixed git executable; log args are built from whitelisted options.
	cmd.Dir = t.workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git log failed: %v\n%s", err, out), IsError: true}, nil
	}

	content := string(out)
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
		BaseTool: NewBaseTool("git_branch", GetToolDescription("git_branch"), true, true, []schema.Field{
			{Name: "action", Type: schema.TypeString, Description: "Action: list, create, switch, delete"},
			{Name: "name", Type: schema.TypeString, Description: "Branch name (for create/switch/delete)"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitBranchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	action := getString(input, "action")
	name := getString(input, "name")

	if action == "" {
		action = "list"
	}

	var args []string
	switch action {
	case "list":
		args = []string{"branch", "-a"}
	case "create":
		if name == "" {
			return types.ToolResult{Error: "branch name is required for create", IsError: true}, nil
		}
		args = []string{"checkout", "-b", "--", name}
	case "switch":
		if name == "" {
			return types.ToolResult{Error: "branch name is required for switch", IsError: true}, nil
		}
		args = []string{"checkout", "--", name}
	case "delete":
		if name == "" {
			return types.ToolResult{Error: "branch name is required for delete", IsError: true}, nil
		}
		args = []string{"branch", "-d", "--", name}
	default:
		return types.ToolResult{Error: fmt.Sprintf("unknown action: %s", action), IsError: true}, nil
	}

	cmd := exec.CommandContext(ctx, "git", args...) // #nosec G204 -- fixed git executable; branch args are built from whitelisted actions.
	cmd.Dir = t.workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("git branch failed: %v\n%s", err, out), IsError: true}, nil
	}

	content := string(out)
	if content == "" {
		content = fmt.Sprintf("Action '%s' completed successfully", action)
	}

	return types.ToolResult{
		Content:    content,
		ToolCallID: toolCtx.CallID,
	}, nil
}

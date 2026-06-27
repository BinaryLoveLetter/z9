package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// FormatCodeTool formats code files
type FormatCodeTool struct {
	BaseTool
	workingDir string
}

func NewFormatCodeTool(workingDir string) *FormatCodeTool {
	return &FormatCodeTool{
		BaseTool: NewBaseTool("format_code", GetToolDescription("format_code"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "File to format", Required: true},
			{Name: "language", Type: schema.TypeString, Description: "Language: go, typescript, python, etc."},
		}),
		workingDir: workingDir,
	}
}

func (t *FormatCodeTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")

	if filePath == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	if result, denied := denySensitiveFileMutationTargets(filePath); denied {
		return result, nil
	}

	fullPath, err := resolveSafePath(t.workingDir, filePath)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	// Detect language if not specified
	if language == "" {
		language = detectLanguage(filePath)
	}

	cmd, err := newFormatCodeCommand(ctx, t.workingDir, language, fullPath)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("format failed: %v\n%s", err, redactCommandOutput(string(out))), IsError: true}, nil
	}

	return types.ToolResult{
		Content: redactedToolMessage("Formatted %s (%s)", filePath, language),
	}, nil
}

func (t *FormatCodeTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("format_code", []string{getString(input, "file_path")}, ctx)
}

func newFormatCodeCommand(ctx context.Context, workingDir, language, fullPath string) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	switch language {
	case "go":
		cmd = exec.CommandContext(ctx, "gofmt", "-w", fullPath) // #nosec G204 -- formatter executable is fixed by whitelisted language.
	case "typescript", "javascript":
		cmd = exec.CommandContext(ctx, "prettier", "--write", fullPath) // #nosec G204 -- formatter executable is fixed by whitelisted language.
	case "python":
		cmd = exec.CommandContext(ctx, "black", fullPath) // #nosec G204 -- formatter executable is fixed by whitelisted language.
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

func detectLanguage(filePath string) string {
	switch {
	case len(filePath) > 3 && filePath[len(filePath)-3:] == ".go":
		return "go"
	case len(filePath) > 3 && (filePath[len(filePath)-3:] == ".ts" || filePath[len(filePath)-4:] == ".tsx"):
		return "typescript"
	case len(filePath) > 3 && (filePath[len(filePath)-3:] == ".js" || filePath[len(filePath)-4:] == ".jsx"):
		return "javascript"
	case len(filePath) > 3 && filePath[len(filePath)-3:] == ".py":
		return "python"
	default:
		return "unknown"
	}
}

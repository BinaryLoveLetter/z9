package tools

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// LintCheckTool runs linter on code files
type LintCheckTool struct {
	BaseTool
	workingDir string
}

func NewLintCheckTool(workingDir string) *LintCheckTool {
	return &LintCheckTool{
		BaseTool: NewBaseTool("lint_check", GetToolDescription("lint_check"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "File to lint (optional, lints all if empty)"},
			{Name: "language", Type: schema.TypeString, Description: "Language: go, typescript, python, etc."},
		}),
		workingDir: workingDir,
	}
}

func (t *LintCheckTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")

	// Detect language if not specified
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	// Run linter based on language
	var cmd *exec.Cmd
	switch language {
	case "go":
		if filePath != "" {
			cmd = exec.CommandContext(ctx, "go", "vet", filePath) // #nosec G204 -- linter executable is fixed by whitelisted language.
		} else {
			cmd = exec.CommandContext(ctx, "go", "vet", "./...") // #nosec G204 -- linter executable is fixed by whitelisted language.
		}
	case "typescript", "javascript":
		if filePath != "" {
			cmd = exec.CommandContext(ctx, "npm", "run", "lint", "--", filePath) // #nosec G204 -- linter executable is fixed by whitelisted language.
		} else {
			cmd = exec.CommandContext(ctx, "npm", "run", "lint") // #nosec G204 -- linter executable is fixed by whitelisted language.
		}
	case "python":
		cmd = exec.CommandContext(ctx, "pylint", filePath) // #nosec G204 -- linter executable is fixed by whitelisted language.
	default:
		return types.ToolResult{Error: fmt.Sprintf("unsupported language: %s", language), IsError: true}, nil
	}

	cmd.Dir = t.workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{
			Content: string(out),
			IsError: true,
		}, nil
	}

	return types.ToolResult{
		Content: string(out),
	}, nil
}

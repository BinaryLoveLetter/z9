package tools

import (
	"context"
	"fmt"
	"os"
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
		BaseTool: NewBaseTool("lint_check", GetToolDescription("lint_check"), false, false, []schema.Field{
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

	cmd, err := newLintCheckCommand(ctx, t.workingDir, language, filePath)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	out, err := cmd.CombinedOutput()
	content := redactCommandOutput(string(out))
	if err != nil {
		return types.ToolResult{
			Content: content,
			IsError: true,
		}, nil
	}

	return types.ToolResult{
		Content: content,
	}, nil
}

func newLintCheckCommand(ctx context.Context, workingDir, language, filePath string) (*exec.Cmd, error) {
	dir, err := resolveCommandWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}
	targetPath := filePath
	if filePath != "" {
		targetPath, err = resolveSafePath(workingDir, filePath)
		if err != nil {
			return nil, err
		}
	}

	var cmd *exec.Cmd
	switch language {
	case "go":
		if targetPath != "" {
			cmd = exec.CommandContext(ctx, "go", "vet", targetPath) // #nosec G204 -- linter executable is fixed by whitelisted language.
		} else {
			cmd = exec.CommandContext(ctx, "go", "vet", "./...") // #nosec G204 -- linter executable is fixed by whitelisted language.
		}
	case "typescript", "javascript":
		if targetPath != "" {
			cmd = exec.CommandContext(ctx, "npm", "run", "lint", "--", targetPath) // #nosec G204 -- linter executable is fixed by whitelisted language.
		} else {
			cmd = exec.CommandContext(ctx, "npm", "run", "lint") // #nosec G204 -- linter executable is fixed by whitelisted language.
		}
	case "python":
		if targetPath == "" {
			targetPath = "."
		}
		cmd = exec.CommandContext(ctx, "pylint", targetPath) // #nosec G204 -- linter executable is fixed by whitelisted language.
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	cmd.Dir = dir
	cmd.Env = nonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = bashCommandWaitDelay
	return cmd, nil
}

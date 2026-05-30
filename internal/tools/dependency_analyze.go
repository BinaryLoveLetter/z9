package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// DependencyAnalyzeTool analyzes project dependencies
type DependencyAnalyzeTool struct {
	BaseTool
	workingDir string
}

func NewDependencyAnalyzeTool(workingDir string) *DependencyAnalyzeTool {
	return &DependencyAnalyzeTool{
		BaseTool: NewBaseTool("dependency_analyze", GetToolDescription("dependency_analyze"), true, true, []schema.Field{
			{Name: "language", Type: schema.TypeString, Description: "Language: go, node, python, etc."},
		}),
		workingDir: workingDir,
	}
}

func (t *DependencyAnalyzeTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	language := getString(input, "language")

	// Detect language if not specified
	if language == "" {
		language = detectProjectLanguage(t.workingDir)
	}

	// Run dependency analysis based on language
	var cmd *exec.Cmd
	switch language {
	case "go":
		cmd = exec.CommandContext(ctx, "go", "list", "-m", "all")
	case "node":
		cmd = exec.CommandContext(ctx, "npm", "list", "--depth=0")
	case "python":
		cmd = exec.CommandContext(ctx, "pip", "list")
	default:
		return types.ToolResult{Error: fmt.Sprintf("unsupported language: %s", language), IsError: true}, nil
	}

	cmd.Dir = t.workingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("analysis failed: %v\n%s", err, out), IsError: true}, nil
	}

	return types.ToolResult{
		Content: string(out),
	}, nil
}

func detectProjectLanguage(workingDir string) string {
	// Check for Go
	if _, err := exec.LookPath("go"); err == nil {
		if _, err := os.Stat(filepath.Join(workingDir, "go.mod")); err == nil {
			return "go"
		}
	}

	// Check for Node.js
	if _, err := exec.LookPath("npm"); err == nil {
		if _, err := os.Stat(filepath.Join(workingDir, "package.json")); err == nil {
			return "node"
		}
	}

	// Check for Python
	if _, err := exec.LookPath("pip"); err == nil {
		if _, err := os.Stat(filepath.Join(workingDir, "requirements.txt")); err == nil {
			return "python"
		}
	}

	return "unknown"
}

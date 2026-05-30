package tools

import (
	"context"
	"fmt"
	"os"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// CreateDirectoryTool creates a new directory
type CreateDirectoryTool struct {
	BaseTool
	workingDir string
}

func NewCreateDirectoryTool(workingDir string) *CreateDirectoryTool {
	return &CreateDirectoryTool{
		BaseTool: NewBaseTool("create_directory", GetToolDescription("create_directory"), false, false, []schema.Field{
			{Name: "path", Type: schema.TypeString, Description: "Directory path to create", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *CreateDirectoryTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	path := getString(input, "path")
	if path == "" {
		return types.ToolResult{Error: "path is required", IsError: true}, nil
	}

	// Resolve path
	fullPath, err := resolveSafePath(t.workingDir, path)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	// Create directory
	if err := os.MkdirAll(fullPath, 0755); err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to create directory: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: fmt.Sprintf("Created directory: %s", path),
	}, nil
}

package tools

import (
	"context"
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

	if result, denied := denySensitiveFileMutationTargets(path); denied {
		return result, nil
	}

	// Resolve path
	fullPath, err := resolveSafePath(t.workingDir, path)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	// Create directory
	if err := os.MkdirAll(fullPath, 0750); err != nil {
		return types.ToolResult{Error: redactedToolMessage("failed to create directory: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: redactedToolMessage("Created directory: %s", path),
	}, nil
}

func (t *CreateDirectoryTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("create_directory", []string{getString(input, "path")}, ctx)
}

package tools

import (
	"context"
	"os"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// DeleteFileTool deletes a file
type DeleteFileTool struct {
	BaseTool
	workingDir string
}

func NewDeleteFileTool(workingDir string) *DeleteFileTool {
	return &DeleteFileTool{
		BaseTool: NewBaseTool("delete_file", GetToolDescription("delete_file"), false, false, []schema.Field{
			{Name: "path", Type: schema.TypeString, Description: "File path to delete", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *DeleteFileTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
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

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return types.ToolResult{Error: "file does not exist", IsError: true}, nil
	}

	// Delete file
	if err := os.Remove(fullPath); err != nil {
		return types.ToolResult{Error: redactedToolMessage("failed to delete file: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: redactedToolMessage("Deleted: %s", path),
	}, nil
}

func (t *DeleteFileTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("delete_file", []string{getString(input, "path")}, ctx)
}

package tools

import (
	"context"
	"os"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// MoveFileTool moves/renames a file
type MoveFileTool struct {
	BaseTool
	workingDir string
}

func NewMoveFileTool(workingDir string) *MoveFileTool {
	return &MoveFileTool{
		BaseTool: NewBaseTool("move_file", GetToolDescription("move_file"), false, false, []schema.Field{
			{Name: "source", Type: schema.TypeString, Description: "Source file path", Required: true},
			{Name: "destination", Type: schema.TypeString, Description: "Destination file path", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *MoveFileTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	source := getString(input, "source")
	destination := getString(input, "destination")

	if source == "" || destination == "" {
		return types.ToolResult{Error: "source and destination are required", IsError: true}, nil
	}

	if result, denied := denySensitiveFileMutationTargets(source, destination); denied {
		return result, nil
	}

	// Resolve paths
	sourcePath, err := resolveSafePath(t.workingDir, source)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	destPath, err := resolveSafePath(t.workingDir, destination)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	// Move file
	if err := os.Rename(sourcePath, destPath); err != nil {
		return types.ToolResult{Error: redactedToolMessage("failed to move file: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: redactedToolMessage("Moved %s to %s", source, destination),
	}, nil
}

func (t *MoveFileTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("move_file", []string{
		getString(input, "source"),
		getString(input, "destination"),
	}, ctx)
}

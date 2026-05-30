package tools

import (
	"context"
	"fmt"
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

	// Resolve paths
	sourcePath, err := resolveSafePath(t.workingDir, source)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	destPath, err := resolveSafePath(t.workingDir, destination)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	// Move file
	if err := os.Rename(sourcePath, destPath); err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to move file: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: fmt.Sprintf("Moved %s to %s", source, destination),
	}, nil
}

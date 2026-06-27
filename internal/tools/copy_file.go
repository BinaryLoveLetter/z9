package tools

import (
	"context"
	"io"
	"os"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// CopyFileTool copies a file
type CopyFileTool struct {
	BaseTool
	workingDir string
}

func NewCopyFileTool(workingDir string) *CopyFileTool {
	return &CopyFileTool{
		BaseTool: NewBaseTool("copy_file", GetToolDescription("copy_file"), false, false, []schema.Field{
			{Name: "source", Type: schema.TypeString, Description: "Source file path", Required: true},
			{Name: "destination", Type: schema.TypeString, Description: "Destination file path", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *CopyFileTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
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

	// Open source file
	srcFile, err := os.Open(sourcePath) // #nosec G304 -- sourcePath is constrained by resolveSafePath.
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("failed to open source: %v", err), IsError: true}, nil
	}
	defer func() { _ = srcFile.Close() }()

	// Create destination file
	destFile, err := os.Create(destPath) // #nosec G304 -- destPath is constrained by resolveSafePath.
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("failed to create destination: %v", err), IsError: true}, nil
	}
	defer func() { _ = destFile.Close() }()

	// Copy
	if _, err := io.Copy(destFile, srcFile); err != nil {
		return types.ToolResult{Error: redactedToolMessage("failed to copy: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: redactedToolMessage("Copied %s to %s", source, destination),
	}, nil
}

func (t *CopyFileTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("copy_file", []string{
		getString(input, "source"),
		getString(input, "destination"),
	}, ctx)
}

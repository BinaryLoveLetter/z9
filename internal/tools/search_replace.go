package tools

import (
	"context"
	"os"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// SearchReplaceTool performs search and replace in files
// Reference: Claude Code's search_replace capability
type SearchReplaceTool struct {
	BaseTool
	workingDir string
}

func NewSearchReplaceTool(workingDir string) *SearchReplaceTool {
	return &SearchReplaceTool{
		BaseTool: NewBaseTool("search_replace", GetToolDescription("search_replace"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "File path", Required: true},
			{Name: "old_text", Type: schema.TypeString, Description: "Text to search for", Required: true},
			{Name: "new_text", Type: schema.TypeString, Description: "Replacement text", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *SearchReplaceTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	oldText := getString(input, "old_text")
	newText := getString(input, "new_text")

	if filePath == "" || oldText == "" {
		return types.ToolResult{Error: "file_path and old_text are required", IsError: true}, nil
	}

	if result, denied := denySensitiveFileMutationTargets(filePath); denied {
		return result, nil
	}

	// Resolve file path
	fullPath, err := resolveSafePath(t.workingDir, filePath)
	if err != nil {
		return types.ToolResult{Error: redactCommandOutput(err.Error()), IsError: true}, nil
	}

	// Read file
	content, err := os.ReadFile(fullPath) // #nosec G304 -- fullPath is constrained by resolveSafePath.
	if err != nil {
		return types.ToolResult{Error: redactedToolMessage("failed to read file: %v", err), IsError: true}, nil
	}

	// Check if old_text exists
	if !strings.Contains(string(content), oldText) {
		return types.ToolResult{Error: "old_text not found in file", IsError: true}, nil
	}

	// Replace
	newContent := strings.Replace(string(content), oldText, newText, 1)

	// Write back
	if err := os.WriteFile(fullPath, []byte(newContent), 0600); err != nil { // #nosec G703 -- fullPath is constrained by resolveSafePath.
		return types.ToolResult{Error: redactedToolMessage("failed to write file: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: redactedToolMessage("Replaced in %s", filePath),
	}, nil
}

func (t *SearchReplaceTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return checkFileMutationPermissions("search_replace", []string{getString(input, "file_path")}, ctx)
}

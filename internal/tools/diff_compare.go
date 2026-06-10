package tools

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// DiffCompareTool compares two files and shows differences
type DiffCompareTool struct {
	BaseTool
	workingDir string
}

func NewDiffCompareTool(workingDir string) *DiffCompareTool {
	return &DiffCompareTool{
		BaseTool: NewBaseTool("diff_compare", GetToolDescription("diff_compare"), true, true, []schema.Field{
			{Name: "file1", Type: schema.TypeString, Description: "First file path", Required: true},
			{Name: "file2", Type: schema.TypeString, Description: "Second file path", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *DiffCompareTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	file1 := getString(input, "file1")
	file2 := getString(input, "file2")

	if file1 == "" || file2 == "" {
		return types.ToolResult{Error: "file1 and file2 are required", IsError: true}, nil
	}

	// Resolve paths
	path1, err := resolveSafePath(t.workingDir, file1)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	path2, err := resolveSafePath(t.workingDir, file2)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	// Read files
	content1, err := os.ReadFile(path1) // #nosec G304 -- path1 is constrained by resolveSafePath.
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to read file1: %v", err), IsError: true}, nil
	}

	content2, err := os.ReadFile(path2) // #nosec G304 -- path2 is constrained by resolveSafePath.
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to read file2: %v", err), IsError: true}, nil
	}

	// Simple diff (line by line)
	lines1 := strings.Split(string(content1), "\n")
	lines2 := strings.Split(string(content2), "\n")

	var diff strings.Builder
	maxLines := len(lines1)
	if len(lines2) > maxLines {
		maxLines = len(lines2)
	}

	for i := 0; i < maxLines; i++ {
		line1 := ""
		line2 := ""
		if i < len(lines1) {
			line1 = lines1[i]
		}
		if i < len(lines2) {
			line2 = lines2[i]
		}

		if line1 != line2 {
			if i < len(lines1) {
				diff.WriteString(fmt.Sprintf("-%s\n", line1))
			}
			if i < len(lines2) {
				diff.WriteString(fmt.Sprintf("+%s\n", line2))
			}
		}
	}

	if diff.Len() == 0 {
		return types.ToolResult{
			Content: "Files are identical",
		}, nil
	}

	return types.ToolResult{
		Content: diff.String(),
	}, nil
}

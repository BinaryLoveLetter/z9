package tools

import (
	"context"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// TestGenerateTool generates tests for code
type TestGenerateTool struct {
	BaseTool
}

func NewTestGenerateTool() *TestGenerateTool {
	return &TestGenerateTool{
		BaseTool: NewBaseTool("test_generate", GetToolDescription("test_generate"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "File to generate tests for", Required: true},
		}),
	}
}

func (t *TestGenerateTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	if filePath == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	// This tool is mainly for the LLM to use as a marker
	// The actual test generation will be done by the LLM
	return types.ToolResult{
		Content: redactedToolMessage("Generating tests for: %s", filePath),
	}, nil
}

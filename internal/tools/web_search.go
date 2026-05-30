package tools

import (
	"context"
	"fmt"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// WebSearchTool performs web searches
// Reference: Claude Code's web_search tool
type WebSearchTool struct {
	BaseTool
}

func NewWebSearchTool() *WebSearchTool {
	return &WebSearchTool{
		BaseTool: NewBaseTool("web_search", GetToolDescription("web_search"), true, true, []schema.Field{
			{Name: "query", Type: schema.TypeString, Description: "Search query", Required: true},
		}),
	}
}

func (t *WebSearchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	query := getString(input, "query")
	if query == "" {
		return types.ToolResult{Error: "query is required", IsError: true}, nil
	}

	// Note: This is a placeholder implementation
	// In a real implementation, this would call a search API (Google, Bing, etc.)
	// For now, return a message indicating the limitation
	return types.ToolResult{
		Content: fmt.Sprintf("Web search is not yet implemented. Query: %s\n\nPlease use web_fetch to access specific URLs directly.", query),
	}, nil
}

package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// WebFetchTool fetches content from a URL
// Reference: Claude Code's web_fetch tool
type WebFetchTool struct {
	BaseTool
}

func NewWebFetchTool() *WebFetchTool {
	return &WebFetchTool{
		BaseTool: NewBaseTool("web_fetch", GetToolDescription("web_fetch"), true, true, []schema.Field{
			{Name: "url", Type: schema.TypeString, Description: "URL to fetch", Required: true},
		}),
	}
}

func (t *WebFetchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	url := getString(input, "url")
	if url == "" {
		return types.ToolResult{Error: "url is required", IsError: true}, nil
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to create request: %v", err), IsError: true}, nil
	}

	// Set user agent
	req.Header.Set("User-Agent", "Alaric/1.0")

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to fetch URL: %v", err), IsError: true}, nil
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return types.ToolResult{Error: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status), IsError: true}, nil
	}

	// Read response body (limit to 1MB)
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to read response: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: string(body),
	}, nil
}

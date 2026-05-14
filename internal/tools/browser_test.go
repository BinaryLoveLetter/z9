package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestBrowserTool_NavigateAndScreenshot(t *testing.T) {
	tool := NewBrowserTool()
	defer func() {
		if tool.started {
			tool.tabCancel()
			tool.allocCancel()
		}
	}()

	// Navigate to a simple page
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "navigate",
		"url":    "https://example.com",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("navigate: %v", err)
	}
	if result.IsError {
		t.Fatalf("navigate error: %s", result.Error)
	}
	t.Logf("navigate: %s", result.Content)

	// Take screenshot
	result, err = tool.Execute(context.Background(), map[string]any{
		"action": "screenshot",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("screenshot: %v", err)
	}
	if result.IsError {
		t.Fatalf("screenshot error: %s", result.Error)
	}
	if !strings.HasPrefix(result.Content, "data:image/png;base64,") {
		t.Errorf("expected base64 PNG, got: %s...", result.Content[:50])
	}
	t.Logf("screenshot: %d bytes (base64)", len(result.Content))
}

func TestBrowserTool_ReadPage(t *testing.T) {
	tool := NewBrowserTool()
	defer func() {
		if tool.started {
			tool.tabCancel()
			tool.allocCancel()
		}
	}()

	// Navigate first
	tool.Execute(context.Background(), map[string]any{
		"action": "navigate",
		"url":    "https://example.com",
	}, types.ToolContext{})

	// Read page
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "read_page",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("read_page: %v", err)
	}
	if result.IsError {
		t.Fatalf("read_page error: %s", result.Error)
	}
	if len(result.Content) > 200 {
		t.Logf("page text: %s...", result.Content[:200])
	} else {
		t.Logf("page text: %s", result.Content)
	}
	if !strings.Contains(result.Content, "Example") {
		t.Error("expected 'Example' in page text")
	}
}

func TestBrowserTool_Find(t *testing.T) {
	tool := NewBrowserTool()
	defer func() {
		if tool.started {
			tool.tabCancel()
			tool.allocCancel()
		}
	}()

	tool.Execute(context.Background(), map[string]any{
		"action": "navigate",
		"url":    "https://example.com",
	}, types.ToolContext{})

	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "find",
		"query":  "more",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if result.IsError {
		t.Fatalf("find error: %s", result.Error)
	}
	t.Logf("find result: %s", result.Content)
	if !strings.Contains(result.Content, "more") {
		t.Error("expected 'more' link in find results")
	}
}

func TestBrowserTool_InvalidAction(t *testing.T) {
	tool := NewBrowserTool()
	defer func() {
		if tool.started {
			tool.tabCancel()
			tool.allocCancel()
		}
	}()

	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "invalid_action",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for invalid action")
	}
}

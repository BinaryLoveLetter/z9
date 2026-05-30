package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestFallbackVisionServiceAnalyze(t *testing.T) {
	service := NewFallbackVisionService()
	caps := service.Capabilities()
	if !caps.Enabled || !caps.LocalFallback || caps.NativeVision {
		t.Fatalf("unexpected fallback capabilities: %#v", caps)
	}
	obs, err := service.Analyze(context.Background(), types.ImageArtifact{
		ID:       "img_test",
		MimeType: "image/png",
		Width:    1280,
		Height:   800,
	}, "check layout", types.VisionOptions{Detail: "high"})
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if obs.Mode != "local_fallback" || obs.Confidence != "low" {
		t.Fatalf("unexpected observation: %#v", obs)
	}
	formatted := FormatVisionObservation(obs)
	if !strings.Contains(formatted, "Vision Observation") || !strings.Contains(formatted, "check layout") {
		t.Fatalf("unexpected formatted observation: %q", formatted)
	}
}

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
	if len(result.Images) != 1 || result.Images[0].MimeType != "image/png" || result.Images[0].ID == "" {
		t.Fatalf("expected screenshot image artifact, got %#v", result.Images)
	}
	t.Logf("screenshot: %d bytes (base64)", len(result.Content))
}

func TestBrowserTool_ScreenshotAnalyze(t *testing.T) {
	tool := NewBrowserTool()
	defer func() {
		if tool.started {
			tool.tabCancel()
			tool.allocCancel()
		}
	}()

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

	result, err = tool.Execute(context.Background(), map[string]any{
		"action": "screenshot_analyze",
		"prompt": "check visual layout",
		"detail": "high",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("screenshot_analyze: %v", err)
	}
	if result.IsError {
		t.Fatalf("screenshot_analyze error: %s", result.Error)
	}
	if result.Vision == nil || result.Vision.Mode != "local_fallback" {
		t.Fatalf("expected fallback vision observation, got %#v", result.Vision)
	}
	if len(result.Images) != 1 || result.Images[0].DataURL == "" {
		t.Fatalf("expected image artifact, got %#v", result.Images)
	}
	if !strings.Contains(result.Content, "Vision Observation") {
		t.Fatalf("expected formatted vision content, got %q", result.Content)
	}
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

// ============================================================================
// Browser Integration Tests (require Chrome, skip in -short mode)
// ============================================================================

func TestBrowserTool_Click(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping browser integration test in short mode")
	}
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
		"action": "click",
		"selector": "a",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("click: %v", err)
	}
	t.Logf("click result: %s (isError: %v)", result.Content, result.IsError)
}

func TestBrowserTool_Type(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping browser integration test in short mode")
	}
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
		"action": "type",
		"text":   "hello",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("type: %v", err)
	}
	t.Logf("type result: %s (isError: %v)", result.Content, result.IsError)
}

func TestBrowserTool_Scroll(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping browser integration test in short mode")
	}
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
		"action": "scroll",
		"direction": "down",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("scroll: %v", err)
	}
	t.Logf("scroll result: %s (isError: %v)", result.Content, result.IsError)
}

func TestBrowserTool_Key(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping browser integration test in short mode")
	}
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
		"action": "key",
		"key":    "Tab",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	t.Logf("key result: %s (isError: %v)", result.Content, result.IsError)
}

func TestBrowserTool_Hover(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping browser integration test in short mode")
	}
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
		"action": "hover",
		"selector": "a",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("hover: %v", err)
	}
	t.Logf("hover result: %s (isError: %v)", result.Content, result.IsError)
}

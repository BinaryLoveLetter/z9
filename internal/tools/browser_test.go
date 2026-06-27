package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/permission"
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

func TestBrowserTool_ResultSummariesRedactSensitiveInputs(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    []string
		leaks   []string
	}{
		{
			name:    "navigate_url",
			content: browserNavigateContent("https://example.com/private/path?page=demo-value"),
			want:    []string{"Navigated to https://example.com"},
			leaks:   []string{"private/path", "demo-value", "page="},
		},
		{
			name:    "type_text",
			content: browserTypeContent("private browser text"),
			want:    []string{"Typed text <redacted"},
			leaks:   []string{"private browser text"},
		},
		{
			name:    "find_empty",
			content: browserFindContent("private browser query", ""),
			want:    []string{"No elements found for query <redacted"},
			leaks:   []string{"private browser query"},
		},
		{
			name:    "find_results",
			content: browserFindContent("private browser query", `[{"text":"Visible result","x":1}]`),
			want:    []string{"Found elements for query <redacted", "Visible result"},
			leaks:   []string{"private browser query"},
		},
		{
			name:    "key_sequence",
			content: browserKeyContent("private-key-sequence"),
			want:    []string{"Pressed key sequence <redacted"},
			leaks:   []string{"private-key-sequence"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, want := range tc.want {
				if !strings.Contains(tc.content, want) {
					t.Fatalf("expected %q in %q", want, tc.content)
				}
			}
			for _, leak := range tc.leaks {
				if strings.Contains(tc.content, leak) {
					t.Fatalf("browser result leaked %q in %q", leak, tc.content)
				}
			}
		})
	}
}

func TestBrowserTool_CheckPermissionsNavigateUsesNetworkTarget(t *testing.T) {
	tool := NewBrowserTool()
	engine := permission.NewEngine(types.ModeDefault)
	engine.AddRule(types.PermissionRule{
		ToolName: "browser",
		Pattern:  "browser:https://example.com",
		Behavior: "allow",
		Source:   "test",
	})

	decision := tool.CheckPermissions(map[string]any{
		"action": "navigate",
		"url":    "https://example.com/private/path?page=demo-value",
	}, types.ToolContext{
		SessionID:   "session-1",
		CallID:      "call-1",
		PermChecker: engine,
	})
	if decision.Behavior != "allow" {
		t.Fatalf("expected browser navigate allow via host rule, got %#v", decision)
	}

	trail := engine.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("expected one browser audit record, got %d", len(trail))
	}
	got := trail[0]
	if got.ToolName != "browser" || got.Input != "browser:https://example.com" {
		t.Fatalf("browser navigate should audit only the network target, got %#v", got)
	}
	if strings.Contains(got.Input, "private/path") || strings.Contains(got.Input, "demo-value") {
		t.Fatalf("browser navigate audit leaked URL path/query: %#v", got)
	}
	if got.SessionID != "session-1" || got.CallID != "call-1" {
		t.Fatalf("browser audit should retain tool context ids, got %#v", got)
	}
}

func TestBrowserTool_CheckPermissionsNavigateRejectsSensitiveURL(t *testing.T) {
	tool := NewBrowserTool()
	decision := tool.CheckPermissions(map[string]any{
		"action": "navigate",
		"url":    "https://example.com/?api_key=demo-value",
	}, types.ToolContext{})
	if decision.Behavior != "deny" {
		t.Fatalf("sensitive browser navigate URL should be denied, got %#v", decision)
	}
	if strings.Contains(decision.Reason, "demo-value") {
		t.Fatalf("permission reason leaked sensitive query value: %#v", decision)
	}
}

func TestBrowserTool_DoNavigateRejectsSensitiveURLBeforeChrome(t *testing.T) {
	tool := NewBrowserTool()
	result, err := tool.doNavigate(context.Background(), map[string]any{
		"url": "https://example.com/?access_token=demo-value",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("expected sensitive URL to be rejected before browser navigation, got %#v", result)
	}
	if strings.Contains(result.Error, "demo-value") {
		t.Fatalf("navigate error leaked sensitive query value: %#v", result)
	}
	if !strings.Contains(result.Error, "sensitive URL query parameter") {
		t.Fatalf("unexpected navigate error: %#v", result)
	}
}

func TestBrowserTool_ExecuteRejectsSensitiveNavigateURLBeforeChrome(t *testing.T) {
	tool := NewBrowserTool()
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "navigate",
		"url":    "https://example.com/?access_token=demo-value",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("expected sensitive URL to be rejected before browser startup, got %#v", result)
	}
	if tool.started {
		t.Fatal("sensitive navigate URL should be rejected before Chrome starts")
	}
	if strings.Contains(result.Error, "demo-value") {
		t.Fatalf("execute error leaked sensitive query value: %#v", result)
	}
	if !strings.Contains(result.Error, "sensitive URL query parameter") {
		t.Fatalf("unexpected execute error: %#v", result)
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
	if tool.started {
		t.Fatal("invalid action should be rejected before Chrome starts")
	}
}

func TestBrowserTool_InvalidActionRedactsSensitiveInput(t *testing.T) {
	tool := NewBrowserTool()
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "invalid api_key=demo-value",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected error for invalid action")
	}
	if strings.Contains(result.Error, "demo-value") || strings.Contains(result.Error, "api_key") {
		t.Fatalf("invalid action error leaked sensitive input: %q", result.Error)
	}
	if !strings.Contains(result.Error, "<redacted") {
		t.Fatalf("invalid action error should include redaction marker, got %q", result.Error)
	}
	if tool.started {
		t.Fatal("invalid action should be rejected before Chrome starts")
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
		"action":   "click",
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
		"action":    "scroll",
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
		"action":   "hover",
		"selector": "a",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("hover: %v", err)
	}
	t.Logf("hover result: %s (isError: %v)", result.Content, result.IsError)
}

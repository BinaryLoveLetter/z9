package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/types"
)

type fakeDesktopService struct {
	windows     []desktop.Window
	active      desktop.Window
	focused     desktop.Window
	shot        desktop.Screenshot
	err         error
	typeCalls   int
	hotkeyCalls int
	focusCalls  int
}

func (s *fakeDesktopService) Capabilities() desktop.Capabilities {
	return desktop.Capabilities{Available: true, ReadOnly: false, CanInputActions: true, RequiresApproval: true}
}
func (s *fakeDesktopService) ListWindows() ([]desktop.Window, error) { return s.windows, s.err }
func (s *fakeDesktopService) ActiveWindow() (desktop.Window, error)  { return s.active, s.err }
func (s *fakeDesktopService) CaptureWindow(handle string) (desktop.Screenshot, error) {
	return s.shot, s.err
}
func (s *fakeDesktopService) CaptureScreen() (desktop.Screenshot, error) { return s.shot, s.err }
func (s *fakeDesktopService) FocusWindow(handle string) (desktop.Window, error) {
	s.focusCalls++
	if s.focused.Handle != "" {
		return s.focused, s.err
	}
	return s.active, s.err
}
func (s *fakeDesktopService) ClickWindow(handle string, x, y int) (desktop.Window, error) {
	return s.active, s.err
}
func (s *fakeDesktopService) TypeText(text string) error {
	s.typeCalls++
	return s.err
}
func (s *fakeDesktopService) Hotkey(keys string) error {
	s.hotkeyCalls++
	return s.err
}
func (s *fakeDesktopService) ScrollWindow(handle string, delta int) (desktop.Window, error) {
	return s.active, s.err
}
func (s *fakeDesktopService) Wait(durationMS int) error { return s.err }

type fakeVisionService struct{}

func (fakeVisionService) Analyze(ctx context.Context, image types.ImageArtifact, prompt string, opts types.VisionOptions) (types.VisionObservation, error) {
	return types.VisionObservation{
		Mode:       "test_vision",
		Summary:    "verified after action",
		Confidence: "high",
	}, nil
}

func (fakeVisionService) Capabilities() types.VisionCapabilities {
	return types.VisionCapabilities{Enabled: true, Mode: "test_vision", SupportsImages: true}
}

func TestDesktopToolListWindows(t *testing.T) {
	tool := NewDesktopTool()
	tool.service = &fakeDesktopService{windows: []desktop.Window{{Handle: "0x1", Title: "Editor", Active: true}}}
	result, err := ExecuteTool(context.Background(), tool, map[string]any{"action": "list_windows"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	var got []desktop.Window
	if err := json.Unmarshal([]byte(result.Content), &got); err != nil {
		t.Fatalf("decode content: %v", err)
	}
	if len(got) != 1 || got[0].Title != "Editor" {
		t.Fatalf("unexpected windows: %#v", got)
	}
}

func TestDesktopToolScreenshotReturnsImage(t *testing.T) {
	tool := NewDesktopTool()
	tool.service = &fakeDesktopService{shot: desktop.Screenshot{
		PNG:       tinyPNG,
		MimeType:  "image/png",
		Width:     1,
		Height:    1,
		Source:    "desktop.test",
		CreatedAt: time.Unix(1, 0),
	}}
	result, err := ExecuteTool(context.Background(), tool, map[string]any{"action": "screenshot", "target": "active"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if len(result.Images) != 1 || result.Images[0].Source != "desktop.test" || result.Images[0].Width != 1 {
		t.Fatalf("expected image artifact, got %#v", result.Images)
	}
}

func TestDesktopToolInputActionsRequireApproval(t *testing.T) {
	tool := NewDesktopTool()
	if got := tool.CheckPermissions(map[string]any{"action": "click"}, types.ToolContext{}); got.Behavior != "ask" {
		t.Fatalf("click should require approval, got %#v", got)
	}
	if got := tool.CheckPermissions(map[string]any{"action": "hotkey", "keys": "Alt+F4"}, types.ToolContext{}); got.Behavior != "deny" {
		t.Fatalf("dangerous hotkey should be denied, got %#v", got)
	}
	if got := tool.CheckPermissions(map[string]any{"action": "wait"}, types.ToolContext{}); got.Behavior != "allow" {
		t.Fatalf("wait should be allowed, got %#v", got)
	}
}

func TestDesktopToolMetadataIncludesPhase2Actions(t *testing.T) {
	tool := NewDesktopTool()
	info := tool.Info()
	if info.IsReadOnly {
		t.Fatalf("desktop tool should no longer be read-only: %#v", info)
	}
	wantActions := []string{"focus_window", "click", "type_text", "hotkey", "scroll", "wait"}
	hasDurationMS := false
	actionDescription := ""
	for _, field := range info.Parameters {
		if field.Name == "action" {
			actionDescription = field.Description
		}
		if field.Name == "duration_ms" {
			hasDurationMS = true
		}
	}
	if !hasDurationMS {
		t.Fatalf("expected phase 2 parameters in desktop schema: %#v", info.Parameters)
	}
	for _, action := range wantActions {
		if !strings.Contains(actionDescription, action) {
			t.Fatalf("expected action %q in desktop schema description: %s", action, actionDescription)
		}
	}
}

func TestDesktopToolClickCanObserveAfterAction(t *testing.T) {
	tool := NewDesktopTool()
	tool.service = &fakeDesktopService{
		active: desktop.Window{Handle: "0x1", Title: "Editor", Active: true},
		shot: desktop.Screenshot{
			PNG:       tinyPNG,
			MimeType:  "image/png",
			Width:     1,
			Height:    1,
			Source:    "desktop.test",
			CreatedAt: time.Unix(1, 0),
		},
	}
	result, err := tool.Execute(context.Background(), map[string]any{
		"action":        "click",
		"handle":        "0x1",
		"x":             1,
		"y":             1,
		"observe_after": true,
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if len(result.Images) != 1 || result.Images[0].Source != "desktop.test" {
		t.Fatalf("expected observation image, got %#v", result.Images)
	}
	if !strings.Contains(result.Content, `"observation"`) {
		t.Fatalf("expected observation in content: %s", result.Content)
	}
}

func TestDesktopToolTypeCanAnalyzeAfterAction(t *testing.T) {
	tool := NewDesktopTool()
	tool.service = &fakeDesktopService{
		active: desktop.Window{Handle: "0x1", Title: "Editor", Active: true},
		shot: desktop.Screenshot{
			PNG:       tinyPNG,
			MimeType:  "image/png",
			Width:     1,
			Height:    1,
			Source:    "desktop.test",
			CreatedAt: time.Unix(1, 0),
		},
	}
	tool.SetVisionService(fakeVisionService{})
	result, err := tool.Execute(context.Background(), map[string]any{
		"action":        "type_text",
		"handle":        "0x1",
		"text":          "hello",
		"analyze_after": true,
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if len(result.Images) != 1 {
		t.Fatalf("expected observation image, got %#v", result.Images)
	}
	if result.Vision == nil || result.Vision.Mode != "test_vision" {
		t.Fatalf("expected vision observation, got %#v", result.Vision)
	}
}

func TestDesktopToolTypeRequiresExplicitWindowHandle(t *testing.T) {
	tool := NewDesktopTool()
	service := &fakeDesktopService{
		active: desktop.Window{Handle: "0x1", Title: "Editor", Active: true},
	}
	tool.service = service
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "type_text",
		"text":   "hello",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "window handle is required") {
		t.Fatalf("expected missing handle error, got %#v", result)
	}
	if service.typeCalls != 0 || service.focusCalls != 0 {
		t.Fatalf("input should not run before handle validation: focus=%d type=%d", service.focusCalls, service.typeCalls)
	}
}

func TestDesktopToolTypeRefusesWhenFocusedWindowDoesNotMatchActive(t *testing.T) {
	tool := NewDesktopTool()
	service := &fakeDesktopService{
		focused: desktop.Window{Handle: "0x1", Title: "Editor", Active: true},
		active:  desktop.Window{Handle: "0x2", Title: "Browser", Active: true},
	}
	tool.service = service
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "type_text",
		"handle": "0x1",
		"text":   "hello",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "focused window confirmation failed") {
		t.Fatalf("expected focus confirmation error, got %#v", result)
	}
	if service.typeCalls != 0 {
		t.Fatalf("type_text should not run after focus mismatch: %d", service.typeCalls)
	}
}

func TestDesktopToolHotkeyRequiresConfirmedWindow(t *testing.T) {
	tool := NewDesktopTool()
	service := &fakeDesktopService{
		active: desktop.Window{Handle: "0x1", Title: "Editor", Active: true},
	}
	tool.service = service
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "hotkey",
		"handle": "0x1",
		"keys":   "Ctrl+S",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if service.focusCalls != 1 || service.hotkeyCalls != 1 {
		t.Fatalf("expected focus confirmation then hotkey: focus=%d hotkey=%d", service.focusCalls, service.hotkeyCalls)
	}
	if strings.Contains(result.Content, "Ctrl+S") {
		t.Fatalf("hotkey result should not echo raw keys: %s", result.Content)
	}
	var payload map[string]string
	if err := json.Unmarshal([]byte(result.Content), &payload); err != nil {
		t.Fatalf("hotkey result should be JSON: %v content=%s", err, result.Content)
	}
	if got := payload["pressed_hotkey"]; !strings.HasPrefix(got, "<redacted") {
		t.Fatalf("hotkey result should include redacted summary, got %q in %s", got, result.Content)
	}
}

func TestDesktopToolDangerousHotkeyErrorDoesNotEchoKeys(t *testing.T) {
	tool := NewDesktopTool()
	result, err := tool.Execute(context.Background(), map[string]any{
		"action": "hotkey",
		"handle": "0x1",
		"keys":   "Alt+F4",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Error, "dangerous hotkey denied") {
		t.Fatalf("expected dangerous hotkey denial, got %#v", result)
	}
	if strings.Contains(result.Error, "Alt+F4") {
		t.Fatalf("dangerous hotkey denial should not echo raw keys: %s", result.Error)
	}
}

var tinyPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

package tools

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

type DesktopTool struct {
	BaseTool
	service desktop.Service
	vision  types.VisionService
}

type desktopActionObservation struct {
	Window   *desktop.Window          `json:"window,omitempty"`
	Image    *desktopObservationImage `json:"image,omitempty"`
	Vision   *types.VisionObservation `json:"vision,omitempty"`
	Mode     string                   `json:"mode,omitempty"`
	Success  bool                     `json:"success"`
	artifact *types.ImageArtifact
}

type desktopObservationImage struct {
	ID        string `json:"id"`
	MimeType  string `json:"mime_type"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Source    string `json:"source,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty"`
}

func NewDesktopTool() *DesktopTool {
	return &DesktopTool{
		BaseTool: NewBaseTool("desktop", "Desktop observation and low-risk input: list windows, inspect the active window, capture screenshots, analyze screenshots, and request approved input actions.", false, false, schema.DesktopToolSchema),
		service:  desktop.NewService(),
		vision:   NewFallbackVisionService(),
	}
}

func (t *DesktopTool) SetVisionService(service types.VisionService) {
	if service == nil {
		service = NewFallbackVisionService()
	}
	t.vision = service
}

func (t *DesktopTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	action := strings.ToLower(strings.TrimSpace(getString(input, "action")))
	switch action {
	case "list_windows", "active_window", "screenshot", "screenshot_analyze", "wait":
		return types.PermissionDecision{Behavior: "allow", Reason: "read-only desktop action"}
	case "focus_window", "click", "type_text", "scroll":
		return types.PermissionDecision{Behavior: "ask", Reason: "desktop input action requires confirmation"}
	case "hotkey":
		if desktop.IsDangerousHotkey(getString(input, "keys")) {
			return types.PermissionDecision{Behavior: "deny", Reason: "dangerous desktop hotkey"}
		}
		return types.PermissionDecision{Behavior: "ask", Reason: "desktop hotkey requires confirmation"}
	default:
		return types.PermissionDecision{Behavior: "deny", Reason: "unknown desktop action"}
	}
}

func (t *DesktopTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	action := strings.ToLower(strings.TrimSpace(getString(input, "action")))
	switch action {
	case "list_windows":
		windows, err := t.service.ListWindows()
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return jsonToolResult(tc.CallID, windows)
	case "active_window":
		window, err := t.service.ActiveWindow()
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return jsonToolResult(tc.CallID, window)
	case "screenshot":
		image, err := t.capture(input)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return types.ToolResult{Content: image.DataURL, Images: []types.ImageArtifact{image}, ToolCallID: tc.CallID}, nil
	case "screenshot_analyze":
		image, err := t.capture(input)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		service := t.vision
		if service == nil {
			service = NewFallbackVisionService()
		}
		prompt := strings.TrimSpace(getString(input, "prompt"))
		if prompt == "" {
			prompt = "Analyze the current desktop screenshot for visible UI state, readable text, layout issues, sensitive content risk, and suggested next actions."
		}
		obs, err := service.Analyze(ctx, image, prompt, types.VisionOptions{Detail: getString(input, "detail")})
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, Images: []types.ImageArtifact{image}, ToolCallID: tc.CallID}, nil
		}
		return types.ToolResult{
			Content:    FormatVisionObservation(obs),
			Images:     []types.ImageArtifact{image},
			Vision:     &obs,
			ToolCallID: tc.CallID,
		}, nil
	case "focus_window":
		win, err := t.focusAndConfirm(getString(input, "handle"))
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return jsonToolResult(tc.CallID, win)
	case "click":
		x := getInt(input, "x")
		y := getInt(input, "y")
		handle := getString(input, "handle")
		if _, err := t.focusAndConfirm(handle); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		win, err := t.service.ClickWindow(handle, x, y)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		out := map[string]any{
			"window": win,
			"click":  map[string]any{"x": x, "y": y},
		}
		obs, err := t.observeAfterAction(ctx, input, &win)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		if obs != nil {
			out["observation"] = obs
		}
		return jsonToolResultWithObservation(tc.CallID, out, obs)
	case "type_text":
		handle := getString(input, "handle")
		text := getString(input, "text")
		if _, err := t.focusAndConfirm(handle); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		if err := t.service.TypeText(text); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		out := map[string]any{
			"typed_characters": len([]rune(text)),
		}
		obs, err := t.observeAfterAction(ctx, input, nil)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		if obs != nil {
			out["observation"] = obs
		}
		return jsonToolResultWithObservation(tc.CallID, out, obs)
	case "hotkey":
		handle := getString(input, "handle")
		keys := getString(input, "keys")
		if desktop.IsDangerousHotkey(keys) {
			return types.ToolResult{Error: "dangerous hotkey denied", IsError: true, ToolCallID: tc.CallID}, nil
		}
		if _, err := t.focusAndConfirm(handle); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		if err := t.service.Hotkey(keys); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		out := map[string]any{"pressed_hotkey": redactedRuntimeValueSummary(keys)}
		obs, err := t.observeAfterAction(ctx, input, nil)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		if obs != nil {
			out["observation"] = obs
		}
		return jsonToolResultWithObservation(tc.CallID, out, obs)
	case "scroll":
		handle := getString(input, "handle")
		if _, err := t.focusAndConfirm(handle); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		win, err := t.service.ScrollWindow(handle, getInt(input, "delta"))
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		out := map[string]any{"window": win, "scroll": map[string]any{"delta": getInt(input, "delta")}}
		obs, err := t.observeAfterAction(ctx, input, &win)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		if obs != nil {
			out["observation"] = obs
		}
		return jsonToolResultWithObservation(tc.CallID, out, obs)
	case "wait":
		ms := getInt(input, "duration_ms")
		if ms <= 0 {
			ms = 500
		}
		if err := t.service.Wait(ms); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return types.ToolResult{Content: fmt.Sprintf("waited %d ms", ms), ToolCallID: tc.CallID}, nil
	default:
		return types.ToolResult{Error: "unknown desktop action: " + action, IsError: true, ToolCallID: tc.CallID}, nil
	}
}

func (t *DesktopTool) focusAndConfirm(handle string) (desktop.Window, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return desktop.Window{}, fmt.Errorf("window handle is required for desktop input actions")
	}
	target, err := t.service.FocusWindow(handle)
	if err != nil {
		return desktop.Window{}, err
	}
	active, err := t.service.ActiveWindow()
	if err != nil {
		return desktop.Window{}, fmt.Errorf("confirm focused window: %w", err)
	}
	if !sameDesktopWindow(target, active) {
		return desktop.Window{}, fmt.Errorf("focused window confirmation failed: target %s is not active window %s", target.Handle, active.Handle)
	}
	return active, nil
}

func sameDesktopWindow(a, b desktop.Window) bool {
	ah := strings.TrimSpace(a.Handle)
	bh := strings.TrimSpace(b.Handle)
	if ah != "" && bh != "" {
		return strings.EqualFold(ah, bh)
	}
	if a.ProcessID != 0 && b.ProcessID != 0 && a.ProcessID != b.ProcessID {
		return false
	}
	return strings.TrimSpace(a.Title) != "" &&
		strings.TrimSpace(a.Title) == strings.TrimSpace(b.Title) &&
		strings.EqualFold(strings.TrimSpace(a.ProcessName), strings.TrimSpace(b.ProcessName))
}

func (t *DesktopTool) observeAfterAction(ctx context.Context, input map[string]any, win *desktop.Window) (*desktopActionObservation, error) {
	if !getBool(input, "observe_after") && !getBool(input, "analyze_after") {
		return nil, nil
	}
	target := strings.ToLower(strings.TrimSpace(getString(input, "observe_target")))
	if target == "" {
		target = "active"
	}
	image, err := t.captureObservation(target, input, win)
	if err != nil {
		return nil, err
	}
	obs := &desktopActionObservation{
		Mode:     "screenshot",
		Image:    desktopObservationImageFromArtifact(image),
		artifact: &image,
		Success:  true,
	}
	if getBool(input, "analyze_after") {
		service := t.vision
		if service == nil {
			service = NewFallbackVisionService()
		}
		prompt := strings.TrimSpace(getString(input, "observe_prompt"))
		if prompt == "" {
			prompt = "Verify whether the previous desktop action succeeded. Report visible UI state, text changes, layout issues, and any remaining risk."
		}
		v, err := service.Analyze(ctx, image, prompt, types.VisionOptions{Detail: getString(input, "observe_detail")})
		if err != nil {
			return nil, err
		}
		obs.Mode = "screenshot_analyze"
		obs.Vision = &v
	}
	return obs, nil
}

func (t *DesktopTool) captureObservation(target string, input map[string]any, win *desktop.Window) (types.ImageArtifact, error) {
	switch target {
	case "window":
		handle := getString(input, "observe_handle")
		if handle == "" && win != nil {
			handle = win.Handle
		}
		shot, err := t.service.CaptureWindow(handle)
		if err != nil {
			return types.ImageArtifact{}, err
		}
		return imageArtifactFromShot(shot), nil
	case "screen", "fullscreen":
		shot, err := t.service.CaptureScreen()
		if err != nil {
			return types.ImageArtifact{}, err
		}
		return imageArtifactFromShot(shot), nil
	default:
		if win != nil && win.Handle != "" {
			shot, err := t.service.CaptureWindow(win.Handle)
			if err != nil {
				return types.ImageArtifact{}, err
			}
			return imageArtifactFromShot(shot), nil
		}
		shot, err := t.service.CaptureWindow("active")
		if err != nil {
			return types.ImageArtifact{}, err
		}
		return imageArtifactFromShot(shot), nil
	}
}

func imageArtifactFromShot(shot desktop.Screenshot) types.ImageArtifact {
	sum := sha256.Sum256(shot.PNG)
	return types.ImageArtifact{
		ID:        "desktop_" + hex.EncodeToString(sum[:8]),
		MimeType:  shot.MimeType,
		DataURL:   "data:" + shot.MimeType + ";base64," + base64.StdEncoding.EncodeToString(shot.PNG),
		Width:     shot.Width,
		Height:    shot.Height,
		Source:    shot.Source,
		CreatedAt: shot.CreatedAt.Unix(),
	}
}

func desktopObservationImageFromArtifact(image types.ImageArtifact) *desktopObservationImage {
	return &desktopObservationImage{
		ID:        image.ID,
		MimeType:  image.MimeType,
		Width:     image.Width,
		Height:    image.Height,
		Source:    image.Source,
		CreatedAt: image.CreatedAt,
	}
}

func (t *DesktopTool) capture(input map[string]any) (types.ImageArtifact, error) {
	target := strings.ToLower(strings.TrimSpace(getString(input, "target")))
	if target == "" {
		target = "active"
	}
	var shot desktop.Screenshot
	var err error
	switch target {
	case "screen", "fullscreen":
		shot, err = t.service.CaptureScreen()
	case "window":
		shot, err = t.service.CaptureWindow(getString(input, "handle"))
	case "active":
		shot, err = t.service.CaptureWindow("active")
	default:
		return types.ImageArtifact{}, fmt.Errorf("unknown screenshot target: %s", target)
	}
	if err != nil {
		return types.ImageArtifact{}, err
	}
	return imageArtifactFromShot(shot), nil
}

func jsonToolResult(callID string, value any) (types.ToolResult, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: callID}, nil
	}
	return types.ToolResult{Content: string(data), ToolCallID: callID}, nil
}

func jsonToolResultWithObservation(callID string, value any, obs *desktopActionObservation) (types.ToolResult, error) {
	result, err := jsonToolResult(callID, value)
	if err != nil || obs == nil {
		return result, err
	}
	if obs.artifact != nil {
		result.Images = []types.ImageArtifact{*obs.artifact}
	}
	if obs.Vision != nil {
		result.Vision = obs.Vision
	}
	return result, nil
}

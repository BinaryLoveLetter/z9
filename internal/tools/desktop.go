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
		win, err := t.service.FocusWindow(getString(input, "handle"))
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return jsonToolResult(tc.CallID, win)
	case "click":
		x := getInt(input, "x")
		y := getInt(input, "y")
		win, err := t.service.ClickWindow(getString(input, "handle"), x, y)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return jsonToolResult(tc.CallID, map[string]any{
			"window": win,
			"click":  map[string]any{"x": x, "y": y},
		})
	case "type_text":
		handle := getString(input, "handle")
		text := getString(input, "text")
		if handle != "" {
			if _, err := t.service.FocusWindow(handle); err != nil {
				return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
			}
		}
		if err := t.service.TypeText(text); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return types.ToolResult{Content: fmt.Sprintf("typed %d characters", len([]rune(text))), ToolCallID: tc.CallID}, nil
	case "hotkey":
		keys := getString(input, "keys")
		if desktop.IsDangerousHotkey(keys) {
			return types.ToolResult{Error: "dangerous hotkey denied: " + keys, IsError: true, ToolCallID: tc.CallID}, nil
		}
		if err := t.service.Hotkey(keys); err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return types.ToolResult{Content: "pressed hotkey: " + keys, ToolCallID: tc.CallID}, nil
	case "scroll":
		win, err := t.service.ScrollWindow(getString(input, "handle"), getInt(input, "delta"))
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: tc.CallID}, nil
		}
		return jsonToolResult(tc.CallID, win)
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
	sum := sha256.Sum256(shot.PNG)
	return types.ImageArtifact{
		ID:        "desktop_" + hex.EncodeToString(sum[:8]),
		MimeType:  shot.MimeType,
		DataURL:   "data:" + shot.MimeType + ";base64," + base64.StdEncoding.EncodeToString(shot.PNG),
		Width:     shot.Width,
		Height:    shot.Height,
		Source:    shot.Source,
		CreatedAt: shot.CreatedAt.Unix(),
	}, nil
}

func jsonToolResult(callID string, value any) (types.ToolResult, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true, ToolCallID: callID}, nil
	}
	return types.ToolResult{Content: string(data), ToolCallID: callID}, nil
}

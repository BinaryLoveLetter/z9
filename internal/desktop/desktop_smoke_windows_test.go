//go:build windows

package desktop

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestDesktopSmokeReadOnlyWindows(t *testing.T) {
	if os.Getenv("ALARIC_DESKTOP_SMOKE") != "1" {
		t.Skip("set ALARIC_DESKTOP_SMOKE=1 to run the real Windows desktop smoke test")
	}

	service := NewService()
	caps := service.Capabilities()
	if !caps.Available || !caps.CanListWindows || !caps.CanActiveWindow || !caps.CanScreenshot {
		t.Fatalf("desktop read-only capabilities are incomplete: %#v", caps)
	}
	if !caps.RequiresApproval || !caps.CanInputActions {
		t.Fatalf("desktop input actions should be available but gated by approval: %#v", caps)
	}

	windows, err := service.ListWindows()
	if err != nil {
		t.Fatalf("list windows: %v", err)
	}
	if len(windows) == 0 {
		t.Fatal("expected at least one visible desktop window")
	}

	active, err := service.ActiveWindow()
	if err != nil {
		t.Fatalf("active window: %v", err)
	}
	if active.Handle == "" || active.Title == "" || !active.Visible {
		t.Fatalf("active window metadata is incomplete: %#v", active)
	}
	if err := CheckWindowAllowed(active); err != nil {
		t.Skipf("active window is intentionally blocked by desktop policy: %v", err)
	}

	shot, err := service.CaptureWindow(active.Handle)
	if err != nil {
		t.Fatalf("capture active window: %v", err)
	}
	if shot.MimeType != "image/png" || shot.Width <= 0 || shot.Height <= 0 || len(shot.PNG) == 0 {
		t.Fatalf("invalid screenshot metadata: mime=%q size=%dx%d bytes=%d", shot.MimeType, shot.Width, shot.Height, len(shot.PNG))
	}
	img, err := png.Decode(bytes.NewReader(shot.PNG))
	if err != nil {
		t.Fatalf("decode screenshot png: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != shot.Width || bounds.Dy() != shot.Height {
		t.Fatalf("decoded PNG dimensions %dx%d do not match metadata %dx%d", bounds.Dx(), bounds.Dy(), shot.Width, shot.Height)
	}

	if err := service.Hotkey("alt+f4"); err == nil {
		t.Fatal("expected dangerous hotkey to be rejected")
	}
	if err := service.TypeText(""); err == nil {
		t.Fatal("expected empty text input to be rejected before any desktop input is sent")
	}
}

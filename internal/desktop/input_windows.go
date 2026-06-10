//go:build windows

package desktop

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

const (
	mouseeventfLeftDown = 0x0002
	mouseeventfLeftUp   = 0x0004
	mouseeventfWheel    = 0x0800
	keyeventfKeyUp      = 0x0002
	keyeventfUnicode    = 0x0004
	vkControl           = 0x11
	vkMenu              = 0x12
	vkShift             = 0x10
	vkLWin              = 0x5B
)

var (
	procSetForegroundWin = user32.NewProc("SetForegroundWindow")
	procSetCursorPos     = user32.NewProc("SetCursorPos")
	procMouseEvent       = user32.NewProc("mouse_event")
	procKeybdEvent       = user32.NewProc("keybd_event")
)

func (platformService) FocusWindow(handle string) (Window, error) {
	hwnd, win, err := resolveAllowedWindow(handle)
	if err != nil {
		return Window{}, err
	}
	ret, _, _ := procSetForegroundWin.Call(uintptr(hwnd))
	if ret == 0 {
		return Window{}, fmt.Errorf("SetForegroundWindow failed")
	}
	win.Active = true
	return win, nil
}

func (platformService) ClickWindow(handle string, x, y int) (Window, error) {
	hwnd, win, err := resolveAllowedWindow(handle)
	if err != nil {
		return Window{}, err
	}
	if x < 0 || y < 0 || x > win.Rect.Width() || y > win.Rect.Height() {
		return Window{}, fmt.Errorf("click coordinates outside target window: %d,%d", x, y)
	}
	_, _, _ = procSetForegroundWin.Call(uintptr(hwnd))
	screenX := win.Rect.Left + x
	screenY := win.Rect.Top + y
	ret, _, _ := procSetCursorPos.Call(uintptr(screenX), uintptr(screenY))
	if ret == 0 {
		return Window{}, fmt.Errorf("SetCursorPos failed")
	}
	_, _, _ = procMouseEvent.Call(mouseeventfLeftDown, 0, 0, 0, 0)
	_, _, _ = procMouseEvent.Call(mouseeventfLeftUp, 0, 0, 0, 0)
	return win, nil
}

func (platformService) TypeText(text string) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("text is required")
	}
	for _, unit := range utf16.Encode([]rune(text)) {
		_, _, _ = procKeybdEvent.Call(0, uintptr(unit), keyeventfUnicode, 0)
		_, _, _ = procKeybdEvent.Call(0, uintptr(unit), keyeventfUnicode|keyeventfKeyUp, 0)
	}
	return nil
}

func (platformService) Hotkey(keys string) error {
	if IsDangerousHotkey(keys) {
		return fmt.Errorf("dangerous hotkey denied: %s", keys)
	}
	parsed, err := parseHotkey(keys)
	if err != nil {
		return err
	}
	for _, vk := range parsed {
		_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, 0, 0)
	}
	for i := len(parsed) - 1; i >= 0; i-- {
		_, _, _ = procKeybdEvent.Call(uintptr(parsed[i]), 0, keyeventfKeyUp, 0)
	}
	return nil
}

func (platformService) ScrollWindow(handle string, delta int) (Window, error) {
	hwnd, win, err := resolveAllowedWindow(handle)
	if err != nil {
		return Window{}, err
	}
	if delta == 0 {
		delta = -120
	}
	_, _, _ = procSetForegroundWin.Call(uintptr(hwnd))
	_, _, _ = procMouseEvent.Call(mouseeventfWheel, 0, 0, wheelDeltaParam(delta), 0)
	return win, nil
}

func wheelDeltaParam(delta int) uintptr {
	return uintptr(uint32(saturatingInt32(delta))) // #nosec G115 -- delta is clamped to int32 range before conversion.
}

func saturatingInt32(n int) int32 {
	const maxInt32 = int(^uint32(0) >> 1)
	const minInt32 = -maxInt32 - 1
	if n > maxInt32 {
		return 1<<31 - 1
	}
	if n < minInt32 {
		return -1 << 31
	}
	return int32(int64(n))
}

func (platformService) Wait(durationMS int) error {
	if durationMS < 0 {
		return fmt.Errorf("wait duration must be non-negative")
	}
	time.Sleep(time.Duration(durationMS) * time.Millisecond)
	return nil
}

func resolveAllowedWindow(handle string) (windows.Handle, Window, error) {
	hwnd, err := parseWindowHandle(handle)
	if err != nil {
		return 0, Window{}, err
	}
	win, ok := windowInfo(hwnd, foregroundWindow())
	if !ok {
		return 0, Window{}, fmt.Errorf("window is not visible or has no title")
	}
	if err := CheckWindowAllowed(win); err != nil {
		return 0, Window{}, err
	}
	return hwnd, win, nil
}

func parseHotkey(keys string) ([]uint16, error) {
	parts := strings.Split(normalizeHotkey(keys), "+")
	if len(parts) == 0 {
		return nil, fmt.Errorf("keys required")
	}
	out := make([]uint16, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "ctrl":
			out = append(out, vkControl)
		case "alt":
			out = append(out, vkMenu)
		case "shift":
			out = append(out, vkShift)
		case "win":
			out = append(out, vkLWin)
		case "enter":
			out = append(out, 0x0D)
		case "tab":
			out = append(out, 0x09)
		case "esc", "escape":
			out = append(out, 0x1B)
		case "backspace":
			out = append(out, 0x08)
		case "delete":
			out = append(out, 0x2E)
		case "up":
			out = append(out, 0x26)
		case "down":
			out = append(out, 0x28)
		case "left":
			out = append(out, 0x25)
		case "right":
			out = append(out, 0x27)
		default:
			if len(part) == 1 {
				ch := part[0]
				if ch >= 'a' && ch <= 'z' {
					out = append(out, uint16(ch-'a'+'A'))
					continue
				}
				if ch >= '0' && ch <= '9' {
					out = append(out, uint16(ch))
					continue
				}
			}
			return nil, fmt.Errorf("unsupported hotkey part: %s", part)
		}
	}
	return out, nil
}

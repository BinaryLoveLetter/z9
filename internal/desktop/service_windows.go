//go:build windows

package desktop

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type platformService struct{}

var (
	user32                 = windows.NewLazySystemDLL("user32.dll")
	gdi32                  = windows.NewLazySystemDLL("gdi32.dll")
	procIsWindowVisible    = user32.NewProc("IsWindowVisible")
	procGetWindowTextW     = user32.NewProc("GetWindowTextW")
	procGetWindowTextLenW  = user32.NewProc("GetWindowTextLengthW")
	procGetWindowRect      = user32.NewProc("GetWindowRect")
	procGetForegroundWin   = user32.NewProc("GetForegroundWindow")
	procGetDesktopWindow   = user32.NewProc("GetDesktopWindow")
	procGetDC              = user32.NewProc("GetDC")
	procReleaseDC          = user32.NewProc("ReleaseDC")
	procGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procGetDIBits          = gdi32.NewProc("GetDIBits")
)

const (
	processQueryLimitedInformation = 0x1000
	smXVirtualScreen               = 76
	smYVirtualScreen               = 77
	smCXVirtualScreen              = 78
	smCYVirtualScreen              = 79
	srccopy                        = 0x00CC0020
	dibRGBColors                   = 0
	biRGB                          = 0
)

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [3]uint32
}

func newPlatformService() Service {
	return platformService{}
}

func (platformService) Capabilities() Capabilities {
	return Capabilities{
		Available:        true,
		Platform:         runtime.GOOS,
		ReadOnly:         false,
		CanListWindows:   true,
		CanActiveWindow:  true,
		CanScreenshot:    true,
		CanAnalyze:       true,
		CanInputActions:  true,
		RequiresApproval: true,
		Actions:          []string{"list_windows", "active_window", "screenshot", "screenshot_analyze", "focus_window", "click", "type_text", "hotkey", "scroll", "wait"},
		DeniedProcesses:  DeniedProcessNames(),
		Status:           "desktop observation and low-risk input actions are available; input actions require approval",
	}
}

func (platformService) ListWindows() ([]Window, error) {
	wins, err := visibleWindows()
	if err != nil {
		return nil, err
	}
	sort.SliceStable(wins, func(i, j int) bool {
		if wins[i].Active != wins[j].Active {
			return wins[i].Active
		}
		return strings.ToLower(wins[i].Title) < strings.ToLower(wins[j].Title)
	})
	return wins, nil
}

func (platformService) ActiveWindow() (Window, error) {
	hwnd := foregroundWindow()
	if hwnd == 0 {
		return Window{}, fmt.Errorf("no active window")
	}
	win, ok := windowInfo(hwnd, hwnd)
	if !ok {
		return Window{}, fmt.Errorf("active window is unavailable")
	}
	return win, nil
}

func (s platformService) CaptureWindow(handle string) (Screenshot, error) {
	hwnd, err := parseWindowHandle(handle)
	if err != nil {
		return Screenshot{}, err
	}
	active := foregroundWindow()
	win, ok := windowInfo(hwnd, active)
	if !ok {
		return Screenshot{}, fmt.Errorf("window is not visible or has no title")
	}
	if err := CheckWindowAllowed(win); err != nil {
		return Screenshot{}, err
	}
	pngData, width, height, err := captureRect(win.Rect)
	if err != nil {
		return Screenshot{}, err
	}
	return Screenshot{
		PNG:       pngData,
		MimeType:  "image/png",
		Width:     width,
		Height:    height,
		Source:    "desktop.window",
		Window:    &win,
		CreatedAt: time.Now(),
	}, nil
}

func (platformService) CaptureScreen() (Screenshot, error) {
	wins, err := visibleWindows()
	if err != nil {
		return Screenshot{}, err
	}
	if err := CheckScreenCaptureAllowed(wins); err != nil {
		return Screenshot{}, fmt.Errorf("fullscreen capture blocked by sensitive window policy: %w", err)
	}
	rect := Rect{
		Left:   systemMetric(smXVirtualScreen),
		Top:    systemMetric(smYVirtualScreen),
		Right:  systemMetric(smXVirtualScreen) + systemMetric(smCXVirtualScreen),
		Bottom: systemMetric(smYVirtualScreen) + systemMetric(smCYVirtualScreen),
	}
	pngData, width, height, err := captureRect(rect)
	if err != nil {
		return Screenshot{}, err
	}
	return Screenshot{
		PNG:       pngData,
		MimeType:  "image/png",
		Width:     width,
		Height:    height,
		Source:    "desktop.screen",
		CreatedAt: time.Now(),
	}, nil
}

func visibleWindows() ([]Window, error) {
	active := foregroundWindow()
	var wins []Window
	err := windows.EnumWindows(windows.NewCallback(func(hwnd windows.Handle, param uintptr) uintptr {
		win, ok := windowInfo(hwnd, active)
		if ok {
			wins = append(wins, win)
		}
		return 1
	}), nil)
	if err != nil {
		return nil, err
	}
	return wins, nil
}

func windowInfo(hwnd windows.Handle, active windows.Handle) (Window, bool) {
	if hwnd == 0 || !isWindowVisible(hwnd) {
		return Window{}, false
	}
	title := windowText(hwnd)
	if strings.TrimSpace(title) == "" {
		return Window{}, false
	}
	rect, ok := windowRect(hwnd)
	if !ok || rect.Width() <= 0 || rect.Height() <= 0 {
		return Window{}, false
	}
	var pid uint32
	_, _ = windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
	exe := processPath(pid)
	return Window{
		Handle:      formatWindowHandle(hwnd),
		Title:       title,
		ProcessID:   pid,
		ProcessName: filepath.Base(exe),
		Executable:  exe,
		Rect:        rect,
		Active:      hwnd == active,
		Visible:     true,
	}, true
}

func foregroundWindow() windows.Handle {
	ret, _, _ := procGetForegroundWin.Call()
	return windows.Handle(ret)
}

func isWindowVisible(hwnd windows.Handle) bool {
	ret, _, _ := procIsWindowVisible.Call(uintptr(hwnd))
	return ret != 0
}

func windowText(hwnd windows.Handle) string {
	length, _, _ := procGetWindowTextLenW.Call(uintptr(hwnd))
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	ret, _, _ := procGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))) // #nosec G103 -- Windows API requires a UTF-16 buffer pointer.
	if ret == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:ret])
}

func windowRect(hwnd windows.Handle) (Rect, bool) {
	var r winRect
	ret, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r))) // #nosec G103 -- Windows API writes RECT through this pointer.
	if ret == 0 {
		return Rect{}, false
	}
	return Rect{Left: int(r.Left), Top: int(r.Top), Right: int(r.Right), Bottom: int(r.Bottom)}, true
}

func processPath(pid uint32) string {
	if pid == 0 {
		return ""
	}
	handle, err := windows.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	buf := make([]uint16, windows.MAX_PATH)
	size := uint32Saturating(len(buf))
	if err := windows.QueryFullProcessImageName(handle, 0, &buf[0], &size); err != nil || size == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

func captureRect(rect Rect) ([]byte, int, int, error) {
	width, height := rect.Width(), rect.Height()
	if width <= 0 || height <= 0 {
		return nil, 0, 0, fmt.Errorf("invalid capture size: %dx%d", width, height)
	}
	desktop, _, _ := procGetDesktopWindow.Call()
	screenDC, _, _ := procGetDC.Call(desktop)
	if screenDC == 0 {
		return nil, 0, 0, fmt.Errorf("GetDC failed")
	}
	defer func() { _, _, _ = procReleaseDC.Call(desktop, screenDC) }()

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return nil, 0, 0, fmt.Errorf("CreateCompatibleDC failed")
	}
	defer func() { _, _, _ = procDeleteDC.Call(memDC) }()

	bitmap, _, _ := procCreateCompatBitmap.Call(screenDC, uintptr(width), uintptr(height))
	if bitmap == 0 {
		return nil, 0, 0, fmt.Errorf("CreateCompatibleBitmap failed")
	}
	defer func() { _, _, _ = procDeleteObject.Call(bitmap) }()

	old, _, _ := procSelectObject.Call(memDC, bitmap)
	defer func() { _, _, _ = procSelectObject.Call(memDC, old) }()

	ret, _, _ := procBitBlt.Call(memDC, 0, 0, uintptr(width), uintptr(height), screenDC, uintptr(rect.Left), uintptr(rect.Top), srccopy)
	if ret == 0 {
		return nil, 0, 0, fmt.Errorf("BitBlt failed")
	}

	pixels := make([]byte, width*height*4)
	info := bitmapInfo{}
	info.Header.Size = uint32(unsafe.Sizeof(info.Header))
	info.Header.Width = int32Saturating(width)
	info.Header.Height = -int32Saturating(height)
	info.Header.Planes = 1
	info.Header.BitCount = 32
	info.Header.Compression = biRGB
	ret, _, _ = procGetDIBits.Call(memDC, bitmap, 0, uintptr(height), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&info)), dibRGBColors) // #nosec G103 -- Windows API fills pixel and bitmap info buffers through pointers.
	if ret == 0 {
		return nil, 0, 0, fmt.Errorf("GetDIBits failed")
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < width*height; i++ {
		b := pixels[i*4]
		g := pixels[i*4+1]
		r := pixels[i*4+2]
		a := pixels[i*4+3]
		if a == 0 {
			a = 255
		}
		img.Pix[i*4] = r
		img.Pix[i*4+1] = g
		img.Pix[i*4+2] = b
		img.Pix[i*4+3] = a
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, 0, 0, err
	}
	return out.Bytes(), width, height, nil
}

func systemMetric(index int) int {
	ret, _, _ := procGetSystemMetrics.Call(uintptr(index))
	return int(ret)
}

func parseWindowHandle(value string) (windows.Handle, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == "active" {
		hwnd := foregroundWindow()
		if hwnd == 0 {
			return 0, fmt.Errorf("no active window")
		}
		return hwnd, nil
	}
	value = strings.TrimPrefix(strings.ToLower(value), "0x")
	n, err := strconv.ParseUint(value, 16, 64)
	if err != nil {
		n, err = strconv.ParseUint(value, 10, 64)
	}
	if err != nil || n == 0 {
		return 0, fmt.Errorf("invalid window handle: %s", value)
	}
	return windows.Handle(n), nil
}

func formatWindowHandle(hwnd windows.Handle) string {
	return fmt.Sprintf("0x%X", uintptr(hwnd))
}

func uint32Saturating(n int) uint32 {
	if n <= 0 {
		return 0
	}
	const maxUint32 = int64(^uint32(0))
	if int64(n) > maxUint32 {
		return ^uint32(0)
	}
	return uint32(n)
}

func int32Saturating(n int) int32 {
	const maxInt32 = int64(1<<31 - 1)
	if int64(n) > maxInt32 {
		return 1<<31 - 1
	}
	return int32(int64(n)) // #nosec G115 -- n is clamped to int32 range above.
}

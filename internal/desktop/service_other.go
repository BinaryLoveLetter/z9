//go:build !windows

package desktop

import (
	"fmt"
	"runtime"
)

type platformService struct{}

func newPlatformService() Service {
	return platformService{}
}

func (platformService) Capabilities() Capabilities {
	return Capabilities{
		Available:       false,
		Platform:        runtime.GOOS,
		DeniedProcesses: DeniedProcessNames(),
		Status:          "desktop automation is only implemented on Windows in this phase",
	}
}

func (platformService) ListWindows() ([]Window, error) {
	return nil, fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) ActiveWindow() (Window, error) {
	return Window{}, fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) CaptureWindow(handle string) (Screenshot, error) {
	return Screenshot{}, fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) CaptureScreen() (Screenshot, error) {
	return Screenshot{}, fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) FocusWindow(handle string) (Window, error) {
	return Window{}, fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) ClickWindow(handle string, x, y int) (Window, error) {
	return Window{}, fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) TypeText(text string) error {
	return fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) Hotkey(keys string) error {
	return fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) ScrollWindow(handle string, delta int) (Window, error) {
	return Window{}, fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

func (platformService) Wait(durationMS int) error {
	return fmt.Errorf("desktop automation is not available on %s", runtime.GOOS)
}

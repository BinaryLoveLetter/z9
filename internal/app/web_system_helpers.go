package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

var defaultStartEditorCommand = func(name string, args ...string) error {
	return exec.Command(name, args...).Start() // #nosec G204 -- editor command is explicit local UI configuration.
}

func (s *webServer) webWorkingDir() string {
	if s != nil && s.app != nil && s.app.CommandServices != nil && strings.TrimSpace(s.app.CommandServices.WorkingDir) != "" {
		return s.app.CommandServices.WorkingDir
	}
	if s != nil && s.cfg != nil && strings.TrimSpace(s.cfg.WorkingDir) != "" {
		return s.cfg.WorkingDir
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}

// nativeFolderPicker opens a native OS folder selection dialog and returns the path.
func nativeFolderPicker() (string, error) {
	if isWindowsShell() {
		script := `Add-Type -AssemblyName System.Windows.Forms
$f = New-Object System.Windows.Forms.FolderBrowserDialog
$f.Description = '选择项目文件夹'
$f.ShowNewFolderButton = $true
if ($f.ShowDialog() -eq 'OK') { $f.SelectedPath }`
		cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", script) // #nosec G204 -- fixed PowerShell executable and static folder-picker script.
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("folder picker failed: %w", err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	cmd := exec.Command("zenity", "--file-selection", "--directory", "--title=选择项目文件夹") // #nosec G204 -- fixed zenity executable and static folder-picker args.
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("folder picker failed (install zenity): %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func runShellCmd(dir, cmd string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	c := exec.CommandContext(ctx, "bash", "-c", cmd) // #nosec G204 -- explicit local shell helper for configured system commands.
	if isWindowsShell() {
		c = exec.CommandContext(ctx, "powershell.exe", "-Command", cmd) // #nosec G204 -- explicit local shell helper for configured system commands.
	}
	c.Dir = dir
	out, err := c.CombinedOutput()
	if len(out) > 5000 {
		out = out[:5000]
	}
	if err != nil {
		return string(out), err
	}
	return string(out), nil
}

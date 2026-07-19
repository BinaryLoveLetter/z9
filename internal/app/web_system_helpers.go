package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/vault"
)

var defaultStartEditorCommand = func(name string, args ...string) error {
	return exec.Command(name, args...).Start() // #nosec G204 -- editor command is explicit local UI configuration.
}

const (
	webShellCommandTimeout     = 30 * time.Second
	webShellCommandWaitDelay   = 2 * time.Second
	webShellCommandOutputLimit = 5000
)

func (s *webServer) webWorkingDir() string {
	if s != nil && s.app != nil && s.app.CommandServices != nil && strings.TrimSpace(s.app.CommandServices.WorkingDir) != "" {
		return s.app.CommandServices.WorkingDir
	}
	if cfg := s.effectiveConfig(); cfg != nil && strings.TrimSpace(cfg.WorkingDir) != "" {
		return cfg.WorkingDir
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}

// nativeFolderPicker opens a native OS folder selection dialog and returns the path.
var nativeFolderPicker = func() (string, error) {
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
	ctx, cancel := context.WithTimeout(context.Background(), webShellCommandTimeout)
	defer cancel()

	c, err := newWebShellCommand(ctx, dir, cmd)
	if err != nil {
		return "", err
	}
	out, err := c.CombinedOutput()
	safeOutput := truncateWebShellOutput(vault.ScrubSecrets(string(out)))
	if ctx.Err() == context.DeadlineExceeded {
		return safeOutput, fmt.Errorf("shell command timed out after %s", webShellCommandTimeout)
	}
	if err != nil {
		return safeOutput, err
	}
	return safeOutput, nil
}

func newWebShellCommand(ctx context.Context, dir, command string) (*exec.Cmd, error) {
	resolvedDir, err := resolveWebShellWorkingDir(dir)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	if isWindowsShell() {
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command) // #nosec G204 -- configured Web shell action is permission-gated and passed to a fixed local shell.
	} else {
		cmd = exec.CommandContext(ctx, "bash", "--noprofile", "--norc", "-c", command) // #nosec G204 -- configured Web shell action is permission-gated and passed to a fixed local shell.
	}
	cmd.Dir = resolvedDir
	cmd.Env = webNonInteractiveCommandEnv(os.Environ())
	cmd.WaitDelay = webShellCommandWaitDelay
	return cmd, nil
}

func resolveWebShellWorkingDir(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("web shell working directory unavailable: empty working directory")
	}
	resolvedDir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("web shell working directory unavailable: %w", err)
	}
	info, err := os.Stat(resolvedDir)
	if err != nil {
		return "", fmt.Errorf("web shell working directory unavailable: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("web shell working directory unavailable: not a directory: %s", dir)
	}
	return resolvedDir, nil
}

func webNonInteractiveCommandEnv(base []string) []string {
	env := append([]string(nil), base...)
	for key, value := range map[string]string{
		"GIT_TERMINAL_PROMPT": "0",
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"PAGER":               "cat",
		"TERM":                "dumb",
		"NO_COLOR":            "1",
	} {
		env = upsertWebCommandEnv(env, key, value)
	}
	return env
}

func upsertWebCommandEnv(env []string, key, value string) []string {
	prefix := strings.ToUpper(key) + "="
	item := key + "=" + value
	for i, existing := range env {
		if strings.HasPrefix(strings.ToUpper(existing), prefix) {
			env[i] = item
			return env
		}
	}
	return append(env, item)
}

func truncateWebShellOutput(output string) string {
	if len(output) > webShellCommandOutputLimit {
		return output[:webShellCommandOutputLimit]
	}
	return output
}

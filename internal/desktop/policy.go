package desktop

import (
	"fmt"
	"path/filepath"
	"strings"
)

var deniedProcessNames = []string{
	"1password",
	"bitwarden",
	"keepass",
	"lastpass",
	"dashlane",
	"authy",
	"bank",
	"wallet",
	"wechat",
	"telegram",
	"signal",
	"whatsapp",
}

func DeniedProcessNames() []string {
	return append([]string(nil), deniedProcessNames...)
}

func CheckWindowAllowed(win Window) error {
	targets := []string{
		strings.ToLower(strings.TrimSpace(win.ProcessName)),
		strings.ToLower(strings.TrimSpace(filepath.Base(win.Executable))),
		strings.ToLower(strings.TrimSpace(win.Title)),
	}
	for _, target := range targets {
		if target == "" {
			continue
		}
		for _, denied := range deniedProcessNames {
			if strings.Contains(target, denied) {
				return fmt.Errorf("desktop access denied for sensitive window/process: %s", denied)
			}
		}
	}
	return nil
}

func CheckScreenCaptureAllowed(wins []Window) error {
	for _, win := range wins {
		if err := CheckWindowAllowed(win); err != nil {
			return err
		}
	}
	return nil
}

func IsDangerousHotkey(keys string) bool {
	switch normalizeHotkey(keys) {
	case "alt+f4", "win+l", "win+r", "ctrl+alt+delete", "ctrl+shift+esc":
		return true
	default:
		return false
	}
}

func normalizeHotkey(keys string) string {
	keys = strings.ToLower(strings.TrimSpace(keys))
	keys = strings.ReplaceAll(keys, " ", "")
	keys = strings.ReplaceAll(keys, "windows", "win")
	keys = strings.ReplaceAll(keys, "cmd", "win")
	keys = strings.ReplaceAll(keys, "control", "ctrl")
	return keys
}

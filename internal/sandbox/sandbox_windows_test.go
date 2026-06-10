//go:build windows

package sandbox

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestPlatformSandbox_WrapWindowsRestrictedToken(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Level = LevelPlatform
	manager := NewManager(cfg)
	cmd := exec.CommandContext(context.Background(), "cmd", "/C", "go version")

	wrapped, err := manager.Prepare(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Prepare should create restricted token: %v", err)
	}
	defer manager.CleanupCommand(wrapped)

	if wrapped.SysProcAttr == nil || wrapped.SysProcAttr.Token == 0 {
		t.Fatal("windows platform sandbox should attach a restricted process token")
	}
	if !hasEnv(wrapped.Env, "Z9_SANDBOX_ENABLED=1") {
		t.Fatalf("expected sandbox env marker, got %#v", wrapped.Env)
	}
}

func TestPlatformSandbox_WindowsRestrictedTokenRunsCommand(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Level = LevelPlatform
	manager := NewManager(cfg)
	cmd := exec.CommandContext(context.Background(), "cmd", "/C", "echo alaric-sandbox")

	wrapped, err := manager.Prepare(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Prepare should create restricted token: %v", err)
	}
	defer manager.CleanupCommand(wrapped)

	output, err := wrapped.CombinedOutput()
	if err != nil {
		t.Fatalf("restricted command failed: %v\n%s", err, string(output))
	}
	if !strings.Contains(string(output), "alaric-sandbox") {
		t.Fatalf("unexpected restricted command output: %q", string(output))
	}
}

func hasEnv(env []string, want string) bool {
	for _, kv := range env {
		if strings.EqualFold(kv, want) {
			return true
		}
	}
	return false
}

package sandbox

import (
	"context"
	"os/exec"
	"testing"
)

func TestManagerPrepare_UnwrapsShellCommandForAllowedCommand(t *testing.T) {
	manager := NewManager(DefaultConfig())
	cmd := exec.CommandContext(context.Background(), "cmd", "/C", "go test ./...")

	wrapped, err := manager.Prepare(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Prepare should allow wrapped go test: %v", err)
	}
	if wrapped != cmd {
		t.Fatal("policy sandbox should not replace the command")
	}
}

func TestManagerPrepare_RejectsDeniedCommandInsideShell(t *testing.T) {
	manager := NewManager(DefaultConfig())
	cmd := exec.CommandContext(context.Background(), "cmd", "/C", "sudo reboot")

	if _, err := manager.Prepare(context.Background(), cmd); err == nil {
		t.Fatal("Prepare should reject denied command inside shell wrapper")
	}
}

func TestManagerPrepare_RejectsDangerousPatternInsideShell(t *testing.T) {
	manager := NewManager(DefaultConfig())
	cmd := exec.CommandContext(context.Background(), "sh", "-c", "dd if=/dev/zero of=/tmp/disk.img")

	if _, err := manager.Prepare(context.Background(), cmd); err == nil {
		t.Fatal("Prepare should reject dangerous dd pattern inside shell wrapper")
	}
}

func TestManagerPrepare_DisabledSandboxAllowsUnknownCommand(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Enabled = false
	manager := NewManager(cfg)
	cmd := exec.CommandContext(context.Background(), "cmd", "/C", "not-in-allowlist")

	if _, err := manager.Prepare(context.Background(), cmd); err != nil {
		t.Fatalf("disabled sandbox should allow commands: %v", err)
	}
}

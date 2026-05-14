package sandbox

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestManagerPrepare_UnwrapsShellCommandForAllowedCommand(t *testing.T) {
	manager := NewManager(DefaultConfig())
	cmd := exec.CommandContext(context.Background(), "cmd", "/C", "go test ./...")

	wrapped, err := manager.Prepare(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Prepare should allow wrapped go test: %v", err)
	}
	defer manager.CleanupCommand(wrapped)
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

func TestDefaultConfig_UsesPlatformSandboxOnWindows(t *testing.T) {
	cfg := DefaultConfig()
	want := LevelPolicy
	if runtime.GOOS == "windows" {
		want = LevelPlatform
	}
	if cfg.Level != want {
		t.Fatalf("default sandbox level = %s, want %s", cfg.Level, want)
	}
}

func TestManagerStatus_Disabled(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Enabled = false
	manager := NewManager(cfg)

	status := manager.Status()
	if status.Enabled || status.Level != "none" || status.Driver != "none" {
		t.Fatalf("unexpected disabled status: %#v", status)
	}
}

func TestPlatformSandbox_BubblewrapArgs(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ReadablePaths = []string{"/repo", "relative"}
	cfg.WritablePaths = []string{"/repo/out"}
	cfg.DeniedPaths = []string{"/repo/.git"}
	cfg.NetworkAllowed = false
	s := NewPlatformSandbox(cfg)
	cmd := exec.CommandContext(context.Background(), "/bin/sh", "-c", "echo ok")

	args := s.buildBubblewrapArgs(cmd)
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--unshare-all",
		"--die-with-parent",
		"--tmpfs /tmp",
		"--ro-bind-try /repo /repo",
		"--bind-try /repo/out /repo/out",
		"--tmpfs /repo/.git",
		"--unshare-net",
		"-- /bin/sh -c echo ok",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("bubblewrap args missing %q in %#v", want, args)
		}
	}
	if strings.Contains(joined, "relative") {
		t.Fatalf("relative paths should be ignored in bubblewrap args: %#v", args)
	}
}

func TestPlatformSandbox_SeatbeltProfileEscapesPaths(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ReadablePaths = []string{`/tmp/read "quoted"`}
	cfg.WritablePaths = []string{"/tmp/write"}
	cfg.DeniedPaths = []string{"/tmp/write/.git"}
	s := NewPlatformSandbox(cfg)

	profile := s.buildSeatbeltProfile()
	for _, want := range []string{
		`(allow process-exec)`,
		`(allow file-read* (subpath "/tmp/read \"quoted\""))`,
		`(allow file-write* (subpath "/tmp/write"))`,
		`(deny file-read* file-write* (subpath "/tmp/write/.git"))`,
	} {
		if !strings.Contains(profile, want) {
			t.Fatalf("seatbelt profile missing %q in:\n%s", want, profile)
		}
	}
}

func TestPlatformSandbox_WrapWindowsRestrictedToken(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows-only restricted token check")
	}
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
	if runtime.GOOS != "windows" {
		t.Skip("windows-only restricted token execution check")
	}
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

func TestConfigFromProfile(t *testing.T) {
	p := types.EnvironmentProfile{
		Name:            "test",
		WorkingDir:      "/workspace",
		SandboxLevel:    types.SandboxLevelPlatform,
		NetworkAllowed:  false,
		ReadablePaths:   []string{"/workspace"},
		WritablePaths:   []string{"/workspace/out"},
		DeniedPaths:     []string{"/etc"},
		AllowedCommands: []string{"go", "npm"},
		DeniedCommands:  []string{"sudo"},
		MaxFileSize:     10 * 1024 * 1024,
		Timeout:         20000,
	}

	cfg := ConfigFromProfile(p)

	if !cfg.Enabled {
		t.Fatal("expected enabled for platform level")
	}
	if cfg.Level != LevelPlatform {
		t.Fatalf("expected LevelPlatform, got %d", cfg.Level)
	}
	if cfg.NetworkAllowed {
		t.Fatal("expected network_allowed=false")
	}
	if len(cfg.ReadablePaths) != 1 || cfg.ReadablePaths[0] != "/workspace" {
		t.Fatalf("readable paths mismatch: %v", cfg.ReadablePaths)
	}
	if len(cfg.AllowedCommands) != 2 {
		t.Fatalf("expected 2 allowed commands, got %d", len(cfg.AllowedCommands))
	}
	if cfg.MaxFileSize != 10*1024*1024 {
		t.Fatalf("max_file_size mismatch: %d", cfg.MaxFileSize)
	}
	if cfg.Timeout != 20*time.Second {
		t.Fatalf("timeout mismatch: %v", cfg.Timeout)
	}
}

func TestConfigFromProfile_NoneLevel(t *testing.T) {
	p := types.EnvironmentProfile{
		Name:         "no-sandbox",
		WorkingDir:   ".",
		SandboxLevel: types.SandboxLevelNone,
	}
	cfg := ConfigFromProfile(p)
	if cfg.Enabled {
		t.Fatal("expected disabled for none level")
	}
	if cfg.Level != LevelNone {
		t.Fatalf("expected LevelNone, got %d", cfg.Level)
	}
}

func TestDefaultEnvironmentProfile(t *testing.T) {
	p := DefaultEnvironmentProfile("/tmp")
	if p.Name != "默认环境" {
		t.Fatalf("name mismatch: %s", p.Name)
	}
	if p.WorkingDir != "/tmp" {
		t.Fatalf("working_dir mismatch: %s", p.WorkingDir)
	}
	if !p.NetworkAllowed {
		t.Fatal("expected network_allowed=true")
	}
	if !p.IsActive {
		t.Fatal("expected is_active=true")
	}
	if len(p.PackageManagers) == 0 {
		t.Fatal("expected package managers")
	}
}

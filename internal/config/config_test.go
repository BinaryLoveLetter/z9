package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadProjectHooksFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".z9.toml")
	content := `
[[hooks]]
event_name = "PreToolUse"
command = "echo {\"outcome\":\"allow\"}"
timeout = "1500ms"
matcher = "read"

[hooks.env]
Z9_TEST_HOOK = "1"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	hooks, err := LoadProjectHooks(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectHooks failed: %v", err)
	}
	if len(hooks) != 1 {
		t.Fatalf("hooks = %d, want 1", len(hooks))
	}
	hook := hooks[0]
	if hook.EventName != "PreToolUse" {
		t.Fatalf("EventName = %q", hook.EventName)
	}
	if hook.Command != `echo {"outcome":"allow"}` {
		t.Fatalf("Command = %q", hook.Command)
	}
	if hook.Timeout != "1500ms" {
		t.Fatalf("Timeout = %q", hook.Timeout)
	}
	if hook.Matcher != "read" {
		t.Fatalf("Matcher = %q", hook.Matcher)
	}
	if hook.Env["Z9_TEST_HOOK"] != "1" {
		t.Fatalf("Env = %#v", hook.Env)
	}
	if hook.SourcePath != path {
		t.Fatalf("SourcePath = %q, want %q", hook.SourcePath, path)
	}
}

func TestLoadProjectHooksMissingFile(t *testing.T) {
	if _, err := LoadProjectHooks(t.TempDir()); err == nil {
		t.Fatal("expected missing .z9.toml error")
	}
}

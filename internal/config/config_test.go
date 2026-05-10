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

func TestLoadProjectHookConfigFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".z9.toml")
	content := `
[hook_settings]
profiles = ["default", "ci"]
include = ["hooks.shared.json"]

[[hook_disabled]]
id = "legacy-check"

[[hooks]]
id = "root"
event_name = "PreToolUse"
command = "echo {\"outcome\":\"allow\"}"
profile = "default"
enabled = true
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	hooks, settings, disabled, err := LoadProjectHookConfig(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectHookConfig failed: %v", err)
	}
	if len(hooks) != 1 {
		t.Fatalf("hooks = %d, want 1", len(hooks))
	}
	if hooks[0].ID != "root" || hooks[0].Profile != "default" {
		t.Fatalf("hook = %#v", hooks[0])
	}
	if len(settings.Profiles) != 2 || settings.Profiles[0] != "default" || settings.Profiles[1] != "ci" {
		t.Fatalf("settings = %#v", settings)
	}
	if len(settings.Include) != 1 || filepath.Clean(settings.Include[0]) != filepath.Clean(filepath.Join(workingDir, "hooks.shared.json")) {
		t.Fatalf("include = %#v", settings.Include)
	}
	if len(disabled) != 1 || disabled[0].ID != "legacy-check" {
		t.Fatalf("disabled = %#v", disabled)
	}
}

func TestLoadProjectHooksMissingFile(t *testing.T) {
	if _, err := LoadProjectHooks(t.TempDir()); err == nil {
		t.Fatal("expected missing .z9.toml error")
	}
}

func TestLoadProjectSkillRootsFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	path := filepath.Join(workingDir, ".z9.toml")
	content := `
[skills]
roots = ["team/skills", "./shared/skills", "team/skills"]
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	roots, err := LoadProjectSkillRoots(workingDir)
	if err != nil {
		t.Fatalf("LoadProjectSkillRoots failed: %v", err)
	}
	want := []string{
		filepath.Join(workingDir, "team", "skills"),
		filepath.Join(workingDir, "shared", "skills"),
	}
	if len(roots) != len(want) {
		t.Fatalf("roots = %#v, want %#v", roots, want)
	}
	for i := range want {
		if roots[i] != want[i] {
			t.Fatalf("roots[%d] = %q, want %q", i, roots[i], want[i])
		}
	}
}

func TestLoadProjectSkillRootsMissingFile(t *testing.T) {
	if _, err := LoadProjectSkillRoots(t.TempDir()); err == nil {
		t.Fatal("expected missing .z9.toml error")
	}
}

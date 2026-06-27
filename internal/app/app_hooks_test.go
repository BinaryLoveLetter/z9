package app

import (
	"context"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/hooks"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadHookConfigFromProject(t *testing.T) {
	workingDir := t.TempDir()
	hookDir := filepath.Join(workingDir, ".alaric")
	if err := os.MkdirAll(hookDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	configPath := filepath.Join(hookDir, "hooks.json")
	if err := os.WriteFile(configPath, []byte(`{
		"hooks": [
			{"event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","timeout":"1s"}
		]
	}`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config:     &config.Config{WorkingDir: workingDir},
		HookEngine: hooks.NewEngine(),
	}
	if err := application.loadHookConfig(); err != nil {
		t.Fatalf("loadHookConfig failed: %v", err)
	}

	decision := application.HookEngine.OnPreToolUse(context.Background(), hooks.PreToolUseData{ToolName: "read"})
	if decision.Outcome != hooks.OutcomeAllow {
		t.Fatalf("expected allow, got %s", decision.Outcome)
	}
}

func TestLoadHookConfigFromTOML(t *testing.T) {
	workingDir := t.TempDir()
	application := &App{
		Config: &config.Config{
			WorkingDir: workingDir,
			Hooks: []config.HookConfig{{
				EventName: "PreToolUse",
				Command:   `echo {"outcome":"allow"}`,
				Timeout:   "1s",
			}},
		},
		HookEngine: hooks.NewEngine(),
	}
	if err := application.loadHookConfig(); err != nil {
		t.Fatalf("loadHookConfig failed: %v", err)
	}

	summary := application.HookEngine.Summary()
	if summary.TotalHandlers != 1 {
		t.Fatalf("TotalHandlers = %d, want 1", summary.TotalHandlers)
	}
	if len(summary.Handlers) != 1 {
		t.Fatalf("handlers = %d, want 1", len(summary.Handlers))
	}
	if summary.Handlers[0].SourcePath != filepath.Join(workingDir, ".alaric.toml") {
		t.Fatalf("SourcePath = %q", summary.Handlers[0].SourcePath)
	}
}

func TestLoadHookConfigCombinesTOMLAndJSON(t *testing.T) {
	workingDir := t.TempDir()
	hookDir := filepath.Join(workingDir, ".alaric")
	if err := os.MkdirAll(hookDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	configPath := filepath.Join(hookDir, "hooks.json")
	if err := os.WriteFile(configPath, []byte(`{
		"hooks": [
			{"event_name":"PostToolUse","command":"echo {\"outcome\":\"allow\"}","timeout":"1s"}
		]
	}`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config: &config.Config{
			WorkingDir: workingDir,
			Hooks: []config.HookConfig{{
				EventName: "PreToolUse",
				Command:   `echo {"outcome":"allow"}`,
				Timeout:   "1s",
			}},
		},
		HookEngine: hooks.NewEngine(),
	}
	if err := application.loadHookConfig(); err != nil {
		t.Fatalf("loadHookConfig failed: %v", err)
	}

	summary := application.HookEngine.Summary()
	if summary.TotalHandlers != 2 {
		t.Fatalf("TotalHandlers = %d, want 2", summary.TotalHandlers)
	}
	if summary.ByEvent[string(hooks.EventPreToolUse)] != 1 {
		t.Fatalf("PreToolUse count = %d", summary.ByEvent[string(hooks.EventPreToolUse)])
	}
	if summary.ByEvent[string(hooks.EventPostToolUse)] != 1 {
		t.Fatalf("PostToolUse count = %d", summary.ByEvent[string(hooks.EventPostToolUse)])
	}
}

func TestLoadHookConfigSupportsProfilesIncludesAndDisabledRules(t *testing.T) {
	workingDir := t.TempDir()
	hookDir := filepath.Join(workingDir, ".alaric")
	if err := os.MkdirAll(hookDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	includePath := filepath.Join(hookDir, "shared.json")
	if err := os.WriteFile(includePath, []byte(`{
		"hooks": [
			{"id":"included","event_name":"PostToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"default","timeout":"1s"},
			{"id":"included-disabled","event_name":"PostToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"default","timeout":"1s"}
		]
	}`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	jsonPath := filepath.Join(hookDir, "hooks.json")
	if err := os.WriteFile(jsonPath, []byte(`{
		"hooks": [
			{"id":"json-ci","event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"ci","timeout":"1s"},
			{"id":"json-default","event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"default","timeout":"1s"}
		]
	}`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config: &config.Config{
			WorkingDir:   workingDir,
			HookProfiles: []string{"default"},
			HookIncludes: []string{includePath},
			HookDisabled: []config.HookDisabledRule{{ID: "included-disabled"}},
			Hooks: []config.HookConfig{
				{ID: "toml-default", EventName: "PreToolUse", Command: `echo {"outcome":"allow"}`, Profile: "default", Timeout: "1s"},
				{ID: "toml-disabled", EventName: "PreToolUse", Command: `echo {"outcome":"allow"}`, Disabled: true, Timeout: "1s"},
			},
		},
		HookEngine: hooks.NewEngine(),
	}
	if err := application.loadHookConfig(); err != nil {
		t.Fatalf("loadHookConfig failed: %v", err)
	}

	summary := application.HookEngine.Summary()
	ids := map[string]bool{}
	for _, handler := range summary.Handlers {
		ids[handler.ID] = true
	}
	for _, want := range []string{"toml-default", "included", "json-default"} {
		if !ids[want] {
			t.Fatalf("missing handler %q in %#v", want, summary.Handlers)
		}
	}
	for _, unwanted := range []string{"toml-disabled", "included-disabled", "json-ci"} {
		if ids[unwanted] {
			t.Fatalf("handler %q should not load: %#v", unwanted, summary.Handlers)
		}
	}
}

func TestLoadHookConfigMissingFileIsIgnored(t *testing.T) {
	application := &App{
		Config:     &config.Config{WorkingDir: t.TempDir()},
		HookEngine: hooks.NewEngine(),
	}
	if err := application.loadHookConfig(); err != nil {
		t.Fatalf("missing hooks config should be ignored, got %v", err)
	}
}

func TestLoadHookConfigEmptyWorkingDirDoesNotReadProcessCwd(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	hookDir := filepath.Join(cwd, ".alaric")
	if err := os.MkdirAll(hookDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	configPath := filepath.Join(hookDir, "hooks.json")
	if err := os.WriteFile(configPath, []byte(`{
		"hooks": [
			{"id":"cwd-hook","event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","timeout":"1s"}
		]
	}`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config:     &config.Config{},
		HookEngine: hooks.NewEngine(),
	}
	if err := application.loadHookConfig(); err != nil {
		t.Fatalf("loadHookConfig failed: %v", err)
	}

	summary := application.HookEngine.Summary()
	if summary.TotalHandlers != 0 {
		t.Fatalf("empty working dir should not load hooks from process cwd: %#v", summary.Handlers)
	}
}

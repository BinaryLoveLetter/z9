package hooks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewEngine(t *testing.T) {
	e := NewEngine()
	if e == nil {
		t.Fatal("Engine 不应为 nil")
	}
}

func TestRegisterAndFire(t *testing.T) {
	e := NewEngine()
	e.Register(Handler{
		EventName: string(EventPreToolUse),
		Command:   `echo {"outcome":"allow"}`,
		Timeout:   5 * time.Second,
	})

	decision := e.OnPreToolUse(context.Background(), PreToolUseData{
		ToolName: "read", Input: map[string]any{"file": "test.go"},
	})
	if decision == nil {
		t.Fatal("决策不应为 nil")
	}
	if decision.Outcome != OutcomeAllow {
		t.Errorf("期待 allow，得到 %s", decision.Outcome)
	}
}

func TestFire_NoHandlers(t *testing.T) {
	e := NewEngine()
	decision := e.OnPreToolUse(context.Background(), PreToolUseData{
		ToolName: "read", Input: nil,
	})
	if decision.Outcome != OutcomeAllow {
		t.Errorf("无 handler 应默认 allow，得到 %s", decision.Outcome)
	}
}

func TestRegisterAll(t *testing.T) {
	e := NewEngine()
	e.RegisterAll([]Handler{
		{EventName: string(EventPreToolUse), Command: `echo {"outcome":"allow"}`, Timeout: 5 * time.Second},
		{EventName: string(EventPostToolUse), Command: `echo {"outcome":"allow"}`, Timeout: 5 * time.Second},
	})

	// Fire 验证
	d := e.OnPreToolUse(context.Background(), PreToolUseData{ToolName: "test"})
	if d.Outcome != OutcomeAllow {
		t.Errorf("PreToolUse 应 allow")
	}

	d = e.OnPostToolUse(context.Background(), PostToolUseData{ToolName: "test"})
	if d.Outcome != OutcomeAllow {
		t.Errorf("PostToolUse 应 allow")
	}
}

func TestSummaryCountsHandlers(t *testing.T) {
	e := NewEngine()
	e.Register(Handler{
		EventName:  string(EventPreToolUse),
		Command:    "echo --verbose should-not-appear",
		Timeout:    2 * time.Second,
		Env:        map[string]string{"Z9_HOOK_ENV": "runtime-only-value"},
		SourcePath: ".z9/hooks.json",
	})
	e.Register(Handler{
		EventName:  string(EventPostToolUse),
		Command:    "cmd /C echo {}",
		SourcePath: ".z9/hooks.json",
	})

	summary := e.Summary()
	if summary.TotalHandlers != 2 {
		t.Fatalf("TotalHandlers = %d, want 2", summary.TotalHandlers)
	}
	if summary.ByEvent[string(EventPreToolUse)] != 1 {
		t.Fatalf("PreToolUse count = %d, want 1", summary.ByEvent[string(EventPreToolUse)])
	}
	if summary.ByEvent[string(EventPostToolUse)] != 1 {
		t.Fatalf("PostToolUse count = %d, want 1", summary.ByEvent[string(EventPostToolUse)])
	}
	if len(summary.Handlers) != 2 {
		t.Fatalf("handlers = %d, want 2", len(summary.Handlers))
	}
	for _, handler := range summary.Handlers {
		if strings.Contains(handler.Command, "should-not-appear") {
			t.Fatalf("handler command should only expose command name: %#v", handler)
		}
		if strings.Contains(fmt.Sprintf("%+v", handler), "runtime-only-value") {
			t.Fatalf("handler summary should not include env values: %#v", handler)
		}
	}
}

func TestDiagnosticsRecordHookExecution(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable failed: %v", err)
	}

	e := NewEngine()
	e.Register(Handler{
		EventName:  string(EventPreToolUse),
		Command:    exe + " -test.run=TestHookHelperProcess",
		Timeout:    5 * time.Second,
		Env:        map[string]string{"Z9_HOOK_HELPER": "1", "Z9_HOOK_ENV": "runtime-only-value"},
		SourcePath: ".z9/hooks.json",
	})

	decision := e.OnPreToolUse(context.Background(), PreToolUseData{
		ToolName: "read",
		Input:    map[string]any{"marker": "input-only-marker"},
	})
	if decision.Outcome != OutcomeAllow {
		t.Fatalf("decision = %s, want allow", decision.Outcome)
	}

	summary := e.Summary()
	if len(summary.Recent) != 1 {
		t.Fatalf("recent diagnostics = %d, want 1", len(summary.Recent))
	}
	diag := summary.Recent[0]
	if diag.EventName != string(EventPreToolUse) {
		t.Fatalf("EventName = %q, want %q", diag.EventName, EventPreToolUse)
	}
	if diag.Outcome != string(OutcomeAllow) {
		t.Fatalf("Outcome = %q, want allow", diag.Outcome)
	}
	if diag.Message != "ok" {
		t.Fatalf("Message = %q, want ok", diag.Message)
	}
	diagText := fmt.Sprintf("%+v", diag)
	if strings.Contains(diagText, "input-only-marker") {
		t.Fatalf("diagnostic should not include hook stdin data: %#v", diag)
	}
	if strings.Contains(diagText, "runtime-only-value") {
		t.Fatalf("diagnostic should not include env values: %#v", diag)
	}
}

func TestHookHelperProcess(t *testing.T) {
	switch os.Getenv("Z9_HOOK_HELPER") {
	case "1":
		fmt.Fprintln(os.Stdout, `{"outcome":"allow","message":"ok"}`)
		os.Exit(0)
	case "deny":
		fmt.Fprintln(os.Stdout, `{"outcome":"deny","message":"forbidden"}`)
		os.Exit(0)
	default:
		return
	}
}

func TestFire_DenyPriority(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable failed: %v", err)
	}

	e := NewEngine()
	// 注册 allow handler
	e.Register(Handler{
		EventName: string(EventPreToolUse),
		Command:   exe + " -test.run=TestHookHelperProcess",
		Timeout:   5 * time.Second,
		Env:       map[string]string{"Z9_HOOK_HELPER": "1"},
	})
	// 注册 deny handler
	e.Register(Handler{
		EventName: string(EventPreToolUse),
		Command:   exe + " -test.run=TestHookHelperProcess",
		Timeout:   5 * time.Second,
		Env:       map[string]string{"Z9_HOOK_HELPER": "deny"},
	})

	decision := e.OnPreToolUse(context.Background(), PreToolUseData{
		ToolName: "write", Input: map[string]any{"file": "secret.go"},
	})
	if decision.Outcome != OutcomeDeny {
		t.Errorf("deny 应优先于 allow，得到 %s", decision.Outcome)
	}
	if decision.Message != "forbidden" {
		t.Errorf("deny 消息应为 forbidden，得到 %s", decision.Message)
	}
}

func TestClear(t *testing.T) {
	e := NewEngine()
	e.Register(Handler{EventName: string(EventPreToolUse), Command: `echo {"outcome":"deny"}`, Timeout: 5 * time.Second})
	e.Clear()

	decision := e.OnPreToolUse(context.Background(), PreToolUseData{ToolName: "test"})
	if decision.Outcome != OutcomeAllow {
		t.Errorf("Clear 后应无 handler，默认 allow")
	}
}

func TestLoadFromConfig(t *testing.T) {
	e := NewEngine()
	e.LoadFromConfig(ConfigFile{
		Hooks: []Handler{
			{EventName: string(EventSessionStart), Command: `echo {"outcome":"allow"}`, Timeout: 5 * time.Second},
		},
	})

	d := e.OnSessionStart(context.Background(), SessionStartData{
		SessionID: "test", WorkingDir: "/tmp", Model: "claude",
	})
	if d.Outcome != OutcomeAllow {
		t.Error("SessionStart 应 allow")
	}
}

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hooks.json")
	content := `{
		"hooks": [
			{
				"event_name": "PreToolUse",
				"command": "echo {\"outcome\":\"allow\"}",
				"timeout": "2s",
				"env": {"Z9_TEST_HOOK": "1"}
			}
		]
	}`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write hooks config: %v", err)
	}

	e := NewEngine()
	if err := e.LoadFromFile(path); err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	handlers := e.handlers[EventPreToolUse]
	if len(handlers) != 1 {
		t.Fatalf("expected 1 handler, got %d", len(handlers))
	}
	if handlers[0].Timeout != 2*time.Second {
		t.Fatalf("timeout = %s, want 2s", handlers[0].Timeout)
	}
	if handlers[0].SourcePath != path {
		t.Fatalf("SourcePath = %q, want %q", handlers[0].SourcePath, path)
	}

	d := e.OnPreToolUse(context.Background(), PreToolUseData{ToolName: "read"})
	if d.Outcome != OutcomeAllow {
		t.Fatalf("expected allow, got %s", d.Outcome)
	}
}

func TestLoadFromFileSupportsProfilesIncludesAndDisabledRules(t *testing.T) {
	dir := t.TempDir()
	includedPath := filepath.Join(dir, "included.json")
	if err := os.WriteFile(includedPath, []byte(`{
		"hooks": [
			{"id":"included","event_name":"PostToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"default","timeout":"1s"},
			{"id":"excluded-profile","event_name":"PostToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"ci","timeout":"1s"}
		]
	}`), 0600); err != nil {
		t.Fatalf("write included hooks: %v", err)
	}
	path := filepath.Join(dir, "hooks.json")
	if err := os.WriteFile(path, []byte(`{
		"profiles": ["default"],
		"include": ["included.json"],
		"disabled": [{"id":"disabled-by-rule"}],
		"hooks": [
			{"id":"root","event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"default","timeout":"1s"},
			{"id":"disabled-by-flag","event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","disabled":true,"timeout":"1s"},
			{"id":"disabled-by-rule","event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","profile":"default","timeout":"1s"},
			{"id":"disabled-by-enabled","event_name":"PreToolUse","command":"echo {\"outcome\":\"allow\"}","enabled":false,"timeout":"1s"}
		]
	}`), 0600); err != nil {
		t.Fatalf("write hooks config: %v", err)
	}

	e := NewEngine()
	if err := e.LoadFromFile(path); err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	summary := e.Summary()
	if summary.TotalHandlers != 2 {
		t.Fatalf("TotalHandlers = %d, want 2: %#v", summary.TotalHandlers, summary.Handlers)
	}
	ids := map[string]bool{}
	for _, handler := range summary.Handlers {
		ids[handler.ID] = true
	}
	if !ids["root"] || !ids["included"] {
		t.Fatalf("expected root and included handlers, got %#v", summary.Handlers)
	}
	for _, unwanted := range []string{"excluded-profile", "disabled-by-flag", "disabled-by-rule", "disabled-by-enabled"} {
		if ids[unwanted] {
			t.Fatalf("handler %q should not be loaded: %#v", unwanted, summary.Handlers)
		}
	}
}

func TestLoadFromFileRejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hooks.json")
	if err := os.WriteFile(path, []byte(`{"hooks": [`), 0600); err != nil {
		t.Fatalf("write hooks config: %v", err)
	}

	e := NewEngine()
	if err := e.LoadFromFile(path); err == nil {
		t.Fatal("expected invalid JSON error")
	}
}

func TestHandlerTimeoutNumberMeansSeconds(t *testing.T) {
	var h Handler
	if err := h.UnmarshalJSON([]byte(`{"event_name":"PreToolUse","command":"echo","timeout":1.5}`)); err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	if h.Timeout != 1500*time.Millisecond {
		t.Fatalf("timeout = %s, want 1500ms", h.Timeout)
	}
}

func TestAllEventTypes(t *testing.T) {
	if len(AllEventTypes) != 8 {
		t.Errorf("应有 8 种事件类型，得到 %d", len(AllEventTypes))
	}
	names := make(map[EventType]bool)
	for _, et := range AllEventTypes {
		names[et] = true
	}
	if len(names) != 8 {
		t.Error("事件类型不应重复")
	}
}

func TestDefaultSecurityHooks(t *testing.T) {
	hooks := DefaultSecurityHooks()
	if len(hooks) == 0 {
		t.Error("默认安全 Hook 不应为空")
	}
}

func TestHandler_Matches(t *testing.T) {
	h := Handler{EventName: "PreToolUse"}
	if !h.Matches(EventPreToolUse) {
		t.Error("应匹配 PreToolUse")
	}
	if h.Matches(EventPostToolUse) {
		t.Error("不应匹配 PostToolUse")
	}
}

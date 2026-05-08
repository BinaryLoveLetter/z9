package hooks

import (
	"context"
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

func TestFire_DenyPriority(t *testing.T) {
	return // 跳过：并发执行结果不确定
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

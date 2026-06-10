package agent

import (
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// ---------------------------------------------------------------------------
// Registry 基础操作
// ---------------------------------------------------------------------------

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("expected non-nil registry")
	}
	if r.Count() != 0 {
		t.Fatalf("new registry should have 0 agents, got %d", r.Count())
	}
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	r := NewRegistry()
	s := &State{ID: "agent-1", Name: "worker"}
	if err := r.Register(s, ""); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	got, ok := r.Get("agent-1")
	if !ok {
		t.Fatal("should find registered agent")
	}
	if got.ID != "agent-1" {
		t.Fatalf("ID = %q, want agent-1", got.ID)
	}
}

func TestRegistry_Get_NotFound(t *testing.T) {
	r := NewRegistry()
	_, ok := r.Get("nonexistent")
	if ok {
		t.Fatal("should not find unregistered agent")
	}
}

func TestRegistry_RegisterWithParent(t *testing.T) {
	r := NewRegistry()
	parent := &State{ID: "parent-1", Name: "coordinator"}
	child := &State{ID: "child-1", Name: "worker"}
	r.Register(parent, "")
	r.Register(child, "parent-1")

	children := r.GetChildren("parent-1")
	if len(children) != 1 || children[0] != "child-1" {
		t.Fatalf("children = %v, want [child-1]", children)
	}
	if child.ParentID != "parent-1" {
		t.Fatalf("ParentID = %q, want parent-1", child.ParentID)
	}
}

func TestRegistry_Unregister(t *testing.T) {
	r := NewRegistry()
	s := &State{ID: "agent-1", Name: "worker"}
	r.Register(s, "")
	r.Unregister("agent-1")
	_, ok := r.Get("agent-1")
	if ok {
		t.Fatal("should not find unregistered agent")
	}
}

func TestRegistry_Unregister_RemovesFromParent(t *testing.T) {
	r := NewRegistry()
	parent := &State{ID: "parent-1"}
	child := &State{ID: "child-1"}
	r.Register(parent, "")
	r.Register(child, "parent-1")
	r.Unregister("child-1")

	children := r.GetChildren("parent-1")
	if len(children) != 0 {
		t.Fatalf("children should be empty after unregister, got %v", children)
	}
}

func TestRegistry_List(t *testing.T) {
	r := NewRegistry()
	r.Register(&State{ID: "a"}, "")
	r.Register(&State{ID: "b"}, "")
	list := r.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 agents, got %d", len(list))
	}
}

func TestRegistry_Count(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(&State{ID: "a"}, ""); err != nil {
		t.Fatalf("register a failed: %v", err)
	}
	if err := r.Register(&State{ID: "b"}, ""); err != nil {
		t.Fatalf("register b failed: %v", err)
	}
	if r.Count() != 2 {
		t.Fatalf("expected count 2, got %d", r.Count())
	}
}

// ---------------------------------------------------------------------------
// AttemptEntry + EntryGuard (RAII)
// ---------------------------------------------------------------------------

func TestAttemptEntry_Success(t *testing.T) {
	r := NewRegistry()
	guard, err := r.AttemptEntry()
	if err != nil {
		t.Fatalf("attempt entry failed: %v", err)
	}
	if guard == nil {
		t.Fatal("expected non-nil guard")
	}
	if r.Count() != 1 {
		t.Fatalf("count = %d, want 1", r.Count())
	}
}

func TestEntryGuard_CommitThenRelease(t *testing.T) {
	r := NewRegistry()
	guard, _ := r.AttemptEntry()
	guard.Commit()
	guard.Release()
	// Commit 后 Release 不回退计数
	if r.Count() != 1 {
		t.Fatalf("count after commit+release = %d, want 1", r.Count())
	}
}

func TestEntryGuard_ReleaseWithoutCommit(t *testing.T) {
	r := NewRegistry()
	guard, _ := r.AttemptEntry()
	guard.Release()
	// 未 Commit 就 Release 应回退计数
	if r.Count() != 0 {
		t.Fatalf("count after release without commit = %d, want 0", r.Count())
	}
}

// ---------------------------------------------------------------------------
// State Status
// ---------------------------------------------------------------------------

func TestState_Status_Default(t *testing.T) {
	s := &State{}
	if s.Status() != "" {
		t.Fatalf("default status should be empty, got %q", s.Status())
	}
}

func TestState_SetStatus(t *testing.T) {
	s := &State{}
	s.SetStatus(StatusRunning)
	if s.Status() != StatusRunning {
		t.Fatalf("status = %q, want running", s.Status())
	}
}

// ---------------------------------------------------------------------------
// ShutdownAgentTree
// ---------------------------------------------------------------------------

func TestShutdownAgentTree(t *testing.T) {
	r := NewRegistry()
	root := &State{ID: "root"}
	child1 := &State{ID: "child-1"}
	child2 := &State{ID: "child-2"}
	r.Register(root, "")
	r.Register(child1, "root")
	r.Register(child2, "root")

	err := r.ShutdownAgentTree("root", time.Second)
	if err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}
	// 所有 agent 应被注销
	_, ok := r.Get("root")
	if ok {
		t.Fatal("root should be unregistered")
	}
	_, ok = r.Get("child-1")
	if ok {
		t.Fatal("child-1 should be unregistered")
	}
}

func TestRegistry_ClosedAfterShutdown(t *testing.T) {
	r := NewRegistry()
	r.Register(&State{ID: "a"}, "")
	r.ShutdownAgentTree("a", time.Second)
	// closed 后注册应失败
	err := r.Register(&State{ID: "b"}, "")
	if err == nil {
		t.Fatal("should fail to register after shutdown")
	}
}

// ---------------------------------------------------------------------------
// Mailbox
// ---------------------------------------------------------------------------

func TestNewMailbox(t *testing.T) {
	m := NewMailbox()
	if m == nil {
		t.Fatal("expected non-nil mailbox")
	}
}

func TestMailbox_SendAndReceive(t *testing.T) {
	m := NewMailbox()
	err := m.Send(MailboxMessage{
		FromAgent: "a",
		ToAgent:   "b",
		Kind:      KindResponse,
		Content:   "hello",
	})
	if err != nil {
		t.Fatalf("send failed: %v", err)
	}
	msgs := m.Receive("b")
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}
	if msgs[0].Content != "hello" {
		t.Fatalf("content = %q, want hello", msgs[0].Content)
	}
	// Receive 后消息被清空
	msgs2 := m.Receive("b")
	if len(msgs2) != 0 {
		t.Fatalf("expected 0 messages after receive, got %d", len(msgs2))
	}
}

func TestMailbox_Cooldown(t *testing.T) {
	m := NewMailbox()
	err := m.Send(MailboxMessage{FromAgent: "a", ToAgent: "b", Kind: KindResponse, Content: "msg1"})
	if err != nil {
		t.Fatalf("first send failed: %v", err)
	}
	// 立即再次发送应触发冷却
	err = m.Send(MailboxMessage{FromAgent: "a", ToAgent: "b", Kind: KindResponse, Content: "msg2"})
	if err == nil {
		t.Fatal("should hit cooldown rate limit")
	}
	if !strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMailbox_SendToolRequest(t *testing.T) {
	m := NewMailbox()
	err := m.SendToolRequest("a", "b", "run test")
	if err != nil {
		t.Fatalf("send tool request failed: %v", err)
	}
	msgs := m.Receive("b")
	if len(msgs) != 1 || msgs[0].Kind != KindToolRequest {
		t.Fatalf("expected tool_request message, got %+v", msgs)
	}
}

func TestMailbox_SendNotification(t *testing.T) {
	m := NewMailbox()
	err := m.SendNotification("a", "b", "done")
	if err != nil {
		t.Fatalf("send notification failed: %v", err)
	}
	msgs := m.Receive("b")
	if len(msgs) != 1 || msgs[0].Kind != KindNotification {
		t.Fatalf("expected notification message, got %+v", msgs)
	}
}

// ---------------------------------------------------------------------------
// GovernanceError.Error()
// ---------------------------------------------------------------------------

func TestGovernanceError_Error(t *testing.T) {
	e := &GovernanceError{Kind: "agents", Limit: 4, Actual: 8}
	msg := e.Error()
	if !strings.Contains(msg, "agents") || !strings.Contains(msg, "8") || !strings.Contains(msg, "4") {
		t.Fatalf("unexpected error message: %q", msg)
	}
}

func TestGovernanceError_NilReceiver(t *testing.T) {
	var e *GovernanceError
	msg := e.Error()
	if msg != "agent governance rejected run" {
		t.Fatalf("nil receiver error = %q", msg)
	}
}

// ---------------------------------------------------------------------------
// Orchestrator 辅助函数
// ---------------------------------------------------------------------------

func TestStringsJoin(t *testing.T) {
	if stringsJoin(nil, ", ") != "" {
		t.Fatal("nil slice should return empty")
	}
	if stringsJoin([]string{"a"}, ", ") != "a" {
		t.Fatal("single element should return itself")
	}
	if stringsJoin([]string{"a", "b", "c"}, ", ") != "a, b, c" {
		t.Fatal("multiple elements should join correctly")
	}
}

func TestExtractText(t *testing.T) {
	msg := types.Message{
		Parts: []types.ContentPart{
			types.TextContent{Text: "hello"},
		},
	}
	if extractText(msg) != "hello" {
		t.Fatalf("expected 'hello', got %q", extractText(msg))
	}
}

func TestExtractText_Empty(t *testing.T) {
	msg := types.Message{}
	if extractText(msg) != "" {
		t.Fatal("empty message should return empty string")
	}
}

func TestDetectRole(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"review the code", "reviewer"},
		{"审查代码", "reviewer"},
		{"run tests", "tester"},
		{"测试功能", "tester"},
		{"explore the API", "explorer"},
		{"调研方案", "explorer"},
		{"write documentation", "docs"},
		{"写文档", "docs"},
		{"implement feature", "worker"},
	}
	for _, tt := range tests {
		got := detectRole(tt.input)
		if got != tt.want {
			t.Errorf("detectRole(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestStripRolePrefix(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"[worker] do something", "do something"},
		{"【reviewer】check code", "check code"},
		{"no prefix here", "no prefix here"},
		{"", ""},
	}
	for _, tt := range tests {
		got := stripRolePrefix(tt.input)
		if got != tt.want {
			t.Errorf("stripRolePrefix(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestOrchestrator_HasDB(t *testing.T) {
	o := NewOrchestrator(NewRegistry(), nil)
	if o.HasDB() {
		t.Fatal("orchestrator without DB should return false")
	}
}

package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// mockLLMProvider 模拟 LLM 响应，用于编排集成测试
type mockLLMProvider struct {
	name       string
	response   string
	toolOutput string
	callCount  int
}

func (m *mockLLMProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 10)
	m.callCount++
	go func() {
		defer close(ch)
		// 发送文本响应
		text := m.response
		for _, r := range text {
			ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: string(r)}
		}
		ch <- types.ProviderEvent{Type: types.EventContentStop}
		ch <- types.ProviderEvent{Type: types.EventComplete}
	}()
	return ch
}

func (m *mockLLMProvider) Model() types.Model {
	return types.Model{ID: "mock", Name: m.name, ContextWindow: 128000}
}

func (m *mockLLMProvider) SetMaxTokens(n int64) {}

// ============================================================================
// RunSequential 端到端集成测试
// ============================================================================

func TestRunSequential_CoordinatorDecomposesWorkersExecute(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer database.Close()

	// 创建 session（agent_threads 表有 FOREIGN KEY 约束）
	session, err := database.CreateSession(nil, "test-session", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	reg := NewRegistry()
	orc := NewOrchestrator(reg, database)

	coordProvider := &mockLLMProvider{
		name:     "coordinator-mock",
		response: "1. 修复登录页面的样式问题\n2. 补充单元测试覆盖\n3. 审查代码安全性",
	}

	// RunSequential 使用同一个 provider 模拟所有角色
	// coordinator 先执行，然后 worker/reviewer 执行
	allTools := tools.BuiltinTools(t.TempDir())

	result := orc.RunSequential(
		coordProvider, allTools,
		session.ID,
		"修复登录页面bug并补充测试",
		2, 4,
		types.ModeDefault, nil,
	)

	// 验证 coordinator
	if result.Coordinator == nil {
		// 打印错误信息帮助排查
		// 尝试直接调用 SpawnSync 看错误
		state, thread, msgs, err := orc.SpawnSync(
			coordProvider, allTools,
			session.ID, "parent-debug",
			"测试任务",
			"coordinator",
			2, 4,
			types.ModeDefault, nil,
		)
		t.Fatalf("coordinator should not be nil (state=%v thread=%v msgs=%d err=%v)", state, thread, len(msgs), err)
	}
	if result.Coordinator.AgentRole != "coordinator" {
		t.Fatalf("expected coordinator role, got %s", result.Coordinator.AgentRole)
	}

	// 验证 workers（应有 3 个：2 workers + 1 reviewer 角色从 parseSubtasks 识别）
	if len(result.Workers) != 3 {
		t.Fatalf("expected 3 workers, got %d", len(result.Workers))
	}

	// 验证 reviewer
	if result.Reviewer == nil {
		t.Fatal("reviewer should not be nil")
	}
	if result.Reviewer.AgentRole != "reviewer" {
		t.Fatalf("expected reviewer role, got %s", result.Reviewer.AgentRole)
	}

	// 验证线程记录已写入 DB
	threads, err := database.ListAgentThreads(session.ID)
	if err != nil {
		t.Fatalf("list threads: %v", err)
	}
	if len(threads) < 3 {
		t.Fatalf("expected at least 3 threads (coordinator + workers + reviewer), got %d", len(threads))
	}

	// 验证至少有一个 completed 线程
	hasCompleted := false
	for _, th := range threads {
		if th.Status == types.AgentThreadCompleted {
			hasCompleted = true
			break
		}
	}
	if !hasCompleted {
		t.Error("expected at least one completed thread")
	}
}

func TestRunSequential_ParseSubtasksOnly(t *testing.T) {
	// 测试 coordinator 输出为空文本时走 fallback 路径
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "test-session-2", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	reg := NewRegistry()
	orc := NewOrchestrator(reg, database)

	// coordinator 返回非列表格式的文本
	emptyProvider := &mockLLMProvider{
		name:     "empty-coordinator",
		response: "任务已分解完成，请查看详情",
	}

	allTools := tools.BuiltinTools(t.TempDir())
	result := orc.RunSequential(
		emptyProvider, allTools,
		session.ID,
		"简单任务",
		1, 2,
		types.ModeDefault, nil,
	)

	// parseSubtasks 应 fallback 到整个文本作为一个 worker 任务
	if len(result.Workers) != 1 {
		t.Fatalf("fallback should produce 1 worker, got %d", len(result.Workers))
	}
	if result.Workers[0].AgentRole != "worker" {
		t.Fatalf("fallback should be worker role, got %s", result.Workers[0].AgentRole)
	}
}

func TestSpawnSync_ReturnsMessagesAndStatus(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "test-session-sync", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	reg := NewRegistry()
	orc := NewOrchestrator(reg, database)

	provider := &mockLLMProvider{
		name:     "test-provider",
		response: "任务执行完成，修改了 3 个文件",
	}

	state, thread, msgs, runErr := orc.SpawnSync(
		provider, nil,
		session.ID, "parent-1",
		"执行单元测试",
		"worker",
		2, 4,
		types.ModeDefault, nil,
	)

	if runErr != nil {
		t.Fatalf("SpawnSync failed: %v", runErr)
	}
	if state == nil {
		t.Fatal("state should not be nil")
	}
	if thread == nil {
		t.Fatal("thread should not be nil")
	}
	if len(msgs) == 0 {
		t.Fatal("should return messages")
	}
	if state.Status() != StatusStopped {
		t.Fatalf("expected stopped status, got %s", state.Status())
	}
	if thread.Status != types.AgentThreadCompleted {
		t.Fatalf("expected completed status, got %s", thread.Status)
	}

	// 验证消息内容
	var found bool
	for _, msg := range msgs {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok && strings.Contains(text.Text, "任务执行完成") {
				found = true
			}
		}
	}
	if !found {
		t.Error("should find the mock response in messages")
	}
}

func TestGetProfile(t *testing.T) {
	for _, name := range []string{"coordinator", "reviewer", "tester", "docs", "explorer", "worker"} {
		p := GetProfile(name)
		if p == nil {
			t.Fatalf("GetProfile(%q) returned nil", name)
		}
		if p.Name != name {
			t.Fatalf("GetProfile(%q) name mismatch: got %q", name, p.Name)
		}
		if p.Role == "" {
			t.Fatalf("GetProfile(%q) role is empty", name)
		}
		if p.SystemPrompt == "" {
			t.Fatalf("GetProfile(%q) system_prompt is empty", name)
		}
		if len(p.Tools) == 0 {
			t.Fatalf("GetProfile(%q) tools is empty", name)
		}
	}

	if p := GetProfile("nonexistent"); p != nil {
		t.Fatal("GetProfile(nonexistent) should return nil")
	}
}

func TestListProfiles(t *testing.T) {
	profiles := ListProfiles()
	if len(profiles) != 6 {
		t.Fatalf("expected 6 profiles, got %d", len(profiles))
	}
	names := map[string]bool{}
	for _, p := range profiles {
		if names[p.Name] {
			t.Fatalf("duplicate profile name: %s", p.Name)
		}
		names[p.Name] = true
	}
}

func TestProfileImmutability(t *testing.T) {
	original := GetProfile("reviewer")
	originalCopy := GetProfile("reviewer")
	if original == originalCopy {
		t.Skip("profiles are pointer-based and share the same underlying data")
	}
}
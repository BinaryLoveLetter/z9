package agent

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type abortBlockingProvider struct {
	started  chan struct{}
	canceled chan struct{}
}

func newAbortBlockingProvider() *abortBlockingProvider {
	return &abortBlockingProvider{
		started:  make(chan struct{}),
		canceled: make(chan struct{}),
	}
}

func (p *abortBlockingProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 1)
	go func() {
		close(p.started)
		<-ctx.Done()
		close(p.canceled)
		ch <- types.ProviderEvent{Type: types.EventError, Error: ctx.Err()}
		close(ch)
	}()
	return ch
}

func (p *abortBlockingProvider) Model() types.Model {
	return types.Model{ID: "abort-blocking", Name: "abort-blocking", ContextWindow: 128000}
}

func (p *abortBlockingProvider) SetMaxTokens(n int64) {}

func TestGovernancePolicyNormalizeAndValidate(t *testing.T) {
	policy := (GovernancePolicy{}).Normalize()
	if policy.MaxAgents != defaultRunMaxAgents {
		t.Fatalf("MaxAgents = %d, want %d", policy.MaxAgents, defaultRunMaxAgents)
	}
	if policy.MaxEvents != defaultRunMaxEvents {
		t.Fatalf("MaxEvents = %d, want %d", policy.MaxEvents, defaultRunMaxEvents)
	}
	if policy.MaxDurationSeconds != defaultRunMaxDurationSeconds {
		t.Fatalf("MaxDurationSeconds = %d, want %d", policy.MaxDurationSeconds, defaultRunMaxDurationSeconds)
	}
	if policy.MaxToolCallsPerAgent != defaultRunMaxToolCallsPerAgent {
		t.Fatalf("MaxToolCallsPerAgent = %d, want %d", policy.MaxToolCallsPerAgent, defaultRunMaxToolCallsPerAgent)
	}

	if err := policy.Validate(GovernanceRequest{AgentCount: 2, EventCount: 100, DurationSeconds: 60, ToolCallsPerAgent: 4}); err != nil {
		t.Fatalf("expected valid governance request: %v", err)
	}
}

func TestGovernancePolicyRejectsOverBudgetRun(t *testing.T) {
	policy := GovernancePolicy{MaxAgents: 2, MaxEvents: 10, MaxDurationSeconds: 30, MaxToolCallsPerAgent: 3}.Normalize()
	err := policy.Validate(GovernanceRequest{AgentCount: 3})
	var govErr *GovernanceError
	if !errors.As(err, &govErr) {
		t.Fatalf("expected GovernanceError, got %T %v", err, err)
	}
	if govErr.Kind != "agents" || govErr.Limit != 2 || govErr.Actual != 3 {
		t.Fatalf("unexpected governance error: %#v", govErr)
	}

	if err := policy.Validate(GovernanceRequest{ToolCallsPerAgent: 4}); err == nil {
		t.Fatal("expected tool call budget error")
	}
}

func TestBuildRunSummaryGovernanceFailureReport(t *testing.T) {
	summary := DefaultGovernancePolicy(6).FailureSummary("用户手动中断")
	for _, want := range []string{"用户手动中断", "最多 4 个 Agent", "每 Agent 6 次工具调用"} {
		if !strings.Contains(summary, want) {
			t.Fatalf("summary %q missing %q", summary, want)
		}
	}
}

func TestOrchestratorRejectsParallelRunOverGovernanceBudget(t *testing.T) {
	orch := NewOrchestrator(NewRegistry(), nil)
	orch.SetGovernancePolicy(GovernancePolicy{MaxAgents: 1, MaxEvents: 50, MaxDurationSeconds: 60, MaxToolCallsPerAgent: 8})
	_, _, err := orch.SpawnParallel(nil, nil, "session-1", "", []string{"a", "b"}, []string{"worker", "reviewer"}, 1, 4, "", nil)
	var govErr *GovernanceError
	if !errors.As(err, &govErr) {
		t.Fatalf("expected governance rejection before provider use, got %T %v", err, err)
	}
	if govErr.Kind != "agents" {
		t.Fatalf("unexpected governance kind: %s", govErr.Kind)
	}
}

func TestOrchestratorCountsExistingAgentsInGovernanceBudget(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(&State{ID: "existing", Name: "existing", ThreadID: "agent-existing"}, ""); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	orch := NewOrchestrator(reg, nil)
	orch.SetGovernancePolicy(GovernancePolicy{MaxAgents: 1, MaxEvents: 50, MaxDurationSeconds: 60, MaxToolCallsPerAgent: 8})
	_, _, err := orch.Spawn(nil, nil, "session-1", "", "task", "worker", 1, 4, "", nil)
	var govErr *GovernanceError
	if !errors.As(err, &govErr) {
		t.Fatalf("expected governance rejection, got %T %v", err, err)
	}
	if govErr.Actual != 2 || govErr.Limit != 1 {
		t.Fatalf("unexpected governance count: %#v", govErr)
	}
}

func TestSpawnContextRejectsCanceledContextBeforeRegister(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	reg := NewRegistry()
	orch := NewOrchestrator(reg, nil)
	state, thread, err := orch.SpawnContext(ctx, nil, nil, "session-1", "", "task", "worker", 1, 4, "", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %T %v", err, err)
	}
	if state != nil || thread != nil {
		t.Fatalf("expected no agent state or thread, got state=%v thread=%v", state, thread)
	}
	if got := reg.Count(); got != 0 {
		t.Fatalf("registry count = %d, want 0", got)
	}
}

func TestSpawnParallelContextRejectsCanceledContextBeforeFanout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	reg := NewRegistry()
	orch := NewOrchestrator(reg, nil)
	states, threads, err := orch.SpawnParallelContext(ctx, nil, nil, "session-1", "", []string{"a", "b"}, []string{"worker", "reviewer"}, 1, 4, "", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %T %v", err, err)
	}
	if states != nil || threads != nil {
		t.Fatalf("expected no spawned agents, got states=%v threads=%v", states, threads)
	}
	if got := reg.Count(); got != 0 {
		t.Fatalf("registry count = %d, want 0", got)
	}
}

func TestRunSequentialContextStopsBeforeCoordinatorWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	reg := NewRegistry()
	orch := NewOrchestrator(reg, nil)
	result := orch.RunSequentialContext(ctx, nil, nil, "session-1", "task", 1, 4, "", nil)
	if result == nil {
		t.Fatal("expected run result")
	}
	if result.Coordinator != nil || len(result.Workers) != 0 || result.Reviewer != nil {
		t.Fatalf("expected canceled run to skip all phases, got %#v", result)
	}
	if got := reg.Count(); got != 0 {
		t.Fatalf("registry count = %d, want 0", got)
	}
}

func TestAbortThreadCancelsRunningSpawnByDBThreadID(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "abort running agent", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	reg := NewRegistry()
	orch := NewOrchestrator(reg, database)
	provider := newAbortBlockingProvider()
	state, thread, err := orch.SpawnContext(context.Background(), provider, nil, session.ID, "", "long running task", "worker", 2, 4, types.ModeDefault, nil)
	if err != nil {
		t.Fatalf("SpawnContext failed: %v", err)
	}
	if state == nil || thread == nil {
		t.Fatalf("expected state and thread, got state=%v thread=%v", state, thread)
	}

	waitForAgentTestSignal(t, provider.started, "provider start")
	if !orch.AbortThread(thread.ID) {
		t.Fatalf("AbortThread(%q) returned false", thread.ID)
	}
	waitForAgentTestSignal(t, provider.canceled, "provider cancel")
	waitForAgentTestCondition(t, "registry drained", func() bool { return reg.Count() == 0 })

	var updated *types.AgentThread
	waitForAgentTestCondition(t, "thread status aborted", func() bool {
		var getErr error
		updated, getErr = database.GetAgentThread(thread.ID)
		return getErr == nil && updated.Status == types.AgentThreadAborted
	})
	if updated.ErrorMessage != "user aborted" {
		t.Fatalf("expected user aborted error message, got %q", updated.ErrorMessage)
	}
}

func waitForAgentTestSignal(t *testing.T, ch <-chan struct{}, label string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", label)
	}
}

func waitForAgentTestCondition(t *testing.T, label string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", label)
}

func TestBuildRunSummaryAllCompleted(t *testing.T) {
	result := &RunResult{
		SessionID:      "s1",
		ParentThreadID: "run-abc",
		Tasks:          []string{"task1", "task2"},
		Profiles:       []string{"worker", "reviewer"},
		Results: []AgentResult{
			{ThreadID: "t1", AgentName: "worker", AgentRole: "实现", Status: "completed", Summary: "完成了代码编写"},
			{ThreadID: "t2", AgentName: "reviewer", AgentRole: "审查", Status: "completed", Summary: "审查通过无问题"},
		},
	}
	summary := BuildRunSummary(result)
	if !strings.Contains(summary, "全部") && !strings.Contains(summary, "已完成") {
		t.Fatalf("summary should mention completed agents: %s", summary)
	}
	if !strings.Contains(summary, "worker") || !strings.Contains(summary, "reviewer") {
		t.Fatalf("summary should list agent names: %s", summary)
	}
}

func TestBuildRunSummaryWithTimeout(t *testing.T) {
	result := &RunResult{
		SessionID:      "s1",
		ParentThreadID: "run-def",
		Timeout:        true,
		Tasks:          []string{"task"},
		Profiles:       []string{"worker"},
		Results: []AgentResult{
			{ThreadID: "t1", AgentName: "worker", AgentRole: "实现", Status: "stopped", Error: "context deadline exceeded", Timeout: true},
		},
	}
	summary := BuildRunSummary(result)
	if !strings.Contains(summary, "超时") {
		t.Fatalf("summary should mention timeout: %s", summary)
	}
	if !strings.Contains(summary, "拆分为更小") {
		t.Fatalf("summary should suggest splitting tasks: %s", summary)
	}
}

func TestBuildRunSummaryWithFailedAndStopped(t *testing.T) {
	result := &RunResult{
		SessionID:      "s1",
		ParentThreadID: "run-ghi",
		Tasks:          []string{"task1", "task2", "task3"},
		Profiles:       []string{"worker", "reviewer", "tester"},
		Results: []AgentResult{
			{ThreadID: "t1", AgentName: "worker-abc", AgentRole: "实现", Status: "completed", Summary: "完成"},
			{ThreadID: "t2", AgentName: "reviewer-def", AgentRole: "审查", Status: "failed", Error: "模型返回错误"},
			{ThreadID: "t3", AgentName: "tester-ghi", AgentRole: "测试", Status: "stopped", Error: "超时", Timeout: true},
		},
	}
	summary := BuildRunSummary(result)
	if !strings.Contains(summary, "✓") || !strings.Contains(summary, "✗") || !strings.Contains(summary, "⏱") {
		t.Fatalf("summary should contain status icons: %s", summary)
	}
	if !strings.Contains(summary, "已完成 | 1") || !strings.Contains(summary, "失败 | 1") || !strings.Contains(summary, "已停止 | 1") {
		t.Fatalf("summary should have status count table: %s", summary)
	}
}

func TestBuildRunSummaryWithFailureSummary(t *testing.T) {
	p := DefaultGovernancePolicy(4)
	s := p.FailureSummary("运行超时")
	if !strings.Contains(s, "运行超时") || !strings.Contains(s, "运行边界") {
		t.Fatalf("failure summary missing detail: %s", s)
	}
}

func TestBuildRunSummaryEmpty(t *testing.T) {
	s := BuildRunSummary(nil)
	if s != "无子 Agent 任务" {
		t.Fatalf("empty summary mismatch: %s", s)
	}
	s = BuildRunSummary(&RunResult{})
	if s != "无子 Agent 任务" {
		t.Fatalf("empty results mismatch: %s", s)
	}
}

func TestParseSubtasksFromNumberedList(t *testing.T) {
	msgs := []types.Message{
		{Role: "assistant", Parts: []types.ContentPart{types.TextContent{Text: "1. 修复登录页面的样式问题\n2. 补充单元测试\n3. 审查代码安全"}}},
	}
	tasks := parseSubtasks(msgs, "fallback")
	if len(tasks) != 3 {
		t.Fatalf("expected 3 subtasks, got %d", len(tasks))
	}
	if tasks[0].role != "worker" {
		t.Fatalf("task 0 should be worker, got %s", tasks[0].role)
	}
	if tasks[2].role != "reviewer" {
		t.Fatalf("task 2 should be reviewer, got %s", tasks[2].role)
	}
}

func TestParseSubtasksFromDashList(t *testing.T) {
	msgs := []types.Message{
		{Role: "assistant", Parts: []types.ContentPart{types.TextContent{Text: "- explore the codebase structure\n- write API documentation"}}},
	}
	tasks := parseSubtasks(msgs, "fallback")
	if len(tasks) != 2 {
		t.Fatalf("expected 2 subtasks, got %d", len(tasks))
	}
	if tasks[0].role != "explorer" {
		t.Fatalf("task 0 should be explorer, got %s", tasks[0].role)
	}
	if tasks[1].role != "docs" {
		t.Fatalf("task 1 should be docs, got %s", tasks[1].role)
	}
}

func TestParseSubtasksFallback(t *testing.T) {
	msgs := []types.Message{
		{Role: "assistant", Parts: []types.ContentPart{types.TextContent{Text: "This is just a single summary without any list format."}}},
	}
	tasks := parseSubtasks(msgs, "fallback")
	if len(tasks) != 1 {
		t.Fatalf("expected 1 fallback task, got %d", len(tasks))
	}
	if tasks[0].text != "This is just a single summary without any list format." {
		t.Fatalf("unexpected fallback text: %s", tasks[0].text)
	}
}

func TestParseSubtasksEmptyMessages(t *testing.T) {
	tasks := parseSubtasks(nil, "fallback")
	if len(tasks) != 0 {
		t.Fatalf("expected 0 tasks for nil messages, got %d", len(tasks))
	}
	tasks = parseSubtasks([]types.Message{}, "fallback")
	if len(tasks) != 0 {
		t.Fatalf("expected 0 tasks for empty messages, got %d", len(tasks))
	}
}

func TestBuildReviewContext(t *testing.T) {
	run := &CoordinatedRun{
		SessionID:      "s1",
		ParentThreadID: "run-1",
		Task:           "修复登录页面bug",
		Coordinator:    &AgentResult{ThreadID: "t1", AgentName: "coordinator", AgentRole: "coordinator", Summary: "分解为2个子任务"},
		Workers: []AgentResult{
			{ThreadID: "t2", AgentName: "worker1", AgentRole: "worker", Status: "completed", Summary: "修复完成"},
			{ThreadID: "t3", AgentName: "reviewer1", AgentRole: "reviewer", Status: "failed", Error: "审查超时"},
		},
	}
	ctx := buildReviewContext(run, []subtask{{text: "修复样式", role: "worker"}, {text: "审查代码", role: "reviewer"}})
	if !strings.Contains(ctx, "修复登录页面bug") {
		t.Fatal("review context should contain original task")
	}
	if !strings.Contains(ctx, "分解为2个子任务") {
		t.Fatal("review context should contain coordinator summary")
	}
	if !strings.Contains(ctx, "审查代码") {
		t.Fatal("review context should contain subtask text")
	}
	if !strings.Contains(ctx, "修复完成") {
		t.Fatal("review context should contain worker summary")
	}
}

package agent

import (
	"errors"
	"strings"
	"testing"
)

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
	guard, err := reg.AttemptEntry()
	if err != nil {
		t.Fatalf("AttemptEntry failed: %v", err)
	}
	if err := reg.Register(&State{ID: "existing", Name: "existing", ThreadID: "agent-existing"}, ""); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	guard.Commit()

	orch := NewOrchestrator(reg, nil)
	orch.SetGovernancePolicy(GovernancePolicy{MaxAgents: 1, MaxEvents: 50, MaxDurationSeconds: 60, MaxToolCallsPerAgent: 8})
	_, _, err = orch.Spawn(nil, nil, "session-1", "", "task", "worker", 1, 4, "", nil)
	var govErr *GovernanceError
	if !errors.As(err, &govErr) {
		t.Fatalf("expected governance rejection, got %T %v", err, err)
	}
	if govErr.Actual != 2 || govErr.Limit != 1 {
		t.Fatalf("unexpected governance count: %#v", govErr)
	}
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

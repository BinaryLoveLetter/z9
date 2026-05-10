package goal

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewGoal_InitialState(t *testing.T) {
	g := NewGoal("测试目标", 100000, 30*time.Minute)
	if g.Status != StatusActive {
		t.Errorf("新 Goal 应是 Active，得到 %s", g.Status)
	}
	if g.Accounting.TokenBudget != 100000 {
		t.Errorf("Token 预算应为 100K，得到 %d", g.Accounting.TokenBudget)
	}
	if g.Description != "测试目标" {
		t.Errorf("描述不匹配")
	}
	if g.ID == "" {
		t.Error("ID 不应为空")
	}
}

func TestGoal_StateTransitions(t *testing.T) {
	g := NewGoal("test", 1000, time.Hour)
	if g.Status != StatusActive {
		t.Fatal("初始不是 Active")
	}

	g.Pause()
	if g.Status != StatusPaused {
		t.Errorf("Pause 后应是 Paused，得到 %s", g.Status)
	}

	err := g.Resume()
	if err != nil {
		t.Fatalf("Resume 失败: %v", err)
	}
	if g.Status != StatusActive {
		t.Errorf("Resume 后应是 Active")
	}

	g.Complete()
	if g.Status != StatusComplete {
		t.Errorf("Complete 后应是 Complete")
	}
	if !g.Status.IsTerminal() {
		t.Error("Complete 应是终态")
	}
}

func TestGoal_TokenBudgetExhaustion(t *testing.T) {
	g := NewGoal("test", 100, time.Hour)
	g.Account(90, 0)
	if g.Status != StatusActive {
		t.Error("90/100 应仍 Active")
	}

	g.Account(20, 0)
	if g.Status != StatusBudgetLimited {
		t.Errorf("110/100 应是 BudgetLimited，得到 %s", g.Status)
	}
	if !g.Accounting.IsTokenExhausted() {
		t.Error("应标记 Token 耗尽")
	}
	if !g.Accounting.IsBudgetExhausted() {
		t.Error("应标记预算耗尽")
	}
}

func TestGoal_TimeBudgetExhaustion(t *testing.T) {
	g := NewGoal("test", 100000, 100*time.Millisecond)
	g.Account(10, 150*time.Millisecond)
	if g.Status != StatusBudgetLimited {
		t.Errorf("时间超出应 BudgetLimited，得到 %s", g.Status)
	}
	if !g.Accounting.IsTimeExhausted() {
		t.Error("应标记时间耗尽")
	}
}

func TestGoal_CannotResumeTerminal(t *testing.T) {
	g := NewGoal("test", 1000, time.Hour)
	g.Complete()
	err := g.Resume()
	if err == nil {
		t.Error("Complete 状态不应能 Resume")
	}
}

func TestGoal_CannotResumeFailed(t *testing.T) {
	g := NewGoal("test", 1000, time.Hour)
	g.Fail("reason")
	err := g.Resume()
	if err == nil {
		t.Error("Failed 状态不应能 Resume")
	}
}

func TestGoal_CanResumeBudgetLimited(t *testing.T) {
	g := NewGoal("test", 10, time.Hour)
	g.Account(15, 0)
	if g.Status != StatusBudgetLimited {
		t.Fatal("应先 BudgetLimited")
	}

	g.AddTokenBudget(100)
	if g.Status != StatusActive {
		t.Errorf("追加预算后应恢复 Active，得到 %s", g.Status)
	}
}

func TestGoal_CanResumePaused(t *testing.T) {
	g := NewGoal("test", 1000, time.Hour)
	g.Pause()
	pausedTime := g.Accounting.LastActiveAt

	g.Resume()
	if g.Accounting.LastActiveAt.Before(pausedTime) {
		t.Error("Resume 后 LastActiveAt 应更新")
	}
}

func TestGoal_ProgressPercent(t *testing.T) {
	g := NewGoal("test", 100, time.Hour)
	g.Account(50, 0)
	pct := g.Accounting.ProgressPercent()
	if pct != 50.0 {
		t.Errorf("50/100 应是 50%%，得到 %.1f%%", pct)
	}

	g.Account(50, 0)
	if g.Accounting.ProgressPercent() != 100.0 {
		t.Errorf("100/100 应是 100%%")
	}
}

func TestGoal_ProgressPercent_ZeroBudget(t *testing.T) {
	g := NewGoal("test", 0, 0)
	pct := g.Accounting.ProgressPercent()
	if pct != 0 {
		t.Errorf("零预算时应返回 0")
	}
}

func TestGoalManager_CreateAndGet(t *testing.T) {
	m := NewManager()
	g := m.Create("task1", 50000, time.Hour)

	retrieved, ok := m.Get(g.ID)
	if !ok {
		t.Fatal("Get 应找到 Goal")
	}
	if retrieved.Description != "task1" {
		t.Error("描述不匹配")
	}
}

func TestGoalManager_ListActive(t *testing.T) {
	m := NewManager()
	m.Create("active1", 1000, time.Hour)
	g2 := m.Create("active2", 1000, time.Hour)
	g2.Pause()

	active := m.ListActive()
	if len(active) != 1 {
		t.Errorf("应有 1 个活跃 Goal，得到 %d", len(active))
	}
}

func TestGoalManager_ListResumable(t *testing.T) {
	m := NewManager()
	g1 := m.Create("paused", 1000, time.Hour)
	g1.Pause()
	g2 := m.Create("budget", 10, time.Hour)
	g2.Account(15, 0)

	resumable := m.ListResumable()
	if len(resumable) != 2 {
		t.Errorf("应有 2 个可恢复 Goal，得到 %d", len(resumable))
	}
}

func TestGoalManager_Cleanup(t *testing.T) {
	m := NewManager()
	m.Create("done", 100, time.Hour).Complete()
	m.Create("failed", 100, time.Hour).Fail("err")

	n := m.CleanupCompleted()
	if n != 2 {
		t.Errorf("应清理 2 个，得到 %d", n)
	}
}

func TestGoal_Checkpoint(t *testing.T) {
	g := NewGoal("test", 1000, time.Hour)
	g.SaveCheckpoint("保存点数据", 500)
	if g.CheckpointData != "保存点数据" {
		t.Error("检查点数据不匹配")
	}
	if g.CheckpointToken != 500 {
		t.Error("检查点 token 不匹配")
	}
}

func TestGoalStepLifecycleAndSnapshotCopy(t *testing.T) {
	g := NewGoal("steps", 1000, time.Hour)
	step, err := g.AddStep("inspect code")
	if err != nil {
		t.Fatalf("AddStep failed: %v", err)
	}
	if step.Status != GoalStepPending || step.Title != "inspect code" {
		t.Fatalf("unexpected initial step: %#v", step)
	}
	if err := g.StartStep(step.ID); err != nil {
		t.Fatalf("StartStep failed: %v", err)
	}
	if err := g.CompleteStep(step.ID); err != nil {
		t.Fatalf("CompleteStep failed: %v", err)
	}
	steps := g.Steps()
	if len(steps) != 1 || steps[0].Status != GoalStepComplete || steps[0].CompletedAt == nil {
		t.Fatalf("unexpected completed step: %#v", steps)
	}
	steps[0].Title = "mutated"
	if g.Steps()[0].Title != "inspect code" {
		t.Fatal("Steps should return a defensive copy")
	}

	snap := g.Snapshot()
	snap.Steps[0].Title = "snapshot mutated"
	if g.Snapshot().Steps[0].Title != "inspect code" {
		t.Fatal("Snapshot should return a defensive step copy")
	}
}

func TestGoalStepRetryFailSkip(t *testing.T) {
	g := NewGoal("steps", 1000, time.Hour)
	steps := g.SetSteps([]string{"first", "second"})
	if len(steps) != 2 {
		t.Fatalf("steps = %#v", steps)
	}
	if err := g.FailStep(steps[0].ID, "broken"); err != nil {
		t.Fatalf("FailStep failed: %v", err)
	}
	if err := g.RetryStep(steps[0].ID); err != nil {
		t.Fatalf("RetryStep failed: %v", err)
	}
	if err := g.SkipStep(steps[1].ID, "not needed"); err != nil {
		t.Fatalf("SkipStep failed: %v", err)
	}
	got := g.Steps()
	if got[0].Status != GoalStepRetrying || got[0].Attempt != 1 || got[0].LastError != "" {
		t.Fatalf("unexpected retrying step: %#v", got[0])
	}
	if got[1].Status != GoalStepSkipped || got[1].Detail != "not needed" || got[1].CompletedAt == nil {
		t.Fatalf("unexpected skipped step: %#v", got[1])
	}
	restored := FromSnapshot(g.Snapshot())
	if restored.Steps()[0].Status != GoalStepRetrying {
		t.Fatalf("snapshot restore lost steps: %#v", restored.Steps())
	}
}

func TestOrchestrator_MaybeContinue(t *testing.T) {
	o := NewOrchestrator()
	m := o.Manager()
	g := m.Create("auto-continue", 100, time.Hour)
	g.Pause()

	resumed := o.MaybeContinue()
	if len(resumed) != 1 {
		t.Errorf("应有 1 个自动续接，得到 %d", len(resumed))
	}
	if g.Status != StatusActive {
		t.Errorf("应恢复为 Active，得到 %s", g.Status)
	}
}

func TestOrchestrator_CheckBudgets(t *testing.T) {
	o := NewOrchestrator()
	m := o.Manager()

	ch := o.Subscribe()
	g := m.Create("warning", 100, time.Hour)
	g.Account(85, 0) // 85% 超 80% 阈值

	o.CheckBudgets()

	select {
	case evt := <-ch:
		if evt.Type != EventBudgetWarning {
			t.Errorf("期待 BudgetWarning，得到 %s", evt.Type)
		}
	case <-time.After(time.Second):
		t.Error("未收到预算警告事件")
	}

	_ = g // 防止 unused
}

func TestScheduler_TickQueuesResumableGoals(t *testing.T) {
	m := NewManager()
	active := m.Create("active", 100, time.Hour)
	paused := m.Create("paused", 100, time.Hour)
	paused.Pause()
	done := m.Create("done", 100, time.Hour)
	done.Complete()

	s := NewScheduler(m, time.Hour)
	added := s.Tick()
	if len(added) != 1 {
		t.Fatalf("queued = %d, want 1", len(added))
	}
	if added[0].GoalID != paused.ID {
		t.Fatalf("queued goal = %q, want %q", added[0].GoalID, paused.ID)
	}
	if added[0].Status != StatusPaused {
		t.Fatalf("queued status = %s, want paused", added[0].Status)
	}
	if active.Status != StatusActive {
		t.Fatalf("active goal should remain active")
	}

	added = s.Tick()
	if len(added) != 0 {
		t.Fatalf("duplicate tick should not queue again: %#v", added)
	}
	snap := s.Snapshot()
	if snap.Queued != 1 {
		t.Fatalf("snapshot queued = %d, want 1", snap.Queued)
	}
}

func TestScheduler_DequeueEmitsEvent(t *testing.T) {
	m := NewManager()
	g := m.Create("paused", 100, time.Hour)
	g.Pause()
	s := NewScheduler(m, time.Hour)
	s.Tick()

	item, ok := s.Dequeue()
	if !ok {
		t.Fatal("expected queued goal")
	}
	if item.GoalID != g.ID {
		t.Fatalf("dequeued = %q, want %q", item.GoalID, g.ID)
	}
	if snap := s.Snapshot(); snap.Queued != 0 {
		t.Fatalf("queued after dequeue = %d", snap.Queued)
	}

	foundQueued := false
	foundDequeued := false
	for i := 0; i < 2; i++ {
		select {
		case evt := <-s.Events():
			if evt.Type == EventGoalQueued {
				foundQueued = true
			}
			if evt.Type == EventGoalDequeued {
				foundDequeued = true
			}
		case <-time.After(time.Second):
			t.Fatal("expected scheduler event")
		}
	}
	if !foundQueued || !foundDequeued {
		t.Fatalf("missing events queued=%v dequeued=%v", foundQueued, foundDequeued)
	}
}

func TestScheduler_StartStop(t *testing.T) {
	m := NewManager()
	g := m.Create("paused", 100, time.Hour)
	g.Pause()
	s := NewScheduler(m, 10*time.Millisecond)
	s.Start()
	defer s.Stop()

	deadline := time.After(time.Second)
	for {
		if snap := s.Snapshot(); snap.State == SchedulerRunning && snap.Queued == 1 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("scheduler did not queue resumable goal")
		case <-time.After(10 * time.Millisecond):
		}
	}

	s.Stop()
	if snap := s.Snapshot(); snap.State != SchedulerStopped {
		t.Fatalf("state = %s, want stopped", snap.State)
	}
}

func TestScheduler_ConsumeAvailableRunsQueuedGoals(t *testing.T) {
	m := NewManager()
	g := m.Create("paused", 100, time.Hour)
	g.Pause()
	s := NewScheduler(m, time.Hour)
	s.Tick()

	var ran []string
	s.SetRunner(func(ctx context.Context, item ScheduledGoal) error {
		ran = append(ran, item.GoalID)
		if snap := s.Snapshot(); snap.RunningGoal == nil || snap.RunningGoal.GoalID != item.GoalID {
			t.Fatalf("running goal missing from snapshot: %#v", snap.RunningGoal)
		}
		return nil
	})
	s.ConsumeAvailable(context.Background())

	if len(ran) != 1 || ran[0] != g.ID {
		t.Fatalf("runner calls = %#v, want %s", ran, g.ID)
	}
	snap := s.Snapshot()
	if snap.Queued != 0 || snap.RunningGoal != nil || snap.LastRunAt.IsZero() || snap.LastRunErr != "" {
		t.Fatalf("unexpected snapshot after consume: %#v", snap)
	}
}

func TestScheduler_ConsumeAvailableRecordsRunnerError(t *testing.T) {
	m := NewManager()
	g := m.Create("paused", 100, time.Hour)
	g.Pause()
	s := NewScheduler(m, time.Hour)
	s.Tick()
	s.SetRunner(func(ctx context.Context, item ScheduledGoal) error {
		return errors.New("runner failed")
	})
	s.ConsumeAvailable(context.Background())

	snap := s.Snapshot()
	if snap.LastRunErr != "runner failed" {
		t.Fatalf("last run error = %q", snap.LastRunErr)
	}
	foundFailed := false
	for i := 0; i < 3; i++ {
		select {
		case evt := <-s.Events():
			if evt.Type == EventGoalFailed && evt.GoalID == g.ID {
				foundFailed = true
			}
		default:
		}
	}
	if !foundFailed {
		t.Fatal("expected goal failed event")
	}
}

func TestAccounting_IsTokenExhausted_ZeroBudget(t *testing.T) {
	a := Accounting{TokenBudget: 0, TokenCount: 100}
	if a.IsTokenExhausted() {
		t.Error("零预算时不应判定耗尽")
	}
}

func TestAccounting_IsTimeExhausted_ZeroBudget(t *testing.T) {
	a := Accounting{TimeBudget: 0, WallClock: time.Hour}
	if a.IsTimeExhausted() {
		t.Error("零时间预算时不应判定耗尽")
	}
}

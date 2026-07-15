package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestFinishGoalFromMetadataMarksGoalStatus(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("finish", 100000, 0)
	application := testCommandApp(t)
	application.GoalManager = manager
	application.CommandServices.GoalComplete = func(id string) error {
		got, ok := manager.Get(id)
		if !ok {
			t.Fatalf("goal not found: %s", id)
		}
		got.Complete()
		return nil
	}

	application.finishGoalFromMetadata(map[string]any{"goal_id": g.ID}, nil)
	if g.Status != goal.StatusComplete {
		t.Fatalf("goal should be complete, got %s", g.Status)
	}

	paused := manager.Create("pause", 100000, 0)
	application.finishGoalFromMetadata(map[string]any{"goal_id": paused.ID}, context.Canceled)
	if paused.Status != goal.StatusPaused {
		t.Fatalf("goal should be paused on cancellation, got %s", paused.Status)
	}

	failed := manager.Create("fail", 100000, 0)
	application.CommandServices.GoalFail = func(id string, reason string) error {
		got, ok := manager.Get(id)
		if !ok {
			t.Fatalf("goal not found: %s", id)
		}
		got.Fail(reason)
		return nil
	}
	application.finishGoalFromMetadata(map[string]any{"goal_id": failed.ID}, errors.New("provider failed"))
	if failed.Status != goal.StatusFailed {
		t.Fatalf("goal should be failed, got %s", failed.Status)
	}
}

func TestGoalServicesPersistToDB(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal app", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	application := testCommandAppWithDB(t, database)
	id, err := application.CommandServices.GoalCreate("persist from app", 3000, session.ID)
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}

	rec, err := database.GetGoal(id)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	if rec.SessionID != session.ID {
		t.Fatalf("sessionID = %q, want %q", rec.SessionID, session.ID)
	}
	g, _, _, _ := goalFromModel(rec)
	if g.Description != "persist from app" {
		t.Fatalf("unexpected description: %q", g.Description)
	}

	if err := application.CommandServices.GoalComplete(id); err != nil {
		t.Fatalf("GoalComplete failed: %v", err)
	}
	rec, err = database.GetGoal(id)
	if err != nil {
		t.Fatalf("GetGoal after complete failed: %v", err)
	}
	g, _, _, _ = goalFromModel(rec)
	if g.Status != goal.StatusComplete {
		t.Fatalf("status = %s, want complete", g.Status)
	}
	if rec.SessionID != session.ID {
		t.Fatalf("session association should be retained, got %q", rec.SessionID)
	}

	resumeID, err := application.CommandServices.GoalCreate("resume from app", 3000, session.ID)
	if err != nil {
		t.Fatalf("GoalCreate for resume failed: %v", err)
	}
	resumeGoal, ok := application.GoalManager.Get(resumeID)
	if !ok {
		t.Fatalf("resume goal missing from manager")
	}
	resumeGoal.Pause()
	resumeModel, err := goalToModel(resumeGoal, session.ID)
	if err != nil {
		t.Fatalf("goalToModel paused failed: %v", err)
	}
	if err := database.SaveGoal(resumeModel); err != nil {
		t.Fatalf("SaveGoal paused failed: %v", err)
	}
	info, err := application.CommandServices.GoalResume(resumeID)
	if err != nil {
		t.Fatalf("GoalResume failed: %v", err)
	}
	if info.SessionID != session.ID {
		t.Fatalf("resume sessionID = %q, want %q", info.SessionID, session.ID)
	}
	if info.Status != string(goal.StatusActive) {
		t.Fatalf("resume status = %q, want active", info.Status)
	}
}

func TestGoalStepServicesPersistToDB(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal steps", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	application := testCommandAppWithDB(t, database)
	id, err := application.CommandServices.GoalCreate("step goal", 3000, session.ID)
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}
	step, err := application.CommandServices.GoalStepAdd(id, "inspect code")
	if err != nil {
		t.Fatalf("GoalStepAdd failed: %v", err)
	}
	if step.Status != string(goal.GoalStepPending) {
		t.Fatalf("step status = %q", step.Status)
	}
	step, err = application.CommandServices.GoalStepUpdate(id, step.ID, "start", "")
	if err != nil {
		t.Fatalf("GoalStepUpdate start failed: %v", err)
	}
	if step.Status != string(goal.GoalStepRunning) || step.Attempt != 1 {
		t.Fatalf("unexpected running step: %#v", step)
	}
	step, err = application.CommandServices.GoalStepUpdate(id, step.ID, "done", "")
	if err != nil {
		t.Fatalf("GoalStepUpdate done failed: %v", err)
	}
	if step.Status != string(goal.GoalStepComplete) || step.CompletedAt == nil {
		t.Fatalf("unexpected complete step: %#v", step)
	}

	rec, err := database.GetGoal(id)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	g, _, _, _ := goalFromModel(rec)
	steps := g.Steps()
	if len(steps) != 1 || steps[0].Status != goal.GoalStepComplete {
		t.Fatalf("persisted steps = %#v", steps)
	}
	list := application.CommandServices.GoalList()
	if len(list) == 0 || len(list[0].Steps) != 1 || list[0].Steps[0].Title != "inspect code" {
		t.Fatalf("GoalList missing steps: %#v", list)
	}
}

func TestLoadPersistedGoalsRestoresGoalManager(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	g := goal.NewGoal("restored goal", 1000, time.Minute)
	g.Pause()
	model, err := goalToModel(g, "")
	if err != nil {
		t.Fatalf("goalToModel failed: %v", err)
	}
	if err := database.SaveGoal(model); err != nil {
		t.Fatalf("SaveGoal failed: %v", err)
	}

	application := testCommandAppWithDB(t, database)
	got, ok := application.GoalManager.Get(g.ID)
	if !ok {
		t.Fatal("persisted goal should be loaded into manager")
	}
	if got.Description != "restored goal" || got.Status != goal.StatusPaused {
		t.Fatalf("unexpected restored goal: %#v", got)
	}
}

func TestFinishGoalFromMetadataPersistsStatus(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	application := testCommandAppWithDB(t, database)
	id, err := application.CommandServices.GoalCreate("finish persists", 1000, "")
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}

	application.finishGoalFromMetadata(map[string]any{"goal_id": id}, nil)

	rec, err := database.GetGoal(id)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	g, _, _, _ := goalFromModel(rec)
	if g.Status != goal.StatusComplete {
		t.Fatalf("status = %s, want complete", g.Status)
	}
}

func TestGoalSchedulerSummaryForCommands(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("scheduled goal", 1000, time.Hour)
	g.Pause()
	scheduler := goal.NewScheduler(manager, time.Hour)
	scheduler.Tick()

	summary := goalSchedulerSummaryForCommands(scheduler)
	if summary.State != string(goal.SchedulerStopped) {
		t.Fatalf("state = %q, want stopped", summary.State)
	}
	if summary.Queued != 1 {
		t.Fatalf("queued = %d, want 1", summary.Queued)
	}
	if len(summary.QueuedGoals) != 1 || summary.QueuedGoals[0].ID != g.ID {
		t.Fatalf("queued goals = %#v", summary.QueuedGoals)
	}
	if summary.QueuedGoals[0].Description != "scheduled goal" {
		t.Fatalf("description = %q", summary.QueuedGoals[0].Description)
	}
}

func TestGoalSchedulerSummaryIncludesRunState(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("scheduled goal", 1000, time.Hour)
	g.Pause()
	scheduler := goal.NewScheduler(manager, time.Hour)
	scheduler.Tick()
	scheduler.SetRunner(func(ctx context.Context, item goal.ScheduledGoal) error {
		return context.Canceled
	})
	scheduler.ConsumeAvailable(context.Background())

	summary := goalSchedulerSummaryForCommands(scheduler)
	if summary.LastRunAt.IsZero() {
		t.Fatalf("expected last run time: %#v", summary)
	}
	if summary.LastRunErr != context.Canceled.Error() {
		t.Fatalf("last run error = %q", summary.LastRunErr)
	}
}

func TestRunScheduledGoalResumesSessionAndCompletes(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "scheduled session", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: session.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "previous work"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	cfg := &config.Config{
		WorkingDir:          t.TempDir(),
		MaxTurns:            3,
		MaxToolCallsPerTurn: 4,
		PermissionMode:      types.ModeAcceptEdits,
	}
	application := &App{
		Config:         cfg,
		DB:             database,
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		ToolRuntime:    &ToolRuntime{},
		GoalManager:    goal.NewManager(),
	}
	application.MultiProvider.Register(appTestProvider{})
	application.MultiProvider.SetDefault(types.ProviderLocal)
	g := application.GoalManager.Create("scheduled goal", 1000, 0)
	g.Pause()
	if err := application.saveGoal(g, session.ID); err != nil {
		t.Fatalf("save goal: %v", err)
	}
	application.CommandServices = application.buildServiceContext()

	err = application.runScheduledGoal(context.Background(), goal.ScheduledGoal{
		GoalID:      g.ID,
		Description: g.Description,
		Status:      goal.StatusPaused,
		QueuedAt:    time.Now(),
	})
	if err != nil {
		t.Fatalf("runScheduledGoal failed: %v", err)
	}
	rec, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("get goal: %v", err)
	}
	gotGoal, _, _, _ := goalFromModel(rec)
	if gotGoal.Status != goal.StatusComplete {
		t.Fatalf("goal status = %s, want complete", gotGoal.Status)
	}
}

func TestRunScheduledGoalIteratesUntilOutcomeLimitAndReturnsIncomplete(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "scheduled outcome", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	cfg := &config.Config{
		WorkingDir:          t.TempDir(),
		MaxTurns:            3,
		MaxToolCallsPerTurn: 4,
		PermissionMode:      types.ModeAcceptEdits,
	}
	application := &App{
		Config:         cfg,
		DB:             database,
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		ToolRuntime:    &ToolRuntime{},
		GoalManager:    goal.NewManager(),
	}
	application.MultiProvider.Register(appTestProvider{})
	application.MultiProvider.SetDefault(types.ProviderLocal)
	g := application.GoalManager.Create("scheduled outcome goal", 1000, 0)
	if _, err := g.AddStep("collect evidence"); err != nil {
		t.Fatalf("add step: %v", err)
	}
	if err := g.SetOutcome("evidence collected", []goal.RubricItem{{
		Criterion: "steps_complete", Weight: 1, PassThreshold: 1,
	}}, 2); err != nil {
		t.Fatalf("set outcome: %v", err)
	}
	g.Pause()
	if err := application.saveGoal(g, session.ID); err != nil {
		t.Fatalf("save goal: %v", err)
	}
	application.CommandServices = application.buildServiceContext()

	err = application.runScheduledGoal(context.Background(), goal.ScheduledGoal{
		GoalID:      g.ID,
		Description: g.Description,
		Status:      goal.StatusPaused,
		QueuedAt:    time.Now(),
	})
	if err == nil {
		t.Fatal("scheduler must not report success when the outcome limit is exhausted")
	}
	record, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("get goal: %v", err)
	}
	if record.Status != string(goal.StatusIncomplete) || record.IterationCount != 2 {
		t.Fatalf("scheduler did not iterate to the explicit limit: %#v", record)
	}
	if record.TurnCount != 2 || record.LastRunID == "" {
		t.Fatalf("scheduler did not persist authoritative per-run facts: %#v", record)
	}
}

func TestGoalSchedulerEnqueueAndConsume(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("入列测试目标", 1000, time.Hour)

	scheduler := goal.NewScheduler(manager, time.Hour)

	if scheduler.Snapshot().Queued != 0 {
		t.Fatal("初始队列应为 0")
	}
	scheduler.Enqueue(g.ID)
	if scheduler.Snapshot().Queued != 1 {
		t.Fatalf("入列后应为 1，得到 %d", scheduler.Snapshot().Queued)
	}

	scheduler.Enqueue(g.ID)
	if scheduler.Snapshot().Queued != 1 {
		t.Fatal("重复入列不应增加")
	}

	nonExist := "non-existent-id"
	scheduler.Enqueue(nonExist)
	if scheduler.Snapshot().Queued != 1 {
		t.Fatal("不存在 Goal 入列不应改变队列")
	}
}

func TestGoalSchedulerEnqueuePausedGoal(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("暂停入列测试", 1000, time.Hour)
	g.Pause()

	scheduler := goal.NewScheduler(manager, time.Hour)

	scheduler.Enqueue(g.ID)
	snap := scheduler.Snapshot()
	if snap.Queued != 1 {
		t.Fatalf("暂停目标入列后队列应为 1，得到 %d", snap.Queued)
	}
	if len(snap.QueuedGoals) != 1 {
		t.Fatal("QueuedGoals 应包含入列目标")
	}
	if snap.QueuedGoals[0].GoalID != g.ID {
		t.Fatalf("入列目标 ID 应匹配，得到 %s", snap.QueuedGoals[0].GoalID)
	}
}

func TestGoalSchedulerFullLifecycle(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("端到端测试目标", 5000, time.Hour)
	g.Pause()

	scheduler := goal.NewScheduler(manager, time.Hour)
	scheduler.Tick()

	snap := scheduler.Snapshot()
	if snap.Queued != 1 {
		t.Fatalf("Tick 后队列应为 1，得到 %d", snap.Queued)
	}
	if len(snap.QueuedGoals) != 1 {
		t.Fatal("QueuedGoals 应包含暂停目标")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var consumptionCount int
	scheduler.SetRunner(func(ctx context.Context, item goal.ScheduledGoal) error {
		consumptionCount++
		finalG, ok := manager.Get(item.GoalID)
		if !ok {
			return errors.New("goal not found")
		}
		finalG.Complete()
		return nil
	})

	scheduler.ConsumeAvailable(ctx)

	if consumptionCount != 1 {
		t.Fatalf("消费次数应为 1，得到 %d", consumptionCount)
	}

	finalG, ok := manager.Get(g.ID)
	if !ok {
		t.Fatal("Goal 应仍存在")
	}
	finalSnap := finalG.Snapshot()
	if finalSnap.Status != goal.StatusComplete {
		t.Fatalf("端到端完成后状态应为 Complete，得到 %s", finalSnap.Status)
	}
	if scheduler.Snapshot().Queued != 0 {
		t.Fatal("消费后队列应为 0")
	}
	if scheduler.Snapshot().LastRunAt.IsZero() {
		t.Fatal("应有最后运行时间")
	}
}

func TestGoalSchedulerStopsCleanly(t *testing.T) {
	manager := goal.NewManager()
	g := manager.Create("停止测试", 1000, time.Hour)
	g.Pause()

	scheduler := goal.NewScheduler(manager, time.Hour)
	scheduler.Tick()

	scheduler.Start()
	if scheduler.Snapshot().State != goal.SchedulerRunning {
		t.Fatalf("启动后状态应为 running，得到 %s", scheduler.Snapshot().State)
	}

	scheduler.Stop()
	if scheduler.Snapshot().State != goal.SchedulerStopped {
		t.Fatalf("停止后状态应为 stopped，得到 %s", scheduler.Snapshot().State)
	}

	if scheduler.Snapshot().Queued != 1 {
		t.Fatal("停止不应清空队列")
	}
}

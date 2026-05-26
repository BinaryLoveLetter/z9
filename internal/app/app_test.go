package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/lsp"
	"github.com/alaric-ai/alaric/internal/mcp"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/skills"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestPlanInteractivePrompt_LocalCommandDoesNotRunHarness(t *testing.T) {
	application := testCommandApp(t)

	plan, err := application.planInteractivePrompt(context.Background(), "/help")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if plan.runHarness {
		t.Fatal("/help should not invoke the harness")
	}
	if !strings.Contains(plan.output, "/review") {
		t.Fatalf("/help output missing command list: %q", plan.output)
	}
}

func TestPlanInteractivePrompt_PromptCommandRunsHarness(t *testing.T) {
	application := testCommandApp(t)

	plan, err := application.planInteractivePrompt(context.Background(), "/review")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("/review should invoke the harness with generated prompt")
	}
	if !strings.Contains(plan.prompt, "代码审查") {
		t.Fatalf("generated review prompt is unexpected: %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_UnknownSlashCommandFails(t *testing.T) {
	application := testCommandApp(t)

	_, err := application.planInteractivePrompt(context.Background(), "/missing")
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("expected unknown command error, got %v", err)
	}
}

func TestPlanInteractivePrompt_SessionRestoreRunsHarness(t *testing.T) {
	application := testCommandApp(t)
	session := types.Session{
		ID:        "abcdef123456",
		Title:     "old session",
		UpdatedAt: time.Now(),
	}
	application.CommandServices.SessionList = func() ([]types.Session, error) {
		return []types.Session{session}, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/sessions 1")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("CLI session restore command should invoke harness")
	}
	if got, _ := plan.metadata["restore_session_id"].(string); got != session.ID {
		t.Fatalf("restore_session_id = %q, want %q", got, session.ID)
	}
	if !strings.Contains(plan.prompt, "恢复会话") || !strings.Contains(plan.prompt, "已恢复的历史会话") {
		t.Fatalf("restore prompt unexpected: %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_SessionRestoreWithPrompt(t *testing.T) {
	application := testCommandApp(t)
	session := types.Session{
		ID:        "abcdef123456",
		Title:     "old session",
		UpdatedAt: time.Now(),
	}
	application.CommandServices.SessionList = func() ([]types.Session, error) {
		return []types.Session{session}, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/sessions 1 继续修复测试")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("CLI session restore command should invoke harness")
	}
	if got, _ := plan.metadata["restore_session_id"].(string); got != session.ID {
		t.Fatalf("restore_session_id = %q, want %q", got, session.ID)
	}
	if got, _ := plan.metadata["restore_prompt"].(string); got != "继续修复测试" {
		t.Fatalf("restore_prompt = %q", got)
	}
	if plan.prompt != "继续修复测试" {
		t.Fatalf("prompt = %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_GoalCommandRunsHarness(t *testing.T) {
	application := testCommandApp(t)
	application.GoalManager = goal.NewManager()
	application.CommandServices.GoalCreate = func(description string, tokenBudget uint32, sessionID string) (string, error) {
		g := application.GoalManager.Create(description, tokenBudget, 0)
		return g.ID, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/goal fix tests")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("/goal should invoke harness with generated goal prompt")
	}
	goalID, _ := plan.metadata["goal_id"].(string)
	if goalID == "" {
		t.Fatalf("goal metadata missing: %#v", plan.metadata)
	}
	if !strings.Contains(plan.prompt, "fix tests") || !strings.Contains(plan.prompt, goalID) {
		t.Fatalf("goal prompt missing description or id: %q", plan.prompt)
	}
}

func TestPlanInteractivePrompt_GoalListStaysLocal(t *testing.T) {
	application := testCommandApp(t)
	application.CommandServices.GoalList = func() []commands.GoalInfo {
		return []commands.GoalInfo{{
			ID:          "goal-1",
			Description: "listed goal",
			Status:      "paused",
		}}
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/goal list")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if plan.runHarness {
		t.Fatal("/goal list should not invoke harness")
	}
	if !strings.Contains(plan.output, "listed goal") {
		t.Fatalf("goal list output missing goal: %q", plan.output)
	}
}

func TestPlanInteractivePrompt_GoalResumeUsesRestoreSession(t *testing.T) {
	application := testCommandApp(t)
	application.CommandServices.GoalList = func() []commands.GoalInfo {
		return []commands.GoalInfo{{
			ID:          "goal-resume",
			SessionID:   "session-resume",
			Description: "resume goal",
			Status:      "paused",
		}}
	}
	application.CommandServices.GoalResume = func(id string) (commands.GoalInfo, error) {
		if id != "goal-resume" {
			t.Fatalf("id = %q", id)
		}
		return commands.GoalInfo{
			ID:          id,
			SessionID:   "session-resume",
			Description: "resume goal",
			Status:      "active",
		}, nil
	}

	plan, err := application.planInteractivePrompt(context.Background(), "/goal resume 1")
	if err != nil {
		t.Fatalf("planInteractivePrompt failed: %v", err)
	}
	if !plan.runHarness {
		t.Fatal("/goal resume should invoke harness")
	}
	if got, _ := plan.metadata["restore_session_id"].(string); got != "session-resume" {
		t.Fatalf("restore_session_id = %q", got)
	}
	if !strings.Contains(plan.prompt, "resume goal") {
		t.Fatalf("resume prompt missing description: %q", plan.prompt)
	}
}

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

	session, err := database.CreateSession(nil, "goal app")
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
	if rec.Goal.Description != "persist from app" {
		t.Fatalf("unexpected description: %q", rec.Goal.Description)
	}

	if err := application.CommandServices.GoalComplete(id); err != nil {
		t.Fatalf("GoalComplete failed: %v", err)
	}
	rec, err = database.GetGoal(id)
	if err != nil {
		t.Fatalf("GetGoal after complete failed: %v", err)
	}
	if rec.Goal.Status != goal.StatusComplete {
		t.Fatalf("status = %s, want complete", rec.Goal.Status)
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
	if err := database.SaveGoal(resumeGoal, session.ID); err != nil {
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

	session, err := database.CreateSession(nil, "goal steps")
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
	steps := rec.Goal.Steps()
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
	if err := database.SaveGoal(g, ""); err != nil {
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
	if rec.Goal.Status != goal.StatusComplete {
		t.Fatalf("status = %s, want complete", rec.Goal.Status)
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

func TestBuildServiceContextIncludesMCPSummary(t *testing.T) {
	disabled := false
	manager := mcp.NewManager(context.Background(), map[string]config.MCPServerConfig{
		"disabled": {
			Command: "unused",
			Enabled: &disabled,
		},
	})
	defer manager.Close()

	application := &App{
		Config: &config.Config{
			WorkingDir: t.TempDir(),
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
		MCPManager:     manager,
	}

	svc := application.buildServiceContext()
	if svc.MCPSummary == nil {
		t.Fatal("MCPSummary callback should be set")
	}
	summary := svc.MCPSummary()
	if summary.Configured != 1 || summary.Connected != 0 || summary.ToolCount != 0 {
		t.Fatalf("unexpected MCP summary: %#v", summary)
	}
	if len(summary.Servers) != 1 || summary.Servers[0].Name != "disabled" || summary.Servers[0].Enabled {
		t.Fatalf("unexpected MCP server summary: %#v", summary.Servers)
	}
}

func TestBuildServiceContextIncludesLSPServers(t *testing.T) {
	application := &App{
		Config: &config.Config{
			WorkingDir: t.TempDir(),
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
		LSPManager: lsp.NewManager(t.TempDir(), []lsp.ServerConfig{{
			Name:         "gopls",
			LanguageID:   "go",
			Command:      "custom-gopls",
			FilePatterns: []string{"*.go"},
			Enabled:      true,
			Source:       "project",
		}}),
	}

	svc := application.buildServiceContext()
	if svc.LSPSummary == nil {
		t.Fatal("LSPSummary callback should be set")
	}
	summary := svc.LSPSummary()
	if len(summary.Servers) != 4 {
		t.Fatalf("unexpected LSP servers: %#v", summary.Servers)
	}
	var goServer commands.LSPServerInfo
	for _, server := range summary.Servers {
		if server.Name == "gopls" {
			goServer = server
			break
		}
	}
	if goServer.Command != "custom-gopls" || goServer.LanguageID != "go" || goServer.Source != "project" || !goServer.Enabled {
		t.Fatalf("unexpected gopls summary: %#v", goServer)
	}
}

func TestLSPConfigsFromProjectConvertsExtensions(t *testing.T) {
	disabled := false
	configs := lspConfigsFromProject(map[string]config.LSPServerConfig{
		"templ": {
			Command:      "templ-lsp",
			LanguageID:   "templ",
			Extensions:   []string{".templ", "go"},
			FilePatterns: []string{"templates/*.tmpl"},
		},
		"pyright": {
			Enabled: &disabled,
		},
	})
	if len(configs) != 2 {
		t.Fatalf("configs = %#v", configs)
	}
	if configs[0].Name != "pyright" || configs[0].Enabled {
		t.Fatalf("disabled config = %#v", configs[0])
	}
	if configs[1].Name != "templ" || configs[1].Command != "templ-lsp" || configs[1].Source != "project" {
		t.Fatalf("templ config = %#v", configs[1])
	}
	want := []string{"templates/*.tmpl", "*.templ", "*.go"}
	if len(configs[1].FilePatterns) != len(want) {
		t.Fatalf("patterns = %#v, want %#v", configs[1].FilePatterns, want)
	}
	for i := range want {
		if configs[1].FilePatterns[i] != want[i] {
			t.Fatalf("patterns[%d] = %q, want %q", i, configs[1].FilePatterns[i], want[i])
		}
	}
}

func TestAllToolsIncludesMCPTools(t *testing.T) {
	manager := mcp.NewManager(context.Background(), map[string]config.MCPServerConfig{
		"fake": {
			Command: "missing-alaric-mcp-server",
		},
	})
	defer manager.Close()
	application := &App{
		Config:     &config.Config{WorkingDir: t.TempDir()},
		MCPManager: manager,
	}
	tls := application.AllTools()
	if len(tls) != len(tools.BuiltinTools(application.Config.WorkingDir)) {
		t.Fatalf("failed MCP server should not add tools: %d", len(tls))
	}
}

func TestRunScheduledGoalResumesSessionAndCompletes(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "scheduled session")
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
	if rec.Goal.Status != goal.StatusComplete {
		t.Fatalf("goal status = %s, want complete", rec.Goal.Status)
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

	scheduler.Start()
	scheduler.Tick()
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

func TestBuildServiceContextIncludesHookSummary(t *testing.T) {
	application := &App{
		Config: &config.Config{
			WorkingDir: t.TempDir(),
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
	}
	application.HookEngine.Register(hooks.Handler{
		EventName: string(hooks.EventPreToolUse),
		Command:   `echo {"outcome":"allow"}`,
		Timeout:   time.Second,
	})

	svc := application.buildServiceContext()
	if svc.HookSummary == nil {
		t.Fatal("HookSummary callback should be set")
	}
	summary := svc.HookSummary()
	if summary.TotalHandlers != 1 {
		t.Fatalf("TotalHandlers = %d, want 1", summary.TotalHandlers)
	}
	if summary.ByEvent[string(hooks.EventPreToolUse)] != 1 {
		t.Fatalf("ByEvent = %#v", summary.ByEvent)
	}
}

func TestSessionRecommendUsesRecentMessages(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	related, err := database.CreateSession(nil, "old bug")
	if err != nil {
		t.Fatalf("CreateSession related failed: %v", err)
	}
	other, err := database.CreateSession(nil, "frontend layout")
	if err != nil {
		t.Fatalf("CreateSession other failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: related.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "payment webhook retry fails"}},
	}); err != nil {
		t.Fatalf("SaveMessage related failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: other.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "adjust sidebar spacing"}},
	}); err != nil {
		t.Fatalf("SaveMessage other failed: %v", err)
	}
	application := testCommandAppWithDB(t, database)

	recs, err := application.CommandServices.SessionRecommend("webhook retry", "", 3)
	if err != nil {
		t.Fatalf("SessionRecommend failed: %v", err)
	}
	if len(recs) == 0 {
		t.Fatal("expected recommendations")
	}
	if recs[0].Session.ID != related.ID {
		t.Fatalf("top recommendation = %q, want %q: %#v", recs[0].Session.ID, related.ID, recs)
	}
}

func TestSessionRecommendMatchesCJKQueryWithoutSpaces(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	related, err := database.CreateSession(nil, "中文召回")
	if err != nil {
		t.Fatalf("CreateSession related failed: %v", err)
	}
	other, err := database.CreateSession(nil, "前端布局")
	if err != nil {
		t.Fatalf("CreateSession other failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: related.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "排查模型路由诊断和中文召回问题"}},
	}); err != nil {
		t.Fatalf("SaveMessage related failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: other.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "调整侧边栏间距和按钮状态"}},
	}); err != nil {
		t.Fatalf("SaveMessage other failed: %v", err)
	}
	application := testCommandAppWithDB(t, database)

	recs, err := application.CommandServices.SessionRecommend("中文召回", "", 3)
	if err != nil {
		t.Fatalf("SessionRecommend failed: %v", err)
	}
	if len(recs) == 0 {
		t.Fatal("expected CJK recommendations")
	}
	if recs[0].Session.ID != related.ID {
		t.Fatalf("top CJK recommendation = %q, want %q: %#v", recs[0].Session.ID, related.ID, recs)
	}
	if recs[0].Reason == "" {
		t.Fatalf("recommendation should include reason: %#v", recs[0])
	}
}

func TestBuildServiceContextIncludesSkillSummary(t *testing.T) {
	workingDir := t.TempDir()
	skillDir := filepath.Join(workingDir, ".alaric", "skills", "project-rule")
	if err := os.MkdirAll(skillDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "skill.md"), []byte(`---
name: project-rule
description: 项目规则
when_to_use: 处理本项目任务时
---
技能正文不应出现在状态摘要。
`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config: &config.Config{
			WorkingDir: workingDir,
			DataDir:    t.TempDir(),
			MaxTurns:   5,
		},
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		HookEngine:     hooks.NewEngine(),
		SkillManager:   skills.NewManager(projectSkillRoots(workingDir, nil), 4000),
	}

	svc := application.buildServiceContext()
	if svc.SkillSummary == nil {
		t.Fatal("SkillSummary callback should be set")
	}
	summary := svc.SkillSummary()
	if summary.TotalSkills != 1 {
		t.Fatalf("TotalSkills = %d, want 1", summary.TotalSkills)
	}
	if summary.ByScope["project"] != 1 {
		t.Fatalf("ByScope = %#v", summary.ByScope)
	}
	if len(summary.Skills) != 1 || summary.Skills[0].Name != "project-rule" {
		t.Fatalf("Skills = %#v", summary.Skills)
	}
	if strings.Contains(summary.Skills[0].Description, "技能正文") {
		t.Fatalf("skill summary should not expose full content: %#v", summary.Skills[0])
	}
}

func TestProjectSkillRootsCombinesDefaultAndConfigRoots(t *testing.T) {
	workingDir := t.TempDir()
	extra := filepath.Join(workingDir, "team", "skills")
	roots := projectSkillRoots(workingDir, []string{extra, extra})

	want := []string{
		filepath.Join(workingDir, ".alaric", "skills"),
		extra,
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

func TestNewHarnessInjectsProjectSkills(t *testing.T) {
	workingDir := t.TempDir()
	skillDir := filepath.Join(workingDir, ".alaric", "skills", "project-rule")
	if err := os.MkdirAll(skillDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "skill.md"), []byte(`---
name: project-rule
description: 项目规则
when_to_use: 处理本项目任务时
---
始终遵循项目级技能。
`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config: &config.Config{
			WorkingDir:          workingDir,
			MaxTurns:            5,
			MaxToolCallsPerTurn: 8,
			PermissionMode:      types.ModeAcceptEdits,
		},
		MultiProvider: provider.NewMultiProvider(),
		SkillManager:  skills.NewManager(projectSkillRoots(workingDir, nil), 4000),
	}
	application.MultiProvider.Register(appTestProvider{})
	application.MultiProvider.SetDefault(types.ProviderLocal)

	h, _, err := application.NewHarness(nil, 5)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}

	if !strings.Contains(h.SystemPrompt(), "project-rule") {
		t.Fatalf("system prompt missing skill name: %q", h.SystemPrompt())
	}
	if strings.Contains(h.SystemPrompt(), "始终遵循项目级技能") {
		t.Fatalf("system prompt should not inline skill content: %q", h.SystemPrompt())
	}
	if !strings.Contains(h.SystemPrompt(), filepath.Join("project-rule", "skill.md")) {
		t.Fatalf("system prompt missing skill path for on-demand reading: %q", h.SystemPrompt())
	}
	if !strings.Contains(h.SystemPrompt(), "详细内容按需读取") {
		t.Fatalf("system prompt missing progressive disclosure summary: %q", h.SystemPrompt())
	}
}

func TestNewHarnessUsesConfiguredPlannerRoute(t *testing.T) {
	application := &App{
		Config: &config.Config{
			WorkingDir:          t.TempDir(),
			DefaultProvider:     types.ProviderOpenAI,
			DefaultModel:        "gpt-4.1-mini",
			MaxTurns:            5,
			MaxToolCallsPerTurn: 8,
			PermissionMode:      types.ModeAcceptEdits,
			ModelRouting: config.ModelRouting{
				Enabled:  true,
				Planner:  "claude-sonnet-4-20250514",
				Executor: "gpt-4.1-mini",
			},
		},
		MultiProvider: provider.NewMultiProvider(),
	}
	application.MultiProvider.Register(appTestProvider{model: types.Model{
		ID:               "gpt-4.1-mini",
		Name:             "GPT-4.1 Mini",
		Provider:         types.ProviderOpenAI,
		APIModel:         "gpt-4.1-mini",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	}})
	application.MultiProvider.Register(appTestProvider{model: types.Model{
		ID:               "claude-sonnet-4-20250514",
		Name:             "Claude Sonnet 4",
		Provider:         types.ProviderAnthropic,
		APIModel:         "claude-sonnet-4-20250514",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	}})

	h, _, err := application.NewHarness(nil, 5)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	if got := h.Model().ID; got != "claude-sonnet-4-20250514" {
		t.Fatalf("harness model = %q, want planner route", got)
	}
}

func TestNewHarnessUsesCurrentDefaultModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer server.Close()

	application := &App{
		Config: &config.Config{
			WorkingDir:          t.TempDir(),
			DefaultProvider:     types.ProviderDeepSeek,
			DefaultModel:        "deepseek-v4-flash",
			MaxTurns:            5,
			MaxToolCallsPerTurn: 8,
			PermissionMode:      types.ModeAcceptEdits,
			Providers: map[types.ModelProvider]provider.ProviderConfig{
				types.ProviderDeepSeek: {
					Provider: types.ProviderDeepSeek,
					APIKey:   "test",
					BaseURL:  server.URL,
					Model: types.Model{
						ID:               "deepseek-v4-pro",
						Name:             "DeepSeek V4 Pro",
						Provider:         types.ProviderDeepSeek,
						APIModel:         "deepseek-v4-pro",
						ContextWindow:    131072,
						DefaultMaxTokens: 4096,
					},
				},
			},
		},
		MultiProvider: provider.NewMultiProvider(),
	}
	application.MultiProvider.Register(appTestProvider{model: types.Model{
		ID:               "deepseek-v4-pro",
		Name:             "DeepSeek V4 Pro",
		Provider:         types.ProviderDeepSeek,
		APIModel:         "deepseek-v4-pro",
		ContextWindow:    131072,
		DefaultMaxTokens: 4096,
	}})
	application.MultiProvider.SetDefault(types.ProviderDeepSeek)

	h, _, err := application.NewHarness(nil, 5)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	if got := h.Model().ID; got != "deepseek-v4-flash" {
		t.Fatalf("harness model = %q, want current default model", got)
	}
}

func TestProviderForModelRouteAppliesRouteSpecificReasoningEffort(t *testing.T) {
	var requests []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		requests = append(requests, body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer server.Close()

	application := &App{
		Config: &config.Config{
			DefaultProvider: types.ProviderOpenAI,
			DefaultModel:    "gpt-4.1",
			ModelRouting: config.ModelRouting{
				Enabled:  true,
				Planner:  "o3",
				Executor: "o4-mini",
			},
			ModelEffort: config.ModelEffort{
				Default: "low",
				Review:  "high",
				Edit:    "medium",
			},
			Providers: map[types.ModelProvider]provider.ProviderConfig{
				types.ProviderOpenAI: {
					Provider: types.ProviderOpenAI,
					APIKey:   "test",
					BaseURL:  server.URL,
				},
			},
		},
	}

	for _, route := range []config.ModelRoute{config.ModelRouteDefault, config.ModelRoutePlanner, config.ModelRouteExecutor} {
		p, _, ok := application.providerForModelRoute(route)
		if !ok {
			t.Fatalf("providerForModelRoute(%s) returned !ok", route)
		}
		if _, err := p.SendMessages(context.Background(), []types.Message{{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: "hello"}},
		}}, "", nil); err != nil {
			t.Fatalf("SendMessages(%s) failed: %v", route, err)
		}
	}

	if len(requests) != 3 {
		t.Fatalf("requests = %d, want 3", len(requests))
	}
	if _, ok := requests[0]["reasoning_effort"]; ok {
		t.Fatalf("unsupported default route should omit reasoning_effort: %#v", requests[0])
	}
	if got := requests[1]["reasoning_effort"]; got != "high" {
		t.Fatalf("planner reasoning_effort = %#v, want high; body=%#v", got, requests[1])
	}
	if got := requests[2]["reasoning_effort"]; got != "medium" {
		t.Fatalf("executor reasoning_effort = %#v, want medium; body=%#v", got, requests[2])
	}
}

func TestNewHarnessInjectsConfiguredSkillRoots(t *testing.T) {
	workingDir := t.TempDir()
	extraRoot := filepath.Join(workingDir, "team", "skills")
	skillDir := filepath.Join(extraRoot, "team-rule")
	if err := os.MkdirAll(skillDir, 0700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "skill.md"), []byte(`---
name: team-rule
description: 团队规则
---
始终遵循团队级技能。
`), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	application := &App{
		Config: &config.Config{
			WorkingDir:          workingDir,
			SkillRoots:          []string{extraRoot},
			MaxTurns:            5,
			MaxToolCallsPerTurn: 8,
			PermissionMode:      types.ModeAcceptEdits,
		},
		MultiProvider: provider.NewMultiProvider(),
		SkillManager:  skills.NewManager(projectSkillRoots(workingDir, []string{extraRoot}), 4000),
	}
	application.MultiProvider.Register(appTestProvider{})
	application.MultiProvider.SetDefault(types.ProviderLocal)

	h, _, err := application.NewHarness(nil, 5)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}

	if !strings.Contains(h.SystemPrompt(), "team-rule") {
		t.Fatalf("system prompt missing configured skill name: %q", h.SystemPrompt())
	}
	if strings.Contains(h.SystemPrompt(), "始终遵循团队级技能") {
		t.Fatalf("system prompt should not inline configured skill content: %q", h.SystemPrompt())
	}
	if !strings.Contains(h.SystemPrompt(), filepath.Join("team-rule", "skill.md")) {
		t.Fatalf("system prompt missing configured skill path for on-demand reading: %q", h.SystemPrompt())
	}
	if !strings.Contains(h.SystemPrompt(), "详细内容按需读取") {
		t.Fatalf("system prompt missing progressive disclosure summary: %q", h.SystemPrompt())
	}
}

func TestNewHarnessInjectsLSPDiagnostics(t *testing.T) {
	application := &App{
		Config: &config.Config{
			WorkingDir:          t.TempDir(),
			MaxTurns:            5,
			MaxToolCallsPerTurn: 8,
			PermissionMode:      types.ModeAcceptEdits,
		},
		MultiProvider: provider.NewMultiProvider(),
		Diagnostics: appTestDiagnostics{summary: &lsp.DiagnosticSummary{
			FileCount:  1,
			ErrorCount: 1,
			Files: []lsp.FileDiagnostics{{
				Path: "main.go",
				Errors: []lsp.Diagnostic{{
					Line:    2,
					Column:  4,
					Message: "undefined: thing",
				}},
			}},
		}},
	}
	application.MultiProvider.Register(appTestProvider{})
	application.MultiProvider.SetDefault(types.ProviderLocal)

	h, _, err := application.NewHarness(nil, 5)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}

	if !strings.Contains(h.SystemPrompt(), "LSP 诊断信息") {
		t.Fatalf("system prompt missing diagnostics header: %q", h.SystemPrompt())
	}
	if !strings.Contains(h.SystemPrompt(), "undefined: thing") {
		t.Fatalf("system prompt missing diagnostic message: %q", h.SystemPrompt())
	}
}

type appTestDiagnostics struct {
	summary *lsp.DiagnosticSummary
}

func (d appTestDiagnostics) BuildDiagnosticsSummary() *lsp.DiagnosticSummary {
	return d.summary
}

type appTestDiagnosticRefresher struct {
	calls  int
	last   types.ToolHookData
	result types.ToolResult
}

func (r *appTestDiagnosticRefresher) RefreshFromTool(ctx context.Context, data types.ToolHookData, result types.ToolResult) error {
	r.calls++
	r.last = data
	r.result = result
	return nil
}

func TestToolRuntimeRefreshesDiagnosticsAfterPostHook(t *testing.T) {
	hookEngine := hooks.NewEngine()
	hookEngine.Register(hooks.Handler{
		EventName: string(hooks.EventPostToolUse),
		Command:   `echo {"outcome":"allow"}`,
		Timeout:   time.Second,
	})
	refresher := &appTestDiagnosticRefresher{}
	runtime := &ToolRuntime{
		HookEngine:  hookEngine,
		Diagnostics: refresher,
	}

	runtime.PostToolUse(context.Background(), types.ToolHookData{
		ToolName:  "write",
		Input:     map[string]any{"file_path": "main.go"},
		SessionID: "session-1",
	}, types.ToolResult{Content: "ok"})

	if refresher.calls != 1 {
		t.Fatalf("diagnostics refresh calls = %d, want 1", refresher.calls)
	}
	if refresher.last.ToolName != "write" || refresher.last.Input["file_path"] != "main.go" {
		t.Fatalf("unexpected refresh data: %#v", refresher.last)
	}
	if refresher.result.Content != "ok" {
		t.Fatalf("unexpected result: %#v", refresher.result)
	}
}

type appTestProvider struct {
	model types.Model
}

func (appTestProvider) SendMessages(context.Context, []types.Message, string, []tools.ToolDef) (*types.ProviderResponse, error) {
	return nil, nil
}

func (appTestProvider) StreamResponse(context.Context, []types.Message, string, []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent)
	close(ch)
	return ch
}

func (p appTestProvider) Model() types.Model {
	if p.model.ID != "" {
		return p.model
	}
	return types.Model{
		ID:               types.ModelID("app-test-model"),
		Name:             "App Test",
		Provider:         types.ProviderLocal,
		APIModel:         "app-test-model",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	}
}

func (appTestProvider) SetMaxTokens(n int64) {}

func testCommandApp(t *testing.T) *App {
	t.Helper()
	svc := &commands.ServiceContext{WorkingDir: t.TempDir()}
	reg := commands.NewRegistry()
	reg.RegisterAll(commands.BuiltinCommands(svc))
	return &App{
		Config:          &config.Config{WorkingDir: svc.WorkingDir},
		CommandRegistry: reg,
		CommandServices: svc,
	}
}

func testCommandAppWithDB(t *testing.T, database *db.DB) *App {
	t.Helper()
	cfg := &config.Config{
		WorkingDir: t.TempDir(),
		DataDir:    t.TempDir(),
		MaxTurns:   5,
	}
	application := &App{
		Config:         cfg,
		DB:             database,
		MultiProvider:  provider.NewMultiProvider(),
		SandboxManager: sandbox.NewManager(sandbox.Config{Enabled: false}),
		GoalManager:    goal.NewManager(),
	}
	if err := application.loadPersistedGoals(); err != nil {
		t.Fatalf("loadPersistedGoals failed: %v", err)
	}
	application.CommandRegistry = commands.NewRegistry()
	application.CommandServices = application.buildServiceContext()
	application.CommandRegistry.RegisterAll(commands.BuiltinCommands(application.CommandServices))
	return application
}

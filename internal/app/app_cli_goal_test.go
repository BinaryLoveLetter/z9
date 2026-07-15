package app

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type cliGoalBlockingProvider struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newCLIGoalBlockingProvider() *cliGoalBlockingProvider {
	return &cliGoalBlockingProvider{started: make(chan struct{}), release: make(chan struct{})}
}

func (p *cliGoalBlockingProvider) SendMessages(context.Context, []types.Message, string, []tools.ToolDef) (*types.ProviderResponse, error) {
	return nil, nil
}

func (p *cliGoalBlockingProvider) StreamResponse(ctx context.Context, _ []types.Message, _ string, _ []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 3)
	go func() {
		defer close(ch)
		p.once.Do(func() { close(p.started) })
		select {
		case <-p.release:
			ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: "goal done"}
			ch <- types.ProviderEvent{Type: types.EventComplete, Usage: &types.TokenUsage{InputTokens: 3, OutputTokens: 2}}
		case <-ctx.Done():
			ch <- types.ProviderEvent{Type: types.EventError, Error: ctx.Err()}
		}
	}()
	return ch
}

func (p *cliGoalBlockingProvider) Model() types.Model {
	return types.Model{
		ID:               "cli-goal-blocking",
		Name:             "CLI Goal Blocking",
		Provider:         types.ProviderLocal,
		APIModel:         "cli-goal-blocking",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	}
}

func (p *cliGoalBlockingProvider) SetMaxTokens(int64) {}

func TestRunInteractiveGoalAcquiresLeaseAndPersistsHarnessStats(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "cli goal lease", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	blocking := newCLIGoalBlockingProvider()
	application := newCLIGoalTestApp(t, database, blocking)
	g := application.GoalManager.Create("cli lease goal", 1000, 0)
	g.Pause()
	if err := application.saveGoal(g, session.ID); err != nil {
		t.Fatalf("save goal: %v", err)
	}

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- application.RunInteractive(context.Background(), "/goal resume "+g.ID)
	}()
	select {
	case <-blocking.started:
	case <-time.After(2 * time.Second):
		t.Fatal("interactive harness did not start")
	}
	competing := map[string]any{"goal_id": g.ID, "run_id": "competing-cli-run"}
	leaseErr := application.beginGoalRun(competing)
	if leaseErr == nil {
		application.releaseGoalRun(g.ID, "competing-cli-run")
	}
	close(blocking.release)
	select {
	case runErr := <-runErrCh:
		if runErr != nil {
			t.Fatalf("RunInteractive failed: %v", runErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("RunInteractive did not finish")
	}
	if leaseErr == nil || !strings.Contains(leaseErr.Error(), "already running") {
		t.Fatalf("concurrent CLI run was not rejected: %v", leaseErr)
	}
	record, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("get goal: %v", err)
	}
	if record.Status != string(goal.StatusComplete) || record.TurnCount != 1 || record.TokenCount != 5 || record.LastRunID == "" {
		t.Fatalf("CLI did not persist authoritative run facts: %#v", record)
	}
}

func TestRunInteractiveGoalContinuesUntilOutcomeLimitAndReturnsIncomplete(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "cli goal outcome", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	application := newCLIGoalTestApp(t, database, appTestProvider{})
	g := application.GoalManager.Create("cli outcome goal", 1000, 0)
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

	runErr := application.RunInteractive(context.Background(), "/goal resume "+g.ID)
	if runErr == nil {
		t.Fatal("CLI must not return success when the explicit outcome remains unmet")
	}
	record, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("get goal: %v", err)
	}
	if record.Status != string(goal.StatusIncomplete) || record.IterationCount != 2 || record.TurnCount != 2 || record.LastRunID == "" {
		t.Fatalf("CLI did not synchronously iterate to the outcome limit: %#v", record)
	}
}

func newCLIGoalTestApp(t *testing.T, database *db.DB, llm provider.Provider) *App {
	t.Helper()
	application := testCommandAppWithDB(t, database)
	application.Config.MaxTurns = 3
	application.Config.MaxToolCallsPerTurn = 4
	application.Config.PermissionMode = types.ModeAcceptEdits
	application.ToolRuntime = &ToolRuntime{SandboxManager: application.SandboxManager}
	application.MultiProvider.Register(llm)
	application.MultiProvider.SetDefault(types.ProviderLocal)
	return application
}

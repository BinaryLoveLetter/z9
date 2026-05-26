package app

import (
	"context"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"testing"
)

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

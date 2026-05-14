package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type tuiTestProvider struct{}

func (tuiTestProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent)
	close(ch)
	return ch
}

func (tuiTestProvider) Model() types.Model {
	return types.Model{
		ID:               "test-model",
		Name:             "Test Model",
		APIModel:         "test-model",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	}
}

func (tuiTestProvider) SetMaxTokens(n int64) {}

func TestModelRestoreHistorySessionReplacesCurrentConversation(t *testing.T) {
	session := &types.Session{
		ID:        "session-2",
		Title:     "Restored",
		UpdatedAt: time.Now(),
	}
	restoredHarness := harness.New(tuiTestProvider{}, "system", nil, nil, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	restoredHarness.SetMessages([]types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "old question"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "old answer"}}},
	})

	model := NewModel()
	model.messages = []ChatMessage{{Role: "user", Content: "current question"}}
	svc := &commands.ServiceContext{
		SessionList: func() ([]types.Session, error) {
			return []types.Session{*session}, nil
		},
	}
	reg := commands.NewRegistry()
	reg.RegisterAll(commands.BuiltinCommands(svc))
	model.SetCommands(reg, svc)
	model.SetSessionRestorer(func(sessionID string) (*harness.Harness, *types.Session, error) {
		if sessionID != session.ID {
			t.Fatalf("sessionID = %q, want %q", sessionID, session.ID)
		}
		return restoredHarness, session, nil
	})

	updated, _ := model.handleSlashCommand("/sessions 1")
	got := updated.(*Model)
	if got.session == nil || got.session.ID != session.ID {
		t.Fatalf("session was not restored: %#v", got.session)
	}
	if len(got.messages) != 3 {
		t.Fatalf("expected restored messages plus status message, got %#v", got.messages)
	}
	if got.messages[0].Content != "old question" || got.messages[1].Content != "old answer" {
		t.Fatalf("conversation was not replaced with restored history: %#v", got.messages)
	}
	if got.messages[2].Role != "system" {
		t.Fatalf("expected restore status message, got %#v", got.messages[2])
	}
}

func TestModelGoalResumeRestoresSessionAndRunsPrompt(t *testing.T) {
	session := &types.Session{
		ID:        "session-goal",
		Title:     "Goal",
		UpdatedAt: time.Now(),
	}
	restoredHarness := harness.New(tuiTestProvider{}, "system", nil, nil, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	restoredHarness.SetMessages([]types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "previous context"}}},
	})

	model := NewModel()
	model.demoMode = true
	svc := &commands.ServiceContext{
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:          "goal-1",
				SessionID:   session.ID,
				Description: "resume tui goal",
				Status:      "paused",
			}}
		},
		GoalResume: func(id string) (commands.GoalInfo, error) {
			if id != "goal-1" {
				t.Fatalf("id = %q", id)
			}
			return commands.GoalInfo{
				ID:          id,
				SessionID:   session.ID,
				Description: "resume tui goal",
				Status:      "active",
			}, nil
		},
	}
	reg := commands.NewRegistry()
	reg.RegisterAll(commands.BuiltinCommands(svc))
	model.SetCommands(reg, svc)
	model.SetSessionRestorer(func(sessionID string) (*harness.Harness, *types.Session, error) {
		if sessionID != session.ID {
			t.Fatalf("sessionID = %q, want %q", sessionID, session.ID)
		}
		return restoredHarness, session, nil
	})

	updated, _ := model.handleSlashCommand("/goal resume 1")
	got := updated.(*Model)
	if got.session == nil || got.session.ID != session.ID {
		t.Fatalf("session was not restored: %#v", got.session)
	}
	if len(got.messages) < 2 {
		t.Fatalf("expected restored context plus resume prompt, got %#v", got.messages)
	}
	if got.messages[0].Content != "previous context" {
		t.Fatalf("restored history missing: %#v", got.messages)
	}
	if !strings.Contains(got.messages[1].Content, "resume tui goal") {
		t.Fatalf("resume prompt missing description: %#v", got.messages)
	}
}

func TestModelStatusBarIncludesSkillCount(t *testing.T) {
	model := NewModel()
	svc := &commands.ServiceContext{
		SkillSummary: func() commands.SkillSummary {
			return commands.SkillSummary{TotalSkills: 3}
		},
	}
	reg := commands.NewRegistry()
	reg.RegisterAll(commands.BuiltinCommands(svc))

	model.SetCommands(reg, svc)
	model.SetStatus("test-model", 0, 0, "connected")

	if !strings.Contains(model.statusBar, "Skills") || !strings.Contains(model.statusBar, "3") {
		t.Fatalf("status bar missing skill count: %q", model.statusBar)
	}
}

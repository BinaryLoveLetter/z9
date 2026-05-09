package tui

import (
	"context"
	"testing"
	"time"

	"github.com/z9-ai/z9/internal/commands"
	"github.com/z9-ai/z9/internal/harness"
	"github.com/z9-ai/z9/internal/tools"
	"github.com/z9-ai/z9/internal/types"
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

package app

import (
	"strings"
	"testing"

	"github.com/z9-ai/z9/internal/commands"
	"github.com/z9-ai/z9/internal/config"
	"github.com/z9-ai/z9/internal/types"
)

func TestPlanWebStart_ClearCommandIsLocal(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, "/clear")
	if plan.runHarness {
		t.Fatal("/clear should not invoke harness")
	}
	if !plan.updateSession {
		t.Fatal("/clear should update the web session")
	}
	if len(plan.sessionMessages) != 0 {
		t.Fatalf("/clear should empty session messages, got %d", len(plan.sessionMessages))
	}
	if len(plan.events) == 0 || plan.events[0]["event"] != "clear" {
		t.Fatalf("/clear should emit clear event, got %#v", plan.events)
	}
}

func TestPlanWebStart_PromptCommandContinuesToHarness(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, "/review")
	if !plan.runHarness {
		t.Fatal("/review should continue to harness with generated prompt")
	}
	if len(plan.messages) != 1 {
		t.Fatalf("expected one generated user message, got %d", len(plan.messages))
	}
	if got := textFromMessage(plan.messages[0]); !strings.Contains(got, "代码") && !strings.Contains(got, "浠ｇ爜") {
		t.Fatalf("generated prompt does not look like review prompt: %q", got)
	}
}

func TestPlanWebStart_CompactCommandCompactsSession(t *testing.T) {
	ws := &webSession{
		messages: []types.Message{
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "u1"}}},
			{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "a1"}}},
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "u2"}}},
			{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "a2"}}},
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "u3"}}},
			{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "a3"}}},
		},
	}
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", ws, "/compact")
	if plan.runHarness {
		t.Fatal("/compact should not invoke harness")
	}
	if len(ws.messages) >= 6 {
		t.Fatalf("/compact should compact session messages, got %d", len(ws.messages))
	}
	if len(plan.events) == 0 || plan.events[0]["event"] != "compact" {
		t.Fatalf("/compact should emit compact event, got %#v", plan.events)
	}
}

func textFromMessage(msg types.Message) string {
	for _, part := range msg.Parts {
		if text, ok := part.(types.TextContent); ok {
			return text.Text
		}
	}
	return ""
}

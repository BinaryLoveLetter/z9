package harness

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type researchBudgetProviderStep struct {
	text string
	call *types.ToolCall
}

type researchBudgetProviderCapture struct {
	messages []types.Message
	tools    []tools.ToolDef
}

type researchBudgetProvider struct {
	steps    []researchBudgetProviderStep
	captures []researchBudgetProviderCapture
	next     int
}

func (provider *researchBudgetProvider) StreamResponse(_ context.Context, messages []types.Message, _ string, toolDefs []tools.ToolDef) <-chan types.ProviderEvent {
	provider.captures = append(provider.captures, researchBudgetProviderCapture{
		messages: append([]types.Message(nil), messages...),
		tools:    append([]tools.ToolDef(nil), toolDefs...),
	})

	step := researchBudgetProviderStep{text: "done"}
	if provider.next < len(provider.steps) {
		step = provider.steps[provider.next]
	}
	provider.next++

	events := make(chan types.ProviderEvent, 4)
	if step.call != nil {
		events <- types.ProviderEvent{Type: types.EventContentDelta, Delta: step.text}
		events <- types.ProviderEvent{Type: types.EventToolUseStart, Tool: step.call}
	} else {
		events <- types.ProviderEvent{Type: types.EventContentDelta, Delta: step.text}
		events <- types.ProviderEvent{Type: types.EventContentStop}
	}
	events <- types.ProviderEvent{Type: types.EventComplete}
	close(events)
	return events
}

func (provider *researchBudgetProvider) Model() types.Model {
	return types.Model{
		ID: "research-budget-test", Name: "Research Budget Test", APIModel: "research-budget-test",
		ContextWindow: 128000, DefaultMaxTokens: 4096,
	}
}

func (provider *researchBudgetProvider) SetMaxTokens(int64) {}

func TestResearchObservationBudgetStopsExplorationAndKeepsSubmissionTool(t *testing.T) {
	provider := &researchBudgetProvider{steps: []researchBudgetProviderStep{
		{call: researchBudgetToolCall("snapshot-1", "mcp_playwright_browser_snapshot", nil)},
		{call: researchBudgetToolCall("report-1", "research_report_submit", nil)},
		{text: "research complete"},
	}}
	h := newResearchBudgetHarness(provider, map[string]types.ToolResult{
		"mcp_playwright_browser_snapshot": {Content: "creator page snapshot loaded"},
		"web_search":                      {Content: "search results"},
		"research_report_submit":          {Content: `{"accepted":true}`},
		"read":                            {Content: "local file"},
	})
	h.SetResearchObservationBudget(1)

	if _, err := h.Run(context.Background(), researchBudgetUserMessage("analyze this creator")); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(provider.captures) != 3 {
		t.Fatalf("provider calls = %d, want 3", len(provider.captures))
	}
	if !toolDefsContain(provider.captures[0].tools, "mcp_playwright_browser_snapshot") {
		t.Fatal("exploration tool disappeared before the budget was reached")
	}
	for _, name := range []string{"mcp_playwright_browser_snapshot", "web_search"} {
		if toolDefsContain(provider.captures[1].tools, name) {
			t.Fatalf("exploration tool %q remained after the budget was reached", name)
		}
	}
	for _, name := range []string{"research_report_submit", "read"} {
		if !toolDefsContain(provider.captures[1].tools, name) {
			t.Fatalf("required completion/core tool %q disappeared after budget exhaustion", name)
		}
	}
	if got := countMessagesContaining(provider.captures[1].messages, researchBudgetPromptMarker); got != 1 {
		t.Fatalf("next turn budget prompts = %d, want 1", got)
	}
	if got := countCapturedMessagesContaining(provider.captures, researchBudgetPromptMarker); got != 1 {
		t.Fatalf("budget prompt was not one-shot across provider turns: count=%d", got)
	}
}

func TestResearchObservationBudgetCountsOnlySuccessfulExploration(t *testing.T) {
	provider := &researchBudgetProvider{steps: []researchBudgetProviderStep{
		{call: researchBudgetToolCall("search-failed", "web_search", nil)},
		{call: researchBudgetToolCall("snapshot-ok", "mcp_playwright_browser_snapshot", nil)},
		{text: "stop"},
	}}
	h := newResearchBudgetHarness(provider, map[string]types.ToolResult{
		"web_search":                      {Error: "search unavailable", IsError: true},
		"mcp_playwright_browser_snapshot": {Content: "creator snapshot"},
		"research_report_submit":          {Content: `{"accepted":true}`},
	})
	h.SetResearchObservationBudget(1)

	if _, err := h.Run(context.Background(), researchBudgetUserMessage("research")); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(provider.captures) != 3 {
		t.Fatalf("provider calls = %d, want 3", len(provider.captures))
	}
	if countMessagesContaining(provider.captures[1].messages, researchBudgetPromptMarker) != 0 ||
		!toolDefsContain(provider.captures[1].tools, "web_search") {
		t.Fatal("failed exploration consumed the observation budget")
	}
	if countMessagesContaining(provider.captures[2].messages, researchBudgetPromptMarker) != 1 ||
		toolDefsContain(provider.captures[2].tools, "mcp_playwright_browser_snapshot") {
		t.Fatal("successful exploration did not exhaust the observation budget")
	}
}

func TestResearchObservationBudgetDoesNotCountReportSubmission(t *testing.T) {
	provider := &researchBudgetProvider{steps: []researchBudgetProviderStep{
		{call: researchBudgetToolCall("report-1", "research_report_submit", nil)},
		{text: "done"},
	}}
	h := newResearchBudgetHarness(provider, map[string]types.ToolResult{
		"mcp_playwright_browser_snapshot": {Content: "creator snapshot"},
		"research_report_submit":          {Content: `{"accepted":true}`},
	})
	h.SetResearchObservationBudget(1)

	if _, err := h.Run(context.Background(), researchBudgetUserMessage("submit")); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if countCapturedMessagesContaining(provider.captures, researchBudgetPromptMarker) != 0 {
		t.Fatal("research_report_submit incorrectly consumed the observation budget")
	}
	if !toolDefsContain(provider.captures[1].tools, "mcp_playwright_browser_snapshot") {
		t.Fatal("exploration tools were hidden after report submission")
	}
}

func TestResearchObservationBudgetResetsForEachRun(t *testing.T) {
	provider := &researchBudgetProvider{steps: []researchBudgetProviderStep{
		{call: researchBudgetToolCall("snapshot-run-1", "mcp_playwright_browser_snapshot", nil)},
		{text: "first run done"},
		{call: researchBudgetToolCall("snapshot-run-2", "mcp_playwright_browser_snapshot", nil)},
		{text: "second run done"},
	}}
	h := newResearchBudgetHarness(provider, map[string]types.ToolResult{
		"mcp_playwright_browser_snapshot": {Content: "creator snapshot"},
		"research_report_submit":          {Content: `{"accepted":true}`},
	})
	h.SetResearchObservationBudget(1)

	if _, err := h.Run(context.Background(), researchBudgetUserMessage("first run")); err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	if _, err := h.Run(context.Background(), researchBudgetUserMessage("second run")); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}
	if len(provider.captures) != 4 {
		t.Fatalf("provider calls = %d, want 4", len(provider.captures))
	}
	if !toolDefsContain(provider.captures[2].tools, "mcp_playwright_browser_snapshot") {
		t.Fatal("second Run inherited the first Run's exhausted budget")
	}
	if countMessagesContaining(provider.captures[2].messages, researchBudgetPromptMarker) != 0 {
		t.Fatal("second Run inherited the first Run's one-shot budget prompt")
	}
	if !toolDefsContain(provider.captures[3].tools, "research_report_submit") ||
		toolDefsContain(provider.captures[3].tools, "mcp_playwright_browser_snapshot") {
		t.Fatal("second Run did not enforce its own observation budget")
	}
}

func TestResearchObservationBudgetIsDisabledByDefault(t *testing.T) {
	provider := &researchBudgetProvider{steps: []researchBudgetProviderStep{
		{call: researchBudgetToolCall("snapshot-1", "mcp_playwright_browser_snapshot", nil)},
		{text: "done"},
	}}
	h := newResearchBudgetHarness(provider, map[string]types.ToolResult{
		"mcp_playwright_browser_snapshot": {Content: "creator snapshot"},
		"research_report_submit":          {Content: `{"accepted":true}`},
	})

	if _, err := h.Run(context.Background(), researchBudgetUserMessage("ordinary task")); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if countCapturedMessagesContaining(provider.captures, researchBudgetPromptMarker) != 0 {
		t.Fatal("default Harness unexpectedly enabled the research observation budget")
	}
	if !toolDefsContain(provider.captures[1].tools, "mcp_playwright_browser_snapshot") {
		t.Fatal("default Harness unexpectedly filtered exploration tools")
	}
}

func TestResearchObservationToolClassification(t *testing.T) {
	tests := []struct {
		name  string
		input map[string]any
		want  bool
	}{
		{name: "mcp_playwright_browser_navigate", want: true},
		{name: "mcp_chrome_browser_snapshot", want: true},
		{name: "mcp_browser_read", want: true},
		{name: "mcp_playwright_browser_evaluate", want: true},
		{name: "mcp_chrome_tabs", want: true},
		{name: "mcp_playwright_browser_wait_for", want: true},
		{name: "browser", input: map[string]any{"action": "read_page"}, want: true},
		{name: "browser", input: map[string]any{"action": "click"}, want: false},
		{name: "web_fetch", want: true},
		{name: "web_search", want: true},
		{name: "research_report_submit", want: false},
		{name: "read", want: false},
		{name: "mcp_playwright_browser_click", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			call := types.ToolCall{Name: test.name}
			if len(test.input) > 0 {
				call.Input, _ = json.Marshal(test.input)
			}
			if got := isResearchObservationToolCall(call); got != test.want {
				t.Fatalf("isResearchObservationToolCall(%q) = %v, want %v", test.name, got, test.want)
			}
		})
	}
}

func newResearchBudgetHarness(provider LLMProvider, results map[string]types.ToolResult) *Harness {
	registered := make([]tools.Tool, 0, len(results))
	for name, result := range results {
		registered = append(registered, stubHarnessTool{
			BaseTool: tools.NewBaseTool(name, name, true, true, nil),
			result:   result,
		})
	}
	return New(provider, "system", registered, nil, "", 12, 8, types.ModeBypass, nil)
}

func researchBudgetToolCall(id, name string, input map[string]any) *types.ToolCall {
	raw := json.RawMessage(`{}`)
	if input != nil {
		raw, _ = json.Marshal(input)
	}
	return &types.ToolCall{ID: id, Name: name, Input: raw}
}

func researchBudgetUserMessage(text string) []types.Message {
	return []types.Message{{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: text}}}}
}

func toolDefsContain(defs []tools.ToolDef, name string) bool {
	for _, def := range defs {
		if def.Name == name {
			return true
		}
	}
	return false
}

func countMessagesContaining(messages []types.Message, marker string) int {
	count := 0
	for _, message := range messages {
		for _, part := range message.Parts {
			if text, ok := part.(types.TextContent); ok && strings.Contains(text.Text, marker) {
				count++
			}
		}
	}
	return count
}

func countCapturedMessagesContaining(captures []researchBudgetProviderCapture, marker string) int {
	count := 0
	for _, capture := range captures {
		count += countMessagesContaining(capture.messages, marker)
	}
	return count
}

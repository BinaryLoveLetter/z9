package app

import (
	"context"
	"encoding/json"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/lsp"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/skills"
	"github.com/alaric-ai/alaric/internal/types"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

func TestNewHarnessForThreadPersistsEventsUnderThreadID(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "thread-bound harness", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	application := &App{
		Config: &config.Config{
			WorkingDir:          t.TempDir(),
			MaxTurns:            1,
			MaxToolCallsPerTurn: 8,
			PermissionMode:      types.ModeAcceptEdits,
		},
		DB:            database,
		MultiProvider: provider.NewMultiProvider(),
	}
	application.MultiProvider.Register(appTestProvider{})
	application.MultiProvider.SetDefault(types.ProviderLocal)

	h, _, err := application.NewHarnessForThread(&session.ID, 1, "run-thread-bound")
	if err != nil {
		t.Fatalf("NewHarnessForThread failed: %v", err)
	}
	drained := make(chan struct{})
	go func() {
		drainHarnessEvents(h.Events())
		close(drained)
	}()
	_, runErr := h.Run(context.Background(), []types.Message{{
		ID:        "thread-user-message",
		SessionID: session.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "test thread persistence"}},
	}})
	h.CloseEvents()
	<-drained
	if runErr != nil {
		t.Fatalf("harness run failed: %v", runErr)
	}

	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: "run-thread-bound",
		Type:     types.SessionEventUserMessage,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("list session events: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("thread-bound user events = %#v", events)
	}
	data, _ := events[0].Data.(map[string]any)
	if data["message_id"] != "thread-user-message" {
		t.Fatalf("persisted event = %#v", events[0])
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

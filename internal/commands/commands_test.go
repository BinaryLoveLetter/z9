package commands

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestGoalCommand_UsesServiceCallback(t *testing.T) {
	called := false
	svc := &ServiceContext{
		GoalCreate: func(description string, tokenBudget uint32, sessionID string) (string, error) {
			called = true
			if description != "修复 bug" {
				t.Fatalf("description = %q", description)
			}
			if tokenBudget != 100000 {
				t.Fatalf("tokenBudget = %d", tokenBudget)
			}
			if sessionID != "session-1" {
				t.Fatalf("sessionID = %q", sessionID)
			}
			return "goal-1", nil
		},
	}

	cmd := BuiltinCommands(svc)[0]
	result, err := cmd.Handler.Handle(context.Background(), []string{"修复", "bug"}, CommandContext{SessionID: "session-1"})
	if err != nil {
		t.Fatalf("Handle 失败: %v", err)
	}
	if !called {
		t.Fatal("GoalCreate 未被调用")
	}
	if result.Metadata["goal_id"] != "goal-1" {
		t.Fatalf("goal_id 未写入 metadata: %#v", result.Metadata)
	}
	if !strings.Contains(result.Content, "Goal ID: goal-1") || !strings.Contains(result.Content, "修复 bug") {
		t.Fatalf("goal command should generate execution prompt, got %q", result.Content)
	}
	if !ShouldRunHarness(cmd.Def, result) {
		t.Fatal("goal create should continue to harness")
	}
}

func TestGoalCommand_ListIsLocal(t *testing.T) {
	svc := &ServiceContext{
		GoalList: func() []GoalInfo {
			return []GoalInfo{{
				ID:          "goal-123456",
				SessionID:   "session-abcdef",
				Description: "历史目标",
				Status:      "paused",
				Steps: []GoalStepInfo{{
					ID:     "step-1",
					Title:  "inspect",
					Status: "complete",
				}, {
					ID:     "step-2",
					Title:  "implement",
					Status: "running",
				}},
			}}
		},
	}

	cmd := BuiltinCommands(svc)[0]
	result, err := cmd.Handler.Handle(context.Background(), []string{"list"}, CommandContext{})
	if err != nil {
		t.Fatalf("Handle 失败: %v", err)
	}
	if ShouldRunHarness(cmd.Def, result) {
		t.Fatal("/goal list should stay local")
	}
	if !strings.Contains(result.Content, "历史目标") || !strings.Contains(result.Content, "session") {
		t.Fatalf("goal list output missing details: %q", result.Content)
	}
	if !strings.Contains(result.Content, "steps: 1/2 complete") || !strings.Contains(result.Content, "implement") {
		t.Fatalf("goal list output missing step summary: %q", result.Content)
	}
}

func TestGoalCommand_StepCommandsUseServices(t *testing.T) {
	svc := &ServiceContext{
		GoalList: func() []GoalInfo {
			return []GoalInfo{{
				ID:          "goal-abcdef",
				Description: "goal",
				Status:      "active",
				Steps: []GoalStepInfo{{
					ID:     "step-abcdef",
					Title:  "inspect",
					Status: "pending",
				}},
			}}
		},
		GoalStepAdd: func(goalID string, title string) (GoalStepInfo, error) {
			if goalID != "goal-abcdef" || title != "write tests" {
				t.Fatalf("unexpected add args goal=%q title=%q", goalID, title)
			}
			return GoalStepInfo{ID: "step-new", Title: title, Status: "pending"}, nil
		},
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (GoalStepInfo, error) {
			if goalID != "goal-abcdef" || stepID != "step-abcdef" || action != "done" {
				t.Fatalf("unexpected update args goal=%q step=%q action=%q", goalID, stepID, action)
			}
			return GoalStepInfo{ID: stepID, Title: "inspect", Status: "complete"}, nil
		},
	}

	cmd := BuiltinCommands(svc)[0]
	result, err := cmd.Handler.Handle(context.Background(), []string{"step", "add", "1", "write", "tests"}, CommandContext{})
	if err != nil {
		t.Fatalf("Handle add failed: %v", err)
	}
	if ShouldRunHarness(cmd.Def, result) || !strings.Contains(result.Content, "Step added") {
		t.Fatalf("unexpected add result: %#v", result)
	}

	result, err = cmd.Handler.Handle(context.Background(), []string{"step", "done", "1", "1"}, CommandContext{})
	if err != nil {
		t.Fatalf("Handle done failed: %v", err)
	}
	if ShouldRunHarness(cmd.Def, result) || !strings.Contains(result.Content, "complete") {
		t.Fatalf("unexpected done result: %#v", result)
	}
}

func TestGoalCommand_ResumeRestoresSession(t *testing.T) {
	svc := &ServiceContext{
		GoalList: func() []GoalInfo {
			return []GoalInfo{{
				ID:          "goal-abcdef",
				SessionID:   "session-123",
				Description: "继续任务",
				Status:      "paused",
			}}
		},
		GoalResume: func(id string) (GoalInfo, error) {
			if id != "goal-abcdef" {
				t.Fatalf("id = %q", id)
			}
			return GoalInfo{
				ID:            id,
				SessionID:     "session-123",
				Description:   "继续任务",
				Status:        "active",
				TokenProgress: 25,
				TokenBudget:   9000,
			}, nil
		},
	}

	cmd := BuiltinCommands(svc)[0]
	result, err := cmd.Handler.Handle(context.Background(), []string{"resume", "1"}, CommandContext{})
	if err != nil {
		t.Fatalf("Handle 失败: %v", err)
	}
	if !ShouldRunHarness(cmd.Def, result) {
		t.Fatal("/goal resume should continue to harness")
	}
	if got, _ := result.Metadata["restore_session_id"].(string); got != "session-123" {
		t.Fatalf("restore_session_id = %q", got)
	}
	if got, _ := result.Metadata["token_budget"].(uint32); got != 9000 {
		t.Fatalf("token_budget = %d", got)
	}
	if !strings.Contains(result.Content, "继续一个已存在的 Alaric Goal") || !strings.Contains(result.Content, "继续任务") {
		t.Fatalf("resume prompt unexpected: %q", result.Content)
	}
}

func TestClearCommand_Metadata(t *testing.T) {
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(&ServiceContext{}))

	cmd, ok := reg.Get("/clear")
	if !ok {
		t.Fatal("/clear 未注册")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{})
	if err != nil {
		t.Fatalf("Handle 失败: %v", err)
	}
	if clear, _ := result.Metadata["clear"].(bool); !clear {
		t.Fatalf("/clear 应返回 clear metadata: %#v", result.Metadata)
	}
}

func TestHistoryCommandListsAndSelectsSession(t *testing.T) {
	session := types.Session{
		ID:           "abcdef123456",
		Title:        "previous task",
		MessageCount: 3,
		UpdatedAt:    time.Date(2026, 5, 10, 12, 30, 0, 0, time.UTC),
	}
	svc := &ServiceContext{
		SessionList: func() ([]types.Session, error) {
			return []types.Session{session}, nil
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/history")
	if !ok {
		t.Fatal("/history 未注册")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{SessionID: session.ID, Services: svc})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	if !strings.Contains(result.Content, "previous task") || !strings.Contains(result.Content, "消息:3") {
		t.Fatalf("history output missing session details: %s", result.Content)
	}

	cmd, ok = reg.Get("/sessions")
	if !ok {
		t.Fatal("/sessions alias 未注册")
	}
	result, err = cmd.Handler.Handle(context.Background(), []string{"1"}, CommandContext{Services: svc})
	if err != nil {
		t.Fatalf("Handle select failed: %v", err)
	}
	if got, _ := result.Metadata["restore_session_id"].(string); got != session.ID {
		t.Fatalf("restore_session_id = %q, want %q", got, session.ID)
	}

	result, err = cmd.Handler.Handle(context.Background(), []string{"1", "继续", "修复测试"}, CommandContext{Services: svc})
	if err != nil {
		t.Fatalf("Handle select with prompt failed: %v", err)
	}
	if got, _ := result.Metadata["restore_session_id"].(string); got != session.ID {
		t.Fatalf("restore_session_id = %q, want %q", got, session.ID)
	}
	if got, _ := result.Metadata["restore_prompt"].(string); got != "继续 修复测试" {
		t.Fatalf("restore_prompt = %q", got)
	}
}

func TestHistoryCommandRecommendsSessions(t *testing.T) {
	old := types.Session{
		ID:           "old-session",
		Title:        "fix payment webhook",
		MessageCount: 4,
		UpdatedAt:    time.Now().Add(-2 * time.Hour),
	}
	other := types.Session{
		ID:           "other-session",
		Title:        "write docs",
		MessageCount: 2,
		UpdatedAt:    time.Now(),
	}
	svc := &ServiceContext{
		SessionList: func() ([]types.Session, error) {
			return []types.Session{other, old}, nil
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))
	cmd, ok := reg.Get("/history")
	if !ok {
		t.Fatal("/history 未注册")
	}

	result, err := cmd.Handler.Handle(context.Background(), []string{"recommend", "payment"}, CommandContext{Services: svc})
	if err != nil {
		t.Fatalf("Handle recommend failed: %v", err)
	}
	if !strings.Contains(result.Content, "fix payment webhook") {
		t.Fatalf("recommend output missing relevant session: %s", result.Content)
	}
	if strings.Contains(result.Content, "write docs") {
		t.Fatalf("recommend output should filter unrelated sessions: %s", result.Content)
	}
}

func TestHistoryCommandShowsRecommendationsForQuery(t *testing.T) {
	related := types.Session{
		ID:           "payment-session",
		Title:        "payment retry investigation",
		MessageCount: 5,
		UpdatedAt:    time.Now(),
	}
	other := types.Session{
		ID:           "docs-session",
		Title:        "docs cleanup",
		MessageCount: 2,
		UpdatedAt:    time.Now(),
	}
	svc := &ServiceContext{
		SessionList: func() ([]types.Session, error) {
			return []types.Session{other, related}, nil
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))
	cmd, ok := reg.Get("/history")
	if !ok {
		t.Fatal("/history 未注册")
	}

	result, err := cmd.Handler.Handle(context.Background(), []string{"payment"}, CommandContext{Input: "/history payment", Services: svc})
	if err != nil {
		t.Fatalf("Handle query failed: %v", err)
	}
	if !strings.Contains(result.Content, "会话历史") || !strings.Contains(result.Content, "最相关") {
		t.Fatalf("history query should include list and recommendations: %s", result.Content)
	}
	if !strings.Contains(result.Content, "payment retry investigation") {
		t.Fatalf("history query missing recommendation: %s", result.Content)
	}
}

func TestDoctorCommandIncludesHookSummary(t *testing.T) {
	svc := &ServiceContext{
		WorkingDir:     t.TempDir(),
		PermissionMode: types.ModePlan,
		SandboxLevel:   "restricted",
		HookSummary: func() HookSummary {
			return HookSummary{
				TotalHandlers: 2,
				ByEvent: map[string]int{
					"PreToolUse":  1,
					"PostToolUse": 1,
				},
				Recent: []HookDiagnostic{{
					EventName:  "PreToolUse",
					Command:    "hook",
					Outcome:    "allow",
					DurationMS: 12,
					StartedAt:  time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC),
				}},
			}
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/doctor")
	if !ok {
		t.Fatal("/doctor 未注册")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{WorkingDir: svc.WorkingDir})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	if !strings.Contains(result.Content, "Hooks:") || !strings.Contains(result.Content, "2 已加载") {
		t.Fatalf("doctor output missing hook summary: %s", result.Content)
	}
	if !strings.Contains(result.Content, "PreToolUse") || !strings.Contains(result.Content, "最近 Hook") {
		t.Fatalf("doctor output missing hook details: %s", result.Content)
	}
}

func TestDoctorCommandIncludesSandboxSummary(t *testing.T) {
	svc := &ServiceContext{
		WorkingDir:     t.TempDir(),
		PermissionMode: types.ModePlan,
		SandboxLevel:   "platform",
		SandboxSummary: func() SandboxSummary {
			return SandboxSummary{
				Enabled:         true,
				Level:           "platform",
				Driver:          "bubblewrap",
				NativeAvailable: false,
				FallbackReason:  "bwrap not found",
			}
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/doctor")
	if !ok {
		t.Fatal("/doctor not registered")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{WorkingDir: svc.WorkingDir})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	for _, want := range []string{"bubblewrap", "false", "bwrap not found"} {
		if !strings.Contains(result.Content, want) {
			t.Fatalf("doctor output missing %q: %s", want, result.Content)
		}
	}
}

func TestDoctorCommandIncludesModelRuntimeSummary(t *testing.T) {
	svc := &ServiceContext{
		WorkingDir:      t.TempDir(),
		DefaultModel:    "gpt-4.1",
		DefaultProvider: types.ProviderOpenAI,
		PermissionMode:  types.ModePlan,
		SandboxLevel:    "restricted",
		ModelRuntime: func() ModelRuntimeSummary {
			return ModelRuntimeSummary{
				RoutingEnabled:            true,
				Route:                     "planner",
				ModelID:                   "claude-opus-4-20250514",
				Provider:                  "anthropic",
				Source:                    "planner",
				ReasoningEffortConfigured: "high",
				ReasoningEffortEffective:  "high",
				UsesMaxCompletionTokens:   false,
				SupportsReasoningEffort:   false,
				SupportsThinkingBudget:    true,
				SupportsAttachments:       true,
				Routes: []ModelRouteRuntimeSummary{{
					Route:                  "planner",
					ModelID:                "claude-opus-4-20250514",
					Provider:               "anthropic",
					Source:                 "planner",
					SupportsThinkingBudget: true,
					SupportsAttachments:    true,
				}},
			}
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/doctor")
	if !ok {
		t.Fatal("/doctor not registered")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{WorkingDir: svc.WorkingDir})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	for _, want := range []string{
		"Model routing: true",
		"Effective route: planner -> claude-opus-4-20250514 (planner)",
		"Reasoning effort: high",
		"Capabilities: max_completion_tokens=false reasoning_effort=false thinking_budget=true attachments=true",
		"Model routes:",
		"planner -> claude-opus-4-20250514 [anthropic] (planner)",
		"caps:max_completion_tokens=false reasoning_effort=false thinking_budget=true attachments=true",
	} {
		if !strings.Contains(result.Content, want) {
			t.Fatalf("doctor output missing %q: %s", want, result.Content)
		}
	}
}

func TestDoctorCommandIncludesSkillSummary(t *testing.T) {
	svc := &ServiceContext{
		WorkingDir:     t.TempDir(),
		PermissionMode: types.ModePlan,
		SandboxLevel:   "restricted",
		SkillSummary: func() SkillSummary {
			return SkillSummary{
				TotalSkills: 1,
				ByScope:     map[string]int{"project": 1},
				Skills: []SkillInfo{{
					Name:        "project-rule",
					Scope:       "project",
					Description: "项目规则",
					Path:        "/tmp/project-rule",
				}},
			}
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/doctor")
	if !ok {
		t.Fatal("/doctor 未注册")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{WorkingDir: svc.WorkingDir})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	if !strings.Contains(result.Content, "Skills:") || !strings.Contains(result.Content, "1 已加载") {
		t.Fatalf("doctor output missing skill summary: %s", result.Content)
	}
	if !strings.Contains(result.Content, "project-rule") || !strings.Contains(result.Content, "项目规则") {
		t.Fatalf("doctor output missing skill details: %s", result.Content)
	}
}

func TestDoctorCommandIncludesGoalSchedulerSummary(t *testing.T) {
	svc := &ServiceContext{
		WorkingDir:     t.TempDir(),
		PermissionMode: types.ModePlan,
		SandboxLevel:   "restricted",
		GoalScheduler: func() GoalSchedulerSummary {
			return GoalSchedulerSummary{
				State:      "running",
				Queued:     1,
				LastTickAt: time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC),
				QueuedGoals: []GoalScheduledInfo{{
					ID:          "goal-123456",
					Description: "继续后台任务",
					Status:      "paused",
					QueuedAt:    time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC),
				}},
			}
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/doctor")
	if !ok {
		t.Fatal("/doctor 未注册")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{WorkingDir: svc.WorkingDir})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	if !strings.Contains(result.Content, "Goal 调度器: running, 队列 1") {
		t.Fatalf("doctor output missing scheduler summary: %s", result.Content)
	}
	if !strings.Contains(result.Content, "继续后台任务") || !strings.Contains(result.Content, "goal-123") {
		t.Fatalf("doctor output missing queued goal: %s", result.Content)
	}
}

func TestDoctorCommandIncludesLSPSummary(t *testing.T) {
	svc := &ServiceContext{
		WorkingDir:     t.TempDir(),
		PermissionMode: types.ModePlan,
		SandboxLevel:   "restricted",
		LSPSummary: func() LSPSummary {
			return LSPSummary{
				ActiveServers: 1,
				OpenFiles:     []string{"main.go"},
				ErrorCount:    2,
				WarningCount:  1,
				Disabled:      map[string]string{"python": "not found"},
				Servers: []LSPServerInfo{{
					Name:       "gopls",
					LanguageID: "go",
					Command:    "custom-gopls",
					Enabled:    true,
					Source:     "project",
				}},
			}
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/doctor")
	if !ok {
		t.Fatal("/doctor not registered")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{WorkingDir: svc.WorkingDir})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	for _, want := range []string{"LSP:", "1 servers", "2 errors", "python", "gopls", "source:project", "custom-gopls"} {
		if !strings.Contains(result.Content, want) {
			t.Fatalf("doctor output missing %q: %s", want, result.Content)
		}
	}
}

func TestSkillsCommandShowsLoadedSkills(t *testing.T) {
	svc := &ServiceContext{
		SkillSummary: func() SkillSummary {
			return SkillSummary{
				TotalSkills: 2,
				ByScope:     map[string]int{"project": 2},
				Skills: []SkillInfo{
					{Name: "project-rule", Scope: "project", Description: "项目规则", Path: "/tmp/project-rule"},
					{Name: "team-rule", Scope: "project", Description: "团队规则", Path: "/tmp/team-rule"},
				},
			}
		},
	}
	reg := NewRegistry()
	reg.RegisterAll(BuiltinCommands(svc))

	cmd, ok := reg.Get("/skills")
	if !ok {
		t.Fatal("/skills 未注册")
	}
	result, err := cmd.Handler.Handle(context.Background(), nil, CommandContext{Services: svc})
	if err != nil {
		t.Fatalf("Handle failed: %v", err)
	}
	if !strings.Contains(result.Content, "Skills: 2 已加载") {
		t.Fatalf("skills output missing count: %s", result.Content)
	}
	if !strings.Contains(result.Content, "project-rule") || !strings.Contains(result.Content, "team-rule") {
		t.Fatalf("skills output missing names: %s", result.Content)
	}
	if result.Metadata["run_harness"] != false {
		t.Fatalf("/skills should be local only: %#v", result.Metadata)
	}
}

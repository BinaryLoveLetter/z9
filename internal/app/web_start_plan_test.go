package app

import (
	"context"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanWebStart_ClearCommandIsLocal(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "/clear"})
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

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "/review"})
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

func TestPlanWebStart_GoalCommandContinuesToHarness(t *testing.T) {
	svc := &commands.ServiceContext{
		WorkingDir: t.TempDir(),
		GoalCreate: func(description string, tokenBudget uint32, sessionID string) (string, error) {
			if description != "fix tests" {
				t.Fatalf("description = %q", description)
			}
			if sessionID != "session-1" {
				t.Fatalf("sessionID = %q", sessionID)
			}
			return "goal-1", nil
		},
	}
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: svc,
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "/goal fix tests"})
	if !plan.runHarness {
		t.Fatal("/goal should continue to harness with generated prompt")
	}
	if len(plan.messages) != 1 {
		t.Fatalf("expected one generated user message, got %d", len(plan.messages))
	}
	if got := textFromMessage(plan.messages[0]); !strings.Contains(got, "Goal ID: goal-1") || !strings.Contains(got, "fix tests") {
		t.Fatalf("generated prompt does not look like goal prompt: %q", got)
	}
	if goalID, _ := plan.metadata["goal_id"].(string); goalID != "goal-1" {
		t.Fatalf("goal metadata missing: %#v", plan.metadata)
	}
}

func TestWebCommandContextUsesConfiguredWorkingDir(t *testing.T) {
	configDir := t.TempDir()
	servicesDir := t.TempDir()
	srv := &webServer{
		cfg: &config.Config{WorkingDir: configDir},
		app: &App{CommandServices: &commands.ServiceContext{WorkingDir: servicesDir}},
	}

	ctx := srv.webCommandContext("session-1", &webSession{}, nil, "/status")

	if ctx.WorkingDir != servicesDir {
		t.Fatalf("command context working dir = %q, want command services dir %q", ctx.WorkingDir, servicesDir)
	}
	if ctx.Services == nil || ctx.Services.WorkingDir != servicesDir {
		t.Fatalf("command services copy missing working dir: %#v", ctx.Services)
	}
}

func TestWebStartMaxTurnsUsesEffectiveConfig(t *testing.T) {
	srv := &webServer{cfg: &config.Config{MaxTurns: 7}, app: &App{}}

	if got := srv.webStartMaxTurns(); got != 7 {
		t.Fatalf("webStartMaxTurns = %d, want effective config value", got)
	}
}

func TestWebStartMaxTurnsFallbackKeepsHarnessDefault(t *testing.T) {
	srv := &webServer{app: &App{}}

	if got := srv.webStartMaxTurns(); got != 0 {
		t.Fatalf("webStartMaxTurns = %d, want 0 to keep harness default", got)
	}
}

func TestInferWebTaskIntent(t *testing.T) {
	cases := []struct {
		name string
		text string
		want taskIntentKind
	}{
		{name: "code", text: "帮我修复登录页并测试", want: taskIntentDebug},
		{name: "ui", text: "看看这个页面有没有错位", want: taskIntentUI},
		{name: "validate", text: "跑一下 go test 和 build", want: taskIntentValidate},
		{name: "regression", text: "跑一下性能和架构稳定性综合回归", want: taskIntentRegress},
		{name: "doc", text: "把这段说明写成文档", want: taskIntentDocument},
		{name: "question", text: "为什么这个接口会失败？", want: taskIntentDebug},
		{name: "goal", text: "/goal 修复登录流程", want: taskIntentCode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := inferWebTaskIntent(tc.text, 0)
			if got.Kind != tc.want {
				t.Fatalf("intent = %#v, want %s", got, tc.want)
			}
			if got.Confidence == "" || got.Reason == "" {
				t.Fatalf("intent missing details: %#v", got)
			}
		})
	}
}

func TestPlanWebStart_UsesRegressionPreflightForStabilityTasks(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "跑一下性能和架构稳定性综合回归"})
	intent, ok := plan.metadata["task_intent"].(map[string]any)
	if !ok {
		t.Fatalf("task_intent metadata missing: %#v", plan.metadata)
	}
	if got := intent["kind"]; got != string(taskIntentRegress) {
		t.Fatalf("task_intent.kind = %v", got)
	}
	strategy, ok := plan.metadata["validation_strategy"].(map[string]any)
	if !ok {
		t.Fatalf("validation_strategy metadata missing: %#v", plan.metadata)
	}
	checks, ok := strategy["checks"].([]map[string]any)
	if !ok || len(checks) != 1 || checks[0]["id"] != "regression-preflight" {
		t.Fatalf("regression strategy checks = %#v", strategy["checks"])
	}
	loop, ok := plan.metadata["execution_loop"].(map[string]any)
	if !ok || loop["mode"] != "regression_preflight" {
		t.Fatalf("execution loop metadata = %#v", plan.metadata["execution_loop"])
	}
	systemText := textFromMessage(plan.messages[0])
	if !strings.Contains(systemText, ".\\scripts\\regression-preflight.ps1") {
		t.Fatalf("system prompt missing regression command: %q", systemText)
	}
}

func TestPlanWebStart_AttachesTaskIntentMetadata(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "帮我修复登录页并测试"})
	intent, ok := plan.metadata["task_intent"].(map[string]any)
	if !ok {
		t.Fatalf("task_intent metadata missing: %#v", plan.metadata)
	}
	if got := intent["kind"]; got != string(taskIntentDebug) {
		t.Fatalf("task_intent.kind = %v", got)
	}
	if _, ok := plan.metadata["validation_strategy"].(map[string]any); !ok {
		t.Fatalf("validation_strategy metadata missing: %#v", plan.metadata)
	}
}

func TestPlanWebStart_InjectsExecutionLoopForChangeTasks(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "帮我修复登录页并测试"})
	if !plan.runHarness {
		t.Fatal("change task should run harness")
	}
	if len(plan.messages) < 2 {
		t.Fatalf("expected system loop message and user message, got %d", len(plan.messages))
	}
	if plan.messages[0].Role != types.RoleSystem {
		t.Fatalf("first message role = %s, want system", plan.messages[0].Role)
	}
	systemText := textFromMessage(plan.messages[0])
	for _, want := range []string{"Alaric execution loop", "Recommended validation checks", "Final response must include"} {
		if !strings.Contains(systemText, want) {
			t.Fatalf("system execution loop missing %q: %q", want, systemText)
		}
	}
	loop, ok := plan.metadata["execution_loop"].(map[string]any)
	if !ok {
		t.Fatalf("execution_loop metadata missing: %#v", plan.metadata)
	}
	if loop["mode"] != "change_verify_retry" {
		t.Fatalf("execution loop mode = %#v", loop["mode"])
	}
}

func TestPlanWebStart_InjectsProjectStatusForExecutionLoopTasks(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	workingDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workingDir, "AGENTS.md"), []byte("rules"), 0o644); err != nil {
		t.Fatalf("write AGENTS.md: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workingDir, "README.md"), []byte("readme"), 0o644); err != nil {
		t.Fatalf("write README.md: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(workingDir, "docs"), 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	projectSummary := strings.Join([]string{
		"# 项目上下文摘要",
		"- 技术栈：Go 1.26 后端，React + Vite 前端。",
		"- 常用验证：go test -count=1 ./internal/app。",
		"- 风险边界：不要提交真实 API key、token、cookie、Bearer value、密码或 private value。",
		"- 脱敏验证：secret=SECRET_VALUE_FOR_TEST。",
	}, "\n")
	if err := os.WriteFile(filepath.Join(workingDir, "docs", "PROJECT_CONTEXT_SUMMARY.md"), []byte(projectSummary), 0o644); err != nil {
		t.Fatalf("write project summary: %v", err)
	}
	personalRules := strings.Join([]string{
		"# 个人工作约定",
		"- 文档约定：仓库内文档除专业术语外使用中文。",
		"- 修改方式：先查真实源码，再做最小改动并主动验证。",
		"- 安全边界：不要提交真实 API key、token、cookie、Bearer value、密码或 private value。",
		"- 脱敏验证：token=SECRET_VALUE_FOR_TEST。",
	}, "\n")
	if err := os.WriteFile(filepath.Join(workingDir, "docs", "PERSONAL_WORKING_RULES.md"), []byte(personalRules), 0o644); err != nil {
		t.Fatalf("write personal rules: %v", err)
	}
	runWebGitTestCommand(t, workingDir, "init")
	runWebGitTestCommand(t, workingDir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, workingDir, "config", "user.name", "Test User")
	runWebGitTestCommand(t, workingDir, "add", "AGENTS.md", "README.md", "docs/PROJECT_CONTEXT_SUMMARY.md", "docs/PERSONAL_WORKING_RULES.md")
	runWebGitTestCommand(t, workingDir, "commit", "-m", "initial")

	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	if len(plan.messages) < 3 {
		t.Fatalf("expected project status, execution loop, and user message, got %d", len(plan.messages))
	}
	if loopText := textFromMessage(plan.messages[0]); !strings.Contains(loopText, "Alaric execution loop") {
		t.Fatalf("first message should remain execution loop context: %q", loopText)
	}
	statusText := textFromMessage(plan.messages[1])
	for _, want := range []string{
		"[project status summary]",
		"Working dir:",
		"Project instructions found: AGENTS.md, README.md",
		"Local project summary: docs/PROJECT_CONTEXT_SUMMARY.md",
		"技术栈：Go 1.26 后端，React + Vite 前端。",
		"常用验证：go test -count=1 ./internal/app。",
		"Personal working rules: docs/PERSONAL_WORKING_RULES.md",
		"文档约定：仓库内文档除专业术语外使用中文。",
		"修改方式：先查真实源码，再做最小改动并主动验证。",
		"Git:",
	} {
		if !strings.Contains(statusText, want) {
			t.Fatalf("project status missing %q: %q", want, statusText)
		}
	}
	if strings.Contains(statusText, "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("project summary should be sanitized: %q", statusText)
	}
}

func TestPlanWebStart_InjectsProjectMemoryForExecutionLoopTasks(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	if err := database.WriteChronicle("style: keep responses concise", "memory", "manual", 3); err != nil {
		t.Fatalf("write memory: %v", err)
	}
	if err := database.WriteChronicle("workflow: run focused tests before broad checks", "memory", "manual", 3); err != nil {
		t.Fatalf("write workflow memory: %v", err)
	}
	if err := database.WriteChronicle("validation: last frontend build passed", "memory", "manual", 3); err != nil {
		t.Fatalf("write validation memory: %v", err)
	}
	if err := database.WriteChronicle("workflow: uncertain old workflow", "memory", "low_confidence", 99); err != nil {
		t.Fatalf("write low confidence memory: %v", err)
	}
	if err := database.WriteChronicle("deleted: __deleted__", "memory", "manual", 99); err != nil {
		t.Fatalf("write deleted memory: %v", err)
	}
	if err := database.WriteChronicle("secret: token=local-example-value", "memory", "manual", 3); err != nil {
		t.Fatalf("write secret memory: %v", err)
	}
	if err := database.WriteChronicle("style: stale value", "memory", "manual", 1); err != nil {
		t.Fatalf("write stale memory: %v", err)
	}

	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: defaultSettings()}
	srv.settings.mu.Lock()
	srv.settings.MemoryEnabled = true
	srv.settings.mu.Unlock()
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	if len(plan.messages) < 3 {
		t.Fatalf("expected project status, execution loop, and user message, got %d", len(plan.messages))
	}
	statusText := textFromMessage(plan.messages[1])
	for _, want := range []string{
		"- Project memory:",
		"preferences: style=keep responses concise",
		"validation conclusions: validation=last frontend build passed",
	} {
		if !strings.Contains(statusText, want) {
			t.Fatalf("project memory missing %q from status context: %q", want, statusText)
		}
	}
	if strings.Contains(statusText, "- Memory:") {
		t.Fatalf("project memory missing from status context: %q", statusText)
	}
	if strings.Contains(statusText, "stale value") || strings.Contains(statusText, "deleted=") {
		t.Fatalf("project memory should ignore stale or deleted entries: %q", statusText)
	}
	if strings.Contains(statusText, "uncertain old workflow") || strings.Contains(statusText, "workflow=run focused tests before broad checks") {
		t.Fatalf("project memory should not promote low confidence entries or older same-key values: %q", statusText)
	}
	if strings.Contains(statusText, "local-example-value") {
		t.Fatalf("project memory should be sanitized: %q", statusText)
	}
	if strings.Contains(statusText, "secret=token") {
		t.Fatalf("project memory should not leak raw token text: %q", statusText)
	}
}

func TestPlanWebStart_InjectsRecentRunFailureContext(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "recent run context", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-old",
		Type:      types.SessionEventRunReport,
		Data: map[string]any{
			"run_id":  "run-old",
			"status":  "done",
			"summary": "older run",
		},
	}); err != nil {
		t.Fatalf("append old report: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-new",
		Type:      types.SessionEventRunReport,
		Data: map[string]any{
			"run_id":  "run-new",
			"status":  "failed",
			"summary": "automatic validation still failed",
			"validation": map[string]any{
				"status": "failed",
			},
			"validation_failure": map[string]any{
				"id":      "go-test-short",
				"title":   "Go short tests",
				"command": "go test -short -count=1 ./...",
				"summary": "unit test failed secret=SECRET_VALUE_FOR_TEST",
			},
			"next_steps": []string{"fix go tests first"},
		},
	}); err != nil {
		t.Fatalf("append new report: %v", err)
	}

	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), session.ID, &webSession{}, webStartRequest{Message: "继续修复失败验证"})
	if len(plan.messages) < 3 {
		t.Fatalf("expected project status, execution loop, and user message, got %d", len(plan.messages))
	}
	recent, _ := plan.metadata["recent_run_context"].(map[string]any)
	failure, _ := recent["validation_failure"].(map[string]any)
	if recent["run_id"] != "run-new" || recent["next_step"] != "fix go tests first" || failure["command"] != "go test -short -count=1 ./..." {
		t.Fatalf("recent run context metadata mismatch: %#v", plan.metadata["recent_run_context"])
	}
	statusText := textFromMessage(plan.messages[1])
	for _, want := range []string{
		"Recent run: id=run-new status=failed",
		"Recent failed validation: Go short tests",
		"Recent rerun command: go test -short -count=1 ./...",
		"Recent next step: fix go tests first",
	} {
		if !strings.Contains(statusText, want) {
			t.Fatalf("recent run context missing %q: %q", want, statusText)
		}
	}
	if strings.Contains(statusText, "run-old") {
		t.Fatalf("recent run context should use latest report: %q", statusText)
	}
	if strings.Contains(statusText, "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("recent run context should be sanitized: %q", statusText)
	}
}

func TestPlanWebStart_ProjectMemoryRequiresSetting(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	if err := database.WriteChronicle("style: keep concise", "memory", "manual", 3); err != nil {
		t.Fatalf("write memory: %v", err)
	}

	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: defaultSettings()}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	statusText := textFromMessage(plan.messages[1])
	if !strings.Contains(statusText, "- Project memory:") {
		t.Fatalf("project memory should be enabled by default: %q", statusText)
	}

	srv.settings.mu.Lock()
	srv.settings.MemoryEnabled = false
	srv.settings.mu.Unlock()
	plan = srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	statusText = textFromMessage(plan.messages[1])
	if strings.Contains(statusText, "- Project memory:") {
		t.Fatalf("project memory should be disabled when turned off: %q", statusText)
	}
	// Re-enable for subsequent assertions
	srv.settings.mu.Lock()
	srv.settings.MemoryEnabled = true
	srv.settings.mu.Unlock()
	plan = srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	statusText = textFromMessage(plan.messages[1])
	if !strings.Contains(statusText, "preferences: style=keep concise") {
		t.Fatalf("project memory should appear when enabled: %q", statusText)
	}
}

func TestPlanWebStart_ProjectMemoryUsesExplicitGroupPrefix(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	if err := database.WriteChronicle("workflow.release: run release checklist", "memory", "manual", 3); err != nil {
		t.Fatalf("write memory: %v", err)
	}
	if err := database.WriteChronicle("validation.build: frontend build passed", "memory", "manual", 3); err != nil {
		t.Fatalf("write memory: %v", err)
	}

	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: defaultSettings()}
	srv.settings.mu.Lock()
	srv.settings.MemoryEnabled = true
	srv.settings.mu.Unlock()
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	statusText := textFromMessage(plan.messages[1])
	for _, want := range []string{
		"workflows: release=run release checklist",
		"validation conclusions: build=frontend build passed",
	} {
		if !strings.Contains(statusText, want) {
			t.Fatalf("project memory missing %q: %q", want, statusText)
		}
	}
}

func TestPlanWebStart_DoesNotInjectExecutionLoopForQuestions(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart(context.Background(), "session-1", &webSession{}, webStartRequest{Message: "Go channel 是什么?"})
	if !plan.runHarness {
		t.Fatal("question should still run harness")
	}
	if len(plan.messages) != 1 {
		t.Fatalf("question should not inject extra system message, got %d", len(plan.messages))
	}
	if _, ok := plan.metadata["execution_loop"]; ok {
		t.Fatalf("question should not have execution_loop metadata: %#v", plan.metadata)
	}
}

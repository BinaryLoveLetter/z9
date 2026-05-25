package app

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestPlanWebStart_ClearCommandIsLocal(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "/clear"})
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

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "/review"})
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

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "/goal fix tests"})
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

func TestInferWebTaskIntent(t *testing.T) {
	cases := []struct {
		name string
		text string
		want taskIntentKind
	}{
		{name: "code", text: "帮我修复登录页并测试", want: taskIntentDebug},
		{name: "ui", text: "看看这个页面有没有错位", want: taskIntentUI},
		{name: "validate", text: "跑一下 go test 和 build", want: taskIntentValidate},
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

func TestPlanWebStart_AttachesTaskIntentMetadata(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "帮我修复登录页并测试"})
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

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "帮我修复登录页并测试"})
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
	workingDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workingDir, "AGENTS.md"), []byte("rules"), 0o644); err != nil {
		t.Fatalf("write AGENTS.md: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workingDir, "README.md"), []byte("readme"), 0o644); err != nil {
		t.Fatalf("write README.md: %v", err)
	}
	runWebGitTestCommand(t, workingDir, "init")

	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	if len(plan.messages) < 3 {
		t.Fatalf("expected project status, execution loop, and user message, got %d", len(plan.messages))
	}
	if loopText := textFromMessage(plan.messages[0]); !strings.Contains(loopText, "Alaric execution loop") {
		t.Fatalf("first message should remain execution loop context: %q", loopText)
	}
	statusText := textFromMessage(plan.messages[1])
	for _, want := range []string{"[project status summary]", "Working dir:", "Project instructions found: AGENTS.md, README.md", "Git:"} {
		if !strings.Contains(statusText, want) {
			t.Fatalf("project status missing %q: %q", want, statusText)
		}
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
	runWebGitTestCommand(t, workingDir, "init")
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

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	if len(plan.messages) < 3 {
		t.Fatalf("expected project status, execution loop, and user message, got %d", len(plan.messages))
	}
	statusText := textFromMessage(plan.messages[1])
	for _, want := range []string{
		"- Project memory:",
		"preferences: style=keep responses concise",
		"workflows: workflow=run focused tests before broad checks",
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
	if strings.Contains(statusText, "local-example-value") {
		t.Fatalf("project memory should be sanitized: %q", statusText)
	}
	if strings.Contains(statusText, "secret=token") {
		t.Fatalf("project memory should not leak raw token text: %q", statusText)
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

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "bug debug"})
	statusText := textFromMessage(plan.messages[1])
	if strings.Contains(statusText, "- Project memory:") {
		t.Fatalf("project memory should stay disabled by default: %q", statusText)
	}

	srv.settings.mu.Lock()
	srv.settings.MemoryEnabled = true
	srv.settings.mu.Unlock()
	plan = srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "bug debug"})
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

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "bug debug"})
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

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "Go channel 是什么?"})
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

func TestInferValidationStrategy(t *testing.T) {
	tests := []struct {
		name   string
		intent taskIntent
		files  []string
		want   string
	}{
		{name: "go fix", intent: taskIntent{Kind: taskIntentDebug}, files: []string{"internal/app/web_start.go"}, want: "go-test-short"},
		{name: "frontend ui", intent: taskIntent{Kind: taskIntentUI}, files: []string{"frontend/src/App.tsx"}, want: "frontend-build"},
		{name: "docs", intent: taskIntent{Kind: taskIntentDocument}, files: []string{"docs/plan.md"}, want: "secret-scan"},
		{name: "validation", intent: taskIntent{Kind: taskIntentValidate}, files: nil, want: "frontend-lint"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := inferValidationStrategy(tt.intent, tt.files)
			if !validationContains(got, tt.want) {
				t.Fatalf("strategy %#v missing %q", got, tt.want)
			}
		})
	}
}

func TestWebExecutionSummaryEvent(t *testing.T) {
	strategy := validationStrategyPayload(validationStrategy{
		Intent: string(taskIntentDebug),
		Checks: []validationRecommendation{
			{ID: "go-test-short", Title: "Go short tests", Command: "go test -short -count=1 ./...", Reason: "unit"},
			{ID: "frontend-build", Title: "Frontend build", Command: "cd frontend && npm run build", Reason: "ui"},
		},
	})
	event := webExecutionSummaryEvent(map[string]any{
		"task_intent": map[string]any{
			"kind":       string(taskIntentDebug),
			"confidence": "high",
			"reason":     "debug terms",
		},
		"validation_strategy": strategy,
	})
	if event == nil || event["event"] != "execution_summary" {
		t.Fatalf("unexpected event: %#v", event)
	}
	data, ok := event["data"].(map[string]any)
	if !ok {
		t.Fatalf("missing data: %#v", event)
	}
	if data["intent"] != string(taskIntentDebug) || data["intent_label"] != "调试修复" || data["confidence"] != "high" {
		t.Fatalf("unexpected summary data: %#v", data)
	}
	checks, ok := data["checks"].([]map[string]any)
	if !ok || len(checks) != 2 {
		t.Fatalf("unexpected checks: %#v", data["checks"])
	}
	if _, ok := checks[0]["command"]; ok {
		t.Fatalf("summary checks should not expose command details: %#v", checks[0])
	}
}

func TestHandleStartEmitsValidationSummary(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "validation summary")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	srv := &webServer{
		app: &App{
			DB:              database,
			Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3},
			CommandRegistry: commands.NewRegistry(),
			CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
		},
		newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			if workingDir == "" {
				t.Fatal("expected working directory")
			}
			if timeout <= 0 {
				t.Fatalf("unexpected timeout: %s", timeout)
			}
			return runner
		},
	}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startBody := []byte(fmt.Sprintf(`{"session_id":"%s","message":"整理这份文档并准备提交"}`, session.ID))
	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader(startBody))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.RunID == "" {
		t.Fatalf("start response should include request and run ids: %#v", started)
	}

	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, polled.Next), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		found := false
		for _, evt := range polled.Events {
			if evt["event"] == "validation_summary" {
				found = true
				data, _ := evt["data"].(map[string]any)
				if data["status"] != "passed" {
					t.Fatalf("unexpected validation summary: %#v", evt)
				}
				break
			}
		}
		if found {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(polled.Events) == 0 {
		t.Fatal("expected events")
	}
	select {
	case ids := <-runner.ids:
		if len(ids) != 2 || ids[0] != "git-diff-check" || ids[1] != "secret-scan" {
			t.Fatalf("unexpected validation ids: %#v", ids)
		}
	default:
		t.Fatal("expected validation runner to be called")
	}
}

func TestHandleStartRunsAutoValidationAfterHarnessCompletes(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "validation order")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	srv := &webServer{
		app: &App{
			DB:              database,
			Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3},
			CommandRegistry: commands.NewRegistry(),
			CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
		},
		newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startBody := []byte(fmt.Sprintf(`{"session_id":"%s","message":"整理文档并准备提交"}`, session.ID))
	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader(startBody))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	var eventOrder []string
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s", started.RequestID), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		var polled struct {
			Events []map[string]any `json:"events"`
		}
		if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		eventOrder = eventOrder[:0]
		for _, evt := range polled.Events {
			if name, _ := evt["event"].(string); name != "" {
				eventOrder = append(eventOrder, name)
			}
		}
		if indexOf(eventOrder, "validation_start") >= 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	toolResultAt := indexOf(eventOrder, "tool_result")
	validationAt := indexOf(eventOrder, "validation_start")
	if toolResultAt < 0 || validationAt < 0 {
		t.Fatalf("expected tool_result and validation_start events, got %#v", eventOrder)
	}
	if validationAt < toolResultAt {
		t.Fatalf("validation started before harness tool result: %#v", eventOrder)
	}
	select {
	case <-runner.ids:
	case <-time.After(2 * time.Second):
		t.Fatal("expected validation runner to be called")
	}
}

func TestHandleStartIncludesHeavyValidationWhenEnabled(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "heavy validation")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.AutoRunHeavyValidation = true
	srv := &webServer{
		app: &App{
			DB:              database,
			Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3},
			CommandRegistry: commands.NewRegistry(),
			CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
		},
		settings: settings,
		newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startBody := []byte(fmt.Sprintf(`{"session_id":"%s","message":"修改前端 UI 后请完整验证构建"}`, session.ID))
	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader(startBody))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}

	select {
	case ids := <-runner.ids:
		want := []string{"frontend-lint", "frontend-build"}
		if !sameStringSet(ids, want) {
			t.Fatalf("validation ids = %#v, want set %#v", ids, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected validation runner to be called")
	}
}

func TestHandleStartRetriesOnceAfterValidationFailure(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "validation retry")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	runner := &sequentialValidationRunner{
		ids:      make(chan []string, 2),
		statuses: []release.Status{release.StatusFailed, release.StatusPassed},
	}
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.AutoRunHeavyValidation = true
	srv := &webServer{
		app: &App{
			DB:              database,
			Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3},
			CommandRegistry: commands.NewRegistry(),
			CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
		},
		settings: settings,
		newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
			fakeHarness := newFakeWebHarness()
			fakeHarness.database = database
			fakeHarness.sessionID = session.ID
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startBody := []byte(fmt.Sprintf(`{"session_id":"%s","message":"帮我修复登录页并测试"}`, session.ID))
	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader(startBody))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.RunID == "" {
		t.Fatalf("start response should include request and run ids: %#v", started)
	}

	allEvents := []map[string]any{}
	nextAfter := 0
	done := false
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, nextAfter), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		var polled struct {
			Events []map[string]any `json:"events"`
			Done   bool             `json:"done"`
			Next   int              `json:"next"`
		}
		if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		allEvents = append(allEvents, polled.Events...)
		nextAfter = polled.Next
		if polled.Done {
			done = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !done {
		t.Fatal("request should finish after retry loop")
	}
	assertEventsRunMetadata(t, allEvents, started.RunID, started.RequestID)
	if countEvents(allEvents, "execution_retry") != 1 {
		t.Fatalf("expected one execution_retry event, got %#v", eventNames(allEvents))
	}
	if countEvents(allEvents, "validation_summary") < 2 {
		t.Fatalf("expected at least two validation summaries, got %#v", eventNames(allEvents))
	}
	statuses := taskRunStatuses(allEvents)
	for _, want := range []string{"planning", "executing", "validating", "retrying", "done"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: statuses=%#v events=%#v", want, statuses, eventNames(allEvents))
		}
	}
	report := finalReportData(allEvents)
	if len(report) == 0 {
		t.Fatalf("expected final_report event, got %#v", eventNames(allEvents))
	}
	if report["status"] != "done" {
		t.Fatalf("final report status = %#v, want done: %#v", report["status"], report)
	}
	if retries, ok := webFinalReportInt(report["retry_count"]); !ok || retries != 1 {
		t.Fatalf("final report retry_count = %#v, want 1: %#v", report["retry_count"], report)
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "passed" {
		t.Fatalf("final report validation status = %#v, want passed: %#v", validation["status"], report)
	}
	storedEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventTaskRun,
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("list task run events: %v", err)
	}
	storedStatuses := taskRunStatusesFromSessionEvents(storedEvents)
	for _, want := range []string{"planning", "executing", "validating", "retrying", "done"} {
		if indexOf(storedStatuses, want) < 0 {
			t.Fatalf("persisted task_run statuses missing %q: %#v", want, storedStatuses)
		}
	}
	eventsReq := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+session.ID+"&limit=20", nil)
	eventsRR := httptest.NewRecorder()
	srv.handleSessionEvents(eventsRR, eventsReq)
	if eventsRR.Code != http.StatusOK {
		t.Fatalf("session events status: %d body=%s", eventsRR.Code, eventsRR.Body.String())
	}
	var replay struct {
		OK     bool                 `json:"ok"`
		Events []types.SessionEvent `json:"events"`
	}
	if err := json.NewDecoder(eventsRR.Body).Decode(&replay); err != nil {
		t.Fatalf("decode session events: %v", err)
	}
	if !replay.OK {
		t.Fatalf("session events should be ok: %#v", replay)
	}
	replayStatuses := taskRunStatusesFromSessionEvents(replay.Events)
	if indexOf(replayStatuses, "planning") < 0 || indexOf(replayStatuses, "done") < 0 {
		t.Fatalf("session events replay missing task_run statuses: %#v", replayStatuses)
	}
	replayReport := finalReportDataFromSessionEvents(replay.Events)
	if len(replayReport) == 0 || replayReport["status"] != "done" {
		t.Fatalf("session events replay missing final report: %#v", replay.Events)
	}
	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run report events: %v", err)
	}
	storedReport := finalReportDataFromSessionEvents(reportEvents)
	if len(storedReport) == 0 || storedReport["status"] != "done" {
		t.Fatalf("persisted run report missing done status: %#v", reportEvents)
	}
	select {
	case <-runner.ids:
	case <-time.After(2 * time.Second):
		t.Fatal("expected first validation run")
	}
	select {
	case <-runner.ids:
	case <-time.After(2 * time.Second):
		t.Fatal("expected retry validation run")
	}
}

func TestAutoValidationIDsFiltersToSafeChecks(t *testing.T) {
	ids := autoValidationIDs(map[string]any{
		"validation_strategy": map[string]any{
			"checks": []any{
				map[string]any{"id": "go-test-short", "title": "Go short tests"},
				map[string]any{"id": "git-diff-check", "title": "Git diff check"},
				map[string]any{"id": "secret-scan", "title": "Secret scan"},
			},
		},
	}, false)
	if len(ids) != 2 || ids[0] != "git-diff-check" || ids[1] != "secret-scan" {
		t.Fatalf("unexpected ids: %#v", ids)
	}
}

func TestAutoValidationIDsIncludesHeavyWhenEnabled(t *testing.T) {
	ids := autoValidationIDs(map[string]any{
		"validation_strategy": map[string]any{
			"checks": []any{
				map[string]any{"id": "go-test-short", "title": "Go short tests"},
				map[string]any{"id": "frontend-lint", "title": "Frontend lint"},
				map[string]any{"id": "frontend-build", "title": "Frontend build"},
				map[string]any{"id": "git-diff-check", "title": "Git diff check"},
			},
		},
	}, true)
	want := []string{"go-test-short", "frontend-lint", "frontend-build", "git-diff-check"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %#v, want %#v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %#v, want %#v", ids, want)
		}
	}
}

func TestPlanWebStart_AttachesImagesToNormalChatMessage(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{
		Message: "inspect this",
		Images:  []webStartImage{{URL: "data:image/png;base64,QUJD", Detail: "high"}},
	})
	if !plan.runHarness {
		t.Fatal("normal message with image should invoke harness")
	}
	if len(plan.messages) != 1 {
		t.Fatalf("expected one message, got %d", len(plan.messages))
	}
	if got := textFromMessage(plan.messages[0]); got != "inspect this" {
		t.Fatalf("text part = %q", got)
	}
	image, ok := imageFromMessage(plan.messages[0])
	if !ok || image.URL != "data:image/png;base64,QUJD" || image.Detail != "high" {
		t.Fatalf("image part missing: %#v", plan.messages[0].Parts)
	}
}

func TestPlanWebStart_RejectsImageSlashCommand(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{
		Message: "/clear",
		Images:  []webStartImage{{URL: "data:image/png;base64,QUJD"}},
	})
	if plan.runHarness {
		t.Fatal("image slash command should not invoke harness")
	}
	if len(plan.events) != 1 || plan.events[0]["event"] != "error" {
		t.Fatalf("expected error event, got %#v", plan.events)
	}
}

func TestPlanWebStart_GoalResumeRestoresSessionMessages(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal resume")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: session.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "previous context"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	svc := &commands.ServiceContext{
		WorkingDir: t.TempDir(),
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:          "goal-1",
				SessionID:   session.ID,
				Description: "resume web goal",
				Status:      "paused",
			}}
		},
		GoalResume: func(id string) (commands.GoalInfo, error) {
			return commands.GoalInfo{
				ID:          id,
				SessionID:   session.ID,
				Description: "resume web goal",
				Status:      "active",
			}, nil
		},
	}
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: svc,
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("current-session", &webSession{}, webStartRequest{Message: "/goal resume 1"})
	if !plan.runHarness {
		t.Fatal("/goal resume should continue to harness")
	}
	if plan.sessionID != session.ID {
		t.Fatalf("plan sessionID = %q, want %q", plan.sessionID, session.ID)
	}
	if len(plan.messages) != 2 {
		t.Fatalf("expected restored history plus resume prompt, got %d", len(plan.messages))
	}
	if got := textFromMessage(plan.messages[0]); got != "previous context" {
		t.Fatalf("first message = %q", got)
	}
	if got := textFromMessage(plan.messages[1]); !strings.Contains(got, "resume web goal") {
		t.Fatalf("resume prompt missing goal description: %q", got)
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

	plan := srv.planWebStart("session-1", ws, webStartRequest{Message: "/compact"})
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

func TestPlanWebStart_ExitCommandEmitsExitEvent(t *testing.T) {
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	plan := srv.planWebStart("session-1", &webSession{}, webStartRequest{Message: "/exit"})
	if plan.runHarness {
		t.Fatal("/exit should not invoke harness")
	}
	if len(plan.events) != 1 {
		t.Fatalf("expected one exit event, got %#v", plan.events)
	}
	if plan.events[0]["event"] != "exit" {
		t.Fatalf("/exit should emit exit event, got %#v", plan.events)
	}
	if _, ok := plan.events[0]["data"].(string); !ok {
		t.Fatalf("exit event should include message text, got %#v", plan.events[0]["data"])
	}
}

func TestHandleStartEmitsStatusForLocalCommand(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "status local")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	req := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"/clear"}`)))
	rr := httptest.NewRecorder()
	srv.handleStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.RunID == "" {
		t.Fatalf("start response should include request and run ids: %#v", started)
	}

	pollReq := httptest.NewRequest(http.MethodGet, "/api/poll?request_id="+started.RequestID, nil)
	pollRR := httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)

	var got struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	if err := json.NewDecoder(pollRR.Body).Decode(&got); err != nil {
		t.Fatalf("decode poll response: %v", err)
	}
	assertEventsRunMetadata(t, got.Events, started.RunID, started.RequestID)
	statusCount := 0
	for _, evt := range got.Events {
		if evt["event"] == "status" {
			statusCount++
		}
	}
	if statusCount < 2 {
		t.Fatalf("expected start and final status events, got %#v", got.Events)
	}
	statuses := taskRunStatuses(got.Events)
	if indexOf(statuses, "planning") < 0 || indexOf(statuses, "done") < 0 {
		t.Fatalf("expected planning and done task_run statuses, got %#v", statuses)
	}
	report := finalReportData(got.Events)
	if len(report) == 0 {
		t.Fatalf("expected final_report event, got %#v", eventNames(got.Events))
	}
	if report["status"] != "done" {
		t.Fatalf("local command final report status = %#v, want done: %#v", report["status"], report)
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "not_run" {
		t.Fatalf("local command validation status = %#v, want not_run: %#v", validation["status"], report)
	}
	storedEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventTaskRun,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("list task run events: %v", err)
	}
	storedStatuses := taskRunStatusesFromSessionEvents(storedEvents)
	if indexOf(storedStatuses, "planning") < 0 || indexOf(storedStatuses, "done") < 0 {
		t.Fatalf("persisted task_run statuses missing planning/done: %#v", storedStatuses)
	}
	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run report events: %v", err)
	}
	storedReport := finalReportDataFromSessionEvents(reportEvents)
	if len(storedReport) == 0 || storedReport["status"] != "done" {
		t.Fatalf("persisted run report missing done status: %#v", reportEvents)
	}

	pollReq = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, got.Next), nil)
	pollRR = httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)
	got = struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}{}
	if err := json.NewDecoder(pollRR.Body).Decode(&got); err != nil {
		t.Fatalf("decode final poll response: %v", err)
	}
	if !got.Done {
		t.Fatal("local command request should be done after events are consumed")
	}
}

func TestWebHarnessHTTPFlowPollsToolEventsAndPersistsMessages(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Harness Flow")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
		if sessionID == nil || *sessionID != session.ID {
			t.Fatalf("unexpected harness session id: %v", sessionID)
		}
		if maxTurns != 3 {
			t.Fatalf("unexpected max turns: %d", maxTurns)
		}
		return fakeHarness, session, nil
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"run tool smoke"}`)))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.SessionID != session.ID {
		t.Fatalf("unexpected start response: %#v", started)
	}

	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, polled.Next), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		if pollRR.Code != http.StatusOK {
			t.Fatalf("poll status: %d body=%s", pollRR.Code, pollRR.Body.String())
		}
		var next struct {
			Events []map[string]any `json:"events"`
			Done   bool             `json:"done"`
			Next   int              `json:"next"`
		}
		if err := json.NewDecoder(pollRR.Body).Decode(&next); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		polled.Events = append(polled.Events, next.Events...)
		polled.Done = next.Done
		polled.Next = next.Next
		if next.Done {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !polled.Done {
		t.Fatalf("harness request did not finish, events=%#v", polled.Events)
	}

	seen := map[string]bool{}
	for _, evt := range polled.Events {
		if name, _ := evt["event"].(string); name != "" {
			seen[name] = true
		}
	}
	for _, name := range []string{"status", "tool", "tool_result", "turn_done"} {
		if !seen[name] {
			t.Fatalf("expected %s event, got %#v", name, polled.Events)
		}
	}

	sessionReq := httptest.NewRequest(http.MethodGet, "/api/session?id="+session.ID, nil)
	sessionRR := httptest.NewRecorder()
	srv.handleSession(sessionRR, sessionReq)
	if sessionRR.Code != http.StatusOK {
		t.Fatalf("session status: %d body=%s", sessionRR.Code, sessionRR.Body.String())
	}
	var gotSession struct {
		Messages []webSessionMessageInfo `json:"messages"`
	}
	if err := json.NewDecoder(sessionRR.Body).Decode(&gotSession); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if len(gotSession.Messages) < 2 {
		t.Fatalf("expected user and assistant messages to persist, got %#v", gotSession.Messages)
	}
	last := gotSession.Messages[len(gotSession.Messages)-1]
	if last.Role != "assistant" || last.Content != "tool flow complete" {
		t.Fatalf("unexpected final persisted message: %#v", last)
	}
}

func TestHandleStartBindsGoalStepMetadataForPlainPrompt(t *testing.T) {
	var updates []string
	srv := &webServer{app: &App{
		CommandServices: &commands.ServiceContext{
			GoalList: func() []commands.GoalInfo {
				return []commands.GoalInfo{{
					ID:          "goal-1",
					Description: "ship tracked step",
					Status:      "active",
					Steps: []commands.GoalStepInfo{{
						ID:     "step-1",
						Title:  "run focused task",
						Status: "pending",
					}},
				}}
			},
			GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
				updates = append(updates, goalID+":"+stepID+":"+action)
				return commands.GoalStepInfo{ID: stepID, Title: "run focused task", Status: "running"}, nil
			},
		},
	}}
	ws := &webSession{}
	req := webStartRequest{Message: "run this step", SessionID: "session-1", GoalID: "goal-1", GoalStepID: "step-1", Source: "goal_step"}
	plan := srv.planWebStart("session-1", ws, req)
	if !plan.runHarness {
		t.Fatal("plain prompt should run harness")
	}
	if got, _ := plan.metadata["goal_id"].(string); got != "goal-1" {
		t.Fatalf("goal_id metadata missing: %#v", plan.metadata)
	}
	if got, _ := plan.metadata["goal_step_id"].(string); got != "step-1" {
		t.Fatalf("goal_step_id metadata missing: %#v", plan.metadata)
	}
	if run, _ := plan.metadata["goal_step_run"].(bool); !run {
		t.Fatalf("goal_step_run metadata missing: %#v", plan.metadata)
	}
	evt := srv.startGoalStepRun(plan.metadata)
	if evt == nil || evt["event"] != "goal_update" {
		t.Fatalf("expected goal_update event, got %#v", evt)
	}
	if len(updates) != 1 || updates[0] != "goal-1:step-1:start" {
		t.Fatalf("unexpected step updates: %#v", updates)
	}
}

func TestPlanWebStart_ClearCommandClearsDBMessages(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "clear db")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: session.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "will clear"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))
	ws := &webSession{
		messages: []types.Message{{
			Role:      types.RoleUser,
			SessionID: session.ID,
			Parts:     []types.ContentPart{types.TextContent{Text: "will clear"}},
		}},
	}

	plan := srv.planWebStart(session.ID, ws, webStartRequest{Message: "/clear"})
	if !plan.updateSession || len(plan.sessionMessages) != 0 {
		t.Fatalf("expected clear plan, got %#v", plan)
	}

	messages, err := database.GetMessages(session.ID)
	if err != nil {
		t.Fatalf("get messages: %v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("expected DB messages to be cleared, got %d", len(messages))
	}
}

func TestHandleStartReplacesStaleSessionID(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: t.TempDir()},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: t.TempDir()},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	req := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"missing","message":"/clear"}`)))
	rr := httptest.NewRecorder()
	srv.handleStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.SessionID == "" || got.SessionID == "missing" {
		t.Fatalf("expected replacement session id, got %q", got.SessionID)
	}
	if _, err := database.GetSession(got.SessionID); err != nil {
		t.Fatalf("replacement session should exist in DB: %v", err)
	}
}

func TestHandleStartRejectsOversizedBody(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodPost, "/api/start", strings.NewReader(strings.Repeat("x", 6*1024*1024+1)))
	rr := httptest.NewRecorder()

	srv.handleStart(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request for oversized body, got %d", rr.Code)
	}
}

func TestHandleGitHubCommentStartDryRunBuildsLocalPrompt(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	body := `{
		"dry_run": true,
		"task": {
			"id": "discussion-1",
			"path": "internal/app/web_start.go",
			"line": 42,
			"comment": "Please handle nil input.",
			"author": "reviewer",
			"url": "https://github.com/owner/repo/pull/1#discussion_r1",
			"source": "review_comment"
		}
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/github/comment/start", strings.NewReader(body))
	rr := httptest.NewRecorder()

	srv.handleGitHubCommentStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK          bool `json:"ok"`
		DryRun      bool `json:"dry_run"`
		RemoteWrite bool `json:"remote_write"`
		Task        struct {
			Path    string `json:"path"`
			Prompt  string `json:"prompt"`
			Comment string `json:"comment"`
		} `json:"task"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.DryRun || got.RemoteWrite {
		t.Fatalf("unexpected dry-run response: %#v", got)
	}
	if got.Task.Path != "internal/app/web_start.go" {
		t.Fatalf("expected normalized path, got %q", got.Task.Path)
	}
	for _, want := range []string{"Please handle nil input.", "不要推送", "不要回复远端评论", "运行相关验证"} {
		if !strings.Contains(got.Task.Prompt, want) {
			t.Fatalf("prompt missing %q: %s", want, got.Task.Prompt)
		}
	}
}

func TestHandleGitHubCommentStartRejectsUnsafePath(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodPost, "/api/github/comment/start", strings.NewReader(`{
		"task": {"path": "../secret.txt", "comment": "fix this"}
	}`))
	rr := httptest.NewRecorder()

	srv.handleGitHubCommentStart(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGitHubCommentStartDelegatesToStartFlow(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "github comment")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	called := make(chan struct{}, 1)
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	workingDir := t.TempDir()
	srv := &webServer{
		app: &App{
			DB:     database,
			Config: &config.Config{WorkingDir: workingDir, MaxTurns: 3},
		},
		newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
			select {
			case called <- struct{}{}:
			default:
			}
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/github/comment/start", strings.NewReader(`{
		"session_id": "`+session.ID+`",
		"task": {
			"id": "discussion-2",
			"path": "internal/app/web_phase_handlers.go",
			"line": 12,
			"comment": "Please add a regression test.",
			"author": "reviewer"
		}
	}`))
	rr := httptest.NewRecorder()

	srv.handleGitHubCommentStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("expected github comment task to create the normal web harness")
	}
	var got struct {
		OK          bool   `json:"ok"`
		RequestID   string `json:"request_id"`
		RunID       string `json:"run_id"`
		SessionID   string `json:"session_id"`
		RemoteWrite bool   `json:"remote_write"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.RequestID == "" || got.RunID == "" || got.SessionID != session.ID || got.RemoteWrite {
		t.Fatalf("unexpected start response: %#v", got)
	}

	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", got.RequestID, polled.Next), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		for _, evt := range polled.Events {
			if evt["event"] == "final_report" {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected final_report event for delegated start flow, last poll=%#v", polled)
}

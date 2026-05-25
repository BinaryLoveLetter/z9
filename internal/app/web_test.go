package app

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/worktree"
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
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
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
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}

	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	allEvents := []map[string]any{}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, polled.Next), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		allEvents = append(allEvents, polled.Events...)
		if polled.Done {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !polled.Done {
		t.Fatal("request should finish after retry loop")
	}
	if countEvents(allEvents, "execution_retry") != 1 {
		t.Fatalf("expected one execution_retry event, got %#v", eventNames(allEvents))
	}
	if countEvents(allEvents, "validation_summary") < 2 {
		t.Fatalf("expected at least two validation summaries, got %#v", eventNames(allEvents))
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

func sameStringSet(got []string, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	counts := make(map[string]int, len(want))
	for _, v := range got {
		counts[v]++
	}
	for _, v := range want {
		if counts[v] == 0 {
			return false
		}
		counts[v]--
	}
	return true
}

func indexOf(items []string, want string) int {
	for i, item := range items {
		if item == want {
			return i
		}
	}
	return -1
}

func validationContains(strategy validationStrategy, id string) bool {
	for _, check := range strategy.Checks {
		if check.ID == id {
			return true
		}
	}
	return false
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

func textFromMessage(msg types.Message) string {
	for _, part := range msg.Parts {
		if text, ok := part.(types.TextContent); ok {
			return text.Text
		}
	}
	return ""
}

func imageFromMessage(msg types.Message) (types.ImageURLContent, bool) {
	for _, part := range msg.Parts {
		if image, ok := part.(types.ImageURLContent); ok {
			return image, true
		}
	}
	return types.ImageURLContent{}, false
}

func TestWebPermissionBroker_AllowsSessionAndSkipsSecondPrompt(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "web permission")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	ws := &webSession{permissionAllows: make(map[string]struct{})}
	pr := &pollRequest{}
	broker := newWebPermissionBroker("req_1", session.ID, pr, ws, database)

	resultCh := make(chan types.PermissionDecision, 1)
	data := types.PermissionRequestData{
		ToolName: "write",
		Input: map[string]any{
			"file_path": "hello.txt",
			"content":   "hello",
		},
		Reason: "write requires confirmation",
	}

	go func() {
		resultCh <- broker.RequestPermission(context.Background(), data)
	}()

	permEvent := waitPermissionEvent(t, pr)
	permData := permEvent["data"].(map[string]any)
	permID, _ := permData["id"].(string)
	if permID == "" {
		t.Fatal("expected permission id")
	}
	if got := permData["request_id"]; got != "req_1" {
		t.Fatalf("unexpected request id: %#v", got)
	}
	diff, ok := permData["diff"].(*webPermissionDiff)
	if !ok || diff.Kind != "write" || diff.File != "hello.txt" {
		t.Fatalf("expected write diff in permission event, got %#v", permData["diff"])
	}

	if !pr.resolvePermission(permID, types.PermissionDecision{Behavior: "allow", Reason: "approved for session"}, true) {
		t.Fatal("permission request should resolve")
	}
	resolved := waitEventType(t, pr, "permission_resolved")
	resolvedData := resolved["data"].(map[string]any)
	if resolvedData["id"] != permID || resolvedData["action"] != "allow_session" || resolvedData["status"] != "resolved" || resolvedData["allowed"] != true {
		t.Fatalf("unexpected permission resolution event: %#v", resolvedData)
	}

	select {
	case decision := <-resultCh:
		if decision.Behavior != "allow" {
			t.Fatalf("unexpected decision: %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission request did not resolve")
	}

	if !ws.hasPermission(webPermissionKey(data)) {
		t.Fatal("session permission should be cached")
	}
	allowed, err := database.HasSessionPermission(session.ID, webPermissionKey(data))
	if err != nil {
		t.Fatalf("HasSessionPermission failed: %v", err)
	}
	if !allowed {
		t.Fatal("session permission should be persisted")
	}

	decision := broker.RequestPermission(context.Background(), data)
	if decision.Behavior != "allow" || decision.Reason != "allowed for session" {
		t.Fatalf("expected cached session allow, got %#v", decision)
	}
}

func TestWebPermissionBroker_LoadsPersistedSessionPermission(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "persisted permission")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	data := types.PermissionRequestData{
		ToolName: "bash",
		Input:    map[string]any{"command": "npm install"},
	}
	key := webPermissionKey(data)
	if err := database.SaveSessionPermission(session.ID, key); err != nil {
		t.Fatalf("SaveSessionPermission failed: %v", err)
	}

	ws := &webSession{permissionAllows: make(map[string]struct{})}
	pr := &pollRequest{}
	broker := newWebPermissionBroker("req_2", session.ID, pr, ws, database)

	decision := broker.RequestPermission(context.Background(), data)
	if decision.Behavior != "allow" || decision.Reason != "allowed for session" {
		t.Fatalf("expected persisted session allow, got %#v", decision)
	}
	if !ws.hasPermission(key) {
		t.Fatal("persisted permission should be warmed into memory cache")
	}
	pr.mu.Lock()
	eventCount := len(pr.events)
	pr.mu.Unlock()
	if eventCount != 0 {
		t.Fatalf("persisted permission should not prompt, got events: %d", eventCount)
	}
}

func TestWebPermissionDiffForEditAndPatch(t *testing.T) {
	editDiff := webPermissionDiffFor(types.PermissionRequestData{
		ToolName: "edit",
		Input: map[string]any{
			"file_path":  "main.go",
			"old_string": "old\nline",
			"new_string": "new\nline",
		},
	})
	if editDiff == nil || editDiff.Kind != "edit" || editDiff.File != "main.go" {
		t.Fatalf("unexpected edit diff: %#v", editDiff)
	}
	if len(editDiff.Lines) != 4 {
		t.Fatalf("expected 4 diff lines, got %#v", editDiff.Lines)
	}
	if editDiff.Lines[0].Type != "remove" || editDiff.Lines[0].Text != "old" {
		t.Fatalf("unexpected first edit diff line: %#v", editDiff.Lines[0])
	}
	if editDiff.Lines[2].Type != "add" || editDiff.Lines[2].Text != "new" {
		t.Fatalf("unexpected added edit diff line: %#v", editDiff.Lines[2])
	}

	patchDiff := webPermissionDiffFor(types.PermissionRequestData{
		ToolName: "patch",
		Input: map[string]any{
			"file_path":      "main.go",
			"change_context": "func main()",
			"old_lines":      []any{"fmt.Println(\"old\")"},
			"new_lines":      []any{"fmt.Println(\"new\")"},
		},
	})
	if patchDiff == nil || patchDiff.Kind != "patch" || patchDiff.File != "main.go" {
		t.Fatalf("unexpected patch diff: %#v", patchDiff)
	}
	if len(patchDiff.Lines) != 3 {
		t.Fatalf("expected context, remove, add lines, got %#v", patchDiff.Lines)
	}
	if patchDiff.Lines[0].Type != "context" || !strings.Contains(patchDiff.Lines[0].Text, "func main") {
		t.Fatalf("unexpected patch context line: %#v", patchDiff.Lines[0])
	}
}

func TestHandlePermissionEndpoint(t *testing.T) {
	srv := &webServer{}
	pr := &pollRequest{}
	reqID := "req_42"
	srv.requests.Store(reqID, pr)

	decisionCh := make(chan types.PermissionDecision, 1)
	perm := &webPermissionRequest{
		id:       "perm_1",
		response: decisionCh,
	}
	pr.registerPermission(perm)

	body, _ := json.Marshal(map[string]string{
		"request_id":    reqID,
		"permission_id": "perm_1",
		"action":        "allow",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/permission", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	srv.handlePermission(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	select {
	case decision := <-decisionCh:
		if decision.Behavior != "allow" {
			t.Fatalf("unexpected decision: %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission decision was not delivered")
	}
}

func TestHandlePermissionAllowOnceDoesNotCacheSession(t *testing.T) {
	srv := &webServer{}
	pr := &pollRequest{}
	reqID := "req_43"
	srv.requests.Store(reqID, pr)

	ws := &webSession{permissionAllows: make(map[string]struct{})}
	decisionCh := make(chan types.PermissionDecision, 1)
	perm := &webPermissionRequest{
		id:         "perm_2",
		sessionKey: "session-key",
		response:   decisionCh,
		allowSession: func(key string) error {
			ws.allowPermission(key)
			return nil
		},
	}
	pr.registerPermission(perm)

	body, _ := json.Marshal(map[string]string{
		"request_id":    reqID,
		"permission_id": "perm_2",
		"action":        "allow",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/permission", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	srv.handlePermission(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	if ws.hasPermission("session-key") {
		t.Fatal("allow once should not cache a session permission")
	}
}

func TestHandleStatus(t *testing.T) {
	workingDir := t.TempDir()
	svc := &commands.ServiceContext{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("demo-model"),
		DefaultProvider: types.ModelProvider("local"),
		PermissionMode:  types.ModePlan,
		SandboxLevel:    "restricted",
		MaxTurns:        12,
		ModelRuntime: func() commands.ModelRuntimeSummary {
			return commands.ModelRuntimeSummary{
				RoutingEnabled:            true,
				Route:                     "default",
				ModelID:                   "o3",
				Provider:                  "openai",
				Source:                    "default",
				ReasoningEffortConfigured: "high",
				ReasoningEffortEffective:  "high",
				UsesMaxCompletionTokens:   true,
				SupportsReasoningEffort:   true,
			}
		},
		SandboxSummary: func() commands.SandboxSummary {
			return commands.SandboxSummary{
				Enabled:         true,
				Level:           "platform",
				Driver:          "bubblewrap",
				NativeAvailable: false,
				FallbackReason:  "bwrap not found",
			}
		},
		HookSummary: func() commands.HookSummary {
			return commands.HookSummary{
				TotalHandlers: 1,
				ByEvent:       map[string]int{"PreToolUse": 1},
				Handlers: []commands.HookHandlerInfo{{
					EventName: "PreToolUse",
					Command:   "hook",
					Timeout:   "1s",
				}},
				Recent: []commands.HookDiagnostic{{
					EventName:  "PreToolUse",
					Outcome:    "allow",
					DurationMS: 9,
				}},
			}
		},
		SkillSummary: func() commands.SkillSummary {
			return commands.SkillSummary{
				TotalSkills: 1,
				ByScope:     map[string]int{"project": 1},
				Skills: []commands.SkillInfo{{
					Name:        "project-rule",
					Path:        workingDir + "/.z9/skills/project-rule",
					Scope:       "project",
					Description: "项目规则",
					WhenToUse:   "处理本项目任务时",
				}},
			}
		},
		GoalScheduler: func() commands.GoalSchedulerSummary {
			return commands.GoalSchedulerSummary{
				State:  "running",
				Queued: 2,
				QueuedGoals: []commands.GoalScheduledInfo{{
					ID:          "queued-goal",
					Description: "queued task",
					Status:      "paused",
					QueuedAt:    time.Now(),
				}},
			}
		},
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:            "goal-active",
				SessionID:     "session-1",
				Description:   "active web goal",
				Status:        "active",
				TokenProgress: 12.5,
				TokenCount:    125,
				TokenBudget:   1000,
				Checkpoint:    100,
				HasCheckpoint: true,
				LastActiveAt:  time.Now(),
				Steps: []commands.GoalStepInfo{{
					ID:     "step-active",
					Title:  "inspect web",
					Status: "running",
				}},
			}}
		},
		LSPSummary: func() commands.LSPSummary {
			return commands.LSPSummary{
				ActiveServers: 1,
				OpenFiles:     []string{workingDir + "/main.go"},
				ErrorCount:    2,
				WarningCount:  1,
				Servers: []commands.LSPServerInfo{{
					Name:         "gopls",
					LanguageID:   "go",
					Command:      "custom-gopls",
					Enabled:      true,
					Source:       "project",
					FilePatterns: []string{"*.go"},
				}},
				Diagnostics: []commands.LSPDiagnostic{{
					File:     workingDir + "/main.go",
					Line:     10,
					Column:   2,
					Severity: "error",
					Message:  "undefined: thing",
				}},
			}
		},
		MCPSummary: func() commands.MCPSummary {
			return commands.MCPSummary{
				Configured:    1,
				Connected:     1,
				ToolCount:     2,
				ResourceCount: 1,
				PromptCount:   1,
				Servers: []commands.MCPServerInfo{{
					Name:          "filesystem",
					Command:       "mcp-server",
					Enabled:       true,
					Connected:     true,
					ToolCount:     2,
					ResourceCount: 1,
					PromptCount:   1,
					ServerName:    "fs",
					Version:       "1.0",
				}},
			}
		},
	}
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: svc,
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()

	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var got struct {
		Model          string `json:"model"`
		Provider       string `json:"provider"`
		WorkingDir     string `json:"working_dir"`
		PermissionMode string `json:"permission_mode"`
		SandboxLevel   string `json:"sandbox_level"`
		MaxTurns       int    `json:"max_turns"`
		ModelRuntime   struct {
			RoutingEnabled            bool   `json:"routing_enabled"`
			Route                     string `json:"route"`
			ModelID                   string `json:"model_id"`
			Provider                  string `json:"provider"`
			Source                    string `json:"source"`
			ReasoningEffortConfigured string `json:"reasoning_effort_configured"`
			ReasoningEffortEffective  string `json:"reasoning_effort_effective"`
			UsesMaxCompletionTokens   bool   `json:"uses_max_completion_tokens"`
			SupportsReasoningEffort   bool   `json:"supports_reasoning_effort"`
			Routes                    []struct {
				Route                   string `json:"route"`
				ModelID                 string `json:"model_id"`
				Provider                string `json:"provider"`
				Source                  string `json:"source"`
				UsesMaxCompletionTokens bool   `json:"uses_max_completion_tokens"`
				SupportsReasoningEffort bool   `json:"supports_reasoning_effort"`
			} `json:"routes"`
		} `json:"model_runtime"`
		Commands []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Type        string `json:"type"`
			Category    string `json:"category"`
		} `json:"commands"`
		Hooks           commands.HookSummary          `json:"hooks"`
		Skills          commands.SkillSummary         `json:"skills"`
		Sandbox         commands.SandboxSummary       `json:"sandbox"`
		LSP             commands.LSPSummary           `json:"lsp"`
		MCP             commands.MCPSummary           `json:"mcp"`
		GoalScheduler   commands.GoalSchedulerSummary `json:"goal_scheduler"`
		Goals           []commands.GoalInfo           `json:"goals"`
		Git             webGitSummary                 `json:"git"`
		Logs            webLogSummary                 `json:"logs"`
		AgentGovernance webAgentGovernance            `json:"agent_governance"`
		Credentials     webCredentialSummary          `json:"credentials"`
		History         webHistorySummary             `json:"history"`
		Vision          types.VisionCapabilities      `json:"vision"`
		Desktop         desktop.Capabilities          `json:"desktop"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}

	if got.Model != string(svc.DefaultModel) {
		t.Fatalf("unexpected model: %q", got.Model)
	}
	if got.Provider != string(svc.DefaultProvider) {
		t.Fatalf("unexpected provider: %q", got.Provider)
	}
	if got.WorkingDir != workingDir {
		t.Fatalf("unexpected working dir: %q", got.WorkingDir)
	}
	if got.PermissionMode != string(svc.PermissionMode) {
		t.Fatalf("unexpected permission mode: %q", got.PermissionMode)
	}
	if got.SandboxLevel != svc.SandboxLevel {
		t.Fatalf("unexpected sandbox level: %q", got.SandboxLevel)
	}
	if got.Sandbox.Driver != "bubblewrap" || got.Sandbox.FallbackReason != "bwrap not found" {
		t.Fatalf("unexpected sandbox summary: %#v", got.Sandbox)
	}
	if got.MaxTurns != svc.MaxTurns {
		t.Fatalf("unexpected max turns: %d", got.MaxTurns)
	}
	if got.ModelRuntime.ModelID != "o3" || got.ModelRuntime.ReasoningEffortEffective != "high" {
		t.Fatalf("unexpected model runtime summary: %+v", got.ModelRuntime)
	}
	if !got.ModelRuntime.UsesMaxCompletionTokens || !got.ModelRuntime.SupportsReasoningEffort {
		t.Fatalf("unexpected model runtime capabilities: %+v", got.ModelRuntime)
	}
	if len(got.ModelRuntime.Routes) != 0 {
		t.Fatalf("service-provided model runtime should be passed through unchanged, got routes: %+v", got.ModelRuntime.Routes)
	}
	if got.Hooks.TotalHandlers != 1 {
		t.Fatalf("unexpected hook count: %d", got.Hooks.TotalHandlers)
	}
	if got.Hooks.ByEvent["PreToolUse"] != 1 {
		t.Fatalf("unexpected hook event counts: %#v", got.Hooks.ByEvent)
	}
	if len(got.Hooks.Recent) != 1 || got.Hooks.Recent[0].Outcome != "allow" {
		t.Fatalf("unexpected hook diagnostics: %#v", got.Hooks.Recent)
	}
	if got.Skills.TotalSkills != 1 {
		t.Fatalf("unexpected skill count: %d", got.Skills.TotalSkills)
	}
	if got.Skills.ByScope["project"] != 1 {
		t.Fatalf("unexpected skill scopes: %#v", got.Skills.ByScope)
	}
	if len(got.Skills.Skills) != 1 || got.Skills.Skills[0].Name != "project-rule" {
		t.Fatalf("unexpected skills: %#v", got.Skills.Skills)
	}
	if got.GoalScheduler.State != "running" || got.GoalScheduler.Queued != 2 {
		t.Fatalf("unexpected goal scheduler: %#v", got.GoalScheduler)
	}
	if len(got.GoalScheduler.QueuedGoals) != 1 || got.GoalScheduler.QueuedGoals[0].ID != "queued-goal" {
		t.Fatalf("unexpected queued goals: %#v", got.GoalScheduler.QueuedGoals)
	}
	if len(got.Goals) != 1 || got.Goals[0].ID != "goal-active" || got.Goals[0].TokenBudget != 1000 || !got.Goals[0].HasCheckpoint {
		t.Fatalf("unexpected goals: %#v", got.Goals)
	}
	if len(got.Goals[0].Steps) != 1 || got.Goals[0].Steps[0].Title != "inspect web" {
		t.Fatalf("unexpected goal steps: %#v", got.Goals[0].Steps)
	}
	if got.LSP.ActiveServers != 1 || got.LSP.ErrorCount != 2 || got.LSP.WarningCount != 1 {
		t.Fatalf("unexpected lsp summary: %#v", got.LSP)
	}
	if len(got.LSP.Diagnostics) != 1 || got.LSP.Diagnostics[0].Severity != "error" {
		t.Fatalf("unexpected lsp diagnostics: %#v", got.LSP.Diagnostics)
	}
	if len(got.LSP.Servers) != 1 || got.LSP.Servers[0].Name != "gopls" || got.LSP.Servers[0].Source != "project" {
		t.Fatalf("unexpected lsp servers: %#v", got.LSP.Servers)
	}
	if got.MCP.Configured != 1 || got.MCP.Connected != 1 || got.MCP.ToolCount != 2 {
		t.Fatalf("unexpected mcp summary: %#v", got.MCP)
	}
	if len(got.MCP.Servers) != 1 || got.MCP.Servers[0].Name != "filesystem" || got.MCP.Servers[0].Command != "mcp-server" {
		t.Fatalf("unexpected mcp servers: %#v", got.MCP.Servers)
	}
	if got.Git.Branch == "" {
		t.Fatalf("expected git summary: %#v", got.Git)
	}
	if got.Git.Files == nil {
		t.Fatalf("expected git files list: %#v", got.Git)
	}
	if got.Logs.RecentErrors == nil {
		t.Fatalf("expected log summary: %#v", got.Logs)
	}
	if got.AgentGovernance.MaxAgents != 4 || got.AgentGovernance.MaxEvents != 500 || got.AgentGovernance.Summary == "" {
		t.Fatalf("expected agent governance summary: %#v", got.AgentGovernance)
	}
	if got.Credentials.Provider == "" {
		t.Fatalf("expected credential summary: %#v", got.Credentials)
	}
	if len(got.History.Diagnostics) == 0 || got.History.Diagnostics[0].Message != "undefined: thing" {
		t.Fatalf("expected diagnostic history: %#v", got.History)
	}
	if !got.Vision.Enabled || !got.Vision.LocalFallback || got.Vision.Mode != "local_fallback" {
		t.Fatalf("expected local fallback vision status, got %#v", got.Vision)
	}
	if got.Desktop.Platform == "" || !got.Desktop.Available || !got.Desktop.CanInputActions || !got.Desktop.RequiresApproval {
		t.Fatalf("expected desktop capabilities, got %#v", got.Desktop)
	}
	if len(got.Commands) == 0 {
		t.Fatal("expected commands in status response")
	}

	foundHelp := false
	for _, cmd := range got.Commands {
		if cmd.Name == "/help" {
			foundHelp = true
			break
		}
	}
	if !foundHelp {
		t.Fatal("expected /help command in status response")
	}
}

func TestWebVisionCapabilitiesOpenAIAdapter(t *testing.T) {
	cfg := &config.Config{
		Vision: config.VisionConfig{
			Enabled:  true,
			Provider: types.ProviderOpenAI,
			Model:    "gpt-4o-mini",
			APIKey:   "test",
			BaseURL:  "https://example.invalid/v1",
		},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.AdapterVision || caps.Mode != "adapter" || caps.Provider != "openai" {
		t.Fatalf("unexpected adapter caps: %#v", caps)
	}
}

func TestWebVisionCapabilitiesAnthropicAdapter(t *testing.T) {
	cfg := &config.Config{
		Vision: config.VisionConfig{
			Enabled:       true,
			Provider:      types.ProviderAnthropic,
			Model:         "claude-sonnet-4-20250514",
			APIKey:        "test",
			MaxImageBytes: 1024,
		},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.AdapterVision || caps.Mode != "adapter" || caps.Provider != "anthropic" {
		t.Fatalf("unexpected adapter caps: %#v", caps)
	}
}

func TestWebVisionCapabilitiesGeminiAdapter(t *testing.T) {
	cfg := &config.Config{
		Vision: config.VisionConfig{
			Enabled:       true,
			Provider:      types.ProviderGemini,
			Model:         "gemini-2.5-flash",
			APIKey:        "test",
			MaxImageBytes: 1024,
		},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.AdapterVision || caps.Mode != "adapter" || caps.Provider != "gemini" {
		t.Fatalf("unexpected adapter caps: %#v", caps)
	}
}

func TestWebVisionCapabilitiesReportsNativeChatModelWithoutAdapter(t *testing.T) {
	cfg := &config.Config{
		DefaultModel:    types.ModelID("gpt-4.1"),
		DefaultProvider: types.ProviderOpenAI,
		Providers:       map[types.ModelProvider]provider.ProviderConfig{},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.LocalFallback || !caps.NativeVision || !caps.SupportsImages {
		t.Fatalf("expected fallback plus native image support, got %#v", caps)
	}
	if caps.Provider != string(types.ProviderOpenAI) || caps.Model != "gpt-4.1" {
		t.Fatalf("expected native model identity, got %#v", caps)
	}
}

func TestWebVisionCapabilitiesReportsTextOnlyChatModel(t *testing.T) {
	cfg := &config.Config{
		DefaultModel:    types.ModelID("o3-mini"),
		DefaultProvider: types.ProviderOpenAI,
		Providers:       map[types.ModelProvider]provider.ProviderConfig{},
	}
	caps := webVisionCapabilities(cfg)
	if caps.NativeVision {
		t.Fatalf("text-only model should not report native vision: %#v", caps)
	}
	if !caps.LocalFallback || !caps.SupportsImages {
		t.Fatalf("fallback screenshot path should remain available: %#v", caps)
	}
}

func TestHandleStatusBuildsModelRouteDiagnosticsFromConfig(t *testing.T) {
	workingDir := t.TempDir()
	cfg := &config.Config{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("gpt-4.1"),
		DefaultProvider: types.ProviderOpenAI,
		PermissionMode:  types.ModeDefault,
		MaxTurns:        3,
		SandboxEnabled:  true,
		Providers:       map[types.ModelProvider]provider.ProviderConfig{},
		ModelRouting: config.ModelRouting{
			Enabled:  true,
			Planner:  "claude-opus-4-20250514",
			Executor: "gpt-4.1-mini",
			Fallback: "gpt-4.1",
		},
	}
	srv := &webServer{app: &App{Config: cfg}, cfg: cfg}

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var got struct {
		ModelRuntime struct {
			RoutingEnabled bool `json:"routing_enabled"`
			Routes         []struct {
				Route                   string `json:"route"`
				ModelID                 string `json:"model_id"`
				Provider                string `json:"provider"`
				Source                  string `json:"source"`
				UsesMaxCompletionTokens bool   `json:"uses_max_completion_tokens"`
				SupportsThinkingBudget  bool   `json:"supports_thinking_budget"`
				SupportsAttachments     bool   `json:"supports_attachments"`
			} `json:"routes"`
		} `json:"model_runtime"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if !got.ModelRuntime.RoutingEnabled {
		t.Fatal("expected routing enabled")
	}
	if len(got.ModelRuntime.Routes) != 4 {
		t.Fatalf("expected four route diagnostics, got %+v", got.ModelRuntime.Routes)
	}
	byRoute := map[string]struct {
		ModelID                 string
		Provider                string
		Source                  string
		UsesMaxCompletionTokens bool
		SupportsThinkingBudget  bool
		SupportsAttachments     bool
	}{}
	for _, route := range got.ModelRuntime.Routes {
		byRoute[route.Route] = struct {
			ModelID                 string
			Provider                string
			Source                  string
			UsesMaxCompletionTokens bool
			SupportsThinkingBudget  bool
			SupportsAttachments     bool
		}{
			ModelID:                 route.ModelID,
			Provider:                route.Provider,
			Source:                  route.Source,
			UsesMaxCompletionTokens: route.UsesMaxCompletionTokens,
			SupportsThinkingBudget:  route.SupportsThinkingBudget,
			SupportsAttachments:     route.SupportsAttachments,
		}
	}
	if byRoute["planner"].ModelID != "claude-opus-4-20250514" || byRoute["planner"].Provider != string(types.ProviderAnthropic) || byRoute["planner"].Source != "planner" {
		t.Fatalf("unexpected planner route: %+v", byRoute["planner"])
	}
	if byRoute["executor"].ModelID != "gpt-4.1-mini" || byRoute["executor"].Source != "executor" {
		t.Fatalf("unexpected executor route: %+v", byRoute["executor"])
	}
	if byRoute["default"].ModelID != "gpt-4.1" || byRoute["fallback"].ModelID != "gpt-4.1" {
		t.Fatalf("unexpected default/fallback routes: %+v", byRoute)
	}
	if !byRoute["planner"].SupportsAttachments || !byRoute["executor"].SupportsAttachments || !byRoute["default"].SupportsAttachments {
		t.Fatalf("expected attachment capability diagnostics: %+v", byRoute)
	}
}

func TestHandleStatusPostShellNoConfig(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := bytes.NewBufferString(`{"action":"shell","command":"echo hi"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr := httptest.NewRecorder()

	srv.handleStatus(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("working directory not configured")) {
		t.Fatalf("expected missing working dir error, got %q", rr.Body.String())
	}
}

func TestHandleStatusMemoryWritesExplicitGroup(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	srv := &webServer{app: &App{DB: database}}

	body := bytes.NewBufferString(`{"action":"update_memory","group":"workflow","key":"release","value":"run release checklist"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}

	body = bytes.NewBufferString(`{"action":"delete_memory","group":"workflow","key":"old","value":""}`)
	req = httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr = httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}

	entries, err := database.GetChronicle("memory", 10)
	if err != nil {
		t.Fatalf("GetChronicle failed: %v", err)
	}
	contents := make([]string, 0, len(entries))
	for _, entry := range entries {
		content, _ := entry["content"].(string)
		contents = append(contents, content)
	}
	joined := strings.Join(contents, "\n")
	if !strings.Contains(joined, "workflow.release: run release checklist") {
		t.Fatalf("memory update should write explicit group prefix: %q", joined)
	}
	if !strings.Contains(joined, "workflow.old: __deleted__") {
		t.Fatalf("memory delete should write explicit group prefix: %q", joined)
	}

	memories := srv.loadMemoriesForStatus()
	if len(memories) != 1 || memories[0].Key != "release" || memories[0].Value != "run release checklist" {
		t.Fatalf("status memories should hide group prefix and deleted entries: %#v", memories)
	}
}

func TestHandleUsageNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/usage?session_id=s1", nil)
	rr := httptest.NewRecorder()

	srv.handleUsage(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleSessionTitleNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := bytes.NewBufferString(`{"session_id":"s1","title":"T"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/session/title", body)
	rr := httptest.NewRecorder()

	srv.handleSessionTitle(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleSettingsNoSettings(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rr := httptest.NewRecorder()

	srv.handleSettings(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleSettingsReportsSaveFailure(t *testing.T) {
	settings := defaultSettings()
	settings.path = filepath.Join(t.TempDir(), "missing", "settings.json")
	srv := &webServer{settings: settings}
	req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"digest_enabled":false}`))
	rr := httptest.NewRecorder()

	srv.handleSettings(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected internal server error, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte(`"ok":false`)) {
		t.Fatalf("expected application error body, got %q", rr.Body.String())
	}
}

func TestHandleSettingsUpdatesHeavyValidationFlag(t *testing.T) {
	dir := t.TempDir()
	settings := defaultSettings()
	settings.path = filepath.Join(dir, "settings.json")
	srv := &webServer{settings: settings}
	req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"auto_run_heavy_validation":true}`))
	rr := httptest.NewRecorder()

	srv.handleSettings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if !settings.AutoRunHeavyValidation {
		t.Fatal("expected heavy validation setting to be enabled")
	}
	saved := defaultSettings()
	data, err := os.ReadFile(settings.path)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if err := json.Unmarshal(data, saved); err != nil {
		t.Fatalf("decode settings: %v", err)
	}
	if !saved.AutoRunHeavyValidation {
		t.Fatal("expected heavy validation setting to be saved")
	}
}

func TestHandleEnvProfilesNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/environment/profiles", nil)
	rr := httptest.NewRecorder()

	srv.handleEnvProfiles(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleChronicleNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/chronicle", nil)
	rr := httptest.NewRecorder()

	srv.handleChronicle(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleChronicleGenerateNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodPost, "/api/chronicle/generate", nil)
	rr := httptest.NewRecorder()

	srv.handleChronicleGenerate(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleChronicleGenerateWritesGroupedMemory(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	srv := &webServer{app: &App{DB: database}}
	srv.sessions.Store("session-1", &webSession{messages: []types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: "验证结论：frontend build passed"}},
	}}})

	req := httptest.NewRequest(http.MethodPost, "/api/chronicle/generate", nil)
	rr := httptest.NewRecorder()
	srv.handleChronicleGenerate(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK      bool   `json:"ok"`
		Written bool   `json:"written"`
		Group   string `json:"group"`
		Key     string `json:"key"`
		Summary string `json:"summary"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.Written || got.Group != "validation" || got.Key != "recent" {
		t.Fatalf("unexpected response: %#v", got)
	}
	if got.Summary == "" {
		t.Fatalf("expected generated summary: %#v", got)
	}
	entries, err := database.GetChronicle("memory", 10)
	if err != nil {
		t.Fatalf("GetChronicle failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected one memory entry, got %#v", entries)
	}
	content, _ := entries[0]["content"].(string)
	if !strings.Contains(content, "validation.recent:") || !strings.Contains(content, "frontend build passed") {
		t.Fatalf("generated memory should be grouped: %q", content)
	}
}

func TestHandleSearchNoDB(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=test", nil)
	rr := httptest.NewRecorder()

	srv.handleSearch(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleReviewDiffNoConfig(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/review/diff?session_id=s1&thread_id=t1&file=a.txt", nil)
	rr := httptest.NewRecorder()

	srv.handleReviewDiff(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("working directory not configured")) {
		t.Fatalf("expected missing working dir error, got %q", rr.Body.String())
	}
}

func TestHandleReviewApplyNoConfig(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	manager, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("new worktree manager: %v", err)
	}
	srv := &webServer{app: &App{DB: database, WorktreeManager: manager}}
	body := bytes.NewBufferString(`{"session_id":"s1","thread_id":"t1"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/review/apply", body)
	rr := httptest.NewRecorder()

	srv.handleReviewApply(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleReviewDiffMissingFileReturnsError(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-diff-missing")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: t.TempDir()}}}
	art := &agent.RunArtifact{ThreadID: "thread-1", Worktree: t.TempDir()}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "thread-1",
		Type:      types.SessionEventRunArtifact,
		Data:      art,
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/review/diff?session_id="+session.ID+"&thread_id=thread-1&file=missing.txt", nil)
	rr := httptest.NewRecorder()
	srv.handleReviewDiff(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok response, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "read original file failed") {
		t.Fatalf("expected missing file error, got %s", rr.Body.String())
	}
}

func TestHandleReviewApplyReturnsErrorWhenWorktreeRemovalFails(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "review-apply-remove")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	repoRoot := t.TempDir()
	runGit := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	runGit(repoRoot, "init")
	runGit(repoRoot, "config", "user.email", "test@example.com")
	runGit(repoRoot, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repoRoot, "a.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write repo file: %v", err)
	}
	runGit(repoRoot, "add", "a.txt")
	runGit(repoRoot, "commit", "-m", "init")

	worktreePath := filepath.Join(t.TempDir(), "agent-worktree")
	runGit(repoRoot, "worktree", "add", "--detach", worktreePath, "HEAD")
	if err := os.WriteFile(filepath.Join(worktreePath, "a.txt"), []byte("hello world\n"), 0600); err != nil {
		t.Fatalf("write worktree file: %v", err)
	}

	art := &agent.RunArtifact{ThreadID: "thread-1", Worktree: worktreePath, DiffFiles: []string{"a.txt"}}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "thread-1",
		Type:      types.SessionEventRunArtifact,
		Data:      art,
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}

	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: repoRoot}, WorktreeManager: &worktree.Manager{}}}
	req := httptest.NewRequest(http.MethodPost, "/api/review/apply", bytes.NewBufferString(`{"session_id":"`+session.ID+`","thread_id":"thread-1"}`))
	rr := httptest.NewRecorder()

	srv.handleReviewApply(rr, req)

	if rr.Code != http.StatusOK && rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "remove worktree failed") {
		t.Fatalf("expected remove failure, got %s", rr.Body.String())
	}
}

func TestHandleGitOperationsNoConfig(t *testing.T) {
	for _, tc := range []struct {
		name    string
		path    string
		body    string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{name: "branch", path: "/api/git/branch", body: `{"name":"feature"}`, handler: (&webServer{app: &App{}}).handleGitBranch},
		{name: "commit", path: "/api/git/commit", body: `{"message":"msg"}`, handler: (&webServer{app: &App{}}).handleGitCommit},
		{name: "pr", path: "/api/git/pr", body: `{"title":"Title"}`, handler: (&webServer{app: &App{}}).handleGitPR},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewBufferString(tc.body))
			rr := httptest.NewRecorder()

			tc.handler(rr, req)

			if rr.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandleGoalOutcomeNoService(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := bytes.NewBufferString(`{"goal_id":"g1","outcome_description":"ship"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/goal/outcome", body)
	rr := httptest.NewRecorder()

	srv.handleGoalOutcome(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleGoalEvaluateNoService(t *testing.T) {
	srv := &webServer{app: &App{}}
	getReq := httptest.NewRequest(http.MethodGet, "/api/goal/evaluate?goal_id=g1", nil)
	getRR := httptest.NewRecorder()
	srv.handleGoalEvaluate(getRR, getReq)
	if getRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected GET service unavailable, got %d body=%s", getRR.Code, getRR.Body.String())
	}

	postReq := httptest.NewRequest(http.MethodPost, "/api/goal/evaluate", bytes.NewBufferString(`{"goal_id":"g1"}`))
	postRR := httptest.NewRecorder()
	srv.handleGoalEvaluate(postRR, postReq)
	if postRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected POST service unavailable, got %d body=%s", postRR.Code, postRR.Body.String())
	}
}

func TestHandleAutomationNoStore(t *testing.T) {
	srv := &webServer{app: &App{}}
	for _, tc := range []struct {
		name    string
		method  string
		path    string
		body    string
		handler func(http.ResponseWriter, *http.Request)
	}{
		{name: "list", method: http.MethodGet, path: "/api/automations", handler: srv.handleAutomations},
		{name: "upsert", method: http.MethodPost, path: "/api/automation", body: `{}`, handler: srv.handleAutomation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			rr := httptest.NewRecorder()

			tc.handler(rr, req)

			if rr.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandleGitHubHookStatusCodes(t *testing.T) {
	payload := []byte(`{"ref":"refs/heads/main","repository":{"full_name":"org/repo"}}`)

	noSecret := &webServer{cfg: &config.Config{}}
	noSecretReq := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	noSecretRR := httptest.NewRecorder()
	noSecret.handleGitHubHook(noSecretRR, noSecretReq)
	if noSecretRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected missing secret service unavailable, got %d body=%s", noSecretRR.Code, noSecretRR.Body.String())
	}

	signed := &webServer{cfg: &config.Config{GitHubWebhookSecret: "secret"}}
	badReq := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	badReq.Header.Set("X-Hub-Signature-256", "sha256=bad")
	badRR := httptest.NewRecorder()
	signed.handleGitHubHook(badRR, badReq)
	if badRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d body=%s", badRR.Code, badRR.Body.String())
	}

	goodReq := httptest.NewRequest(http.MethodPost, "/api/hooks/github", bytes.NewReader(payload))
	goodReq.Header.Set("X-GitHub-Event", "push")
	goodReq.Header.Set("X-Hub-Signature-256", "sha256="+hmacSHA256Hex("secret", payload))
	goodRR := httptest.NewRecorder()
	signed.handleGitHubHook(goodRR, goodReq)
	if goodRR.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", goodRR.Code, goodRR.Body.String())
	}
}

func TestCheckAPITokenAllowsStaticAssetsButProtectsAPI(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "test")
	handler := checkAPIToken(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	for _, path := range []string{"/", "/assets/index.js", "/manifest.json", "/favicon.svg", "/app/settings"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)
			if rr.Code == http.StatusUnauthorized {
				t.Fatalf("static/frontend path should not require API token")
			}
		})
	}

	apiReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	apiRR := httptest.NewRecorder()
	handler.ServeHTTP(apiRR, apiReq)
	if apiRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected API path to require token, got %d", apiRR.Code)
	}

	queryReq := httptest.NewRequest(http.MethodGet, "/api/status?token=test", nil)
	queryRR := httptest.NewRecorder()
	handler.ServeHTTP(queryRR, queryReq)
	if queryRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected query token to be rejected, got %d", queryRR.Code)
	}

	wsReq := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
	wsReq.Header.Set("Sec-WebSocket-Protocol", "alaric-token.test")
	wsRR := httptest.NewRecorder()
	handler.ServeHTTP(wsRR, wsReq)
	if wsRR.Code != http.StatusNoContent {
		t.Fatalf("expected terminal websocket protocol token through middleware, got %d", wsRR.Code)
	}

	authedReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	authedReq.Header.Set("Authorization", "Bearer test")
	authedRR := httptest.NewRecorder()
	handler.ServeHTTP(authedRR, authedReq)
	if authedRR.Code != http.StatusNoContent {
		t.Fatalf("expected authorized API request through, got %d", authedRR.Code)
	}
}

func TestTerminalCheckOriginRejectsPrefixSpoofing(t *testing.T) {
	tests := []struct {
		name   string
		origin string
		want   bool
	}{
		{name: "empty", origin: "", want: true},
		{name: "localhost", origin: "http://localhost:9876", want: true},
		{name: "loopback", origin: "http://127.0.0.1:9876", want: true},
		{name: "ipv6 loopback", origin: "http://[::1]:9876", want: true},
		{name: "localhost prefix spoof", origin: "http://localhost.evil.com", want: false},
		{name: "unsupported scheme", origin: "file://localhost", want: false},
		{name: "remote host", origin: "https://example.com", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := upgrader.CheckOrigin(req); got != tc.want {
				t.Fatalf("CheckOrigin(%q)=%v want %v", tc.origin, got, tc.want)
			}
		})
	}
}

func TestTerminalRequestAuthorizedUsesProtocolToken(t *testing.T) {
	t.Setenv("ALARIC_API_TOKEN", "test/token value")
	req := httptest.NewRequest(http.MethodGet, "/api/terminal", nil)
	req.Header.Set("Sec-WebSocket-Protocol", "alaric-token.test%2Ftoken%20value")
	if !terminalRequestAuthorized(req) {
		t.Fatalf("expected terminal protocol token to authorize request")
	}

	badReq := httptest.NewRequest(http.MethodGet, "/api/terminal?token=test%2Ftoken%20value", nil)
	if terminalRequestAuthorized(badReq) {
		t.Fatalf("query token should not authorize terminal request")
	}
}

func TestHandleIndexFallsBackToSecureFallbackPage(t *testing.T) {
	t.Cleanup(func() { frontendFSProvider = frontendFS })
	frontendFSProvider = func() fs.FS {
		return os.DirFS(t.TempDir())
	}

	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	srv.handleIndex(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "Alaric 前端资源未构建") || strings.Contains(body, "<script") || strings.Contains(body, "<style") || strings.Contains(body, " style=") {
		if len(body) > 120 {
			body = body[:120]
		}
		t.Fatalf("expected secure fallback page content, got %q", body)
	}
	csp := rr.Header().Get("Content-Security-Policy")
	if csp == "" || strings.Contains(csp, "unsafe-inline") {
		t.Fatalf("expected strict fallback CSP without unsafe-inline, got %q", csp)
	}

	cssReq := httptest.NewRequest(http.MethodGet, "/fallback.css", nil)
	cssRR := httptest.NewRecorder()
	srv.handleIndex(cssRR, cssReq)
	if cssRR.Code != http.StatusOK || !strings.Contains(cssRR.Body.String(), ".fallback-shell") {
		t.Fatalf("expected fallback css, status=%d body=%q", cssRR.Code, cssRR.Body.String())
	}
}

func TestHandleIndexDoesNotSetWildcardCORS(t *testing.T) {
	t.Cleanup(func() { frontendFSProvider = frontendFS })
	frontendFSProvider = func() fs.FS {
		return os.DirFS(t.TempDir())
	}

	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	srv.handleIndex(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no wildcard CORS header, got %q", got)
	}
}

func TestSecurityHeadersUseStrictDefaultCSP(t *testing.T) {
	handler := securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	csp := rr.Header().Get("Content-Security-Policy")
	if csp == "" || strings.Contains(csp, "unsafe-inline") {
		t.Fatalf("expected strict CSP without unsafe-inline, got %q", csp)
	}
}

func TestRateLimitRequestsRejectsExcessAPIRequests(t *testing.T) {
	handler := rateLimitRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for i := 0; i < webRateLimitMaxBurst; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
		req.RemoteAddr = "198.51.100.10:1234"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusNoContent {
			t.Fatalf("request %d should pass, got %d", i, rr.Code)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.RemoteAddr = "198.51.100.10:1234"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after burst, got %d", rr.Code)
	}
}

func hmacSHA256Hex(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestWebHistorySummaryRetainsSanitizedRunsAndDiagnostics(t *testing.T) {
	srv := &webServer{}
	srv.recordTestHistory(&webTestSummary{
		Command: "go test ./internal/app",
		Status:  "failed",
		Packages: []webTestPackageInfo{{
			Package:  "github.com/alaric-ai/alaric/internal/app",
			Status:   "failed",
			Duration: "0.12s",
		}},
		Failures: []string{"provider failed: api" + "_key=local-example-value"},
	})
	srv.recordDiagnosticsHistory([]commands.LSPDiagnostic{{
		File:     "internal/app/web.go",
		Line:     12,
		Column:   3,
		Severity: "error",
		Message:  "token" + "=local-example-value",
	}})
	srv.recordDiagnosticsHistory([]commands.LSPDiagnostic{{
		File:     "internal/app/web.go",
		Line:     12,
		Column:   3,
		Severity: "error",
		Message:  "token" + "=local-example-value",
	}})

	got := srv.historySummary()
	if len(got.TestRuns) != 1 || len(got.Diagnostics) != 1 {
		t.Fatalf("unexpected history: %#v", got)
	}
	if strings.Contains(strings.Join(got.TestRuns[0].Failures, "\n"), "local-example-value") {
		t.Fatalf("test history should be sanitized: %#v", got.TestRuns[0])
	}
	if strings.Contains(got.Diagnostics[0].Message, "local-example-value") {
		t.Fatalf("diagnostic history should be sanitized: %#v", got.Diagnostics[0])
	}
	if got.TestRuns[0].At == 0 || got.Diagnostics[0].At == 0 || got.UpdatedAt == 0 {
		t.Fatalf("history timestamps should be set: %#v", got)
	}
}

func TestWebHistoryPersistsByProject(t *testing.T) {
	dataDir := t.TempDir()
	workingDir := t.TempDir()
	srv := &webServer{cfg: &config.Config{DataDir: dataDir, WorkingDir: workingDir}}
	srv.recordTestHistory(&webTestSummary{
		Command:  "go test ./internal/app",
		Status:   "failed",
		Failures: []string{"bear" + "er local-sensitive-value"},
	})
	srv.recordDiagnosticsHistory([]commands.LSPDiagnostic{{
		File:     "internal/app/web.go",
		Line:     42,
		Column:   7,
		Severity: "error",
		Message:  "api" + "_key=local-sensitive-value",
	}})

	path := srv.historyStorePath()
	if path == "" {
		t.Fatal("expected history store path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read history store: %v", err)
	}
	if strings.Contains(string(data), "local-sensitive-value") {
		t.Fatalf("history store should be sanitized: %s", string(data))
	}

	restarted := &webServer{cfg: &config.Config{DataDir: dataDir, WorkingDir: workingDir}}
	got := restarted.historySummary()
	if len(got.TestRuns) != 1 || got.TestRuns[0].Command != "go test ./internal/app" {
		t.Fatalf("expected persisted test run: %#v", got)
	}
	if len(got.Diagnostics) != 1 || got.Diagnostics[0].File != "internal/app/web.go" {
		t.Fatalf("expected persisted diagnostic: %#v", got)
	}
	if strings.Contains(strings.Join(got.TestRuns[0].Failures, "\n"), "local-sensitive-value") || strings.Contains(got.Diagnostics[0].Message, "local-sensitive-value") {
		t.Fatalf("restored history should be sanitized: %#v", got)
	}

	other := &webServer{cfg: &config.Config{DataDir: dataDir, WorkingDir: t.TempDir()}}
	if other.historyStorePath() == path {
		t.Fatalf("history store should be project-scoped")
	}
	if otherGot := other.historySummary(); len(otherGot.TestRuns) != 0 || len(otherGot.Diagnostics) != 0 {
		t.Fatalf("other project should not load history: %#v", otherGot)
	}
}

func TestWebGitSummaryIncludesDiffFiles(t *testing.T) {
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	path := filepath.Join(dir, "tracked.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
		t.Fatalf("write tracked: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	if err := os.WriteFile(path, []byte("old\nnew\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("fresh\n"), 0600); err != nil {
		t.Fatalf("write untracked: %v", err)
	}

	summary := webGitSummaryFor(dir)
	if summary.StagedFiles == 0 || summary.DirtyFiles == 0 {
		t.Fatalf("unexpected git counts: %#v", summary)
	}
	var tracked webGitFileSummary
	for _, file := range summary.Files {
		if file.Path == "tracked.txt" {
			tracked = file
			break
		}
	}
	if tracked.Path == "" || tracked.Staged == "" || tracked.Unstaged == "" {
		t.Fatalf("tracked file missing staged/unstaged status: %#v", summary.Files)
	}
	if tracked.Group != "mixed" {
		t.Fatalf("expected mixed group for tracked file: %#v", tracked)
	}
	if summary.Groups.Mixed != 1 || summary.MixedFiles != 1 || summary.UntrackedFiles != 1 {
		t.Fatalf("unexpected git groups: %#v", summary)
	}
	if summary.AddedLines == 0 || tracked.Added == 0 {
		t.Fatalf("expected added line stats: %#v", summary)
	}
	if len(tracked.Lines) == 0 {
		t.Fatalf("expected diff lines for tracked file: %#v", tracked)
	}
}

func TestWebGitSummaryGroupsChangedFiles(t *testing.T) {
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	files := map[string]string{
		"staged.txt":   "base\n",
		"unstaged.txt": "base\n",
		"mixed.txt":    "base\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	runWebGitTestCommand(t, dir, "add", "staged.txt", "unstaged.txt", "mixed.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")

	if err := os.WriteFile(filepath.Join(dir, "staged.txt"), []byte("base\nstaged\n"), 0600); err != nil {
		t.Fatalf("modify staged: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "staged.txt")
	if err := os.WriteFile(filepath.Join(dir, "unstaged.txt"), []byte("base\nunstaged\n"), 0600); err != nil {
		t.Fatalf("modify unstaged: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mixed.txt"), []byte("base\nfirst\n"), 0600); err != nil {
		t.Fatalf("modify mixed staged part: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	if err := os.WriteFile(filepath.Join(dir, "mixed.txt"), []byte("base\nfirst\nsecond\n"), 0600); err != nil {
		t.Fatalf("modify mixed unstaged part: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("fresh\n"), 0600); err != nil {
		t.Fatalf("write untracked: %v", err)
	}

	summary := webGitSummaryFor(dir)
	gotGroups := map[string]string{}
	for _, file := range summary.Files {
		gotGroups[file.Path] = file.Group
	}
	want := map[string]string{
		"staged.txt":    "staged",
		"unstaged.txt":  "unstaged",
		"mixed.txt":     "mixed",
		"untracked.txt": "untracked",
	}
	for path, group := range want {
		if gotGroups[path] != group {
			t.Fatalf("group for %s = %q, want %q; summary=%#v", path, gotGroups[path], group, summary)
		}
	}
	if summary.Groups.Staged != 1 || summary.Groups.Unstaged != 1 || summary.Groups.Mixed != 1 || summary.Groups.Untracked != 1 {
		t.Fatalf("unexpected group counts: %#v", summary.Groups)
	}
	if summary.StagedFiles != 2 || summary.UnstagedFiles != 3 || summary.DirtyFiles != 4 {
		t.Fatalf("unexpected file counts: %#v", summary)
	}
	if summary.AddedLines < 3 || summary.RemovedLines != 0 {
		t.Fatalf("unexpected line stats: %#v", summary)
	}
}

func TestHandleWorkspaceTreeSkipsSensitiveFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme\n"), 0600); err != nil {
		t.Fatalf("write readme: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".alaric.toml"), []byte("provider_config\n"), 0600); err != nil {
		t.Fatalf("write alaric config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret-token.txt"), []byte("secret\n"), 0600); err != nil {
		t.Fatalf("write blocked file: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0700); err != nil {
		t.Fatalf("mkdir git: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("private\n"), 0600); err != nil {
		t.Fatalf("write git config: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "opencode"), 0700); err != nil {
		t.Fatalf("mkdir external reference: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/workspace/tree", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceTree(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got webWorkspaceTree
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode tree: %v", err)
	}
	if !got.OK || !workspaceEntryExists(got.Entries, "README.md") {
		t.Fatalf("expected README in tree: %#v", got)
	}
	for _, blocked := range []string{".env", ".alaric.toml", "secret-token.txt", ".git", ".git/config", "opencode"} {
		if workspaceEntryExists(got.Entries, blocked) {
			t.Fatalf("sensitive path %q should not be exposed: %#v", blocked, got.Entries)
		}
	}
}

func TestHandleWorkspaceFileRedactsAndBlocksSensitiveFiles(t *testing.T) {
	dir := t.TempDir()
	credentialLine := "api_" + "key=local-example-value"
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("hello\n"+credentialLine+"\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=safe.txt", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceFile(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got webWorkspaceFile
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode file: %v", err)
	}
	joined := strings.Join(got.Lines, "\n")
	if !got.OK || !got.Redacted || strings.Contains(joined, "local-example-value") || !strings.Contains(joined, "<redacted>") {
		t.Fatalf("expected redacted preview, got %#v text %q", got, joined)
	}

	blockedReq := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=.env", nil)
	blockedRR := httptest.NewRecorder()
	srv.handleWorkspaceFile(blockedRR, blockedReq)
	if blockedRR.Code != http.StatusForbidden {
		t.Fatalf("expected .env to be blocked, got %d", blockedRR.Code)
	}

	escapeReq := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=../outside.txt", nil)
	escapeRR := httptest.NewRecorder()
	srv.handleWorkspaceFile(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected path escape to be rejected, got %d", escapeRR.Code)
	}
}

func TestHandleWorkspaceSearchReturnsSafeMatches(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello needle\nsecond line\n"), 0600); err != nil {
		t.Fatalf("write readme: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "internal"), 0700); err != nil {
		t.Fatalf("mkdir internal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "internal", "app.go"), []byte("package app\n// needle inside code\n"), 0600); err != nil {
		t.Fatalf("write app: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("needle API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("needle api_"+"key=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	req := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=needle", nil)
	rr := httptest.NewRecorder()
	srv.handleWorkspaceSearch(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webWorkspaceSearch
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if !got.OK || got.Count < 2 {
		t.Fatalf("expected safe search results, got %#v", got)
	}
	var sawReadme, sawInternal, sawRedacted bool
	for _, result := range got.Results {
		if strings.Contains(result.Path, ".env") {
			t.Fatalf("sensitive path should not be searched: %#v", got.Results)
		}
		if strings.Contains(result.Preview, "local-example-value") {
			t.Fatalf("secret-like value should be redacted in preview: %#v", result)
		}
		if result.Path == "README.md" && result.Line == 1 {
			sawReadme = true
		}
		if result.Path == "internal/app.go" && result.Line == 2 {
			sawInternal = true
		}
		if result.Path == "safe.txt" && result.Redacted && strings.Contains(result.Preview, "<redacted>") {
			sawRedacted = true
		}
	}
	if !sawReadme || !sawInternal || !sawRedacted {
		t.Fatalf("missing expected results: readme=%v internal=%v redacted=%v %#v", sawReadme, sawInternal, sawRedacted, got.Results)
	}

	shortReq := httptest.NewRequest(http.MethodGet, "/api/workspace/search?q=n", nil)
	shortRR := httptest.NewRecorder()
	srv.handleWorkspaceSearch(shortRR, shortReq)
	if shortRR.Code != http.StatusBadRequest {
		t.Fatalf("expected short query to be rejected, got %d", shortRR.Code)
	}
}

func TestHandleWorkspaceOpenUsesSafeEditorLaunch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "safe.txt"), []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	originalStarter := startWorkspaceEditorCommand
	t.Cleanup(func() { startWorkspaceEditorCommand = originalStarter })
	t.Setenv("Z9_EDITOR", "test-editor --reuse-window")
	var gotName string
	var gotArgs []string
	startWorkspaceEditorCommand = func(name string, args ...string) error {
		gotName = name
		gotArgs = append([]string(nil), args...)
		return nil
	}

	req := httptest.NewRequest(http.MethodPost, "/api/workspace/open", strings.NewReader(`{"path":"safe.txt"}`))
	rr := httptest.NewRecorder()
	srv.handleWorkspaceOpen(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webWorkspaceOpenResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode open response: %v", err)
	}
	if !got.OK || got.Path != "safe.txt" || got.Editor != "test-editor" {
		t.Fatalf("unexpected open response: %#v", got)
	}
	if gotName != "test-editor" || len(gotArgs) != 2 || gotArgs[0] != "--reuse-window" || gotArgs[1] != filepath.Join(dir, "safe.txt") {
		t.Fatalf("unexpected editor command: name=%q args=%#v", gotName, gotArgs)
	}

	blockedReq := httptest.NewRequest(http.MethodPost, "/api/workspace/open", strings.NewReader(`{"path":".env"}`))
	blockedRR := httptest.NewRecorder()
	srv.handleWorkspaceOpen(blockedRR, blockedReq)
	if blockedRR.Code != http.StatusForbidden {
		t.Fatalf("expected .env open to be blocked, got %d", blockedRR.Code)
	}

	escapeReq := httptest.NewRequest(http.MethodPost, "/api/workspace/open", strings.NewReader(`{"path":"../outside.txt"}`))
	escapeRR := httptest.NewRecorder()
	srv.handleWorkspaceOpen(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected path escape to be rejected, got %d", escapeRR.Code)
	}
}

func TestHandleWorkspaceSaveUsesHashAndSafetyGuards(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "safe.txt")
	if err := os.WriteFile(path, []byte("hello\n"), 0600); err != nil {
		t.Fatalf("write safe: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_"+"KEY=local-example-value\n"), 0600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}

	fileReq := httptest.NewRequest(http.MethodGet, "/api/workspace/file?path=safe.txt", nil)
	fileRR := httptest.NewRecorder()
	srv.handleWorkspaceFile(fileRR, fileReq)
	if fileRR.Code != http.StatusOK {
		t.Fatalf("unexpected file status: %d body=%s", fileRR.Code, fileRR.Body.String())
	}
	var file webWorkspaceFile
	if err := json.NewDecoder(fileRR.Body).Decode(&file); err != nil {
		t.Fatalf("decode file: %v", err)
	}
	if !file.OK || !file.CanEdit || file.Hash == "" || file.Content != "hello\n" {
		t.Fatalf("expected editable file with hash and content, got %#v", file)
	}

	saveBody, _ := json.Marshal(webWorkspaceSaveRequest{Path: "safe.txt", Content: "hello\nsaved\n", BaseHash: file.Hash})
	saveReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", bytes.NewReader(saveBody))
	saveRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(saveRR, saveReq)
	if saveRR.Code != http.StatusOK {
		t.Fatalf("unexpected save status: %d body=%s", saveRR.Code, saveRR.Body.String())
	}
	var saved webWorkspaceSaveResponse
	if err := json.NewDecoder(saveRR.Body).Decode(&saved); err != nil {
		t.Fatalf("decode save: %v", err)
	}
	if !saved.OK || saved.Path != "safe.txt" || saved.Hash == "" || saved.Hash == file.Hash || saved.Size == 0 {
		t.Fatalf("unexpected save response: %#v", saved)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(raw) != "hello\nsaved\n" {
		t.Fatalf("unexpected saved content: %q", string(raw))
	}

	staleBody, _ := json.Marshal(webWorkspaceSaveRequest{Path: "safe.txt", Content: "stale\n", BaseHash: file.Hash})
	staleReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", bytes.NewReader(staleBody))
	staleRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(staleRR, staleReq)
	if staleRR.Code != http.StatusConflict {
		t.Fatalf("expected stale hash conflict, got %d body=%s", staleRR.Code, staleRR.Body.String())
	}

	blockedReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", strings.NewReader(`{"path":".env","content":"x","base_hash":"abc"}`))
	blockedRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(blockedRR, blockedReq)
	if blockedRR.Code != http.StatusForbidden {
		t.Fatalf("expected .env save to be blocked, got %d", blockedRR.Code)
	}

	escapeReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", strings.NewReader(`{"path":"../outside.txt","content":"x","base_hash":"abc"}`))
	escapeRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected path escape to be rejected, got %d", escapeRR.Code)
	}

	secretBody, _ := json.Marshal(webWorkspaceSaveRequest{Path: "safe.txt", Content: "api_" + "key=local-example-value\n", BaseHash: saved.Hash})
	secretReq := httptest.NewRequest(http.MethodPost, "/api/workspace/save", bytes.NewReader(secretBody))
	secretRR := httptest.NewRecorder()
	srv.handleWorkspaceSave(secretRR, secretReq)
	if secretRR.Code != http.StatusForbidden {
		t.Fatalf("expected secret-like content to be blocked, got %d", secretRR.Code)
	}
}

func TestHandleGitDiffEndpoint(t *testing.T) {
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	path := filepath.Join(dir, "tracked.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
		t.Fatalf("write tracked: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	credentialLine := "api_" + "key=local-example-value"
	if err := os.WriteFile(path, []byte("old\nnew\n"+credentialLine+"\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/git/diff?path=tracked.txt", nil)
	rr := httptest.NewRecorder()
	srv.handleGitDiff(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got webGitDiffResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode diff: %v", err)
	}
	var addedNew bool
	for _, line := range got.Lines {
		if line.Type == "add" && line.Text == "new" {
			addedNew = true
		}
		if strings.Contains(line.Text, "local-example-value") {
			t.Fatalf("diff line leaked sensitive value: %#v", line)
		}
	}
	if !got.OK || got.Source != "worktree" || !got.Redacted || !addedNew {
		t.Fatalf("unexpected diff response: %#v", got)
	}
	if got.Added == 0 || got.Removed != 0 {
		t.Fatalf("unexpected diff stats: %#v", got)
	}

	escapeReq := httptest.NewRequest(http.MethodGet, "/api/git/diff?file=../outside.txt", nil)
	escapeRR := httptest.NewRecorder()
	srv.handleGitDiff(escapeRR, escapeReq)
	if escapeRR.Code != http.StatusBadRequest {
		t.Fatalf("expected file path escape to be rejected, got %d body=%s", escapeRR.Code, escapeRR.Body.String())
	}
}

func TestHandleGitDiffEndpointSupportsSourceSelection(t *testing.T) {
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	path := filepath.Join(dir, "mixed.txt")
	if err := os.WriteFile(path, []byte("base\n"), 0600); err != nil {
		t.Fatalf("write base: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")
	if err := os.WriteFile(path, []byte("base\nstaged\n"), 0600); err != nil {
		t.Fatalf("write staged: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "mixed.txt")
	if err := os.WriteFile(path, []byte("base\nstaged\nworktree\n"), 0600); err != nil {
		t.Fatalf("write worktree: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	for _, tc := range []struct {
		source string
		want   string
		text   string
	}{
		{source: "worktree", want: "worktree", text: "worktree"},
		{source: "staged", want: "staged", text: "staged"},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/git/diff?path=mixed.txt&source="+tc.source, nil)
		rr := httptest.NewRecorder()
		srv.handleGitDiff(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s unexpected status: %d body=%s", tc.source, rr.Code, rr.Body.String())
		}
		var got webGitDiffResponse
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode %s diff: %v", tc.source, err)
		}
		joined := ""
		for _, line := range got.Lines {
			joined += line.Text + "\n"
		}
		if got.Source != tc.want || !strings.Contains(joined, tc.text) {
			t.Fatalf("unexpected %s diff: %#v joined=%q", tc.source, got, joined)
		}
		if len(got.Sources) != 3 || len(got.Compare.Available) != 2 {
			t.Fatalf("expected compare metadata for mixed file: %#v", got)
		}
	}

	badReq := httptest.NewRequest(http.MethodGet, "/api/git/diff?path=mixed.txt&source=invalid", nil)
	badRR := httptest.NewRecorder()
	srv.handleGitDiff(badRR, badReq)
	if badRR.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid source to be rejected, got %d", badRR.Code)
	}
}

func TestHandleGitDiffEndpointListsRealChangedFilesOnly(t *testing.T) {
	dir := t.TempDir()
	runWebGitTestCommand(t, dir, "init")
	runWebGitTestCommand(t, dir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, dir, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("base\n"), 0600); err != nil {
		t.Fatalf("write tracked: %v", err)
	}
	runWebGitTestCommand(t, dir, "add", "tracked.txt")
	runWebGitTestCommand(t, dir, "commit", "-m", "base")
	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("base\nchanged\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("fresh\n"), 0600); err != nil {
		t.Fatalf("write untracked: %v", err)
	}

	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: dir}}}
	req := httptest.NewRequest(http.MethodGet, "/api/git/diff?source=all", nil)
	rr := httptest.NewRecorder()
	srv.handleGitDiff(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK    bool             `json:"ok"`
		Files []map[string]any `json:"files"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode files: %v", err)
	}
	if !got.OK {
		t.Fatalf("expected ok response: %#v", got)
	}
	if len(got.Files) != 2 {
		t.Fatalf("expected only real changed files, got %#v", got.Files)
	}
	names := map[string]bool{}
	for _, item := range got.Files {
		name, _ := item["file"].(string)
		names[name] = true
	}
	if !names["tracked.txt"] || !names["untracked.txt"] {
		t.Fatalf("expected tracked and untracked files, got %#v", got.Files)
	}
	for _, item := range got.Files {
		if file, _ := item["file"].(string); strings.Contains(file, "warning:") {
			t.Fatalf("warning text leaked into files payload: %#v", got.Files)
		}
	}
}

func workspaceEntryExists(entries []webWorkspaceEntry, path string) bool {
	for _, entry := range entries {
		if entry.Path == path {
			return true
		}
		if workspaceEntryExists(entry.Children, path) {
			return true
		}
	}
	return false
}

func runWebGitTestCommand(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func TestRuntimeLogSummaryRetainsErrorsAfterPollCleanup(t *testing.T) {
	srv := &webServer{}
	reqID := "req_done"
	pr := &pollRequest{}
	pr.appendEvent(map[string]any{"event": "error", "data": "provider failed"})
	pr.done.Store(true)
	srv.requests.Store(reqID, pr)
	srv.recordRuntimeLog("error", "provider failed")

	pollReq := httptest.NewRequest(http.MethodGet, "/api/poll?request_id="+reqID+"&after=1", nil)
	pollRR := httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)
	if pollRR.Code != http.StatusOK {
		t.Fatalf("unexpected poll status: %d", pollRR.Code)
	}
	if _, ok := srv.requests.Load(reqID); ok {
		t.Fatal("completed request should be removed after final poll")
	}

	logs := srv.runtimeLogSummary(commands.HookSummary{})
	if len(logs.RecentErrors) != 1 || logs.RecentErrors[0] != "provider failed" {
		t.Fatalf("expected retained runtime error, got %#v", logs)
	}
}

func TestRuntimeLogSummaryRecordsPermissionToolOnly(t *testing.T) {
	srv := &webServer{}
	ws := &webSession{permissionAllows: make(map[string]struct{})}
	pr := &pollRequest{}
	broker := newWebPermissionBrokerWithServer(srv, "req_perm", "session-1", pr, ws, nil)
	data := types.PermissionRequestData{
		ToolName: "bash",
		Input: map[string]any{
			"command": "echo private_marker=abc123",
		},
		Reason: "command requires confirmation",
	}

	done := make(chan types.PermissionDecision, 1)
	go func() {
		done <- broker.RequestPermission(context.Background(), data)
	}()

	permEvent := waitPermissionEvent(t, pr)
	permData := permEvent["data"].(map[string]any)
	permID, _ := permData["id"].(string)
	if permID == "" {
		t.Fatal("expected permission id")
	}

	logs := srv.runtimeLogSummary(commands.HookSummary{})
	if logs.LastPermission != "bash" {
		t.Fatalf("expected last permission tool only, got %#v", logs)
	}
	if strings.Contains(fmt.Sprintf("%#v", logs), "private_marker") || strings.Contains(fmt.Sprintf("%#v", logs), "abc123") {
		t.Fatalf("runtime log summary leaked permission input: %#v", logs)
	}

	if !pr.resolvePermission(permID, types.PermissionDecision{Behavior: "deny", Reason: "test complete"}, false) {
		t.Fatal("permission request should resolve")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("permission request did not resolve")
	}
}

func TestPollRequestDenyPendingPermissionsEmitsCanceledEvent(t *testing.T) {
	pr := &pollRequest{}
	decisionCh := make(chan types.PermissionDecision, 1)
	pr.registerPermission(&webPermissionRequest{
		id:       "perm_cancel",
		response: decisionCh,
	})

	pr.denyPendingPermissions("request aborted")

	resolved := waitEventType(t, pr, "permission_resolved")
	data := resolved["data"].(map[string]any)
	if data["id"] != "perm_cancel" || data["status"] != "canceled" || data["allowed"] != false {
		t.Fatalf("unexpected canceled permission event: %#v", data)
	}
	select {
	case decision := <-decisionCh:
		if decision.Behavior != "deny" || decision.Reason != "request aborted" {
			t.Fatalf("unexpected decision: %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission cancel decision was not delivered")
	}
}

func TestHandleGoalStepEndpoint(t *testing.T) {
	var steps []commands.GoalStepInfo
	svc := &commands.ServiceContext{
		GoalStepAdd: func(goalID string, title string) (commands.GoalStepInfo, error) {
			if goalID != "goal-1" || title != "inspect code" {
				t.Fatalf("unexpected add args goal=%q title=%q", goalID, title)
			}
			step := commands.GoalStepInfo{ID: "step-1", Title: title, Status: "pending"}
			steps = append(steps, step)
			return step, nil
		},
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			if goalID != "goal-1" || stepID != "step-1" || action != "done" {
				t.Fatalf("unexpected update args goal=%q step=%q action=%q", goalID, stepID, action)
			}
			steps[0].Status = "complete"
			return steps[0], nil
		},
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:          "goal-1",
				Description: "web goal",
				Status:      "active",
				Steps:       steps,
			}}
		},
	}
	srv := &webServer{app: &App{CommandServices: svc}}

	body := bytes.NewReader([]byte(`{"goal_id":"goal-1","action":"add","title":"inspect code"}`))
	req := httptest.NewRequest(http.MethodPost, "/api/goal/step", body)
	rr := httptest.NewRecorder()
	srv.handleGoalStep(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected add status: %d body=%s", rr.Code, rr.Body.String())
	}
	var addResp struct {
		OK    bool                  `json:"ok"`
		Step  commands.GoalStepInfo `json:"step"`
		Goals []commands.GoalInfo   `json:"goals"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&addResp); err != nil {
		t.Fatalf("decode add response: %v", err)
	}
	if !addResp.OK || addResp.Step.ID != "step-1" || len(addResp.Goals) != 1 || len(addResp.Goals[0].Steps) != 1 {
		t.Fatalf("unexpected add response: %#v", addResp)
	}

	body = bytes.NewReader([]byte(`{"goal_id":"goal-1","step_id":"step-1","action":"done"}`))
	req = httptest.NewRequest(http.MethodPost, "/api/goal/step", body)
	rr = httptest.NewRecorder()
	srv.handleGoalStep(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected update status: %d body=%s", rr.Code, rr.Body.String())
	}
	var doneResp struct {
		OK   bool                  `json:"ok"`
		Step commands.GoalStepInfo `json:"step"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&doneResp); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if !doneResp.OK || doneResp.Step.Status != "complete" {
		t.Fatalf("unexpected update response: %#v", doneResp)
	}
}

func TestRuntimeLogMessageRedactsCredentials(t *testing.T) {
	rawAPIKey := "sk" + "-1234567890abcdef"
	got := webRuntimeLogMessage("provider failed: api" + "_key=" + rawAPIKey + " bear" + "er abc.def tok" + "en=abc123")
	for _, forbidden := range []string{rawAPIKey, "abc.def", "abc123"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("runtime log message leaked credential %q in %q", forbidden, got)
		}
	}
	if !strings.Contains(got, "<redacted>") {
		t.Fatalf("expected redacted marker in %q", got)
	}
}

func TestFriendlyRuntimeErrorExplainsAuthenticationFailure(t *testing.T) {
	got := webFriendlyRuntimeError("stream processing error: API error (401): Authentication Fails")
	if strings.Contains(got, "Authentication Fails") {
		t.Fatalf("expected user-friendly auth error, got %q", got)
	}
	if !strings.Contains(got, "服务商认证失败") || !strings.Contains(got, "环境变量") {
		t.Fatalf("auth error should explain next action, got %q", got)
	}
}

func TestWebCredentialSummaryForDeepSeekEnv(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "test-key")
	cfg := &config.Config{
		DefaultProvider: types.ProviderDeepSeek,
		Providers: map[types.ModelProvider]provider.ProviderConfig{
			types.ProviderDeepSeek: {APIKey: "test-key"},
		},
	}
	got := webCredentialSummaryFor(cfg)
	if !got.Loaded || got.EnvVar != "DEEPSEEK_API_KEY" || got.Source != "environment" {
		t.Fatalf("unexpected credential summary: %#v", got)
	}
	if strings.Contains(fmt.Sprintf("%#v", got), "test-key") {
		t.Fatalf("credential summary leaked key: %#v", got)
	}
}

func TestWebStatusEventForHarness(t *testing.T) {
	ws := &webSession{
		messages: []types.Message{{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: "hello"}},
		}},
	}

	evt := webStatusEventForHarness("session-1", ws, harness.Event{
		Type: harness.EventTurnStarted,
		Data: 3,
	})
	if evt == nil || evt["event"] != "status" {
		t.Fatalf("expected status event, got %#v", evt)
	}
	data, ok := evt["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected status data map, got %#v", evt["data"])
	}
	if data["session_id"] != "session-1" || data["running"] != true || data["turn"] != 3 {
		t.Fatalf("unexpected status data: %#v", data)
	}
	if data["message_count"] != 1 {
		t.Fatalf("unexpected message count: %#v", data["message_count"])
	}

	done := webStatusEventForHarness("session-1", ws, harness.Event{Type: harness.EventTurnComplete})
	doneData := done["data"].(map[string]any)
	if doneData["running"] != false {
		t.Fatalf("turn complete should mark running false: %#v", doneData)
	}
}

func TestHarnessEventToMapToolEventsIncludeTimelineMetadata(t *testing.T) {
	toolEvt := harnessEventToMap(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-1",
			Name:   "bash",
			Input:  map[string]any{"command": "go test ./..."},
			Status: "running",
		},
	})
	if toolEvt["event"] != "tool" {
		t.Fatalf("expected tool event, got %#v", toolEvt)
	}
	toolData := toolEvt["data"].(map[string]any)
	if toolData["id"] != "call-1" || toolData["status"] != "running" {
		t.Fatalf("tool metadata missing: %#v", toolData)
	}
	if toolData["target"] != "go test ./..." {
		t.Fatalf("tool target = %#v", toolData["target"])
	}
	if ts, ok := toolData["timestamp_ms"].(int64); !ok || ts <= 0 {
		t.Fatalf("tool timestamp missing: %#v", toolData["timestamp_ms"])
	}

	resultEvt := harnessEventToMap(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-1",
			Name:    "bash",
			Content: "ok",
			IsError: true,
			File:    "internal/app/web.go",
		},
	})
	if resultEvt["event"] != "tool_result" {
		t.Fatalf("expected tool_result event, got %#v", resultEvt)
	}
	resultData := resultEvt["data"].(map[string]any)
	if resultData["callId"] != "call-1" || resultData["status"] != "error" || resultData["target"] != "internal/app/web.go" {
		t.Fatalf("result metadata missing: %#v", resultData)
	}
	if ts, ok := resultData["timestamp_ms"].(int64); !ok || ts <= 0 {
		t.Fatalf("result timestamp missing: %#v", resultData["timestamp_ms"])
	}
}

func TestHarnessEventToMapToolResultIncludesWriteDiff(t *testing.T) {
	state := make(map[string]webToolCallState)
	toolEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:   "call-write",
			Name: "write",
			Input: map[string]any{
				"file_path": "hello.txt",
				"content":   "hello\nworld",
			},
			Status: "running",
		},
	}, state)
	toolData := toolEvt["data"].(map[string]any)
	if diff, ok := toolData["diff"].(*webPermissionDiff); !ok || diff == nil || diff.Kind != "write" || diff.File != "hello.txt" {
		t.Fatalf("tool call should include write diff, got %#v", toolData["diff"])
	}

	resultEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-write",
			Name:    "write",
			Content: "ok",
		},
	}, state)
	resultData := resultEvt["data"].(map[string]any)
	diff, ok := resultData["diff"].(*webPermissionDiff)
	if !ok || diff == nil {
		t.Fatalf("tool result should include write diff, got %#v", resultData["diff"])
	}
	if resultData["target"] != "hello.txt" {
		t.Fatalf("tool result target should use diff file, got %#v", resultData["target"])
	}
	if diff.Kind != "write" || diff.File != "hello.txt" || len(diff.Lines) != 2 {
		t.Fatalf("unexpected write diff: %#v", diff)
	}
}

func TestHarnessEventToMapToolResultIncludesGoTestSummary(t *testing.T) {
	state := make(map[string]webToolCallState)
	harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-test",
			Name:   "bash",
			Input:  map[string]any{"command": "go test ./..."},
			Status: "running",
		},
	}, state)

	resultEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-test",
			Name:    "bash",
			Content: "ok  \tgithub.com/alaric-ai/alaric/internal/app\t0.12s\nFAIL\tgithub.com/alaric-ai/alaric/internal/web\t0.01s\n--- FAIL: TestThing (0.00s)\n",
			IsError: true,
		},
	}, state)
	resultData := resultEvt["data"].(map[string]any)
	summary, ok := resultData["test_summary"].(*webTestSummary)
	if !ok || summary == nil {
		t.Fatalf("expected test summary, got %#v", resultData["test_summary"])
	}
	if summary.Status != "failed" || len(summary.Packages) != 2 || len(summary.Failures) != 1 {
		t.Fatalf("unexpected test summary: %#v", summary)
	}
	if summary.Packages[0].Status != "passed" || summary.Packages[1].Status != "failed" {
		t.Fatalf("unexpected package statuses: %#v", summary.Packages)
	}
}

func TestHarnessEventToMapToolResultIncludesGoTestJSONSummary(t *testing.T) {
	state := make(map[string]webToolCallState)
	harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-json-test",
			Name:   "bash",
			Input:  map[string]any{"command": "go test -json ./internal/app"},
			Status: "running",
		},
	}, state)

	output := strings.Join([]string{
		`{"Action":"run","Package":"github.com/alaric-ai/alaric/internal/app","Test":"TestThing"}`,
		`{"Action":"output","Package":"github.com/alaric-ai/alaric/internal/app","Test":"TestThing","Output":"--- FAIL: TestThing (0.00s)\n"}`,
		`{"Action":"fail","Package":"github.com/alaric-ai/alaric/internal/app","Elapsed":0.12}`,
	}, "\n")
	resultEvt := harnessEventToMapWithState(harness.Event{
		Type: harness.EventToolResult,
		Data: harness.ToolResultData{
			CallID:  "call-json-test",
			Name:    "bash",
			Content: output,
			IsError: true,
		},
	}, state)
	resultData := resultEvt["data"].(map[string]any)
	summary, ok := resultData["test_summary"].(*webTestSummary)
	if !ok || summary == nil {
		t.Fatalf("expected JSON test summary, got %#v", resultData["test_summary"])
	}
	if summary.Status != "failed" || len(summary.Packages) != 1 || summary.Packages[0].Status != "failed" {
		t.Fatalf("unexpected JSON summary: %#v", summary)
	}
	if len(summary.Failures) != 1 || !strings.Contains(summary.Failures[0], "TestThing") {
		t.Fatalf("unexpected JSON failures: %#v", summary.Failures)
	}
}

func TestWebStepEventForHarness(t *testing.T) {
	evt := webStepEventForHarness(harness.Event{
		Type: harness.EventToolCall,
		Data: harness.ToolCallData{
			ID:     "call-step",
			Name:   "bash",
			Input:  map[string]any{"command": "go test ./..."},
			Status: "running",
		},
	})
	if evt == nil || evt["event"] != "step_update" {
		t.Fatalf("expected step_update event, got %#v", evt)
	}
	data := evt["data"].(map[string]any)
	if data["status"] != "running" || !strings.Contains(fmt.Sprint(data["title"]), "go test ./...") {
		t.Fatalf("unexpected step data: %#v", data)
	}
}

func TestWebGoalEventFromMetadata(t *testing.T) {
	evt := webGoalEventFromMetadata(map[string]any{
		"goal_id":      "goal-1",
		"description":  "ship feature",
		"session_id":   "session-1",
		"token_budget": 5000,
		"steps": []commands.GoalStepInfo{{
			ID:     "step-1",
			Title:  "inspect",
			Status: "running",
		}},
	}, "active")
	if evt == nil || evt["event"] != "goal_update" {
		t.Fatalf("expected goal_update event, got %#v", evt)
	}
	data := evt["data"].(map[string]any)
	if data["id"] != "goal-1" || data["description"] != "ship feature" || data["status"] != "active" {
		t.Fatalf("unexpected goal data: %#v", data)
	}
	if data["token_budget"] != 5000 {
		t.Fatalf("unexpected token budget: %#v", data["token_budget"])
	}
	steps, ok := data["steps"].([]commands.GoalStepInfo)
	if !ok || len(steps) != 1 || steps[0].ID != "step-1" {
		t.Fatalf("unexpected steps: %#v", data["steps"])
	}
}

func TestChatPageContainsEnhancedToolTimelineUI(t *testing.T) {
	required := []string{
		"var toolCards={}",
		"var changes=[]",
		"var workspaceCollapsed={}",
		"var workspaceFocusLine=0",
		"var workspaceContentResults=[]",
		"var workspaceEditing=false",
		"var workspaceEditBaseHash=''",
		"var workspaceLastSavedPath=''",
		"var testSummaries=[]",
		"var planSteps=[]",
		"var activeGoal=null",
		"var stepDetailEditor=null",
		"function setInspectorTab",
		"function buildToolCard",
		"function finishToolCard",
		"function recordChange",
		"function recordTestSummary",
		"function renderChanges",
		"function renderGitReview",
		"function renderGitReviewFilters",
		"function gitDeliveryCheck",
		"function renderGitDeliveryCheck",
		"function latestDeliveryTest",
		"function deliveryTestLabel",
		"function deliveryDocsChanged",
		"function deliveryValidationActions",
		"function deliveryValidationPrompt",
		"function draftDeliveryValidation",
		"function gitCandidateReview",
		"function gitCandidateReviewActions",
		"function gitCandidatePrompt",
		"function formatGitCandidateCommitDraft",
		"function draftGitCandidateReview",
		"function renderGitCandidateReview",
		"function setGitReviewFilter",
		"function gitReviewFilteredFiles",
		"function renderGitDiffSources",
		"function gitReviewGroups",
		"function gitReviewDiffActions",
		"function gitStatsText",
		"function gitFileMetaText",
		"function renderDiagnostics",
		"function renderRunReviews",
		"function diagnosticRow",
		"function renderTests",
		"function renderGit",
		"function renderLogs",
		"function renderLSP",
		"function renderMCP",
		"function recommendSessions",
		"function openCommandCenter",
		"function closeCommandCenter",
		"function collectCommandCenterItems",
		"function activateCommandCenterItem",
		"function welcomeHTML",
		"function renderWelcome",
		"function setConnectionState",
		"function inspectorPanelSummary",
		"function renderPanelSummary",
		"function runPanelSummaryAction",
		"function focusElementById",
		"function renderGoalStrip",
		"function goalStripInfo",
		"function openGoalStrip",
		"function renderGoals",
		"function renderGoalFilters",
		"function renderSteps",
		"function displaySteps",
		"function stepMetaText",
		"function stepDetailEditorEl",
		"function openStepDetail",
		"function cancelStepDetail",
		"function submitStepDetail",
		"function createGoalStep",
		"function updateGoalStep",
		"function postGoalStep",
		"function refreshWorkspace",
		"function searchWorkspaceContent",
		"function clearWorkspaceContentSearch",
		"function renderWorkspaceContentResults",
		"function workspaceSearchResultRow",
		"function openWorkspaceSearchResult",
		"function renderWorkspaceTree",
		"function workspaceVisibleEntries",
		"function workspaceEntryLabel",
		"function toggleWorkspaceDir",
		"function appendWorkspaceHighlight",
		"function expandWorkspaceAncestors",
		"function workspaceFileEditText",
		"function startWorkspaceEdit",
		"function cancelWorkspaceEdit",
		"function saveWorkspaceFile",
		"function openWorkspaceSavedDiff",
		"function openWorkspaceFile",
		"function openWorkspaceFileExternal",
		"function renderWorkspaceFile",
		"function openGitDiff",
		"function renderGitDiff",
		"function renderGitDiffReviewTools",
		"function gitDiffRiskInfo",
		"function gitDiffRiskLabel",
		"function gitDiffRiskText",
		"function formatGitDiffSummary",
		"function gitDiffReviewPrompt",
		"function draftGitDiffReviewPrompt",
		"function formatGitCommitDraft",
		"function draftGitCommitMessage",
		"function renderGitCompareSummary",
		"function applyHistory",
		"function resolvePerm",
		"function recordStep",
		"function handleGoalUpdate",
		"function toolSection",
		"function addFlow",
		`<span>变更</span><span id="chgCount">0</span>`,
		`id="gitReviewSummary"`,
		`id="gitDeliveryCheck"`,
		`id="gitCandidateReview"`,
		`id="gitReviewSearch"`,
		`id="gitReviewFilters"`,
		`id="gitReviewList"`,
		`id="gitDiffSources"`,
		`id="toolChangeCount"`,
		`id="wsContentSearch"`,
		`id="wsContentResults"`,
		`id="wsContentStatus"`,
		`/api/workspace/search?q=`,
		`/api/workspace/save`,
		`.file-line.focus`,
		`.workspace-edit-area`,
		`workspaceFocusLine=Number(line)||0`,
		`base_hash:workspaceEditBaseHash`,
		`workspaceLastSavedPath=data.path||workspaceFile.path||''`,
		`textContent='查看变更'`,
		`openWorkspaceSavedDiff(data.path)`,
		`textContent='回到编辑'`,
		`textContent='复制路径'`,
		`textContent='复制摘要'`,
		`textContent='复制提交说明'`,
		`textContent='刷新 Diff'`,
		`textContent='生成审查提示'`,
		`textContent='生成提交草稿'`,
		`fillReviewSuggestion(gitDiffReviewPrompt(data),'审查提示')`,
		`fillReviewSuggestion(formatGitCommitDraft(data),'提交草稿')`,
		`className='git-diff-review-tools'`,
		`className='git-diff-risk '+risk.level`,
		`className='git-risk-pill '+risk.level`,
		`className='git-delivery-check '`,
		`textContent='交付检查'`,
		`textContent=check.label`,
		`['风险',check.high+' 高 / '+check.medium+' 中']`,
		`['文档记录',check.docsChanged?'已包含':'未看到']`,
		`className='git-delivery-actions'`,
		`className='git-delivery-action'`,
		`['app-tests','应用测试','go test -count=1 ./internal/app']`,
		`['secret-scan','敏感扫描','扫描当前 diff 和 staged diff 的 key/token/password 形态']`,
		`fillReviewSuggestion(deliveryValidationPrompt(kind,(statusData&&statusData.git)||{}),'验证任务')`,
		`className='git-candidate-review '`,
		`textContent='候选提交'`,
		`['会进入提交',review.staged+' 个']`,
		`['未纳入',review.notIncluded+' 个']`,
		`['review','审查候选提交','检查会进入提交的已暂存内容']`,
		`['excluded','检查未纳入','检查未暂存、混合和未跟踪内容']`,
		`fillReviewSuggestion(gitCandidatePrompt(kind,(statusData&&statusData.git)||{}),'候选提交')`,
		`className='chg-kind saved'`,
		`className='chg-kind risk-'+risk.level`,
		`openWorkspaceFile(data.path,0,true)`,
		`textContent='编辑'`,
		`workspaceSaving?'保存中':'保存'`,
		`textContent='取消'`,
		`<span>文件</span><span id="wsCount">0</span>`,
		`onclick="expandWorkspaceTree()"`,
		`onclick="collapseWorkspaceTree()"`,
		`<span>预览</span><span id="wsFileMeta">无</span>`,
		`<span>Git Diff</span><span id="gitDiffMeta">无</span>`,
		`<span>计划 / Goal</span><span id="goalCount">0</span>`,
		`<span>步骤</span><span id="stepCount">0</span>`,
		`id="goalStepInput"`,
		`/api/goal/step`,
		`/api/workspace/tree`,
		`/api/workspace/file?path=`,
		`/api/workspace/open`,
		`/api/git/diff?path=`,
		`&source=`,
		`case 'permission_resolved':resolvePerm(d.data);break;`,
		`<span>诊断</span><span id="diagCount">0</span>`,
		`<span>测试</span><span id="testCount">0</span>`,
		"var diagnosticHistory=[]",
		`<span>Git</span><span id="gitBranch">未知</span>`,
		`<span>LSP</span><span id="lspCount">0</span>`,
		`<span>MCP</span><span id="mcpCount">0</span>`,
		`id="sessionSearch"`,
		`id="sideSessions"`,
		`id="sideStatus"`,
		`onclick="newSess()"`,
		`onclick="switchSideTab('sessions')"`,
		`onclick="refreshSessions()"`,
		`id="commandCenter"`,
		`id="ccInput"`,
		`id="panelSummary"`,
		`id="panelSummaryTitle"`,
		`id="panelSummaryStatus"`,
		`id="panelSummaryBody"`,
		`id="panelSummaryActions"`,
		`class="panel-summary ready"`,
		`title:'变更与交付'`,
		`actions:[['审查候选提交','draftGitCandidateReview',true,'review'],['验证任务','draftDeliveryValidation',false,'app-tests']]`,
		`btn.className='panel-summary-action'+(item[2]?' primary':'')`,
		`runPanelSummaryAction(fn,arg)`,
		`id="connState"`,
		`id="wel"`,
		`id="goalStrip"`,
		`class="search-trigger"`,
		`data-mobile="status"`,
		`data-panel="diagnostics"`,
		`class="mobile-nav"`,
		"function setMobileView",
		"function syncResponsiveLayout",
		"tool-state running",
		"tool-copy",
		"chg-list",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing marker %q", marker)
		}
	}
}

func TestChatPageLayoutCSSSupportsScrollablePanels(t *testing.T) {
	required := []string{
		".main{flex:1;display:grid;grid-template-columns:260px minmax(0,1fr) 320px",
		".sidebar{background:var(--bg2);border-right:1px solid var(--border);display:flex;flex-direction:column;min-width:0;min-height:0;overflow:hidden}",
		".session-tools{padding:10px 12px;border-bottom:1px solid var(--border);display:grid;gap:8px;flex:0 0 auto;max-height:38vh;overflow:auto}",
		".si{padding:8px 10px;border:1px solid transparent;border-radius:6px;cursor:pointer;font-size:13px;margin:2px 4px;min-height:48px;display:grid;gap:4px",
		".si.active{background:var(--bg3);color:var(--text);border-color:rgba(88,166,255,.55);box-shadow:inset 3px 0 0 var(--accent)",
		".sidebar-list{flex:1 1 auto;min-height:0;overflow-y:auto;padding:6px 4px;overscroll-behavior:contain;scrollbar-gutter:stable}",
		".chat{flex:1;display:flex;flex-direction:column;min-width:0;min-height:0;overflow:hidden;position:relative}",
		".starter{display:flex;gap:7px;padding:8px 16px 0",
		".side-tab.active{color:var(--accent);border-bottom-color:var(--accent)}",
		".btn-d{background:var(--red);color:#fff}",
		".starter.compact{display:none}",
		`id="taskLauncher"`,
		"function shouldCompactStarter",
		"function updateStarterState",
		".inspector-toggle{width:26px;height:26px;border:1px solid var(--border)",
		".inspector{background:var(--bg2);border-left:1px solid var(--border);display:flex;flex-direction:column;overflow:hidden;min-width:0;min-height:0}",
		".inspector-body{flex:1 1 auto;min-height:0;overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable}",
		".metric-groups{display:grid;gap:10px}",
		".metric.ok{border-color:rgba(63,185,80,.45)}",
		".ws-tree{display:flex;flex-direction:column;max-height:360px;overflow-y:auto}",
		".ws-row.collapsed .ws-name{color:var(--text2)}",
		".ws-mark{background:rgba(88,166,255,.18)",
		".file-pre,.diff-pre{max-height:360px;overflow:auto",
		".msgs{flex:1 1 auto;min-height:0;overflow-y:auto;padding:16px 24px;overscroll-behavior:contain;scrollbar-gutter:stable}",
		`id="newUpdates"`,
		`id="scrollTools"`,
		".scroll-tools{position:absolute;right:16px;bottom:78px;display:flex;gap:6px;opacity:0;pointer-events:none",
		"function scrollMetrics",
		"function nearBottom",
		"function setUpdatePill",
		"function updateScrollTools",
		"function jumpToLatest",
		"function jumpToTop",
		"function sd(force)",
		"function renderSessionBar",
		"function openSessionList",
		"function requestClearCurrentSession",
		"function scrollActiveSessionIntoView",
		`aria-label="展开检查器">◀</button>`,
		"toggle.textContent=inspectorCollapsed?'◀':'▶'",
		"@media(max-width:1200px){.main{grid-template-columns:220px minmax(0,1fr) 280px}",
		".main.mobile-sessions .sidebar{display:flex;position:fixed;z-index:20;left:0;right:0;top:76px;height:calc(100dvh - 76px);border-right:none;min-height:0;overflow:hidden}",
		".main.mobile-sessions .session-tools{max-height:32vh;overflow-y:auto}",
		".main.mobile-sessions .sidebar-list{overflow-y:auto;-webkit-overflow-scrolling:touch}",
		".main.mobile-status .chat,.main.mobile-status .sidebar{display:none}",
		".panel-summary{padding:8px 10px}",
		".starter{padding:6px 10px 0}",
		".new-updates{bottom:102px}",
		".scroll-tools{right:10px;bottom:102px}",
		"#bProvider,#bPerm{display:none}",
		"window.matchMedia('(max-width: 980px)')",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing layout marker %q", marker)
		}
	}
}

func TestChatPageChatStreamComfortMarkers(t *testing.T) {
	required := []string{
		".thinking-dock{border:1px solid rgba(88,166,255,.25)",
		".mb.asst{max-width:min(90%,820px)}",
		".mb{margin-bottom:18px;animation:fadeIn .2s ease;display:flex;flex-direction:column",
		".msg-head{display:flex;align-items:center;gap:7px",
		".mb.streaming .msg-state{color:var(--accent)",
		"function createMsgHead",
		"function updateMsgState",
		"b.appendChild(createMsgHead('assistant','生成中'))",
		"d.appendChild(createMsgHead(role,role==='user'?'已发送':'完成'))",
		"updateMsgState(curBlock,'完成',true)",
		".mb.asst .ct ul{margin:8px 0 8px 18px",
		"function currentThinkingDock",
		"function lastAssistantBlock",
		"function finishThinkingDock",
		"host.insertBefore(b,host.firstChild)",
		"if(kind==='running'||kind==='done'||kind==='usage')return;",
		"if(activeGoal.status==='complete'||activeGoal.status==='failed'||activeGoal.status==='paused'||activeGoal.status==='budget_limited')addGoalNote(activeGoal);",
		"c.className='tc call';",
		"function(block){var items=block.trim().split",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing chat comfort marker %q", marker)
		}
	}
	forbidden := []string{
		"var b=M.querySelector('.thk:last-child');",
		"M.appendChild(b);}",
		"addFlow('usage','Usage +'+t+' tok')",
		"addFlow('running','Tool running:",
		"addFlow(isErr?'error':'done','Tool ",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("chat page should not keep noisy chat stream marker %q", marker)
		}
	}
}

func TestChatPageDraftSourceMarkers(t *testing.T) {
	required := []string{
		`class="composer-wrap"`,
		`class="composer-intent" id="composerIntent"`,
		`id="composerIntentKind"`,
		`id="composerIntentText"`,
		`id="runHint"`,
		`class="command-confirm" id="commandConfirm"`,
		`id="commandConfirmTitle"`,
		`id="commandConfirmNote"`,
		`onclick="confirmCommandIntent()"`,
		`class="draft-source" id="draftSource"`,
		`id="draftSourceKind"`,
		`id="draftSourceTitle"`,
		`id="draftSourceNote"`,
		`onclick="clearDraftSource()"`,
		`onclick="clearComposerInput()"`,
		`oninput="onComposerInput()"`,
		".composer-intent{display:flex;align-items:center;gap:8px",
		".command-confirm{border:1px solid rgba(210,153,29,.45)",
		".draft-source{border:1px solid rgba(88,166,255,.28)",
		".draft-source.edited{border-color:rgba(210,153,29,.45)",
		".draft-source.appended{border-color:rgba(163,113,247,.45)",
		"var draftSource=null;",
		"var commandIntentConfirmed=false;",
		"var lastComposerIntent=null;",
		"function setDraftSource",
		"function clearDraftSource",
		"function clearComposerInput",
		"function onComposerInput",
		"function renderDraftSource",
		"function commandDescription",
		"function composerIntent",
		"function updateComposerIntent",
		"function renderCommandConfirm",
		"function confirmCommandIntent",
		"function renderRunHint",
		"setDraftSource('任务模板',label||'任务'",
		"setDraftSource('建议草稿',label||'建议'",
		"setDraftSource('Goal 步骤',(step&&step.title)||'步骤'",
		"setDraftSource(text.charAt(0)==='/'?'命令':'手动草稿'",
		"commandIntentConfirmed=false;clearDraftSource();setInfo('正在发送...')",
		"draftSource=null;commandIntentConfirmed=false;renderDraftSource();updateComposerIntent();",
		"已手动修改草稿，发送前再确认。",
		"已追加到现有输入后方，发送前请整体确认。",
		"请先确认这个命令再发送",
		"命令已确认，按发送继续",
		"if(draftSource&&draftSource.kind==='Goal 步骤')pendingGoalStepRun=null;",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing draft source marker %q", marker)
		}
	}
	forbidden := []string{
		"function runCmd(text){if(!text||exited)return;fillCmd(text);doSend();}",
		"function qs(el){if(I&&!exited)I.value=el.textContent;doSend();}",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("composer guardrail should avoid auto-send marker %q", marker)
		}
	}
}

func TestChatPageWorkbenchWelcomeMarkers(t *testing.T) {
	required := []string{
		".welcome{display:grid;gap:12px;align-content:start",
		".welcome-panel{display:grid;gap:12px}",
		".welcome-summary{font-size:13px;color:var(--text2);line-height:1.45}",
		".welcome-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}",
		".welcome-actions{display:flex;flex-wrap:wrap;gap:7px}",
		".welcome-hidden{display:none}",
		".welcome-state.ready{color:var(--green)",
		".conn{border:1px solid var(--border);border-radius:999px",
		`<span class="conn sync" id="connState">加载中</span>`,
		`<div class="welcome" id="wel"></div>`,
		`id="welSummary"`,
		`模型与凭据`,
		`会话与 Git`,
		`运行检查`,
		`id="welModel"`,
		`id="welSession"`,
		`id="welGit"`,
		`id="welWorkspace"`,
		`id="welTests"`,
		`id="welGoal"`,
		`id="welDiag"`,
		`id="welLogs"`,
		`id="welCredentials"`,
		`id="rtCredentials"`,
		"function showWelcome",
		"function markWelcomeTile",
		"function renderCredentialStatus",
		"function runtimeErrorInfo",
		"function clientSafeText",
		"setConnectionState('offline','离线')",
		"setConnectionState('error','error')",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing workbench marker %q", marker)
		}
	}
}

func TestChatPageGoalStepInlineDetailEditorMarkers(t *testing.T) {
	forbidden := []string{
		"window.prompt",
		"Failure reason','')",
		"Skip reason','')",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("chat page should use inline step detail editor instead of %q", marker)
		}
	}
	required := []string{
		".step-detail-editor{border:1px solid var(--border)",
		".step-detail-input{width:100%;min-height:58px",
		"var stepDetailEditor=null",
		"function stepDetailEditorEl",
		"function openStepDetail",
		"function cancelStepDetail",
		"function submitStepDetail",
		`input.id='stepDetailInput'`,
		`if(a==='fail'||a==='skip')openStepDetail(a,id);`,
		`updateGoalStep(action,stepID,detail);`,
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing inline step detail marker %q", marker)
		}
	}
}

func TestChatPageGoalStepResponseUsesPersistedStepsOnly(t *testing.T) {
	forbidden := "\n  recordStep({id:step.id,status:step.status,title:'步骤 '+statusLabel(label)+': '+(step.title||'步骤')"
	if strings.Contains(chatPage, forbidden) {
		t.Fatal("goal step API response should not always append a duplicate transient step")
	}
	required := `if(!data.goals)recordStep({id:step.id,status:step.status,title:'步骤 '+statusLabel(label)+': '+(step.title||'步骤')`
	if !strings.Contains(chatPage, required) {
		t.Fatal("goal step API response should only record a transient step when no persisted goals were returned")
	}
}

func TestChatPagePermissionResolutionMarkers(t *testing.T) {
	required := []string{
		`case 'permission_resolved':resolvePerm(d.data);break;`,
		"function resolvePerm",
		"dataset.permissionId=permID",
		"perm-result",
		"本会话已允许",
		".perm.resolved",
		".perm.canceled",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing permission resolution marker %q", marker)
		}
	}
}

func TestChatPageGoalStripMarkers(t *testing.T) {
	required := []string{
		".goal-strip{border-top:1px solid var(--border)",
		".goal-strip.show{display:flex}",
		".goal-strip.running .goal-dot{background:var(--accent)",
		".goal-strip.complete .goal-strip-state{color:var(--green)",
		".goal-strip.failed .goal-strip-state{color:var(--red)",
		`<div class="goal-strip" id="goalStrip" onclick="openGoalStrip()" title="打开 Goal 面板">`,
		`id="goalStripState"`,
		`id="goalStripTitle"`,
		`id="goalStripMeta"`,
		"function renderGoalStrip",
		"function goalStripInfo",
		"function goalStripKind",
		"function goalStripPayload",
		"function openGoalStrip",
		"renderGoalStrip();",
		"scheduler.running_goal",
		"scheduler.queued_goals",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing goal strip marker %q", marker)
		}
	}
}

func TestChatPageCommandCenterMarkers(t *testing.T) {
	required := []string{
		".command-center{position:fixed;inset:0;z-index:1000;display:none}",
		".command-center.open{display:block}",
		".cc-panel{position:absolute;top:56px;left:50%;transform:translateX(-50%)",
		".cc-group{display:flex;align-items:center;justify-content:space-between",
		".cc-row:hover,.cc-row.active{background:var(--bg3);border-color:var(--border)}",
		".cc-match{font-family:var(--mono);font-size:10px",
		`<button class="search-trigger" onclick="openCommandCenter()"`,
		`role="dialog" aria-label="命令中心"`,
		`placeholder="搜索工作区..."`,
		"var commandCenterOpen=false",
		"var commandCenterItems=[]",
		"var commandCenterRecency=loadCommandCenterRecency()",
		"var taskTemplates=[",
		"function bindCommandCenterKeys",
		"function commandCenterKeyNav",
		"function renderCommandCenterRows",
		"function commandCenterGroupLabel",
		"function commandCenterGroupCount",
		"function syncCommandCenterActive",
		"add('task',tpl.label||''",
		"add('multi-agent','多 Agent 处理当前任务'",
		"add('command',c.name||''",
		"add('session',ss.title||ss.id",
		"add('goal',goal.description||goal.id",
		"add('step',step.title||stepID",
		"add('git',file.path||'-'",
		"gitFileMetaText(file)",
		"add('file',entry.path||entry.name",
		"add('change',change.file||'-'",
		"add('review',review.title||review.id",
		"openInspectorPanel('goal')",
		"prepareGoalStepRun(parts[1]||'')",
		"openWorkspaceFile(item.payload)",
		"openGitDiff(item.payload)",
		"openInspectorPanel('changes')",
		"activateRunReview(item.payload)",
		"applyTaskTemplate(item.payload)",
		"draftMultiAgentTask()",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing command center marker %q", marker)
		}
	}
}

func TestChatPageGoalStepExecutionMarkers(t *testing.T) {
	required := []string{
		".step-row.current{border-color:rgba(88,166,255,.6)",
		".step-review{border:1px solid rgba(48,54,61,.75)",
		"var pendingGoalStepRun=null",
		"var currentGoalStepRun=null",
		"var stepRunReviews=[]",
		"var stepRunSeq=0",
		"var selectedStepRunReviewID=''",
		"var expandedStepRunReviewID=''",
		"var reviewFilter='all'",
		`data-tab="review"`,
		`data-panel="review"`,
		`id="reviewSearch"`,
		`id="reviewFilters"`,
		`id="reviewList"`,
		`id="reviewCount"`,
		"actions.push(['execute','执行']);",
		"if(a==='execute')prepareGoalStepRun(id);",
		"function goalStepByID",
		"function goalStepRunPrompt",
		"function prepareGoalStepRun",
		"function fillGoalStepPrompt",
		"function isCurrentGoalStepRun",
		"function beginStepRunReview",
		"function finishCurrentStepRunReview",
		"function attachChangeToCurrentStepRun",
		"function attachTestToCurrentStepRun",
		"function latestStepRunReview",
		"function stepRunReviewByID",
		"function findStepRunGoal",
		"function findStepRunStep",
		"function stepRunReviewStorageKey",
		"function safeReviewString",
		"function sanitizeStepRunReview",
		"function maxStepRunSeq",
		"function persistStepRunReviews",
		"function loadStepRunReviews",
		"function stepRunReviewEl",
		"function stepRunReviewText",
		"function formatRunReviewSummary",
		"function formatRunReviewMarkdown",
		"function reviewTestSummaryLine",
		"function copyRunReviewSummary",
		"function stepRunReviewActions",
		"function renderRunReviews",
		"function renderReviewFilters",
		"function reviewFilteredReviews",
		"function reviewMatchesFilter",
		"function reviewSearchText",
		"function runReviewRow",
		"function stepRunReviewMeta",
		"function activateRunReview",
		"function runReviewActions",
		"function toggleRunReviewDetail",
		"function runReviewExpandedDetail",
		"function reviewDetailSection",
		"function stepRunSuggestions",
		"function stepRunSuggestionBar",
		"function applyStepRunSuggestion",
		"function nextStepAfterReview",
		"function stepRunSuggestionPrompt",
		"function runReviewNextActionLabel",
		"function runReviewNextStepPrompt",
		"function draftRunReviewNextStep",
		"function fillReviewSuggestion",
		"function fallbackCopyText",
		"function updateCurrentStepRunFromGoal",
		"localStorage.setItem(stepRunReviewStorageKey(),JSON.stringify(safe))",
		"localStorage.getItem(stepRunReviewStorageKey())",
		"return 'alaric.stepRunReviews.'+String(sid||'local')",
		"persistStepRunReviews();",
		"copyRunReviewSummary(review,'markdown',mdBtn)",
		"draftRunReviewNextStep(review)",
		"formatRunReviewMarkdown(review)",
		"expandedStepRunReviewID=expandedStepRunReviewID===id?'':id",
		"cpText(text,btn,restoreLabel)",
		"复制摘要",
		"复制 Markdown",
		"展开详情",
		"下一步草稿",
		"loadStepRunReviews();renderChanges();renderTests();renderGoals();renderSteps();renderRunReviews();renderGoalStrip();",
		"请继续执行当前 Goal 的这个步骤：",
		"要求：",
		"existing+'\\n\\n---\\n'+text",
		"pendingGoalStepRun={goal_id:goal.id,step_id:step.id,title:step.title||'步骤',source:'goal_step'}",
		"var stepRun=pendingGoalStepRun",
		"payload.goal_step_id=stepRun.step_id;",
		"payload.source=stepRun.source||'goal_step';",
		"beginStepRunReview(stepRun,r.request_id)",
		"finishCurrentStepRunReview(null,'')",
		"finishCurrentStepRunReview('failed'",
		"finishCurrentStepRunReview('canceled'",
		"attachChangeToCurrentStepRun(item);",
		"attachTestToCurrentStepRun(item);",
		"本轮执行中",
		"复盘 ",
		"查看变更",
		"查看测试",
		"暂无测试摘要",
		"运行复盘",
		"搜索复盘...",
		"没有匹配的步骤复盘",
		"暂无步骤复盘",
		"有变更",
		"有测试",
		"定位步骤",
		"继续下一个步骤",
		"重试失败步骤",
		"补充测试",
		"做代码审查",
		"更新文档",
		"已填入建议：",
		"请根据这个步骤的执行结果更新开发记录和相关文档：",
		"不写入任何 API Key、Token 或私密值",
		"setInfo('已填入步骤执行：'",
		"function commandCenterStepPriority",
		"add('step',step.title||stepID",
		"'goal-step',goal.id+'|'+stepID",
		"aliases:[step.title,step.detail,step.status,goal.description,goal.id,stepID,'goal step','步骤执行','执行步骤']",
		"if(kind==='goal'||kind==='step')return 'goals';",
		"if(kind==='review')return 'reviews';",
		"if(kind==='step')return 24;",
		"if(kind==='review')return 23;",
		"prepareGoalStepRun(parts[1]||'')",
		"commandCenterKindLabel(kind)",
		"step:'步骤'",
		"review:'复盘'",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing goal step execution marker %q", marker)
		}
	}
	forbidden := []string{
		"prepareGoalStepRun(parts[1]||'');doSend()",
		"fillGoalStepPrompt(text,step);doSend()",
		"applyStepRunSuggestion(kind,review,label);doSend()",
		"fillReviewSuggestion(text,label);doSend()",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("goal step execution should fill composer without auto-sending, found %q", marker)
		}
	}
}

func TestChatPageTaskLauncherMarkers(t *testing.T) {
	required := []string{
		".starter{display:flex;gap:7px",
		".starter.compact{display:none}",
		".starter-chip{border:1px solid var(--border)",
		`<div class="starter" id="taskLauncher" aria-label="任务启动器"></div>`,
		"renderTaskLauncher();",
		"id:'bug',label:'修 Bug'",
		"id:'feature',label:'加功能'",
		"id:'ui',label:'优化 UI'",
		"id:'test',label:'写测试'",
		"id:'review',label:'代码审查'",
		"id:'docs',label:'整理文档'",
		"function taskTemplateByID",
		"function renderTaskLauncher",
		"function shouldCompactStarter",
		"function updateStarterState",
		"updateStarterState();",
		"function selectedWorkspaceContext",
		"function selectedGitContext",
		"function currentGoalContext",
		"function taskTemplateContext",
		"function applyTaskTemplate",
		"function fillTaskTemplate",
		"当前文件：",
		"当前变更：",
		"当前 Goal：",
		"existing+'\\n\\n---\\n'+text",
		"setInfo('已填入任务模板：'",
		"fillTaskTemplate(text,tpl.label,appended);",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing task starter marker %q", marker)
		}
	}
	forbidden := []string{
		"applyTaskTemplate(id);doSend()",
		"fillTaskTemplate(text,tpl.label);doSend()",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("task starter should fill composer without auto-sending, found %q", marker)
		}
	}
}

func TestChatPagePlanStepExtractionMarkers(t *testing.T) {
	required := []string{
		".msg-actions{display:flex;align-items:center",
		".msg-action.done{border-color:rgba(63,185,80,.45)",
		"function candidatePlanStepLines",
		"function extractPlanSteps",
		"function normalizePlanStepTitle",
		"function planStepTitleKey",
		"function planExtractableSteps",
		"function planExtractHash",
		"function updatePlanExtractAction",
		"function refreshPlanExtractActions",
		"function extractPlanStepsFromBlock",
		"dataset.rawText",
		"block.dataset.planStepHash=planExtractHash(all)",
		"block.dataset.planStepExtracted='true'",
		"btn.dataset.action='extract-plan-steps'",
		"btn.textContent=available.length?'提取步骤 '+available.length:'无新步骤';",
		"btn.disabled=!final||!available.length",
		"return out.length>=2?out:[];",
		"postGoalStep({goal_id:goal.id,action:'add',title:title}",
		"setInfo('暂无可写入步骤的活跃 Goal')",
		"setInfo('已提取 '+items.length+' 个步骤')",
		"function postGoalStep(payload,cb,errCb)",
		"if(!data||data.ok!==true){addErr('Goal 步骤更新失败');if(errCb)errCb(data);return;}",
		"refreshPlanExtractActions();",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing plan extraction marker %q", marker)
		}
	}
	forbidden := []string{
		"extractPlanStepsFromBlock(block);doSend()",
		"postGoalStep({goal_id:goal.id,action:'add',title:title});",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("plan extraction should remain user-triggered and callback-driven, found %q", marker)
		}
	}
}

func TestChatPageCommandCenterRankingMarkers(t *testing.T) {
	required := []string{
		"function normalizeCommandQuery",
		"function commandCenterMatch",
		"function commandCenterCommandPriority",
		"function commandCenterGoalPriority",
		"function commandCenterTypeBoost",
		"function commandCenterGroupFor",
		"function commandCenterGroupOrder",
		"function commandCenterLimitItems",
		"function commandCenterMatchLabel",
		"function commandCenterItemKey",
		"function commandCenterRecencyScore",
		"function commandCenterTimestamp",
		"function rememberCommandCenterItem",
		"function loadCommandCenterRecency",
		"commandCenterMatch(q,kind,label,detail,rank.aliases||[])",
		"commandCenterCommandPriority(c)",
		"commandCenterGoalPriority(goal)",
		"commandCenterTimestamp(goal.last_active_at||goal.updated_at)",
		"items.sort(function(a,b){return (a.groupOrder-b.groupOrder)||(a.score-b.score)||(b.priority-a.priority)||(b.recency-a.recency)||(a.order-b.order);})",
		"return commandCenterLimitItems(items,q)",
		"rememberCommandCenterItem(item)",
		"localStorage.setItem('alaric.cc.recency'",
		"type='compact-prefix'",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing command center ranking marker %q", marker)
		}
	}
}

func TestChatPageManagedAgentReviewMarkers(t *testing.T) {
	required := []string{
		"var sessionEvents=[]",
		"var eventTypeFilter='all'",
		"var eventThreadFilter=''",
		"var agentThreads=[]",
		"var selectedAgentThreadID=''",
		`<div class="evt-tools" id="eventFilters"></div>`,
		`<div class="agent-tools" id="agentFilters"></div>`,
		"function selectAgentThread",
		"function setEventTypeFilter",
		"function clearEventThreadFilter",
		"function clearEventFilters",
		"function mergeSessionEvents",
		"function filteredSessionEvents",
		"function renderEventFilters",
		"function renderAgentFilters",
		"function escJS",
		"查看事件",
		"清除线程",
		"点击任一线程即可跳到对应事件复盘",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing managed agent review marker %q", marker)
		}
	}
}

func TestChatPageManagedAgentEventCardMarkers(t *testing.T) {
	required := []string{
		".evt-row.highlight{background:rgba(88,166,255,.06)",
		".evt-row.tool-pair{background:rgba(210,153,29,.03)",
		".evt-head{display:flex;align-items:center",
		".evt-detail-body{margin-top:4px",
		"var highlightedEventPosition=0",
		"var eventErrorPriority=false",
		"var eventHighlightTimer=null",
		"function setEventErrorPriority",
		"function latestEventPositionForThread",
		"function jumpToEventPosition",
		"function scrollToEventPosition",
		"function eventSafeText",
		"function eventShortText",
		"function eventStringifyText",
		"function eventCallID",
		"function eventToolName",
		"function eventToolTarget",
		"function eventToolResultText",
		"function eventToolResultStatus",
		"function eventIsToolType",
		"function eventRowFromEvent",
		"function eventRowFromToolPair",
		"function eventTimelineRows",
		"function eventRowErrorScore",
		"function eventRowPositions",
		"function eventRowMatchesPosition",
		"function eventRowTypeLabel",
		"function eventRowDotClass",
		"function eventRowTitle",
		"function eventRowSummary",
		"function eventRowDetail",
		"function eventRowHTML",
		"pairMap[cid]",
		"row.tool_result&&row.tool_result.data&&row.tool_result.data.is_error",
		"rows.sort(function(a,b){",
		"eventRowErrorScore(b)-eventRowErrorScore(a)",
		"data-positions",
		"evt-pos-",
		"查看详情",
		"错误优先",
		"定位",
		"折叠",
		"工具失败",
		"工具链",
		"sk-...",
		"$1 ...",
		"$1=...",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing managed agent event card marker %q", marker)
		}
	}
	forbidden := []string{
		"jumpToEventPosition(position);doSend()",
		"setEventErrorPriority(enabled);doSend()",
		"selectAgentThread(threadID);doSend()",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("event card controls should not auto-send, found %q", marker)
		}
	}
}

func TestChatPageManagedAgentGovernanceMarkers(t *testing.T) {
	required := []string{
		".agent-governance{border:1px solid var(--border)",
		`id="rtAgentGovernance"`,
		`id="agentGovernance"`,
		`id="agentGovLimits"`,
		`id="agentGovBudget"`,
		`id="agentGovStop"`,
		"var agentGovernance=null",
		"function agentGovernanceSummary",
		"function renderAgentGovernance",
		"agentGovernance=data.governance||agentGovernance",
		"agentGovernance=d.agent_governance||agentGovernance",
		"运行边界",
		"当前预算",
		"停止原因",
		"Agent 治理",
		"/api/agent/abort',{thread_id:dbID,session_id:sid,agent_thread_id:threadID}",
		"fetchEvents();",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing managed agent governance marker %q", marker)
		}
	}
	forbidden := []string{
		"renderAgentGovernance(agentGovernance);doSend()",
		"abortAgentThread(dbID,threadID);doSend()",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("managed agent governance controls should not auto-send, found %q", marker)
		}
	}
}

func TestChatPageManagedAgentDraftEntryMarkers(t *testing.T) {
	required := []string{
		`onclick="draftMultiAgentTask()"`,
		"function multiAgentPromptFromInput",
		"function draftMultiAgentTask",
		"多 Agent 处理当前任务",
		"coordinator：拆解任务",
		"explorer：快速阅读相关代码",
		"worker：按最小必要改动实现",
		"tester：运行相关测试",
		"reviewer：自审风险",
		"不写入、展示或提交任何 API Key、Token、密码或私密值",
		"不自动提交、不自动推送",
		"setDraftSource('多 Agent','多 Agent 处理当前任务','只填入输入框，不会自动运行。'",
		"add('multi-agent','多 Agent 处理当前任务'",
		"'multi-agent-draft'",
		"aliases:['multi agent','agent','多 Agent','多智能体','协作','coordinator','explorer','worker','tester','reviewer','编排','并行']",
		"if(kind==='multi-agent')return 'agents';",
		"'multi-agent':'多 Agent'",
		"agents:'Agent'",
		"agents:7",
		"agents:10",
		"agents:4",
		"agents:2",
		"if(kind==='multi-agent')return 36;",
		"setInfo('已填入多 Agent 协作草稿')",
	}
	for _, marker := range required {
		if !strings.Contains(chatPage, marker) {
			t.Fatalf("chat page missing managed agent draft entry marker %q", marker)
		}
	}
	forbidden := []string{
		"draftMultiAgentTask();doSend()",
		"multiAgentPromptFromInput();doSend()",
		"item.action==='multi-agent-draft'){draftMultiAgentTask();doSend()",
	}
	for _, marker := range forbidden {
		if strings.Contains(chatPage, marker) {
			t.Fatalf("managed agent draft entry should fill composer without auto-sending, found %q", marker)
		}
	}
}

func TestWebListenAddrFromEnvironment(t *testing.T) {
	t.Setenv("ALARIC_WEB_ADDR", "")
	if got := webListenAddr(); got != "127.0.0.1:9876" {
		t.Fatalf("default web listen addr = %q, want 127.0.0.1:9876", got)
	}

	t.Setenv("ALARIC_WEB_ADDR", "19987")
	if got := webListenAddr(); got != ":19987" {
		t.Fatalf("numeric web listen addr = %q, want :19987", got)
	}

	t.Setenv("ALARIC_WEB_ADDR", "127.0.0.1:19988")
	if got := webListenAddr(); got != "127.0.0.1:19988" {
		t.Fatalf("host web listen addr = %q", got)
	}
}

func TestWebDisplayURL(t *testing.T) {
	cases := map[string]string{
		"":               "http://localhost:9876",
		":19987":         "http://localhost:19987",
		"0.0.0.0:19987":  "http://localhost:19987",
		"[::]:19987":     "http://localhost:19987",
		"127.0.0.1:1998": "http://127.0.0.1:1998",
	}
	for input, want := range cases {
		if got := webDisplayURL(input); got != want {
			t.Fatalf("webDisplayURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNewTestHandlerCoreHTTPSmoke(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	workingDir := t.TempDir()
	svc := &commands.ServiceContext{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("smoke-model"),
		DefaultProvider: types.ProviderLocal,
		MaxTurns:        5,
	}
	reg := commands.NewRegistry()
	reg.RegisterAll(commands.BuiltinCommands(svc))
	cfg := &config.Config{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("smoke-model"),
		DefaultProvider: types.ProviderLocal,
		MaxTurns:        5,
	}
	handler := NewTestHandler(&App{
		DB:              database,
		Config:          cfg,
		CommandRegistry: reg,
		CommandServices: svc,
		AgentRegistry:   agent.NewRegistry(),
	}, cfg)

	pingRR := httptest.NewRecorder()
	handler.ServeHTTP(pingRR, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/ping", nil))
	if pingRR.Code != http.StatusOK || strings.TrimSpace(pingRR.Body.String()) != "ok" {
		t.Fatalf("unexpected /ping response: status=%d body=%q", pingRR.Code, pingRR.Body.String())
	}
	if got := pingRR.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("security header missing on /ping: %q", got)
	}

	statusRR := httptest.NewRecorder()
	handler.ServeHTTP(statusRR, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/status", nil))
	if statusRR.Code != http.StatusOK {
		t.Fatalf("unexpected /api/status response: status=%d body=%s", statusRR.Code, statusRR.Body.String())
	}
	var status struct {
		Model      string `json:"model"`
		Provider   string `json:"provider"`
		WorkingDir string `json:"working_dir"`
		MaxTurns   int    `json:"max_turns"`
	}
	if err := json.NewDecoder(statusRR.Body).Decode(&status); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if status.Model != "smoke-model" || status.Provider != string(types.ProviderLocal) || status.WorkingDir != workingDir || status.MaxTurns != 5 {
		t.Fatalf("unexpected status payload: %#v", status)
	}

	newSessionRR := httptest.NewRecorder()
	handler.ServeHTTP(newSessionRR, httptest.NewRequest(http.MethodPost, "http://127.0.0.1/api/session/new", strings.NewReader(`{"title":"Mux Smoke"}`)))
	if newSessionRR.Code != http.StatusOK {
		t.Fatalf("unexpected /api/session/new response: status=%d body=%s", newSessionRR.Code, newSessionRR.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(newSessionRR.Body).Decode(&created); err != nil {
		t.Fatalf("decode new session response: %v", err)
	}
	if created.ID == "" || created.Title != "Mux Smoke" {
		t.Fatalf("unexpected created session: %#v", created)
	}

	sessionRR := httptest.NewRecorder()
	handler.ServeHTTP(sessionRR, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/session?id="+created.ID, nil))
	if sessionRR.Code != http.StatusOK {
		t.Fatalf("unexpected /api/session response: status=%d body=%s", sessionRR.Code, sessionRR.Body.String())
	}
	var session struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(sessionRR.Body).Decode(&session); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if session.ID != created.ID || session.Title != "Mux Smoke" {
		t.Fatalf("unexpected session payload: %#v", session)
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
	}
	if err := json.NewDecoder(rr.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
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
	statusCount := 0
	for _, evt := range got.Events {
		if evt["event"] == "status" {
			statusCount++
		}
	}
	if statusCount < 2 {
		t.Fatalf("expected start and final status events, got %#v", got.Events)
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

func TestWebLocalCommandHTTPFlowClearsSessionAndPolls(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	newReq := httptest.NewRequest(http.MethodPost, "/api/session/new", bytes.NewReader([]byte(`{"title":"Flow Smoke"}`)))
	newRR := httptest.NewRecorder()
	srv.handleNewSession(newRR, newReq)
	if newRR.Code != http.StatusOK {
		t.Fatalf("new session status: %d body=%s", newRR.Code, newRR.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(newRR.Body).Decode(&created); err != nil {
		t.Fatalf("decode new session: %v", err)
	}
	if created.ID == "" || created.Title != "Flow Smoke" {
		t.Fatalf("unexpected new session response: %#v", created)
	}

	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: created.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "stale context"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	startBody := []byte(`{"session_id":"` + created.ID + `","message":"/clear"}`)
	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader(startBody))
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
	if started.RequestID == "" || started.SessionID != created.ID {
		t.Fatalf("unexpected start response: %#v", started)
	}

	pollReq := httptest.NewRequest(http.MethodGet, "/api/poll?request_id="+started.RequestID, nil)
	pollRR := httptest.NewRecorder()
	srv.handlePoll(pollRR, pollReq)
	if pollRR.Code != http.StatusOK {
		t.Fatalf("poll status: %d body=%s", pollRR.Code, pollRR.Body.String())
	}
	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	if err := json.NewDecoder(pollRR.Body).Decode(&polled); err != nil {
		t.Fatalf("decode poll response: %v", err)
	}
	if len(polled.Events) == 0 || polled.Next == 0 {
		t.Fatalf("expected local command events, got %#v", polled)
	}
	hasClear := false
	hasStatus := false
	for _, evt := range polled.Events {
		switch evt["event"] {
		case "clear":
			hasClear = true
		case "status":
			hasStatus = true
		}
	}
	if !hasClear || !hasStatus {
		t.Fatalf("expected clear and status events, got %#v", polled.Events)
	}

	finalPollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", started.RequestID, polled.Next), nil)
	finalPollRR := httptest.NewRecorder()
	srv.handlePoll(finalPollRR, finalPollReq)
	var finalPoll struct {
		Done bool `json:"done"`
	}
	if err := json.NewDecoder(finalPollRR.Body).Decode(&finalPoll); err != nil {
		t.Fatalf("decode final poll response: %v", err)
	}
	if !finalPoll.Done {
		t.Fatal("request should be done after all local-command events are consumed")
	}

	sessionReq := httptest.NewRequest(http.MethodGet, "/api/session?id="+created.ID, nil)
	sessionRR := httptest.NewRecorder()
	srv.handleSession(sessionRR, sessionReq)
	if sessionRR.Code != http.StatusOK {
		t.Fatalf("session status: %d body=%s", sessionRR.Code, sessionRR.Body.String())
	}
	var session struct {
		ID       string                  `json:"id"`
		Count    int32                   `json:"count"`
		Messages []webSessionMessageInfo `json:"messages"`
	}
	if err := json.NewDecoder(sessionRR.Body).Decode(&session); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if session.ID != created.ID || session.Count != 0 || len(session.Messages) != 0 {
		t.Fatalf("session should be cleared, got %#v", session)
	}
}

type fakeWebHarness struct {
	events    chan harness.Event
	database  *db.DB
	sessionID string
}

func newFakeWebHarness() *fakeWebHarness {
	return &fakeWebHarness{events: make(chan harness.Event, 8)}
}

func (f *fakeWebHarness) Run(ctx context.Context, messages []types.Message) ([]types.Message, error) {
	f.events <- harness.Event{Type: harness.EventToolCall, Data: harness.ToolCallData{
		ID:     "call-1",
		Name:   "bash",
		Input:  map[string]any{"command": "go test ./internal/app"},
		Status: "running",
	}}
	f.events <- harness.Event{Type: harness.EventToolResult, Data: harness.ToolResultData{
		CallID:  "call-1",
		Name:    "bash",
		Content: "ok github.com/alaric-ai/alaric/internal/app 0.01s",
	}}
	f.events <- harness.Event{Type: harness.EventTurnComplete}
	out := append(messages, types.Message{
		Role:  types.RoleAssistant,
		Parts: []types.ContentPart{types.TextContent{Text: "tool flow complete"}},
	})
	if f.database != nil && f.sessionID != "" {
		for i := range out {
			out[i].SessionID = f.sessionID
			if err := f.database.SaveMessage(&out[i]); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func (f *fakeWebHarness) Events() <-chan harness.Event {
	return f.events
}

func (f *fakeWebHarness) CloseEvents() {
	close(f.events)
}

func (f *fakeWebHarness) SetPermissionRequester(types.PermissionRequester) {}

type fakeValidationRunner struct {
	ids    chan []string
	status release.Status
}

func (f fakeValidationRunner) Run(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
	if f.ids != nil {
		cp := append([]string(nil), ids...)
		select {
		case f.ids <- cp:
		case <-ctx.Done():
		}
	}
	status := f.status
	if status == "" {
		status = release.StatusPassed
	}
	checklist := release.NewChecklist(defs)
	for _, id := range ids {
		checklist.SetResult(id, status, "ok", time.Millisecond, time.Now(), time.Now())
	}
	return checklist
}

type sequentialValidationRunner struct {
	ids      chan []string
	statuses []release.Status
	calls    int
}

func (f *sequentialValidationRunner) Run(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
	if f.ids != nil {
		cp := append([]string(nil), ids...)
		select {
		case f.ids <- cp:
		case <-ctx.Done():
		}
	}
	status := release.StatusPassed
	if f.calls < len(f.statuses) && f.statuses[f.calls] != "" {
		status = f.statuses[f.calls]
	}
	f.calls++
	checklist := release.NewChecklist(defs)
	for _, id := range ids {
		checklist.SetResult(id, status, "ok", time.Millisecond, time.Now(), time.Now())
	}
	return checklist
}

func countEvents(events []map[string]any, eventType string) int {
	count := 0
	for _, evt := range events {
		if evt["event"] == eventType {
			count++
		}
	}
	return count
}

func eventNames(events []map[string]any) []string {
	names := make([]string, 0, len(events))
	for _, evt := range events {
		if name, _ := evt["event"].(string); name != "" {
			names = append(names, name)
		}
	}
	return names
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

func TestGoalStepRunFinishUpdatesStepStatus(t *testing.T) {
	var actions []string
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{ID: "goal-1", Description: "tracked", Status: "active"}}
		},
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			actions = append(actions, action+":"+detail)
			status := "complete"
			if action == "fail" {
				status = "failed"
			}
			return commands.GoalStepInfo{ID: stepID, Title: "tracked step", Status: status, Detail: detail}, nil
		},
	}}}
	metadata := map[string]any{"goal_id": "goal-1", "goal_step_id": "step-1", "goal_step_run": true}
	if evt := srv.finishGoalStepRun(metadata, nil); evt == nil || evt["event"] != "goal_update" {
		t.Fatalf("expected success goal update, got %#v", evt)
	}
	if evt := srv.finishGoalStepRun(metadata, errors.New("boom")); evt == nil || evt["event"] != "goal_update" {
		t.Fatalf("expected failure goal update, got %#v", evt)
	}
	if len(actions) != 2 || actions[0] != "done:自动完成：本轮执行已结束" || !strings.HasPrefix(actions[1], "fail:boom") {
		t.Fatalf("unexpected finish actions: %#v", actions)
	}
}

func TestGoalStepRunEventFallsBackToUpdatedStepMetadata(t *testing.T) {
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			return commands.GoalStepInfo{ID: stepID, Title: "tracked step", Status: "running", Detail: detail}, nil
		},
	}}}
	metadata := map[string]any{
		"goal_id":       "goal-1",
		"description":   "tracked",
		"goal_step_id":  "step-1",
		"goal_step_run": true,
		"steps": []commands.GoalStepInfo{{
			ID:     "step-1",
			Title:  "tracked step",
			Status: "pending",
		}},
	}

	evt := srv.startGoalStepRun(metadata)

	data, ok := evt["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected goal update data, got %#v", evt)
	}
	steps, ok := data["steps"].([]commands.GoalStepInfo)
	if !ok || len(steps) != 1 || steps[0].Status != "running" {
		t.Fatalf("expected updated fallback steps, got %#v", data["steps"])
	}
}

func TestFinishWebGoalRunStateKeepsGoalActiveForStepRun(t *testing.T) {
	var completed []string
	var failed []string
	var actions []string
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalComplete: func(id string) error {
			completed = append(completed, id)
			return nil
		},
		GoalFail: func(id string, reason string) error {
			failed = append(failed, id+":"+reason)
			return nil
		},
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:          "goal-1",
				Description: "tracked",
				Status:      "active",
				Steps: []commands.GoalStepInfo{{
					ID:     "step-1",
					Title:  "tracked step",
					Status: "complete",
				}},
			}}
		},
		GoalStepUpdate: func(goalID string, stepID string, action string, detail string) (commands.GoalStepInfo, error) {
			actions = append(actions, action+":"+detail)
			return commands.GoalStepInfo{ID: stepID, Title: "tracked step", Status: "complete", Detail: detail}, nil
		},
	}}}
	pr := &pollRequest{}
	metadata := map[string]any{"goal_id": "goal-1", "goal_step_id": "step-1", "goal_step_run": true}

	srv.finishWebGoalRunState(pr, metadata, nil)
	srv.finishWebGoalRunState(pr, metadata, errors.New("boom"))

	if len(completed) != 0 || len(failed) != 0 {
		t.Fatalf("step run should not finish whole goal, completed=%#v failed=%#v", completed, failed)
	}
	if len(actions) != 2 || actions[0] != "done:自动完成：本轮执行已结束" || !strings.HasPrefix(actions[1], "fail:boom") {
		t.Fatalf("unexpected step actions: %#v", actions)
	}
	if len(pr.events) != 2 {
		t.Fatalf("expected two goal update events, got %#v", pr.events)
	}
	for _, evt := range pr.events {
		data, ok := evt["data"].(map[string]any)
		if !ok || data["status"] != "active" {
			t.Fatalf("step run should keep goal active in event, got %#v", evt)
		}
	}
}

func TestFinishWebGoalRunStateCompletesPlainGoalRun(t *testing.T) {
	var completed []string
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{
		GoalComplete: func(id string) error {
			completed = append(completed, id)
			return nil
		},
	}}}
	pr := &pollRequest{}
	metadata := map[string]any{"goal_id": "goal-1", "description": "plain goal"}

	srv.finishWebGoalRunState(pr, metadata, nil)

	if len(completed) != 1 || completed[0] != "goal-1" {
		t.Fatalf("plain goal run should complete whole goal, got %#v", completed)
	}
	if len(pr.events) != 1 {
		t.Fatalf("expected one goal update event, got %#v", pr.events)
	}
	data, ok := pr.events[0]["data"].(map[string]any)
	if !ok || data["status"] != "complete" {
		t.Fatalf("plain goal should emit complete event, got %#v", pr.events[0])
	}
}

func TestHandleAbortPausesActiveGoalAndEmitsGoalUpdate(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "abort goal")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	application := &App{
		DB:          database,
		GoalManager: goal.NewManager(),
	}
	application.CommandServices = &commands.ServiceContext{
		GoalCreate: func(description string, tokenBudget uint32, sessionID string) (string, error) {
			g := application.GoalManager.Create(description, tokenBudget, 0)
			if err := application.saveGoal(g, sessionID); err != nil {
				return "", err
			}
			return g.ID, nil
		},
	}
	goalID, err := application.CommandServices.GoalCreate("abortable goal", 1000, session.ID)
	if err != nil {
		t.Fatalf("GoalCreate failed: %v", err)
	}
	srv := &webServer{app: application}
	reqID := "req_abort_goal"
	pr := &pollRequest{
		sessionID: session.ID,
		metadata: map[string]any{
			"goal_id":     goalID,
			"description": "abortable goal",
			"session_id":  session.ID,
		},
	}
	srv.requests.Store(reqID, pr)

	req := httptest.NewRequest(http.MethodPost, "/api/abort", bytes.NewReader([]byte(`{"request_id":"`+reqID+`"}`)))
	rr := httptest.NewRecorder()
	srv.handleAbort(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected abort status: %d body=%s", rr.Code, rr.Body.String())
	}

	rec, err := database.GetGoal(goalID)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	if rec.Goal.Snapshot().Status != goal.StatusPaused {
		t.Fatalf("goal should be paused after abort, got %s", rec.Goal.Snapshot().Status)
	}
	goalEvt := waitEventType(t, pr, "goal_update")
	data := goalEvt["data"].(map[string]any)
	if data["id"] != goalID || data["status"] != "paused" {
		t.Fatalf("unexpected goal update after abort: %#v", data)
	}
}

func TestHandleNewSessionAndSessionUseDB(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodPost, "/api/session/new", bytes.NewReader([]byte(`{"title":"Web Test"}`)))
	rr := httptest.NewRecorder()

	srv.handleNewSession(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var created struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&created); err != nil {
		t.Fatalf("decode created session: %v", err)
	}
	if created.ID == "" || created.Title != "Web Test" {
		t.Fatalf("unexpected created session: %#v", created)
	}

	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: created.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "hello db"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/session?id="+created.ID, nil)
	rr = httptest.NewRecorder()
	srv.handleSession(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if got.ID != created.ID || got.Title != "Web Test" {
		t.Fatalf("unexpected session payload: %#v", got)
	}
	if len(got.Messages) != 1 || got.Messages[0].Role != "user" || got.Messages[0].Content != "hello db" {
		t.Fatalf("unexpected messages: %#v", got.Messages)
	}
}

func TestHandleSessionEventsReadsIncrementalEvents(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "events api")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	for i := 0; i < 3; i++ {
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  "main",
			Type:      types.SessionEventAgentMessage,
			Data:      map[string]any{"summary": fmt.Sprintf("event-%d", i)},
		}); err != nil {
			t.Fatalf("append event %d: %v", i, err)
		}
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+session.ID+"&after=1&limit=2", nil)
	rr := httptest.NewRecorder()

	srv.handleSessionEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		OK     bool                 `json:"ok"`
		Events []types.SessionEvent `json:"events"`
		Latest int64                `json:"latest_position"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode session events: %v", err)
	}
	if len(got.Events) != 2 {
		t.Fatalf("expected 2 incremental events, got %d", len(got.Events))
	}
	if !got.OK {
		t.Fatal("expected ok response")
	}
	if got.Events[0].Position != 2 || got.Events[1].Position != 3 || got.Latest != 3 {
		t.Fatalf("unexpected event positions: latest=%d events=%#v", got.Latest, got.Events)
	}
}

func TestHandleAgentThreadsIncludesGovernance(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent governance")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "agent-worker-1",
		Type:      types.SessionEventSessionStatus,
		Data:      map[string]any{"status": "running"},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	thread := &types.AgentThread{
		SessionID: session.ID,
		ThreadID:  "agent-worker-1",
		AgentName: "worker",
		AgentRole: "实现",
		Status:    types.AgentThreadRunning,
	}
	if err := database.CreateAgentThread(thread); err != nil {
		t.Fatalf("create thread: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: agent.NewRegistry(), Config: &config.Config{MaxToolCallsPerTurn: 6}},
		cfg: &config.Config{MaxToolCallsPerTurn: 6},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/agent/threads?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleAgentThreads(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		OK         bool                `json:"ok"`
		Threads    []types.AgentThread `json:"threads"`
		Governance webAgentGovernance  `json:"governance"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode threads: %v", err)
	}
	if !got.OK || len(got.Threads) != 1 {
		t.Fatalf("unexpected threads payload: %#v", got)
	}
	if got.Governance.MaxAgents != 4 || got.Governance.MaxToolCallsPerAgent != 6 {
		t.Fatalf("unexpected governance policy: %#v", got.Governance)
	}
	if got.Governance.SessionThreads != 1 || got.Governance.RunningThreads != 1 || got.Governance.CurrentEvents != 1 {
		t.Fatalf("unexpected governance counts: %#v", got.Governance)
	}
}

func TestHandleAgentAbortWritesGovernanceEvent(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent abort")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	thread := &types.AgentThread{
		SessionID: session.ID,
		ThreadID:  "agent-reviewer-1",
		AgentName: "reviewer",
		AgentRole: "审查",
		Status:    types.AgentThreadRunning,
	}
	if err := database.CreateAgentThread(thread); err != nil {
		t.Fatalf("create thread: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: agent.NewRegistry(), Config: &config.Config{MaxToolCallsPerTurn: 5}},
		cfg: &config.Config{MaxToolCallsPerTurn: 5},
	}

	body := fmt.Sprintf(`{"thread_id":"%s","session_id":"%s","agent_thread_id":"%s"}`, thread.ID, session.ID, thread.ThreadID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/abort", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentAbort(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	updated, err := database.GetAgentThread(thread.ID)
	if err != nil {
		t.Fatalf("get updated thread: %v", err)
	}
	if updated.Status != types.AgentThreadAborted {
		t.Fatalf("expected aborted thread, got %s", updated.Status)
	}
	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 10})
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(events) != 1 || events[0].ThreadID != thread.ThreadID || events[0].Type != types.SessionEventSessionStatus {
		t.Fatalf("expected abort governance event, got %#v", events)
	}
	data, ok := events[0].Data.(map[string]any)
	if !ok {
		t.Fatalf("expected map data, got %T", events[0].Data)
	}
	if data["status"] != string(types.AgentThreadAborted) ||
		data["reason"] != "user aborted" ||
		!strings.Contains(fmt.Sprint(data["failure_summary"]), "user aborted") {
		t.Fatalf("unexpected abort event data: %#v", data)
	}
}

func TestHandleAgentRunMethodNotAllowed(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/run", nil)
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}

func TestHandleAgentRunMissingTask(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := `{"session_id":"s1","task":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var resp map[string]any
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp["ok"] != false {
		t.Fatalf("expected ok=false, got %#v", resp)
	}
	if resp["error"] != "task required" {
		t.Fatalf("unexpected error: %v", resp["error"])
	}
}

func TestHandleAgentRunNoApp(t *testing.T) {
	srv := &webServer{}
	body := `{"session_id":"s1","task":"build a web server"}`
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rr.Code)
	}
	var resp map[string]any
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp["ok"] != false || resp["error"] != "agent runtime is not available" {
		t.Fatalf("expected agent runtime unavailable, got %#v", resp)
	}
}

func TestHandleAgentRunDryRun(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "dry run")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: agent.NewRegistry(), Config: &config.Config{MaxToolCallsPerTurn: 4}},
		cfg: &config.Config{MaxToolCallsPerTurn: 4},
	}
	body := fmt.Sprintf(`{"session_id":"%s","task":"test task","roles":["worker"],"dry_run":true}`, session.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp struct {
		OK         bool               `json:"ok"`
		DryRun     bool               `json:"dry_run"`
		Governance webAgentGovernance `json:"governance"`
	}
	json.NewDecoder(rr.Body).Decode(&resp)
	if !resp.OK || !resp.DryRun {
		t.Fatalf("expected dry run response, got %#v", resp)
	}
	if resp.Governance.MaxAgents != 4 {
		t.Fatalf("unexpected max agents: %d", resp.Governance.MaxAgents)
	}
	if resp.Governance.MaxToolCallsPerAgent != 4 {
		t.Fatalf("unexpected max tool calls: %d", resp.Governance.MaxToolCallsPerAgent)
	}
}

type webAgentRunTestProvider struct{}

func (webAgentRunTestProvider) SendMessages(context.Context, []types.Message, string, []tools.ToolDef) (*types.ProviderResponse, error) {
	return nil, nil
}

func (webAgentRunTestProvider) StreamResponse(context.Context, []types.Message, string, []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 4)
	go func() {
		defer close(ch)
		ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: "agent run complete"}
		ch <- types.ProviderEvent{Type: types.EventContentStop}
		ch <- types.ProviderEvent{Type: types.EventComplete}
	}()
	return ch
}

func (webAgentRunTestProvider) Model() types.Model {
	return types.Model{
		ID:               types.ModelID("web-agent-run-test"),
		Name:             "Web Agent Run Test",
		Provider:         types.ProviderLocal,
		APIModel:         "web-agent-run-test",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	}
}

func (webAgentRunTestProvider) SetMaxTokens(int64) {}

func TestHandleAgentRunCreatesThreadsAndThreadsAPIReadsBack(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "agent run flow")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	mp := provider.NewMultiProvider()
	mp.Register(webAgentRunTestProvider{})
	mp.SetDefault(types.ProviderLocal)
	reg := agent.NewRegistry()
	srv := &webServer{
		app: &App{
			DB:                database,
			Config:            &config.Config{WorkingDir: t.TempDir(), MaxTurns: 1, MaxToolCallsPerTurn: 3},
			MultiProvider:     mp,
			AgentRegistry:     reg,
			AgentOrchestrator: agent.NewOrchestrator(reg, database),
		},
		cfg: &config.Config{MaxTurns: 1, MaxToolCallsPerTurn: 3},
	}

	body := fmt.Sprintf(`{"session_id":"%s","task":"smoke agent run","roles":["worker"]}`, session.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var resp struct {
		OK         bool   `json:"ok"`
		SessionID  string `json:"session_id"`
		ThreadID   string `json:"thread_id"`
		AgentCount int    `json:"agent_count"`
		Threads    []struct {
			ThreadID string `json:"thread_id"`
			Status   string `json:"status"`
		} `json:"threads"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode run response: %v", err)
	}
	if !resp.OK || resp.SessionID != session.ID || resp.ThreadID == "" || resp.AgentCount != 1 || len(resp.Threads) != 1 {
		t.Fatalf("unexpected agent run response: %#v", resp)
	}

	deadline := time.Now().Add(2 * time.Second)
	var threads []types.AgentThread
	for time.Now().Before(deadline) {
		threads, err = database.ListAgentThreads(session.ID)
		if err != nil {
			t.Fatalf("list agent threads: %v", err)
		}
		if len(threads) == 1 && threads[0].Status == types.AgentThreadCompleted {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(threads) != 1 {
		t.Fatalf("expected one thread, got %#v", threads)
	}
	if threads[0].ParentThreadID != resp.ThreadID || threads[0].Status != types.AgentThreadCompleted {
		t.Fatalf("unexpected completed thread: %#v", threads[0])
	}
	if !strings.Contains(threads[0].ResultSummary, "agent run complete") {
		t.Fatalf("thread summary missing provider output: %q", threads[0].ResultSummary)
	}

	threadsReq := httptest.NewRequest(http.MethodGet, "/api/agent/threads?session_id="+session.ID, nil)
	threadsRR := httptest.NewRecorder()
	srv.handleAgentThreads(threadsRR, threadsReq)
	if threadsRR.Code != http.StatusOK {
		t.Fatalf("threads status: %d body=%s", threadsRR.Code, threadsRR.Body.String())
	}
	var listed struct {
		OK         bool                `json:"ok"`
		Threads    []types.AgentThread `json:"threads"`
		Governance webAgentGovernance  `json:"governance"`
	}
	if err := json.NewDecoder(threadsRR.Body).Decode(&listed); err != nil {
		t.Fatalf("decode threads response: %v", err)
	}
	if !listed.OK || len(listed.Threads) != 1 || listed.Threads[0].ThreadID != threads[0].ThreadID {
		t.Fatalf("unexpected threads response: %#v", listed)
	}
	if listed.Governance.SessionThreads != 1 || listed.Governance.RunningThreads != 0 {
		t.Fatalf("unexpected governance after completion: %#v", listed.Governance)
	}
}

func TestHandleAgentRunGovernanceRejection(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "governance reject")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	reg := agent.NewRegistry()
	for i := 0; i < 4; i++ {
		guard, err := reg.AttemptEntry()
		if err != nil {
			t.Fatalf("attempt entry: %v", err)
		}
		st := &agent.State{
			ID:   fmt.Sprintf("agent-%d", i),
			Name: "worker",
			Role: "实现",
		}
		st.SetStatus(agent.StatusRunning)
		reg.Register(st, "")
		guard.Commit()
		thread := &types.AgentThread{
			SessionID: session.ID,
			ThreadID:  st.ID,
			AgentName: "worker",
			AgentRole: "实现",
			Status:    types.AgentThreadRunning,
		}
		database.CreateAgentThread(thread)
	}
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: reg, Config: &config.Config{MaxToolCallsPerTurn: 3}},
		cfg: &config.Config{MaxToolCallsPerTurn: 3},
	}
	body := fmt.Sprintf(`{"session_id":"%s","task":"new task","roles":["worker","reviewer"]}`, session.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", rr.Code, rr.Body.String())
	}

	var resp struct {
		OK         bool               `json:"ok"`
		Error      string             `json:"error"`
		Governance webAgentGovernance `json:"governance"`
	}
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.OK {
		t.Fatalf("expected ok=false for rejection, got %#v", resp)
	}
	if resp.Error != "agent governance limit reached" {
		t.Fatalf("expected generic governance error, got: %s", resp.Error)
	}
	if resp.Governance.ActiveAgents != 4 || resp.Governance.RunningThreads != 4 {
		t.Fatalf("unexpected governance counts: active=%d running=%d", resp.Governance.ActiveAgents, resp.Governance.RunningThreads)
	}
}

func TestHandleSessionRecommendUsesService(t *testing.T) {
	now := time.Now()
	svc := &commands.ServiceContext{
		SessionRecommend: func(query string, currentSessionID string, limit int) ([]commands.SessionRecommendation, error) {
			if query != "retry" || currentSessionID != "current" || limit != 3 {
				t.Fatalf("unexpected recommend args: query=%q current=%q limit=%d", query, currentSessionID, limit)
			}
			return []commands.SessionRecommendation{{
				Session: types.Session{
					ID:           "session-related",
					Title:        "retry workflow",
					MessageCount: 4,
					CreatedAt:    now,
					UpdatedAt:    now,
				},
				Score:  9.5,
				Reason: "关键词匹配",
			}}, nil
		},
	}
	srv := &webServer{app: &App{CommandServices: svc}}
	req := httptest.NewRequest(http.MethodGet, "/api/session/recommend?q=retry&current_session_id=current&limit=3", nil)
	rr := httptest.NewRecorder()

	srv.handleSessionRecommend(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got []webSessionRecommendationInfo
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode recommendations: %v", err)
	}
	if len(got) != 1 || got[0].ID != "session-related" || got[0].Score != 9.5 {
		t.Fatalf("unexpected recommendations: %#v", got)
	}
	if got[0].Count != 4 || got[0].MessageCount != 4 {
		t.Fatalf("recommendation should expose count and message_count: %#v", got[0])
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

func TestWebMessageInfosIncludesImageAttachments(t *testing.T) {
	infos := webMessageInfos([]types.Message{{
		ID:   "msg-1",
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: "inspect"},
			types.ImageURLContent{URL: "data:image/png;base64,QUJD", Detail: "high"},
		},
	}})
	if len(infos) != 1 {
		t.Fatalf("infos = %#v", infos)
	}
	if infos[0].Content != "inspect" || len(infos[0].Images) != 1 {
		t.Fatalf("message info missing content/images: %#v", infos[0])
	}
	if infos[0].Images[0].URL != "data:image/png;base64,QUJD" || infos[0].Images[0].Detail != "high" {
		t.Fatalf("image info = %#v", infos[0].Images[0])
	}
}

func TestHandleVisionAnalyzeRequiresURL(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodPost, "/api/vision/analyze", strings.NewReader(`{"prompt":"check"}`))
	rr := httptest.NewRecorder()

	srv.handleVisionAnalyze(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "url required") {
		t.Fatalf("unexpected response: %s", rr.Body.String())
	}
}

func TestHandleVisionAnalyzeUsesFallbackVision(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodPost, "/api/vision/analyze", strings.NewReader(`{"url":"https://example.com","prompt":"check layout","detail":"high"}`))
	rr := httptest.NewRecorder()

	srv.handleVisionAnalyze(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK           bool                     `json:"ok"`
		Content      string                   `json:"content"`
		Vision       types.VisionObservation  `json:"vision"`
		Capabilities types.VisionCapabilities `json:"capabilities"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Vision.Mode != "local_fallback" {
		t.Fatalf("unexpected vision payload: %#v", got)
	}
	if !got.Capabilities.LocalFallback {
		t.Fatalf("expected fallback capabilities, got %#v", got.Capabilities)
	}
	if !strings.Contains(got.Content, "Vision Observation") {
		t.Fatalf("unexpected content: %q", got.Content)
	}
}

func waitPermissionEvent(t *testing.T, pr *pollRequest) map[string]any {
	t.Helper()
	return waitEventType(t, pr, "permission")
}

func waitEventType(t *testing.T, pr *pollRequest, eventType string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		pr.mu.Lock()
		for _, evt := range pr.events {
			if evt["event"] == eventType {
				pr.mu.Unlock()
				return evt
			}
		}
		pr.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s event not emitted", eventType)
	return nil
}

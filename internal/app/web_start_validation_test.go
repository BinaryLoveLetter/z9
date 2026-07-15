package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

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
		{name: "regression", intent: taskIntent{Kind: taskIntentRegress}, files: nil, want: "regression-preflight"},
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

func TestInferValidationStrategyUsesDiffScopedCommands(t *testing.T) {
	strategy := inferValidationStrategy(taskIntent{Kind: taskIntentCode}, []string{
		"internal/app/web_start.go",
		"internal/tools/tool.go",
		"frontend/src/App.tsx",
		"scripts/dev-web.ps1",
	})
	checks := map[string]validationRecommendation{}
	for _, check := range strategy.Checks {
		checks[check.ID] = check
	}
	if got := checks["go-test-short"].Command; got != "go test -count=1 ./internal/app ./internal/tools" {
		t.Fatalf("go package command = %q", got)
	}
	if got := checks["frontend-test"].Command; got != "cd frontend && npm test" {
		t.Fatalf("frontend test command = %q", got)
	}
	if got := checks["frontend-build"].Command; got != "cd frontend && npm run build:embed" {
		t.Fatalf("frontend build command = %q", got)
	}
	if got := checks["dev-web-check"].Command; got != "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly" {
		t.Fatalf("script validation command = %q", got)
	}
}

func TestInferValidationStrategyDocsOnlyStaysLightweight(t *testing.T) {
	strategy := inferValidationStrategy(taskIntent{Kind: taskIntentDocument}, []string{"docs/PERSONAL_USE_OPTIMIZATION_PLAN.md"})
	if !validationContains(strategy, "git-diff-check") || !validationContains(strategy, "secret-scan") {
		t.Fatalf("docs strategy missing lightweight checks: %#v", strategy)
	}
	for _, check := range strategy.Checks {
		switch check.ID {
		case "git-diff-check", "secret-scan":
		default:
			t.Fatalf("docs-only strategy should not include heavy check: %#v", strategy)
		}
	}
}

func TestValidationStrategyForIntentUsesConfiguredWorkingDir(t *testing.T) {
	workingDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workingDir, "internal", "app"), 0o755); err != nil {
		t.Fatalf("mkdir app package: %v", err)
	}
	sourcePath := filepath.Join(workingDir, "internal", "app", "handler.go")
	if err := os.WriteFile(sourcePath, []byte("package app\n\nfunc handler() string { return \"old\" }\n"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	runWebGitTestCommand(t, workingDir, "init")
	runWebGitTestCommand(t, workingDir, "config", "user.email", "test@example.invalid")
	runWebGitTestCommand(t, workingDir, "config", "user.name", "Test User")
	runWebGitTestCommand(t, workingDir, "add", "internal/app/handler.go")
	runWebGitTestCommand(t, workingDir, "commit", "-m", "base")
	if err := os.WriteFile(sourcePath, []byte("package app\n\nfunc handler() string { return \"new\" }\n"), 0o644); err != nil {
		t.Fatalf("modify source: %v", err)
	}
	srv := &webServer{app: &App{CommandServices: &commands.ServiceContext{WorkingDir: workingDir}}}

	strategy := srv.validationStrategyForIntent(taskIntent{Kind: taskIntentCode})

	checks := map[string]validationRecommendation{}
	for _, check := range strategy.Checks {
		checks[check.ID] = check
	}
	if got := checks["go-test-short"].Command; got != "go test -count=1 ./internal/app" {
		t.Fatalf("go validation command = %q, want diff-scoped app package", got)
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

func TestWebExecutionPlanEventBuildsAuditablePlan(t *testing.T) {
	strategy := validationStrategyPayload(validationStrategy{
		Intent: string(taskIntentDebug),
		Checks: []validationRecommendation{{
			ID:      "go-test-short",
			Title:   "Go short tests",
			Command: "go test -short -count=1 ./...",
			Reason:  "unit",
		}},
	})
	event := webExecutionPlanEvent(map[string]any{
		"task_intent": map[string]any{
			"kind":       string(taskIntentDebug),
			"confidence": "high",
		},
		"validation_strategy": strategy,
		"execution_loop": map[string]any{
			"mode":        "change_verify_retry",
			"max_retries": 1,
		},
		"runner_plan": webRunnerPlan{
			TargetKind:                "local",
			ExecutionMode:             webRunnerPlanModeLegacyHarness,
			EnvironmentPackageVersion: 1,
		},
		"recent_run_context": map[string]any{
			"run_id":            "run-1",
			"status":            "failed",
			"validation_status": "failed",
			"next_step":         "fix go tests",
			"validation_failure": map[string]any{
				"id":      "go-test-short",
				"title":   "Go short tests",
				"command": "go test -short -count=1 ./...",
				"summary": "unit failed secret=SECRET_VALUE_FOR_TEST",
			},
		},
	})
	if event == nil || event["event"] != "execution_plan" {
		t.Fatalf("unexpected event: %#v", event)
	}
	data, _ := event["data"].(map[string]any)
	if data["intent"] != string(taskIntentDebug) || data["execution_mode"] != "change_verify_retry" || data["max_retries"] != 1 {
		t.Fatalf("execution plan core fields mismatch: %#v", data)
	}
	checks, _ := data["validation_checks"].([]map[string]any)
	if len(checks) != 1 || checks[0]["command"] != "go test -short -count=1 ./..." {
		t.Fatalf("execution plan validation checks mismatch: %#v", data)
	}
	runner, _ := data["runner_plan"].(map[string]any)
	if runner["execution_mode"] != webRunnerPlanModeLegacyHarness {
		t.Fatalf("execution plan runner mismatch: %#v", data)
	}
	recent, _ := data["recent_run_context"].(map[string]any)
	failure, _ := recent["validation_failure"].(map[string]any)
	if recent["next_step"] != "fix go tests" || failure["command"] != "go test -short -count=1 ./..." {
		t.Fatalf("execution plan recent context mismatch: %#v", data)
	}
	quality, _ := data["quality_checks"].([]map[string]any)
	if len(quality) == 0 {
		t.Fatalf("execution plan quality checks missing: %#v", data)
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal plan: %v", err)
	}
	if strings.Contains(string(encoded), "SECRET_VALUE_FOR_TEST") {
		t.Fatalf("execution plan leaked secret fixture: %s", string(encoded))
	}
}

func TestHandleStartEmitsValidationSummary(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "validation summary", "")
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
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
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

	events, _ := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	foundValidationSummary := false
	for _, evt := range events {
		if evt["event"] == "validation_summary" {
			foundValidationSummary = true
			data, _ := evt["data"].(map[string]any)
			if data["status"] != "passed" {
				t.Fatalf("unexpected validation summary: %#v", evt)
			}
			break
		}
	}
	if len(events) == 0 {
		t.Fatal("expected events")
	}
	if !foundValidationSummary {
		t.Fatalf("expected validation_summary event, got %#v", eventNames(events))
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

	session, err := database.CreateSession(nil, "validation order", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	orderErr := make(chan string, 1)
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	fakeHarness.done = make(chan struct{}, 1)
	runner.beforeRun = func() {
		select {
		case <-fakeHarness.done:
		default:
			orderErr <- "validation started before harness completed"
		}
	}
	workingDir := t.TempDir()
	srv := &webServer{
		app: &App{
			DB:              database,
			Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3},
			CommandRegistry: commands.NewRegistry(),
			CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
		},
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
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

	events, _ := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	eventOrder := eventNames(events)
	toolResultAt := indexOf(eventOrder, "tool_result")
	validationAt := indexOf(eventOrder, "validation_start")
	if toolResultAt < 0 || validationAt < 0 {
		t.Fatalf("expected tool_result and validation_start events, got %#v", eventOrder)
	}
	waitValidationIDsForTest(t, runner.ids, 10*time.Second, "expected validation runner to be called")
	select {
	case err := <-orderErr:
		t.Fatal(err)
	default:
	}
}

func TestHandleStartIncludesHeavyValidationWhenEnabled(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "heavy validation", "")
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
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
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
	var started struct {
		RequestID string `json:"request_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}

	ids := waitValidationIDsForTest(t, runner.ids, 10*time.Second, "expected validation runner to be called")
	want := []string{"frontend-lint", "frontend-build"}
	if !sameStringSet(ids, want) {
		t.Fatalf("validation ids = %#v, want set %#v", ids, want)
	}
	if _, done := pollRunEventsForTest(t, srv, started.RequestID, 10*time.Second); !done {
		t.Fatal("expected start request to finish")
	}
}

func TestHandleStartRetriesOnceAfterValidationFailure(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "validation retry", "")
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
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
			fakeHarness := newFakeWebHarness()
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

	allEvents, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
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
	waitValidationIDsForTest(t, runner.ids, 10*time.Second, "expected first validation run")
	waitValidationIDsForTest(t, runner.ids, 10*time.Second, "expected retry validation run")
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
				map[string]any{"id": "frontend-test", "title": "Frontend unit tests"},
				map[string]any{"id": "frontend-build", "title": "Frontend build"},
				map[string]any{"id": "dev-web-check", "title": "Local Web startup check"},
				map[string]any{"id": "regression-preflight", "title": "Regression preflight"},
				map[string]any{"id": "git-diff-check", "title": "Git diff check"},
			},
		},
	}, true)
	want := []string{"go-test-short", "frontend-lint", "frontend-test", "frontend-build", "dev-web-check", "regression-preflight", "git-diff-check"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %#v, want %#v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %#v, want %#v", ids, want)
		}
	}
}

func TestValidationStrategyAnyChecksPreservesCommands(t *testing.T) {
	checks := validationStrategyAnyChecks([]any{map[string]any{
		"id":      "go-test-short",
		"title":   "Go changed package tests",
		"command": "go test -count=1 ./internal/app",
		"reason":  "Go 文件变更",
	}})
	if len(checks) != 1 || checks[0]["command"] != "go test -count=1 ./internal/app" {
		t.Fatalf("command should be preserved for Run Details: %#v", checks)
	}
}

func TestSkippedAutoValidationChecksReportsHeavyWhenDisabled(t *testing.T) {
	skipped := skippedAutoValidationChecks(map[string]any{
		"validation_strategy": map[string]any{
			"checks": []any{
				map[string]any{"id": "frontend-lint", "title": "Frontend lint", "reason": "前端文件变更"},
				map[string]any{"id": "git-diff-check", "title": "Git diff check"},
				map[string]any{"id": "frontend-lint", "title": "Frontend lint duplicate"},
			},
		},
	}, false)
	if len(skipped) != 1 {
		t.Fatalf("skipped = %#v, want one heavy check", skipped)
	}
	if skipped[0]["id"] != "frontend-lint" || skipped[0]["title"] != "Frontend lint" || skipped[0]["reason"] != "前端文件变更" {
		t.Fatalf("unexpected skipped item: %#v", skipped[0])
	}
	if got := skippedAutoValidationChecks(map[string]any{
		"validation_strategy": map[string]any{
			"checks": []any{map[string]any{"id": "frontend-lint", "title": "Frontend lint"}},
		},
	}, true); len(got) != 0 {
		t.Fatalf("heavy validation enabled should not report skipped heavy checks: %#v", got)
	}
}

func TestMaybeStartAutoValidationReportsSkippedHeavyChecks(t *testing.T) {
	pr := &pollRequest{
		sessionID: "session-1",
		requestID: "req-1",
		runID:     "run-1",
		metadata:  map[string]any{"run_id": "run-1", "request_id": "req-1", "session_id": "session-1"},
		notifyCh:  make(chan struct{}, 8),
	}
	srv := &webServer{settings: defaultSettings()}
	checklist := srv.maybeStartAutoValidation(context.Background(), pr, map[string]any{
		"validation_strategy": map[string]any{
			"checks": []any{
				map[string]any{"id": "frontend-lint", "title": "Frontend lint"},
				map[string]any{"id": "frontend-build", "title": "Frontend build"},
			},
		},
	})
	if len(checklist.Runs) != 0 {
		t.Fatalf("heavy-only skipped validation should not run checklist: %#v", checklist)
	}
	events := pr.eventSnapshot()
	if indexOf(eventNames(events), "validation_start") >= 0 {
		t.Fatalf("validation_start should not be emitted when heavy checks are skipped: %#v", eventNames(events))
	}
	var summary map[string]any
	for _, evt := range events {
		if evt["event"] == "validation_summary" {
			summary, _ = evt["data"].(map[string]any)
		}
	}
	if summary["status"] != "skipped" || summary["message"] == "" {
		t.Fatalf("expected skipped validation summary with message, got %#v events=%#v", summary, events)
	}
	statuses := taskRunStatuses(events)
	if indexOf(statuses, "validating") < 0 {
		t.Fatalf("expected validating status for skipped heavy checks, got %#v", statuses)
	}
}

func TestWebFinalReportIncludesSpecificValidationFailureFromChecklist(t *testing.T) {
	pr := &pollRequest{
		sessionID: "session-1",
		requestID: "request-1",
		runID:     "run-1",
		metadata:  map[string]any{},
	}
	checklist := release.NewChecklist([]release.Definition{
		{ID: "go-test-short", Title: "Go short tests", Command: "go test -short -count=1 ./..."},
		{ID: "git-diff-check", Title: "Git diff check", Command: "git diff --check"},
	})
	checklist.SetResult("go-test-short", release.StatusFailed, "unit test failed", time.Millisecond, time.Now(), time.Now())
	checklist.SetResult("git-diff-check", release.StatusPassed, "ok", time.Millisecond, time.Now(), time.Now())

	evt := webFinalReportEvent(pr, "done", checklist, 0, "")
	data, _ := evt["data"].(map[string]any)
	failure, _ := data["validation_failure"].(map[string]any)
	if failure["id"] != "go-test-short" || failure["title"] != "Go short tests" || failure["command"] != "go test -short -count=1 ./..." || failure["summary"] != "unit test failed" {
		t.Fatalf("validation failure detail mismatch: %#v", failure)
	}
	steps, _ := data["next_steps"].([]string)
	if len(steps) == 0 || !strings.Contains(steps[0], "go test -short -count=1 ./...") {
		t.Fatalf("next steps should include failed validation command: %#v", steps)
	}
}

func TestWebFinalReportPreservesCommandFromValidationSummary(t *testing.T) {
	pr := &pollRequest{
		sessionID: "session-1",
		requestID: "request-1",
		runID:     "run-1",
		metadata:  map[string]any{},
		events: []map[string]any{{
			"event": "validation_summary",
			"data": map[string]any{
				"status": "failed",
				"results": []map[string]any{{
					"id":      "frontend-build",
					"title":   "Frontend build",
					"status":  "failed",
					"command": "cd frontend && npm run build:embed",
					"summary": "build failed",
				}},
			},
		}},
	}

	evt := webFinalReportEvent(pr, "done", release.Checklist{}, 0, "")
	data, _ := evt["data"].(map[string]any)
	validation, _ := data["validation"].(map[string]any)
	results, _ := validation["results"].([]map[string]any)
	if len(results) != 1 || results[0]["command"] != "cd frontend && npm run build:embed" {
		t.Fatalf("validation command not preserved: %#v", validation)
	}
	failure, _ := data["validation_failure"].(map[string]any)
	if failure["command"] != "cd frontend && npm run build:embed" {
		t.Fatalf("validation failure command missing: %#v", failure)
	}
}

func TestWebFinalReportIncludesPlanReview(t *testing.T) {
	pr := &pollRequest{
		sessionID: "session-1",
		requestID: "request-1",
		runID:     "run-1",
		metadata: map[string]any{
			"task_intent": map[string]any{
				"kind":       string(taskIntentDebug),
				"confidence": "high",
			},
			"validation_strategy": validationStrategyPayload(validationStrategy{
				Intent: string(taskIntentDebug),
				Checks: []validationRecommendation{{
					ID:      "go-test-short",
					Title:   "Go short tests",
					Command: "go test -short -count=1 ./...",
					Reason:  "unit",
				}},
			}),
			"execution_loop": map[string]any{
				"mode":        "change_verify_retry",
				"max_retries": 1,
			},
			"runner_plan": webRunnerPlan{
				TargetKind:                "local",
				ExecutionMode:             webRunnerPlanModeLegacyHarness,
				EnvironmentPackageVersion: 1,
			},
			"recent_run_context": map[string]any{
				"run_id": "run-prev",
				"status": "failed",
			},
		},
	}
	checklist := release.NewChecklist([]release.Definition{
		{ID: "go-test-short", Title: "Go short tests", Command: "go test -short -count=1 ./..."},
	})
	checklist.SetResult("go-test-short", release.StatusPassed, "ok", time.Millisecond, time.Now(), time.Now())

	evt := webFinalReportEvent(pr, "done", checklist, 0, "")
	data, _ := evt["data"].(map[string]any)
	review, _ := data["plan_review"].(map[string]any)
	if review["status"] != "aligned" || review["planned_validation_count"] != 1 {
		t.Fatalf("plan review summary mismatch: %#v", review)
	}
	items, _ := review["items"].([]map[string]any)
	if len(items) == 0 {
		t.Fatalf("plan review items missing: %#v", review)
	}
	want := map[string]string{
		"intent":         "matched",
		"validation":     "executed",
		"runner":         "matched",
		"recent_failure": "checked",
		"quality_checks": "passed",
	}
	for _, item := range items {
		if id, _ := item["id"].(string); id != "" {
			delete(want, id)
		}
	}
	if len(want) != 0 {
		t.Fatalf("plan review missing expected items %#v from %#v", want, items)
	}
}

func TestWebFinalReportPlanReviewAttributesMissingValidation(t *testing.T) {
	pr := &pollRequest{
		sessionID: "session-1",
		requestID: "request-1",
		runID:     "run-1",
		metadata: map[string]any{
			"task_intent": map[string]any{
				"kind":       string(taskIntentDebug),
				"confidence": "high",
			},
			"validation_strategy": validationStrategyPayload(validationStrategy{
				Intent: string(taskIntentDebug),
				Checks: []validationRecommendation{{
					ID:      "go-test-short",
					Title:   "Go short tests",
					Command: "go test -short -count=1 ./...",
					Reason:  "unit",
				}},
			}),
			"execution_loop": map[string]any{"mode": "change_verify_retry"},
			"runner_plan": webRunnerPlan{
				TargetKind:    "local",
				ExecutionMode: webRunnerPlanModeLegacyHarness,
			},
		},
	}

	evt := webFinalReportEvent(pr, "done", release.Checklist{}, 0, "")
	data, _ := evt["data"].(map[string]any)
	review, _ := data["plan_review"].(map[string]any)
	if review["status"] != "review" {
		t.Fatalf("plan review should need review: %#v", review)
	}
	items, _ := review["items"].([]map[string]any)
	var validationItem map[string]any
	for _, item := range items {
		if item["id"] == "validation" {
			validationItem = item
			break
		}
	}
	if validationItem["status"] != "missing" || validationItem["cause"] != "validation_not_run" {
		t.Fatalf("validation attribution mismatch: %#v", validationItem)
	}
	policy, _ := review["retry_policy"].(map[string]any)
	if policy["decision"] != "retry_validation" || policy["cause"] != "validation_not_run" || policy["auto_retry_allowed"] != true {
		t.Fatalf("retry policy mismatch: %#v", policy)
	}
	nextAction, _ := validationItem["next_action"].(string)
	if !strings.Contains(nextAction, "go test -short -count=1 ./...") {
		t.Fatalf("validation next action should include planned command: %#v", validationItem)
	}
	steps, _ := data["next_steps"].([]string)
	if len(steps) == 0 || !strings.Contains(steps[0], "go test -short -count=1 ./...") {
		t.Fatalf("final report next steps should include attribution action: %#v", steps)
	}
	risks, _ := data["remaining_risks"].([]string)
	if len(risks) == 0 || !strings.Contains(strings.Join(risks, "\n"), "validation_not_run") {
		t.Fatalf("final report risks should include attribution cause: %#v", risks)
	}
}

func TestRetryPolicyValidationRunsWhenPlannedValidationWasMissing(t *testing.T) {
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	pr := &pollRequest{
		sessionID: "session-1",
		requestID: "request-1",
		runID:     "run-1",
		metadata:  map[string]any{},
		notifyCh:  make(chan struct{}, 8),
	}
	workingDir := t.TempDir()
	srv := &webServer{
		app: &App{Config: &config.Config{WorkingDir: workingDir}},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	metadata := map[string]any{
		"task_intent": map[string]any{
			"kind":       string(taskIntentDebug),
			"confidence": "high",
		},
		"validation_strategy": validationStrategyPayload(validationStrategy{
			Intent: string(taskIntentDebug),
			Checks: []validationRecommendation{{
				ID:      "go-test-short",
				Title:   "Go short tests",
				Command: "go test -short -count=1 ./...",
				Reason:  "unit",
			}},
		}),
		"execution_loop": map[string]any{"mode": "change_verify_retry"},
		"runner_plan": webRunnerPlan{
			TargetKind:    "local",
			ExecutionMode: webRunnerPlanModeLegacyHarness,
		},
	}

	checklist := srv.maybeRunRetryPolicyValidation(context.Background(), pr, metadata, release.Checklist{})
	if len(checklist.Runs) != 1 || checklist.Runs[0].Status != release.StatusPassed {
		t.Fatalf("retry policy validation checklist mismatch: %#v", checklist)
	}
	select {
	case ids := <-runner.ids:
		if len(ids) != 1 || ids[0] != "go-test-short" {
			t.Fatalf("retry policy validation ids = %#v", ids)
		}
	default:
		t.Fatal("expected retry policy validation runner to be called")
	}
	events := pr.eventSnapshot()
	if countEvents(events, "validation_start") != 1 || countEvents(events, "validation_summary") != 1 {
		t.Fatalf("retry policy validation events missing: %#v", eventNames(events))
	}
	var start map[string]any
	for _, evt := range events {
		if evt["event"] == "validation_start" {
			start, _ = evt["data"].(map[string]any)
		}
	}
	if start["source"] != "retry_policy" {
		t.Fatalf("validation_start should record retry policy source: %#v", start)
	}
}

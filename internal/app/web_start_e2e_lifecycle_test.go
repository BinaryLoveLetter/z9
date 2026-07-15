package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
)

// newLifecycleTestServer creates a webServer with injected fake harness and validation runner
// for lifecycle testing. Returns the server, database, session, and the start response fields.
func newLifecycleTestServer(t *testing.T, harnesses *[]*fakeWebHarness, runner webValidationRunner) (*webServer, *db.DB, *types.Session) {
	t.Helper()
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}

	session, err := database.CreateSession(nil, "Lifecycle Test", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.AutoRunHeavyValidation = true
	settings.LocalRunnerEnabled = false // use legacy harness for tool/tool_result timeline
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3, PermissionMode: types.ModeDefault},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: settings, newHarness: func(sessionID *string, maxTurns int, threadID string) (webHarnessRunner, *types.Session, error) {
		if sessionID == nil || *sessionID != session.ID {
			t.Fatalf("unexpected harness session id: %v", sessionID)
		}
		fakeHarness := newFakeWebHarness()
		fakeHarness.database = database
		fakeHarness.sessionID = session.ID
		fakeHarness.threadID = threadID
		*harnesses = append(*harnesses, fakeHarness)
		return fakeHarness, session, nil
	}, runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
		return runner
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))
	return srv, database, session
}

type lifecycleStartResult struct {
	RequestID string `json:"request_id"`
	RunID     string `json:"run_id"`
	SessionID string `json:"session_id"`
}

func startLifecycleTask(t *testing.T, srv *webServer, sessionID, message string) lifecycleStartResult {
	t.Helper()
	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+sessionID+`","message":"`+message+`"}`)))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started lifecycleStartResult
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.RunID == "" || started.SessionID != sessionID {
		t.Fatalf("unexpected start response: %#v", started)
	}
	return started
}

func TestE2ETaskLifecycle_HappyPath(t *testing.T) {
	var harnesses []*fakeWebHarness
	runner := fakeValidationRunner{status: release.StatusPassed}
	srv, database, session := newLifecycleTestServer(t, &harnesses, runner)
	defer database.Close()

	started := startLifecycleTask(t, srv, session.ID, "帮我修复登录页并测试")
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("happy path request did not finish: %#v", events)
	}

	// Task run status chain
	statuses := taskRunStatuses(events)
	for _, want := range []string{"planning", "executing", "validating", "done"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: %#v", want, statuses)
		}
	}

	// Required event types
	for _, want := range []string{"execution_summary", "execution_plan", "validation_start", "validation_summary", "final_report"} {
		if countEvents(events, want) == 0 {
			t.Fatalf("expected %s event, got events: %v", want, eventNames(events))
		}
	}

	// Execution summary has intent
	for _, evt := range events {
		if evt["event"] == "execution_summary" {
			data, _ := evt["data"].(map[string]any)
			if intent, _ := data["intent"].(string); intent == "" {
				t.Fatalf("execution_summary missing intent: %#v", data)
			}
			break
		}
	}

	// Execution plan has execution_mode and validation_checks
	for _, evt := range events {
		if evt["event"] == "execution_plan" {
			data, _ := evt["data"].(map[string]any)
			if _, ok := data["execution_mode"]; !ok {
				t.Fatalf("execution_plan missing execution_mode: %#v", data)
			}
			if _, ok := data["validation_checks"]; !ok {
				t.Fatalf("execution_plan missing validation_checks: %#v", data)
			}
			break
		}
	}

	// Final report completeness
	report := finalReportData(events)
	if report["status"] != "done" {
		t.Fatalf("final report status = %v, want done", report["status"])
	}
	if retries, ok := webFinalReportInt(report["retry_count"]); !ok || retries != 0 {
		t.Fatalf("final report retry_count = %v, want 0", report["retry_count"])
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "passed" {
		t.Fatalf("final report validation status = %v, want passed", validation["status"])
	}
	if _, ok := report["remaining_risks"].([]any); !ok {
		t.Fatalf("final report missing remaining_risks: %#v", report)
	}
	if _, ok := report["next_steps"].([]any); !ok {
		t.Fatalf("final report missing next_steps: %#v", report)
	}
	if _, ok := report["plan_review"].(map[string]any); !ok {
		t.Fatalf("final report missing plan_review: %#v", report)
	}
	if _, ok := report["evidence_gate"].(map[string]any); !ok {
		t.Fatalf("final report missing evidence_gate: %#v", report)
	}

	// DB persistence: task run events
	taskRunEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventTaskRun,
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("list task run events: %v", err)
	}
	if len(taskRunEvents) == 0 {
		t.Fatal("expected persisted task_run events in DB")
	}

	// DB persistence: run report
	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run reports: %v", err)
	}
	storedReport := finalReportDataFromSessionEvents(reportEvents)
	if storedReport["status"] != "done" {
		t.Fatalf("persisted final report status = %v, want done", storedReport["status"])
	}

	// DB persistence: run artifact with timeline
	artifactEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunArtifact,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("list run artifacts: %v", err)
	}
	if len(artifactEvents) == 0 {
		t.Fatal("expected persisted run artifact in DB")
	}
	var timelineFound bool
	for _, ae := range artifactEvents {
		artifact, _ := ae.Data.(map[string]any)
		if artifact["artifact_type"] != "timeline" {
			continue
		}
		timelineFound = true
		items, _ := artifact["items"].([]any)
		kinds := map[string]bool{}
		for _, raw := range items {
			item, _ := raw.(map[string]any)
			if kind, _ := item["kind"].(string); kind != "" {
				kinds[kind] = true
			}
		}
		for _, want := range []string{"tool", "tool_result", "validation_summary"} {
			if !kinds[want] {
				t.Fatalf("timeline missing %q kind: %#v", want, items)
			}
		}
		break
	}
	if !timelineFound {
		t.Fatal("expected timeline artifact in DB")
	}

	// Event metadata consistency
	assertEventsRunMetadata(t, events, started.RunID, started.RequestID)
}

func TestE2ETaskLifecycle_RetryThenSucceed(t *testing.T) {
	var harnesses []*fakeWebHarness
	runner := &sequentialValidationRunner{
		ids:      make(chan []string, 2),
		statuses: []release.Status{release.StatusFailed, release.StatusPassed},
	}
	srv, database, session := newLifecycleTestServer(t, &harnesses, runner)
	defer database.Close()

	started := startLifecycleTask(t, srv, session.ID, "帮我修复登录页并测试")
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("retry path request did not finish: %#v", events)
	}

	// Harness should run twice (initial + retry)
	totalRuns := 0
	for _, h := range harnesses {
		totalRuns += h.runCount
		if h.threadID != started.RunID {
			t.Fatalf("retry harness thread id = %q, want run id %q", h.threadID, started.RunID)
		}
	}
	if totalRuns != 2 {
		t.Fatalf("expected harness to run twice, got %d", totalRuns)
	}

	// Execution retry event
	if countEvents(events, "execution_retry") != 1 {
		t.Fatalf("expected 1 execution_retry event, got events: %v", eventNames(events))
	}
	if countEvents(events, "validation_summary") < 2 {
		t.Fatalf("expected ≥2 validation_summary events, got events: %v", eventNames(events))
	}

	// Task run status chain
	statuses := taskRunStatuses(events)
	for _, want := range []string{"planning", "executing", "validating", "retrying", "done"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: %#v", want, statuses)
		}
	}

	// Final report
	report := finalReportData(events)
	if report["status"] != "done" {
		t.Fatalf("final report status = %v, want done", report["status"])
	}
	if retries, ok := webFinalReportInt(report["retry_count"]); !ok || retries != 1 {
		t.Fatalf("final report retry_count = %v, want 1", report["retry_count"])
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "passed" {
		t.Fatalf("final report validation status = %v, want passed", validation["status"])
	}

	// DB persistence: status chain
	storedEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventTaskRun,
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("list stored task run events: %v", err)
	}
	storedStatuses := taskRunStatusesFromSessionEvents(storedEvents)
	for _, want := range []string{"planning", "executing", "validating", "retrying", "done"} {
		if indexOf(storedStatuses, want) < 0 {
			t.Fatalf("persisted task_run statuses missing %q: %#v", want, storedStatuses)
		}
	}

	// Validation runner called twice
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

	assertEventsRunMetadata(t, events, started.RunID, started.RequestID)
}

func TestE2ETaskLifecycle_FailureRecovery(t *testing.T) {
	var harnesses []*fakeWebHarness
	runner := &sequentialValidationRunner{
		ids:      make(chan []string, 2),
		statuses: []release.Status{release.StatusFailed, release.StatusFailed},
	}
	srv, database, session := newLifecycleTestServer(t, &harnesses, runner)
	defer database.Close()

	started := startLifecycleTask(t, srv, session.ID, "帮我修复登录页并测试")
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("failure recovery request did not finish: %#v", events)
	}

	// Harness should run twice
	totalRuns := 0
	for _, h := range harnesses {
		totalRuns += h.runCount
	}
	if totalRuns != 2 {
		t.Fatalf("expected harness to run twice, got %d", totalRuns)
	}

	// Task run status chain: ends in failed
	statuses := taskRunStatuses(events)
	for _, want := range []string{"planning", "executing", "validating", "retrying", "failed"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: %#v", want, statuses)
		}
	}

	// Final report: failed with risks and next steps
	report := finalReportData(events)
	if report["status"] != "failed" {
		t.Fatalf("final report status = %v, want failed", report["status"])
	}
	if retries, ok := webFinalReportInt(report["retry_count"]); !ok || retries != 1 {
		t.Fatalf("final report retry_count = %v, want 1", report["retry_count"])
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "failed" {
		t.Fatalf("final report validation status = %v, want failed", validation["status"])
	}
	risks, _ := report["remaining_risks"].([]any)
	if len(risks) == 0 {
		t.Fatalf("failed report should have remaining_risks: %#v", report)
	}
	nextSteps, _ := report["next_steps"].([]any)
	if len(nextSteps) == 0 {
		t.Fatalf("failed report should have next_steps for user guidance: %#v", report)
	}

	// DB persistence
	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run reports: %v", err)
	}
	storedReport := finalReportDataFromSessionEvents(reportEvents)
	if storedReport["status"] != "failed" {
		t.Fatalf("persisted report status = %v, want failed", storedReport["status"])
	}

	// Validation runner called twice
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

	assertEventsRunMetadata(t, events, started.RunID, started.RequestID)
}

func newTestPollRequest() *pollRequest {
	return &pollRequest{
		sessionID: "session-understand",
		requestID: "req-understand",
		runID:     "run-understand",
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
		},
	}
}

func TestE2EFinalReport_UnderstandabilityDonePassed(t *testing.T) {
	pr := newTestPollRequest()
	checklist := release.NewChecklist([]release.Definition{
		{ID: "go-test-short", Title: "Go short tests", Command: "go test -short -count=1 ./..."},
	})
	checklist.SetResult("go-test-short", release.StatusPassed, "ok", time.Millisecond, time.Now(), time.Now())

	evt := webFinalReportEvent(pr, "done", checklist, 0, "")
	data, _ := evt["data"].(map[string]any)

	summary, _ := data["summary"].(string)
	if !strings.Contains(summary, "任务已完成") {
		t.Fatalf("done+passed summary should mention completion: %q", summary)
	}
	if !strings.Contains(summary, "验证通过") {
		t.Fatalf("done+passed summary should mention validation passed: %q", summary)
	}

	risks, _ := data["remaining_risks"].([]string)
	if len(risks) > 0 {
		t.Fatalf("done+passed should have no remaining risks: %v", risks)
	}

	nextSteps, _ := data["next_steps"].([]string)
	hasReview := false
	for _, step := range nextSteps {
		if strings.Contains(step, "人工复核") || strings.Contains(step, "后续交付") {
			hasReview = true
		}
	}
	if !hasReview {
		t.Fatalf("done+passed next_steps should suggest review: %v", nextSteps)
	}
}

func TestE2EFinalReport_UnderstandabilityDoneNotRun(t *testing.T) {
	pr := newTestPollRequest()

	evt := webFinalReportEvent(pr, "done", release.Checklist{}, 0, "")
	data, _ := evt["data"].(map[string]any)

	summary, _ := data["summary"].(string)
	if !strings.Contains(summary, "未运行自动验证") {
		t.Fatalf("done+not_run summary should mention validation not run: %q", summary)
	}

	risks, _ := data["remaining_risks"].([]string)
	hasNotRunRisk := false
	for _, risk := range risks {
		if strings.Contains(risk, "未运行自动验证") {
			hasNotRunRisk = true
		}
	}
	if !hasNotRunRisk {
		t.Fatalf("done+not_run risks should mention validation not run: %v", risks)
	}

	nextSteps, _ := data["next_steps"].([]string)
	hasSupplement := false
	for _, step := range nextSteps {
		if strings.Contains(step, "补充人工或自动验证") {
			hasSupplement = true
		}
	}
	if !hasSupplement {
		t.Fatalf("done+not_run next_steps should suggest supplementing validation: %v", nextSteps)
	}

	validation, _ := data["validation"].(map[string]any)
	if validation["status"] != "not_run" {
		t.Fatalf("done+not_run validation status = %v, want not_run", validation["status"])
	}
}

func TestE2EFinalReport_UnderstandabilityFailed(t *testing.T) {
	pr := newTestPollRequest()
	checklist := release.NewChecklist([]release.Definition{
		{ID: "go-test-short", Title: "Go short tests", Command: "go test -short -count=1 ./..."},
	})
	checklist.SetResult("go-test-short", release.StatusFailed, "FAIL: TestLogin", time.Millisecond, time.Now(), time.Now())

	evt := webFinalReportEvent(pr, "failed", checklist, 1, "go test failed")
	data, _ := evt["data"].(map[string]any)

	risks, _ := data["remaining_risks"].([]string)
	hasFailedRisk := false
	for _, risk := range risks {
		if strings.Contains(risk, "存在失败验证项") {
			hasFailedRisk = true
		}
	}
	if !hasFailedRisk {
		t.Fatalf("failed risks should mention failed validation: %v", risks)
	}

	nextSteps, _ := data["next_steps"].([]string)
	hasFixStep := false
	for _, step := range nextSteps {
		if strings.Contains(step, "修复验证项") || strings.Contains(step, "重新运行任务") {
			hasFixStep = true
		}
	}
	if !hasFixStep {
		t.Fatalf("failed next_steps should suggest fixing validation: %v", nextSteps)
	}

	validation, _ := data["validation"].(map[string]any)
	if validation["status"] != "failed" {
		t.Fatalf("failed validation status = %v, want failed", validation["status"])
	}
}

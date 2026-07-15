package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestWebLocalRunnerGrayValidationMatrixCoverage(t *testing.T) {
	matrix := webLocalRunnerGrayValidationMatrix()
	want := []string{
		"happy_path",
		"validation_failed",
		"retry_resolved",
		"retry_failed",
		"artifact_missing",
		"runner_unavailable",
	}
	if len(matrix) != len(want) {
		t.Fatalf("matrix size = %d, want %d: %#v", len(matrix), len(want), matrix)
	}
	seen := map[string]webLocalRunnerGrayScenario{}
	for _, scenario := range matrix {
		if scenario.ID == "" || scenario.Title == "" || scenario.ExpectedStatus == "" || scenario.ExpectedNextAction == "" {
			t.Fatalf("scenario has incomplete contract: %#v", scenario)
		}
		if len(scenario.ExpectedEvidence) == 0 {
			t.Fatalf("scenario missing expected evidence: %#v", scenario)
		}
		if scenario.RunnerEnabled != scenario.DefaultEnabled {
			t.Fatalf("gray scenario default-enable contract must match its runner setting: %#v", scenario)
		}
		seen[scenario.ID] = scenario
	}
	for _, id := range want {
		if _, ok := seen[id]; !ok {
			t.Fatalf("matrix missing %q: %#v", id, seen)
		}
	}
	if seen["runner_unavailable"].RunnerEnabled {
		t.Fatalf("runner_unavailable scenario should exercise the explicitly disabled fallback: %#v", seen["runner_unavailable"])
	}
}

func TestWebStartLocalRunnerGrayEventOrderAndValidationEvidence(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Local Runner Gray Matrix", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	validationRunner := fakeValidationRunner{ids: make(chan []string, 1)}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.LocalRunnerEnabled = true
	settings.AutoRunHeavyValidation = true
	harnessThreadIDs := make(chan string, 1)
	srv := &webServer{
		app: &App{
			DB:              database,
			Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3},
			CommandRegistry: commands.NewRegistry(),
			CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
		},
		settings: settings,
		newHarness: func(sessionID *string, maxTurns int, threadID string) (webHarnessRunner, *types.Session, error) {
			harnessThreadIDs <- threadID
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return validationRunner
		},
	}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(fmt.Sprintf(`{"session_id":"%s","message":"update docs and prepare handoff"}`, session.ID))))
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
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("local runner gray request did not finish: %#v", eventNames(events))
	}
	select {
	case harnessThreadID := <-harnessThreadIDs:
		if harnessThreadID != started.RunID {
			t.Fatalf("local runner harness thread id = %q, want run id %q", harnessThreadID, started.RunID)
		}
	default:
		t.Fatal("local runner did not create a harness")
	}

	runnerOrder := runnerEventOrder(events)
	for _, want := range []string{"prepared", "started", "completed"} {
		if indexOf(runnerOrder, want) < 0 {
			t.Fatalf("missing runner event %q in %#v", want, runnerOrder)
		}
	}
	if indexOf(runnerOrder, "prepared") > indexOf(runnerOrder, "started") || indexOf(runnerOrder, "started") > indexOf(runnerOrder, "completed") {
		t.Fatalf("runner event order mismatch: %#v", runnerOrder)
	}

	names := eventNames(events)
	finalReportAt := indexOf(names, "final_report")
	validationSummaryAt := indexOf(names, "validation_summary")
	if validationSummaryAt < 0 || finalReportAt < 0 || validationSummaryAt > finalReportAt {
		t.Fatalf("final report should follow validation summary: %#v", names)
	}
	if validationEvidenceAt := artifactTypeIndex(events, "validation_evidence"); validationEvidenceAt < finalReportAt {
		t.Fatalf("validation evidence artifact should be appended after final report: index=%d final=%d names=%#v", validationEvidenceAt, finalReportAt, names)
	}
	if timelineAt := artifactTypeIndex(events, "timeline"); timelineAt < 0 {
		t.Fatalf("missing timeline artifact: %#v", names)
	}

	report := finalReportData(events)
	if report["status"] != "done" {
		t.Fatalf("local runner gray happy path should finish done: %#v", report)
	}
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if runnerPlan["execution_mode"] != webRunnerPlanModeLocalRunner {
		t.Fatalf("runner plan should record local runner execution: %#v", runnerPlan)
	}
	waitValidationIDsForTest(t, validationRunner.ids, 10*time.Second, "expected validation runner to be called")
}

func TestWebStartLocalRunnerExplicitlyDisabledRecordsFallbackEvidence(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Local Runner Fallback", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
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
		settings: func() *WebSettings {
			s := defaultSettings()
			s.LocalRunnerEnabled = false // explicitly disable to test fallback path
			return s
		}(),
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return fakeValidationRunner{}
		},
	}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(fmt.Sprintf(`{"session_id":"%s","message":"update docs and prepare handoff"}`, session.ID))))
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
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("fallback request did not finish: %#v", eventNames(events))
	}
	report := finalReportData(events)
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if runnerPlan["execution_mode"] != webRunnerPlanModeLegacyHarness {
		t.Fatalf("explicitly disabled local runner should use legacy harness: %#v", runnerPlan)
	}
	if runnerPlan["fallback_to"] != "web_harness" || runnerPlan["fallback_reason"] != "runner_execution_not_enabled" {
		t.Fatalf("fallback evidence missing: %#v", runnerPlan)
	}
	if hasTaskRunRunnerEvent(events, "started") {
		t.Fatalf("explicitly disabled path should not emit local runner started event: %#v", eventNames(events))
	}
}

func runnerEventOrder(events []map[string]any) []string {
	out := make([]string, 0)
	for _, evt := range events {
		if evt["event"] != "task_run" {
			continue
		}
		data, _ := evt["data"].(map[string]any)
		if runnerEvent, _ := data["runner_event"].(string); runnerEvent != "" {
			out = append(out, runnerEvent)
		}
	}
	return out
}

func artifactTypeIndex(events []map[string]any, artifactType string) int {
	for i, evt := range events {
		if evt["event"] != "run_artifact" {
			continue
		}
		data, _ := evt["data"].(map[string]any)
		if data["artifact_type"] == artifactType {
			return i
		}
	}
	return -1
}

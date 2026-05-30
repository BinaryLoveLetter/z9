package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/safety"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/types"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestWebHarnessHTTPFlowPollsToolEventsAndPersistsMessages(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Harness Flow", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	sandboxCfg := sandbox.DefaultConfig()
	sandboxCfg.Level = sandbox.LevelPolicy
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3, PermissionMode: types.ModeDefault},
		ExecPolicy:      safety.NewExecPolicy(),
		SandboxManager:  sandbox.NewManager(sandboxCfg),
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
		RunID     string `json:"run_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if started.RequestID == "" || started.RunID == "" || started.SessionID != session.ID {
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

	artifactEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunArtifact,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run artifacts: %v", err)
	}
	if len(artifactEvents) == 0 {
		t.Fatalf("expected run timeline artifact")
	}
	artifact, _ := artifactEvents[0].Data.(map[string]any)
	if artifact["artifact_type"] != "timeline" {
		t.Fatalf("unexpected artifact: %#v", artifact)
	}
	items, _ := artifact["items"].([]any)
	if len(items) == 0 {
		t.Fatalf("timeline artifact missing items: %#v", artifact)
	}
	kinds := map[string]bool{}
	for _, raw := range items {
		item, _ := raw.(map[string]any)
		if kind, _ := item["kind"].(string); kind != "" {
			kinds[kind] = true
		}
	}
	for _, want := range []string{"tool", "tool_result", "validation_summary"} {
		if !kinds[want] {
			t.Fatalf("timeline missing %s: %#v", want, items)
		}
	}

	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run reports: %v", err)
	}
	report := finalReportDataFromSessionEvents(reportEvents)
	policy, _ := report["policy_snapshot"].(map[string]any)
	if len(policy) == 0 {
		t.Fatalf("final report missing policy snapshot: %#v", report)
	}
	if policy["permission_mode"] != string(types.ModeDefault) {
		t.Fatalf("policy permission_mode = %#v", policy["permission_mode"])
	}
	sandboxPolicy, _ := policy["sandbox"].(map[string]any)
	if sandboxPolicy["level"] != "policy" {
		t.Fatalf("policy sandbox snapshot missing: %#v", policy)
	}
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if len(runnerPlan) == 0 {
		t.Fatalf("final report missing runner plan: %#v", report)
	}
	if runnerPlan["target_kind"] != "local" || runnerPlan["execution_mode"] != webRunnerPlanModeLegacyHarness {
		t.Fatalf("runner plan should keep default harness execution: %#v", runnerPlan)
	}
	if runnerPlan["fallback_to"] != "web_harness" || runnerPlan["fallback_reason"] != "runner_execution_not_enabled" {
		t.Fatalf("runner plan fallback missing: %#v", runnerPlan)
	}
	if version, ok := webFinalReportInt(runnerPlan["environment_package_version"]); !ok || version != 1 {
		t.Fatalf("runner plan environment package version = %#v", runnerPlan["environment_package_version"])
	}
}

func TestWebStartUsesLocalRunnerWhenEnabled(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Local Runner Flow", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.LocalRunnerEnabled = true
	harnessCreated := false
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3, PermissionMode: types.ModeDefault},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: settings, newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
		harnessCreated = true
		if sessionID == nil || *sessionID != session.ID {
			t.Fatalf("unexpected harness session id: %v", sessionID)
		}
		if maxTurns != 3 {
			t.Fatalf("unexpected max turns: %d", maxTurns)
		}
		return fakeHarness, session, nil
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"run local runner smoke"}`)))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
		SessionID string `json:"session_id"`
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
		t.Fatalf("local runner request did not finish, events=%#v", polled.Events)
	}
	if !harnessCreated {
		t.Fatal("local runner should create the local harness through its adapter")
	}
	statuses := taskRunStatuses(polled.Events)
	for _, want := range []string{"planning", "executing", "done"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: %#v", want, statuses)
		}
	}
	if !hasTaskRunRunnerEvent(polled.Events, "started") || !hasTaskRunRunnerEvent(polled.Events, "completed") {
		t.Fatalf("expected runner_event metadata in task_run events: %#v", polled.Events)
	}
	report := finalReportData(polled.Events)
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if runnerPlan["execution_mode"] != webRunnerPlanModeLocalRunner {
		t.Fatalf("runner plan should record local runner execution: %#v", runnerPlan)
	}
	if runnerPlan["fallback_to"] != nil || runnerPlan["fallback_reason"] != nil {
		t.Fatalf("local runner plan should not record fallback: %#v", runnerPlan)
	}
}

func TestWebStartLocalRunnerFailurePersistsReportAndArtifact(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Local Runner Failure", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	fakeHarness.runErr = errors.New("local runner injected failure")
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.LocalRunnerEnabled = true
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3, PermissionMode: types.ModeDefault},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: settings, newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
		if sessionID == nil || *sessionID != session.ID {
			t.Fatalf("unexpected harness session id: %v", sessionID)
		}
		if maxTurns != 3 {
			t.Fatalf("unexpected max turns: %d", maxTurns)
		}
		return fakeHarness, session, nil
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"run local runner failure smoke"}`)))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("local runner failure request did not finish: %#v", events)
	}

	statuses := taskRunStatuses(events)
	for _, want := range []string{"planning", "executing", "failed"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: %#v", want, statuses)
		}
	}
	if !hasTaskRunRunnerEvent(events, "failed") {
		t.Fatalf("expected failed runner_event metadata in task_run events: %#v", events)
	}
	report := finalReportData(events)
	if report["status"] != "failed" {
		t.Fatalf("final report should fail: %#v", report)
	}
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if runnerPlan["execution_mode"] != webRunnerPlanModeLocalRunner {
		t.Fatalf("runner plan should record local runner execution: %#v", runnerPlan)
	}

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
		t.Fatalf("persisted final report should fail: %#v", storedReport)
	}
	artifactEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunArtifact,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("list run artifacts: %v", err)
	}
	if len(artifactEvents) == 0 {
		t.Fatal("local runner failure should persist run artifact")
	}
	artifact, _ := artifactEvents[0].Data.(map[string]any)
	if artifact["artifact_type"] != "timeline" {
		t.Fatalf("unexpected artifact type: %#v", artifact)
	}
	items, _ := artifact["items"].([]any)
	if len(items) == 0 {
		t.Fatalf("timeline artifact missing items: %#v", artifact)
	}
	item, _ := items[0].(map[string]any)
	if item["kind"] != "runner_artifact" || item["status"] != "failed" {
		t.Fatalf("timeline artifact should record failed runner artifact: %#v", item)
	}
	if summary, _ := item["summary"].(string); !strings.Contains(summary, "local runner injected failure") {
		t.Fatalf("timeline artifact should include failure summary: %#v", item)
	}
}

func TestWebStartLocalRunnerRetriesOnceAfterValidationFailure(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Local Runner Retry", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	harnesses := []*fakeWebHarness{}
	validationRunner := &sequentialValidationRunner{
		ids:      make(chan []string, 2),
		statuses: []release.Status{release.StatusFailed, release.StatusPassed},
	}
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.LocalRunnerEnabled = true
	settings.AutoRunHeavyValidation = true
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3, PermissionMode: types.ModeDefault},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: settings, newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
		if sessionID == nil || *sessionID != session.ID {
			t.Fatalf("unexpected harness session id: %v", sessionID)
		}
		if maxTurns != 3 {
			t.Fatalf("unexpected max turns: %d", maxTurns)
		}
		fakeHarness := newFakeWebHarness()
		fakeHarness.database = database
		fakeHarness.sessionID = session.ID
		harnesses = append(harnesses, fakeHarness)
		return fakeHarness, session, nil
	}, runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
		return validationRunner
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"帮我修复登录页并测试"}`)))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("local runner retry request did not finish: %#v", events)
	}
	runCount := 0
	for _, h := range harnesses {
		runCount += h.runCount
	}
	if runCount != 2 {
		t.Fatalf("local runner should run twice after validation retry, got %d", runCount)
	}
	if countEvents(events, "execution_retry") != 1 {
		t.Fatalf("expected one execution_retry event, got %#v", eventNames(events))
	}
	if countEvents(events, "validation_summary") < 2 {
		t.Fatalf("expected two validation summaries, got %#v", eventNames(events))
	}
	statuses := taskRunStatuses(events)
	for _, want := range []string{"planning", "executing", "validating", "retrying", "done"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: %#v", want, statuses)
		}
	}
	report := finalReportData(events)
	if report["status"] != "done" {
		t.Fatalf("final report should be done after retry: %#v", report)
	}
	if retries, ok := webFinalReportInt(report["retry_count"]); !ok || retries != 1 {
		t.Fatalf("final report retry_count = %#v, want 1: %#v", report["retry_count"], report)
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "passed" {
		t.Fatalf("final report validation status should pass after retry: %#v", report)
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
	select {
	case <-validationRunner.ids:
	case <-time.After(2 * time.Second):
		t.Fatal("expected first validation run")
	}
	select {
	case <-validationRunner.ids:
	case <-time.After(2 * time.Second):
		t.Fatal("expected retry validation run")
	}
}

func TestWebStartLocalRunnerRetryPersistsFailedValidation(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Local Runner Retry Failed", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	harnesses := []*fakeWebHarness{}
	validationRunner := &sequentialValidationRunner{
		ids:      make(chan []string, 2),
		statuses: []release.Status{release.StatusFailed, release.StatusFailed},
	}
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.LocalRunnerEnabled = true
	settings.AutoRunHeavyValidation = true
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3, PermissionMode: types.ModeDefault},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: settings, newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
		if sessionID == nil || *sessionID != session.ID {
			t.Fatalf("unexpected harness session id: %v", sessionID)
		}
		if maxTurns != 3 {
			t.Fatalf("unexpected max turns: %d", maxTurns)
		}
		fakeHarness := newFakeWebHarness()
		fakeHarness.database = database
		fakeHarness.sessionID = session.ID
		harnesses = append(harnesses, fakeHarness)
		return fakeHarness, session, nil
	}, runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
		return validationRunner
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"帮我修复登录页并测试"}`)))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("local runner retry failure request did not finish: %#v", events)
	}
	runCount := 0
	for _, h := range harnesses {
		runCount += h.runCount
	}
	if runCount != 2 {
		t.Fatalf("local runner should run twice after validation retry, got %d", runCount)
	}
	if countEvents(events, "execution_retry") != 1 {
		t.Fatalf("expected one execution_retry event, got %#v", eventNames(events))
	}
	if countEvents(events, "validation_summary") < 2 {
		t.Fatalf("expected two validation summaries, got %#v", eventNames(events))
	}
	statuses := taskRunStatuses(events)
	for _, want := range []string{"planning", "executing", "validating", "retrying", "failed"} {
		if indexOf(statuses, want) < 0 {
			t.Fatalf("task_run statuses missing %q: %#v", want, statuses)
		}
	}
	report := finalReportData(events)
	if report["status"] != "failed" {
		t.Fatalf("final report should stay failed after retry validation failure: %#v", report)
	}
	if retries, ok := webFinalReportInt(report["retry_count"]); !ok || retries != 1 {
		t.Fatalf("final report retry_count = %#v, want 1: %#v", report["retry_count"], report)
	}
	validation, _ := report["validation"].(map[string]any)
	if validation["status"] != "failed" {
		t.Fatalf("final report validation status should stay failed: %#v", report)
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
	if storedReport["status"] != "failed" {
		t.Fatalf("persisted final report should stay failed: %#v", storedReport)
	}
	if retries, ok := webFinalReportInt(storedReport["retry_count"]); !ok || retries != 1 {
		t.Fatalf("persisted retry_count = %#v, want 1: %#v", storedReport["retry_count"], storedReport)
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
	for _, want := range []string{"planning", "executing", "validating", "retrying", "failed"} {
		if indexOf(storedStatuses, want) < 0 {
			t.Fatalf("persisted task_run statuses missing %q: %#v", want, storedStatuses)
		}
	}
	select {
	case <-validationRunner.ids:
	case <-time.After(2 * time.Second):
		t.Fatal("expected first validation run")
	}
	select {
	case <-validationRunner.ids:
	case <-time.After(2 * time.Second):
		t.Fatal("expected retry validation run")
	}
}

func TestWebStartLocalRunnerSmoke(t *testing.T) {
	if os.Getenv("ALARIC_LOCAL_RUNNER_SMOKE") != "1" {
		t.Skip("set ALARIC_LOCAL_RUNNER_SMOKE=1 to run the local runner Web smoke test")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Local Runner Smoke", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	workingDir := t.TempDir()
	settings := defaultSettings()
	settings.LocalRunnerEnabled = true
	srv := &webServer{app: &App{
		DB:              database,
		Config:          &config.Config{WorkingDir: workingDir, MaxTurns: 3, PermissionMode: types.ModeDefault},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}, settings: settings, newHarness: func(sessionID *string, maxTurns int) (webHarnessRunner, *types.Session, error) {
		return fakeHarness, session, nil
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	startReq := httptest.NewRequest(http.MethodPost, "/api/start", bytes.NewReader([]byte(`{"session_id":"`+session.ID+`","message":"run gated local runner smoke"}`)))
	startRR := httptest.NewRecorder()
	srv.handleStart(startRR, startReq)
	if startRR.Code != http.StatusOK {
		t.Fatalf("start status: %d body=%s", startRR.Code, startRR.Body.String())
	}
	var started struct {
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(startRR.Body).Decode(&started); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 3*time.Second)
	if !done {
		t.Fatalf("local runner smoke did not finish: %#v", events)
	}
	if !hasTaskRunRunnerEvent(events, "started") || !hasTaskRunRunnerEvent(events, "completed") {
		t.Fatalf("local runner smoke missing runner task_run events: %#v", events)
	}
	report := finalReportData(events)
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if runnerPlan["execution_mode"] != webRunnerPlanModeLocalRunner {
		t.Fatalf("local runner smoke runner plan mismatch: %#v", runnerPlan)
	}
	reportEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunReport,
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("list run reports: %v", err)
	}
	if stored := finalReportDataFromSessionEvents(reportEvents); stored["status"] != "done" {
		t.Fatalf("persisted final report mismatch: %#v", stored)
	}
	artifactEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{
		ThreadID: started.RunID,
		Type:     types.SessionEventRunArtifact,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("list run artifacts: %v", err)
	}
	if len(artifactEvents) == 0 {
		t.Fatal("local runner smoke should persist run artifacts")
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

	session, err := database.CreateSession(nil, "clear db", "")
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

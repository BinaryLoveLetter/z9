package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleTriggerStartDryRunBuildsTaskCandidate(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	event := &types.TriggerEvent{
		Source:         "github",
		EventType:      "issues.opened",
		DedupeKey:      "issue-9",
		PayloadSummary: map[string]any{"title": "build failed"},
	}
	if err := database.SaveTriggerEvent(event); err != nil {
		t.Fatalf("SaveTriggerEvent failed: %v", err)
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/start", strings.NewReader(`{"event_id":"`+event.ID+`"}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK          bool `json:"ok"`
		DryRun      bool `json:"dry_run"`
		Confirm     bool `json:"confirm"`
		RemoteWrite bool `json:"remote_write"`
		Task        struct {
			ID     string `json:"id"`
			Prompt string `json:"prompt"`
		} `json:"task"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.DryRun || got.Confirm || got.RemoteWrite {
		t.Fatalf("unexpected dry-run response: %#v", got)
	}
	for _, want := range []string{"github", "issues.opened", "build failed", "不要推送", "外部 payload"} {
		if !strings.Contains(got.Task.Prompt, want) {
			t.Fatalf("prompt missing %q: %s", want, got.Task.Prompt)
		}
	}
	unchanged, err := database.GetTriggerEvent(event.ID)
	if err != nil {
		t.Fatalf("GetTriggerEvent failed: %v", err)
	}
	if unchanged.Status != types.TriggerEventReceived {
		t.Fatalf("dry-run should not convert event, got status %s", unchanged.Status)
	}
}

func TestHandleTriggerStartConfirmFalseDoesNotRunHarness(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	event := &types.TriggerEvent{Source: "webhook", EventType: "ping"}
	if err := database.SaveTriggerEvent(event); err != nil {
		t.Fatalf("SaveTriggerEvent failed: %v", err)
	}
	called := make(chan struct{}, 1)
	srv := &webServer{
		app: &App{DB: database},
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
			called <- struct{}{}
			return nil, nil, fmt.Errorf("should not run")
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/start", strings.NewReader(`{"event_id":"`+event.ID+`","confirm":false}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	select {
	case <-called:
		t.Fatal("confirm=false should not run harness")
	default:
	}
}

func TestHandleTriggerStartDryRunSupportsRetryableFailedEvent(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	event := &types.TriggerEvent{
		Source:         "github",
		EventType:      "issues.opened",
		DedupeKey:      "issue-10",
		PayloadSummary: map[string]any{"title": "retry failed trigger"},
		Status:         types.TriggerEventFailed,
		StatusReason:   "previous dry-run failed",
	}
	if err := database.SaveTriggerEvent(event); err != nil {
		t.Fatalf("SaveTriggerEvent failed: %v", err)
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/start", strings.NewReader(`{"event_id":"`+event.ID+`","confirm":false}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK                   bool                     `json:"ok"`
		DryRun               bool                     `json:"dry_run"`
		Retry                bool                     `json:"retry"`
		OriginalStatus       types.TriggerEventStatus `json:"original_status"`
		OriginalStatusReason string                   `json:"original_status_reason"`
		Task                 struct {
			ID        string `json:"id"`
			DedupeKey string `json:"dedupe_key"`
			Prompt    string `json:"prompt"`
		} `json:"task"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.DryRun || !got.Retry || got.OriginalStatus != types.TriggerEventFailed || got.OriginalStatusReason != "previous dry-run failed" {
		t.Fatalf("unexpected retry dry-run response: %#v", got)
	}
	if got.Task.ID != event.ID || got.Task.DedupeKey != "issue-10" || !strings.Contains(got.Task.Prompt, "retry failed trigger") {
		t.Fatalf("task candidate missing original event context: %#v", got.Task)
	}
	unchanged, err := database.GetTriggerEvent(event.ID)
	if err != nil {
		t.Fatalf("GetTriggerEvent failed: %v", err)
	}
	if unchanged.Status != types.TriggerEventFailed || unchanged.StatusReason != "previous dry-run failed" {
		t.Fatalf("retry dry-run should not mutate event: %#v", unchanged)
	}
}

func TestHandleTriggerStartConfirmDelegatesToStartFlow(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "trigger start", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	event := &types.TriggerEvent{
		Source:         "webhook",
		EventType:      "deploy.requested",
		PayloadSummary: map[string]any{"title": "check deployment"},
	}
	if err := database.SaveTriggerEvent(event); err != nil {
		t.Fatalf("SaveTriggerEvent failed: %v", err)
	}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	called := make(chan struct{}, 1)
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	srv := &webServer{
		app: &App{
			DB:     database,
			Config: &config.Config{WorkingDir: t.TempDir(), MaxTurns: 3},
		},
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
			called <- struct{}{}
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/start", strings.NewReader(`{"event_id":"`+event.ID+`","session_id":"`+session.ID+`","confirm":true}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("expected trigger start to create the normal web harness")
	}
	var got struct {
		OK          bool   `json:"ok"`
		DryRun      bool   `json:"dry_run"`
		RequestID   string `json:"request_id"`
		RunID       string `json:"run_id"`
		SessionID   string `json:"session_id"`
		RemoteWrite bool   `json:"remote_write"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.DryRun || got.RequestID == "" || got.RunID == "" || got.SessionID != session.ID || got.RemoteWrite {
		t.Fatalf("unexpected start response: %#v", got)
	}
	converted := waitForTriggerEventStatus(t, database, event.ID, types.TriggerEventConverted)
	if converted.Status != types.TriggerEventConverted || converted.StatusReason != "started local task" {
		t.Fatalf("confirmed trigger should be converted, got %#v", converted)
	}
}

func TestHandleTriggerStartConfirmRetryRecordsMetadata(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "trigger retry start", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	event := &types.TriggerEvent{
		Source:         "github",
		EventType:      "issues.opened",
		DedupeKey:      "issue-11",
		PayloadSummary: map[string]any{"title": "retry confirm"},
		Status:         types.TriggerEventFailed,
		StatusReason:   "dry-run failed",
	}
	if err := database.SaveTriggerEvent(event); err != nil {
		t.Fatalf("SaveTriggerEvent failed: %v", err)
	}
	fakeHarness := newFakeWebHarness()
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	runner := fakeValidationRunner{ids: make(chan []string, 1)}
	srv := &webServer{
		app: &App{
			DB:     database,
			Config: &config.Config{WorkingDir: t.TempDir(), MaxTurns: 3},
		},
		newHarness: func(sessionID *string, maxTurns int, _ string) (webHarnessRunner, *types.Session, error) {
			return fakeHarness, session, nil
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/start", strings.NewReader(`{"event_id":"`+event.ID+`","session_id":"`+session.ID+`","confirm":true}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerStart(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK        bool   `json:"ok"`
		DryRun    bool   `json:"dry_run"`
		RequestID string `json:"request_id"`
		RunID     string `json:"run_id"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.DryRun || got.RequestID == "" || got.RunID == "" {
		t.Fatalf("unexpected start response: %#v", got)
	}
	converted := waitForTriggerEventStatus(t, database, event.ID, types.TriggerEventConverted)
	if converted.Status != types.TriggerEventConverted || converted.StatusReason != "retry started local task" {
		t.Fatalf("retry trigger should be converted with retry reason, got %#v", converted)
	}
	allEvents, done := pollRunEventsForTest(t, srv, got.RequestID, 2*time.Second)
	if !done {
		t.Fatalf("request should finish, events=%#v", eventNames(allEvents))
	}
	report := finalReportData(allEvents)
	triggerEvent, _ := report["trigger_event"].(map[string]any)
	if triggerEvent["id"] != event.ID ||
		triggerEvent["retry"] != true ||
		triggerEvent["original_status"] != string(types.TriggerEventFailed) ||
		triggerEvent["original_status_reason"] != "dry-run failed" ||
		triggerEvent["dedupe_key"] != "issue-11" {
		t.Fatalf("final report trigger retry metadata missing: %#v", report)
	}
}

func waitForTriggerEventStatus(t *testing.T, database *db.DB, id string, status types.TriggerEventStatus) *types.TriggerEvent {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	var last *types.TriggerEvent
	for time.Now().Before(deadline) {
		event, err := database.GetTriggerEvent(id)
		if err != nil {
			t.Fatalf("GetTriggerEvent failed: %v", err)
		}
		last = event
		if event.Status == status {
			return event
		}
		time.Sleep(25 * time.Millisecond)
	}
	return last
}

func TestHandleTriggerStartRejectsMissingEvent(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/start", strings.NewReader(`{"event_id":"missing"}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerStart(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected not found, got %d body=%s", rr.Code, rr.Body.String())
	}
}

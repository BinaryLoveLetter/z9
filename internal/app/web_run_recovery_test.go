package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestAnalyzeWebRunRecoveryRequiresConfirmForInterruptedRun(t *testing.T) {
	events := []types.SessionEvent{
		{
			SessionID: "session-1",
			ThreadID:  "run-active",
			Type:      types.SessionEventTaskRun,
			Data:      map[string]any{"run_id": "run-active", "status": "executing", "message": "正在验证"},
		},
		{
			SessionID: "session-1",
			ThreadID:  "run-done",
			Type:      types.SessionEventTaskRun,
			Data:      map[string]any{"run_id": "run-done", "status": "done"},
		},
		{
			SessionID: "session-1",
			ThreadID:  "run-done",
			Type:      types.SessionEventRunReport,
			Data:      map[string]any{"run_id": "run-done", "status": "done"},
		},
	}

	decision := analyzeWebRunRecovery(webRunRecoveryRequest{SessionID: "session-1", Events: events})
	if !decision.CanResume || !decision.ConfirmRequired {
		t.Fatalf("expected confirmable recovery decision, got %#v", decision)
	}
	if decision.RunID != "run-active" || decision.LastStatus != "executing" {
		t.Fatalf("unexpected active run decision: %#v", decision)
	}
	if decision.ResumeEndpoint != webRunResumeEndpoint {
		t.Fatalf("resume endpoint not surfaced: %#v", decision)
	}

	done := analyzeWebRunRecovery(webRunRecoveryRequest{SessionID: "session-1", RunID: "run-done", Events: events})
	if done.CanResume || !strings.Contains(done.Reason, "最终报告") {
		t.Fatalf("done run should not be directly resumable: %#v", done)
	}
}

func TestHandleSessionResumeRequiresConfirm(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "恢复确认", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{app: &App{DB: database, Config: &config.Config{}}, cfg: &config.Config{}}

	req := httptest.NewRequest(http.MethodPost, "/api/session/resume", strings.NewReader(`{"session_id":"`+session.ID+`","run_id":"run-active"}`))
	rr := httptest.NewRecorder()
	srv.handleSessionResume(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected conflict without confirm, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleSessionResumeStartsContinuationRun(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "恢复执行", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-recover",
		Type:      types.SessionEventTaskRun,
		Data:      map[string]any{"run_id": "run-recover", "status": "executing", "summary": "正在继续收尾"},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	fakeHarness := newFakeWebHarness()
	fakeHarness.done = make(chan struct{}, 1)
	fakeHarness.database = database
	fakeHarness.sessionID = session.ID
	srv := &webServer{
		app: &App{DB: database, Config: &config.Config{MaxTurns: 3}},
		cfg: &config.Config{MaxTurns: 3},
		newHarness: func(sessionID *string, _ int, _ string) (webHarnessRunner, *types.Session, error) {
			if sessionID == nil || *sessionID != session.ID {
				t.Fatalf("unexpected session id: %v", sessionID)
			}
			return fakeHarness, session, nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/session/resume", strings.NewReader(`{"session_id":"`+session.ID+`","run_id":"run-recover","confirm":true}`))
	rr := httptest.NewRecorder()
	srv.handleSessionResume(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK               bool   `json:"ok"`
		RequestID        string `json:"request_id"`
		RunID            string `json:"run_id"`
		SessionID        string `json:"session_id"`
		ResumedFromRunID string `json:"resumed_from_run_id"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.RequestID == "" || got.RunID == "" || got.SessionID != session.ID || got.ResumedFromRunID != "run-recover" {
		t.Fatalf("unexpected resume response: %#v", got)
	}
	val, ok := srv.requests.Load(got.RequestID)
	if !ok {
		t.Fatalf("request not registered: %#v", got)
	}
	pr, ok := val.(*pollRequest)
	if !ok || pr.metadata["origin"] != "run_recovery" || pr.metadata["resume_of_run_id"] != "run-recover" {
		t.Fatalf("resume metadata missing: %#v", pr)
	}
	select {
	case <-fakeHarness.done:
	case <-time.After(2 * time.Second):
		t.Fatal("resume harness did not finish")
	}
}

func TestHandleSessionResumeRejectsTerminalGoal(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "恢复终态 Goal", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	manager := goal.NewManager()
	g := manager.Create("terminal goal", 1000, 0)
	g.Complete()
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-goal",
		Type:      types.SessionEventTaskRun,
		Data: map[string]any{
			"run_id":  "run-goal",
			"status":  "executing",
			"goal_id": g.ID,
		},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, Config: &config.Config{}, GoalManager: manager},
		cfg: &config.Config{},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/session/resume", strings.NewReader(`{"session_id":"`+session.ID+`","run_id":"run-goal","confirm":true}`))
	rr := httptest.NewRecorder()
	srv.handleSessionResume(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected terminal goal conflict, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "Goal") {
		t.Fatalf("response should explain goal constraint: %s", rr.Body.String())
	}
}

func TestInterruptedRecoveryRunsAppliesTerminalGoalConstraint(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "状态摘要终态 Goal", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	manager := goal.NewManager()
	g := manager.Create("terminal summary goal", 1000, 0)
	g.Complete()
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-goal",
		Type:      types.SessionEventTaskRun,
		Data: map[string]any{
			"run_id":  "run-goal",
			"status":  "executing",
			"goal_id": g.ID,
		},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, Config: &config.Config{}, GoalManager: manager},
		cfg: &config.Config{},
	}

	if got := srv.interruptedRecoveryRuns(); len(got) != 0 {
		t.Fatalf("terminal goal run should not be surfaced as resumable: %#v", got)
	}
}

func TestAnalyzeWebRunRecoveryComparesWorkspaceFingerprint(t *testing.T) {
	startWorkspace := map[string]any{
		"status":      "known",
		"fingerprint": "sha256:start",
		"algorithm":   "git-status-v1",
		"branch":      "main",
		"dirty_files": 2,
	}
	events := []types.SessionEvent{{
		SessionID: "session-1",
		ThreadID:  "run-active",
		Type:      types.SessionEventTaskRun,
		Data: map[string]any{
			"run_id":                "run-active",
			"status":                "executing",
			"workspace_fingerprint": startWorkspace,
		},
	}}

	same := analyzeWebRunRecovery(webRunRecoveryRequest{
		SessionID: "session-1",
		Events:    events,
		Workspace: webRunRecoveryWorkspaceState{FingerprintKnown: true, Fingerprint: "sha256:start", Branch: "main", DirtyFiles: 2},
	})
	if same.Workspace.Status != "same" || same.Workspace.CurrentFingerprint != "sha256:start" {
		t.Fatalf("expected same workspace, got %#v", same.Workspace)
	}

	changed := analyzeWebRunRecovery(webRunRecoveryRequest{
		SessionID: "session-1",
		Events:    events,
		Workspace: webRunRecoveryWorkspaceState{FingerprintKnown: true, Fingerprint: "sha256:changed", Branch: "feature", DirtyFiles: 3},
	})
	if changed.Workspace.Status != "changed" || changed.Workspace.CurrentBranch != "feature" {
		t.Fatalf("expected changed workspace, got %#v", changed.Workspace)
	}
}

func TestHandleSessionRecoveryReturnsReadOnlyDecision(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "恢复接口", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-recover",
		Type:      types.SessionEventTaskRun,
		Data:      map[string]any{"run_id": "run-recover", "status": "validating", "summary": "正在收尾"},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, Config: &config.Config{}},
		cfg: &config.Config{},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/session/recovery?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleSessionRecovery(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK       bool                   `json:"ok"`
		Recovery webRunRecoveryDecision `json:"recovery"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.Recovery.CanResume || got.Recovery.RunID != "run-recover" {
		t.Fatalf("unexpected recovery payload: %#v", got)
	}
	if got.Recovery.Workspace.FingerprintKnown {
		t.Fatalf("fingerprint should be unknown in first recovery phase: %#v", got.Recovery.Workspace)
	}
}

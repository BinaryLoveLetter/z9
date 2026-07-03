package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleSessionSnapshotExportsReadOnlyState(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "snapshot token=demo-value", "demo-model")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: session.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "secret body should not be exported"}},
	}); err != nil {
		t.Fatalf("save message: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "main",
		Type:      types.SessionEventTaskRun,
		Data: map[string]any{
			"run_id": "run-1",
			"status": "running",
			"token":  "demo-value",
		},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}

	engine := permission.NewEngine(types.ModeDefault)
	engine.RecordAuditDecision("bash", "echo token=demo-value", types.ToolContext{
		SessionID: session.ID,
		CallID:    "call-1",
	}, types.PermissionDecision{
		Behavior: "deny",
		Reason:   "token=demo-value should redact",
		Rule:     "demo-rule",
	})

	srv := &webServer{app: &App{
		DB:               database,
		PermissionEngine: engine,
		CommandServices: &commands.ServiceContext{
			GoalList: func() []commands.GoalInfo {
				return []commands.GoalInfo{{
					ID:            "goal-1",
					SessionID:     session.ID,
					Description:   "finish token=demo-value task",
					Status:        "active",
					TokenProgress: 0.25,
					TokenCount:    25,
					TokenBudget:   100,
					HasCheckpoint: true,
					LastActiveAt:  time.Unix(1234, 0),
					Steps: []commands.GoalStepInfo{
						{ID: "step-1", Title: "inspect", Status: "complete"},
						{ID: "step-2", Title: "validate", Status: "running"},
					},
				}}
			},
		},
	}}

	req := httptest.NewRequest(http.MethodGet, "/api/session/snapshot?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleSessionSnapshot(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if strings.Contains(body, "demo-value") || strings.Contains(body, "secret body should not be exported") {
		t.Fatalf("snapshot leaked raw sensitive or message content: %s", body)
	}

	var got struct {
		SchemaVersion int `json:"schema_version"`
		Session       struct {
			ID           string `json:"id"`
			Title        string `json:"title"`
			MessageCount int32  `json:"message_count"`
		} `json:"session"`
		Runtime struct {
			MessageCount  int `json:"message_count"`
			ToolCallCount int `json:"tool_call_count"`
		} `json:"runtime"`
		LatestEvent struct {
			Type         string   `json:"type"`
			Position     int64    `json:"position"`
			DataKeys     []string `json:"data_keys"`
			StoresData   bool     `json:"stores_data"`
			DataKeyCount int      `json:"data_key_count"`
		} `json:"latest_event"`
		PermissionAudit struct {
			RecentCount  int              `json:"recent_count"`
			LastSequence int64            `json:"last_sequence"`
			Recent       []map[string]any `json:"recent"`
		} `json:"permission_audit"`
		Goals []struct {
			ID            string `json:"id"`
			Description   string `json:"description"`
			StepCount     int    `json:"step_count"`
			HasCheckpoint bool   `json:"has_checkpoint"`
		} `json:"goals"`
		SensitivePolicy struct {
			StoresFileContent bool `json:"stores_file_content"`
			StoresEventData   bool `json:"stores_event_data"`
			StoresAuditInput  bool `json:"stores_audit_input"`
			ReadOnly          bool `json:"read_only"`
		} `json:"sensitive_policy"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if got.SchemaVersion != 1 || got.Session.ID != session.ID {
		t.Fatalf("unexpected snapshot identity: %#v", got)
	}
	if got.Session.Title != "snapshot token=<redacted>" {
		t.Fatalf("session title should be redacted, got %q", got.Session.Title)
	}
	if got.Session.MessageCount != 1 || got.Runtime.MessageCount != 1 {
		t.Fatalf("message counts missing: %#v", got)
	}
	if got.LatestEvent.Type != string(types.SessionEventTaskRun) || got.LatestEvent.Position != 1 {
		t.Fatalf("latest event missing: %#v", got.LatestEvent)
	}
	if got.LatestEvent.StoresData || got.LatestEvent.DataKeyCount != 3 {
		t.Fatalf("latest event should only keep keys: %#v", got.LatestEvent)
	}
	if got.PermissionAudit.RecentCount != 1 || got.PermissionAudit.LastSequence != 1 {
		t.Fatalf("permission audit summary missing: %#v", got.PermissionAudit)
	}
	if _, ok := got.PermissionAudit.Recent[0]["input"]; ok {
		t.Fatalf("permission audit snapshot must not include input: %#v", got.PermissionAudit.Recent[0])
	}
	if len(got.Goals) != 1 || got.Goals[0].ID != "goal-1" || got.Goals[0].StepCount != 2 || !got.Goals[0].HasCheckpoint {
		t.Fatalf("goal snapshot missing: %#v", got.Goals)
	}
	if got.Goals[0].Description != "finish token=<redacted> task" {
		t.Fatalf("goal description should be redacted, got %q", got.Goals[0].Description)
	}
	if got.SensitivePolicy.StoresFileContent || got.SensitivePolicy.StoresEventData || got.SensitivePolicy.StoresAuditInput || !got.SensitivePolicy.ReadOnly {
		t.Fatalf("unexpected sensitive policy: %#v", got.SensitivePolicy)
	}
}

func TestHandleSessionSnapshotUsesLatestRecoverySessionWhenSessionIDMissing(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "latest", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/session/snapshot", nil)
	rr := httptest.NewRecorder()

	srv.handleSessionSnapshot(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Session struct {
			ID string `json:"id"`
		} `json:"session"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if got.Session.ID != session.ID {
		t.Fatalf("expected latest session %q, got %q", session.ID, got.Session.ID)
	}
}

func TestHandleSessionSnapshotRejectsUnsupportedInputs(t *testing.T) {
	srv := &webServer{}
	tests := []struct {
		name   string
		method string
		target string
		want   int
	}{
		{name: "post", method: http.MethodPost, target: "/api/session/snapshot", want: http.StatusMethodNotAllowed},
		{name: "invalid session id", method: http.MethodGet, target: "/api/session/snapshot?session_id=../secret", want: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)
			rr := httptest.NewRecorder()
			srv.handleSessionSnapshot(rr, req)
			if rr.Code != tt.want {
				t.Fatalf("status = %d, want %d body=%s", rr.Code, tt.want, rr.Body.String())
			}
		})
	}
}

package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleACPCapabilitiesExportsReadOnlyDraft(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "acp token=demo-value", "demo-model")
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

	srv := &webServer{
		app: &App{
			DB:               database,
			PermissionEngine: engine,
			CommandServices: &commands.ServiceContext{
				WorkingDir:      t.TempDir(),
				DefaultModel:    types.ModelID("demo-model"),
				DefaultProvider: types.ProviderOpenAI,
				PermissionMode:  types.ModeDefault,
				SandboxLevel:    "disabled",
				GoalList: func() []commands.GoalInfo {
					return []commands.GoalInfo{{ID: "goal-1", SessionID: session.ID, Status: "active"}}
				},
				MCPSummary: func() commands.MCPSummary {
					return commands.MCPSummary{Configured: 2}
				},
				LSPSummary: func() commands.LSPSummary {
					return commands.LSPSummary{ActiveServers: 1}
				},
				SandboxSummary: func() commands.SandboxSummary {
					return commands.SandboxSummary{Driver: "local"}
				},
			},
		},
		cfg: &config.Config{},
	}
	mux := http.NewServeMux()
	srv.registerRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/acp/capabilities?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	for _, forbidden := range []string{"demo-value", "secret body should not be exported", "should redact"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("ACP capability draft leaked %q: %s", forbidden, body)
		}
	}

	var got struct {
		SchemaVersion int    `json:"schema_version"`
		Status        string `json:"status"`
		ACP           struct {
			ProtocolVersion   int  `json:"protocolVersion"`
			CompliantAgent    bool `json:"compliantAgent"`
			AgentCapabilities struct {
				Meta map[string]struct {
					Mode                    string `json:"mode"`
					CapabilitiesEndpoint    string `json:"capabilitiesEndpoint"`
					StatusEndpoint          string `json:"statusEndpoint"`
					SessionSnapshotEndpoint string `json:"sessionSnapshotEndpoint"`
					RemoteWrite             bool   `json:"remoteWrite"`
					DestructiveRestore      bool   `json:"destructiveRestore"`
				} `json:"_meta"`
			} `json:"agentCapabilities"`
			BaselineMethods map[string]bool `json:"baselineMethods"`
			OptionalMethods map[string]bool `json:"optionalMethods"`
			StatusMapping   struct {
				Available               bool   `json:"available"`
				Provider                string `json:"provider"`
				Model                   string `json:"model"`
				WorkingDirAvailable     bool   `json:"working_dir_available"`
				MCPConfigured           int    `json:"mcp_configured"`
				LSPActiveServers        int    `json:"lsp_active_servers"`
				SandboxDriver           string `json:"sandbox_driver"`
				AgentReviewPendingCount int    `json:"agent_review_pending_count"`
			} `json:"statusMapping"`
			SnapshotMapping struct {
				Available            bool   `json:"available"`
				FailureCategory      string `json:"failure_category"`
				SessionID            string `json:"session_id"`
				MessageCount         int    `json:"message_count"`
				LatestEventType      string `json:"latest_event_type"`
				LatestEventKeyCount  int    `json:"latest_event_key_count"`
				PermissionAuditCount int    `json:"permission_audit_count"`
				GoalsCount           int    `json:"goals_count"`
				ReadOnly             bool   `json:"read_only"`
				StoresEventData      bool   `json:"stores_event_data"`
				StoresAuditInput     bool   `json:"stores_audit_input"`
				RevertAvailable      bool   `json:"revert_available"`
			} `json:"snapshotMapping"`
		} `json:"acp"`
		SensitivePolicy struct {
			StoresFullStatus   bool `json:"stores_full_status"`
			StoresFullSnapshot bool `json:"stores_full_snapshot"`
			StoresDiffContent  bool `json:"stores_diff_content"`
			StoresFileContent  bool `json:"stores_file_content"`
			StoresAuditInput   bool `json:"stores_audit_input"`
			ReadOnly           bool `json:"read_only"`
		} `json:"sensitive_policy"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode draft: %v", err)
	}
	if got.SchemaVersion != 1 || got.Status != "pass" || got.ACP.ProtocolVersion != 1 || got.ACP.CompliantAgent {
		t.Fatalf("unexpected draft identity: %#v", got)
	}
	meta, ok := got.ACP.AgentCapabilities.Meta["alaric.local"]
	if !ok {
		t.Fatalf("missing alaric.local metadata: %#v", got.ACP.AgentCapabilities.Meta)
	}
	if meta.Mode != "read_only_draft" || meta.CapabilitiesEndpoint != "/api/acp/capabilities" || meta.StatusEndpoint != "/api/status" || meta.SessionSnapshotEndpoint != "/api/session/snapshot" {
		t.Fatalf("unexpected metadata: %#v", meta)
	}
	if meta.RemoteWrite || meta.DestructiveRestore {
		t.Fatalf("metadata must not expose write or destructive restore: %#v", meta)
	}
	for _, method := range []string{"session/new", "session/prompt", "session/cancel", "session/update"} {
		if got.ACP.BaselineMethods[method] {
			t.Fatalf("baseline method %s must remain false: %#v", method, got.ACP.BaselineMethods)
		}
	}
	for _, method := range []string{"session/list", "session/load", "session/delete", "terminal/*", "fs/write"} {
		if got.ACP.OptionalMethods[method] {
			t.Fatalf("optional method %s must remain false: %#v", method, got.ACP.OptionalMethods)
		}
	}
	if !got.ACP.StatusMapping.Available || got.ACP.StatusMapping.Provider != string(types.ProviderOpenAI) || got.ACP.StatusMapping.Model != "demo-model" {
		t.Fatalf("status mapping missing safe runtime identity: %#v", got.ACP.StatusMapping)
	}
	if !got.ACP.StatusMapping.WorkingDirAvailable || got.ACP.StatusMapping.MCPConfigured != 2 || got.ACP.StatusMapping.LSPActiveServers != 1 || got.ACP.StatusMapping.SandboxDriver != "local" {
		t.Fatalf("status mapping missing safe counts: %#v", got.ACP.StatusMapping)
	}
	if !got.ACP.SnapshotMapping.Available || got.ACP.SnapshotMapping.FailureCategory != "none" || got.ACP.SnapshotMapping.SessionID != session.ID {
		t.Fatalf("snapshot mapping missing session summary: %#v", got.ACP.SnapshotMapping)
	}
	if got.ACP.SnapshotMapping.MessageCount != 1 || got.ACP.SnapshotMapping.LatestEventType != string(types.SessionEventTaskRun) || got.ACP.SnapshotMapping.LatestEventKeyCount != 2 {
		t.Fatalf("snapshot mapping missing counts: %#v", got.ACP.SnapshotMapping)
	}
	if got.ACP.SnapshotMapping.PermissionAuditCount != 1 || got.ACP.SnapshotMapping.GoalsCount != 1 {
		t.Fatalf("snapshot mapping missing audit or goal count: %#v", got.ACP.SnapshotMapping)
	}
	if !got.ACP.SnapshotMapping.ReadOnly || got.ACP.SnapshotMapping.StoresEventData || got.ACP.SnapshotMapping.StoresAuditInput || got.ACP.SnapshotMapping.RevertAvailable {
		t.Fatalf("snapshot mapping must remain read-only: %#v", got.ACP.SnapshotMapping)
	}
	if got.SensitivePolicy.StoresFullStatus || got.SensitivePolicy.StoresFullSnapshot || got.SensitivePolicy.StoresDiffContent || got.SensitivePolicy.StoresFileContent || got.SensitivePolicy.StoresAuditInput || !got.SensitivePolicy.ReadOnly {
		t.Fatalf("unexpected sensitive policy: %#v", got.SensitivePolicy)
	}
}

func TestHandleACPCapabilitiesDoesNotRequireSnapshotDatabase(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/acp/capabilities", nil)
	rr := httptest.NewRecorder()

	srv.handleACPCapabilities(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		ACP struct {
			CompliantAgent  bool `json:"compliantAgent"`
			SnapshotMapping struct {
				Available       bool   `json:"available"`
				FailureCategory string `json:"failure_category"`
				ReadOnly        bool   `json:"read_only"`
				RevertAvailable bool   `json:"revert_available"`
			} `json:"snapshotMapping"`
		} `json:"acp"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode draft: %v", err)
	}
	if got.ACP.CompliantAgent || got.ACP.SnapshotMapping.Available || got.ACP.SnapshotMapping.FailureCategory != "db_unavailable" {
		t.Fatalf("unexpected unavailable snapshot mapping: %#v", got.ACP.SnapshotMapping)
	}
	if !got.ACP.SnapshotMapping.ReadOnly || got.ACP.SnapshotMapping.RevertAvailable {
		t.Fatalf("unavailable snapshot must still preserve read-only boundary: %#v", got.ACP.SnapshotMapping)
	}
}

func TestHandleACPCapabilitiesRejectsUnsupportedInputs(t *testing.T) {
	srv := &webServer{}
	tests := []struct {
		name   string
		method string
		target string
		want   int
	}{
		{name: "post", method: http.MethodPost, target: "/api/acp/capabilities", want: http.StatusMethodNotAllowed},
		{name: "invalid session id", method: http.MethodGet, target: "/api/acp/capabilities?session_id=../secret", want: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)
			rr := httptest.NewRecorder()
			srv.handleACPCapabilities(rr, req)
			if rr.Code != tt.want {
				t.Fatalf("status = %d, want %d body=%s", rr.Code, tt.want, rr.Body.String())
			}
		})
	}
}

package app

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
)

type webACPCapabilitiesResponse struct {
	SchemaVersion   int                          `json:"schema_version"`
	GeneratedAt     int64                        `json:"generated_at"`
	Status          string                       `json:"status"`
	FailureCategory string                       `json:"failure_category"`
	ACP             webACPDraft                  `json:"acp"`
	SensitivePolicy webACPCapabilitiesSafePolicy `json:"sensitive_policy"`
}

type webACPDraft struct {
	ProtocolVersion   int                     `json:"protocolVersion"`
	CompliantAgent    bool                    `json:"compliantAgent"`
	ComplianceReason  string                  `json:"complianceReason"`
	AgentCapabilities webACPAgentCapabilities `json:"agentCapabilities"`
	AgentInfo         webACPAgentInfo         `json:"agentInfo"`
	AuthMethods       []string                `json:"authMethods"`
	BaselineMethods   map[string]bool         `json:"baselineMethods"`
	OptionalMethods   map[string]bool         `json:"optionalMethods"`
	StatusMapping     webACPStatusMapping     `json:"statusMapping"`
	SnapshotMapping   webACPSnapshotMapping   `json:"snapshotMapping"`
}

type webACPAgentCapabilities struct {
	Meta map[string]webACPLocalMeta `json:"_meta"`
}

type webACPLocalMeta struct {
	Mode                    string `json:"mode"`
	CapabilitiesEndpoint    string `json:"capabilitiesEndpoint"`
	StatusEndpoint          string `json:"statusEndpoint"`
	SessionSnapshotEndpoint string `json:"sessionSnapshotEndpoint"`
	RevertPlanAvailable     bool   `json:"revertPlanAvailable"`
	StoresDiffContent       bool   `json:"storesDiffContent"`
	StoresFileContent       bool   `json:"storesFileContent"`
	StoresAuditInput        bool   `json:"storesAuditInput"`
	RemoteWrite             bool   `json:"remoteWrite"`
	DestructiveRestore      bool   `json:"destructiveRestore"`
}

type webACPAgentInfo struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Version string `json:"version"`
}

type webACPStatusMapping struct {
	Available               bool   `json:"available"`
	Provider                string `json:"provider"`
	Model                   string `json:"model"`
	WorkingDirAvailable     bool   `json:"working_dir_available"`
	PermissionMode          string `json:"permission_mode"`
	SandboxLevel            string `json:"sandbox_level"`
	CommandsCount           int    `json:"commands_count"`
	GoalsCount              int    `json:"goals_count"`
	MCPConfigured           int    `json:"mcp_configured"`
	LSPActiveServers        int    `json:"lsp_active_servers"`
	SandboxDriver           string `json:"sandbox_driver"`
	DesktopAvailable        bool   `json:"desktop_available"`
	VisionAvailable         bool   `json:"vision_available"`
	LatestRecoverySessionID string `json:"latest_recovery_session_id,omitempty"`
	AgentReviewPendingCount int    `json:"agent_review_pending_count"`
}

type webACPSnapshotMapping struct {
	Available            bool   `json:"available"`
	FailureCategory      string `json:"failure_category,omitempty"`
	SessionID            string `json:"session_id,omitempty"`
	MessageCount         int    `json:"message_count"`
	TokensUsed           int64  `json:"tokens_used"`
	ToolCallCount        int    `json:"tool_call_count"`
	ErrorCount           int    `json:"error_count"`
	AgentThreads         int    `json:"agent_threads"`
	LatestEventType      string `json:"latest_event_type,omitempty"`
	LatestEventKeyCount  int    `json:"latest_event_key_count"`
	PermissionAuditCount int    `json:"permission_audit_count"`
	GoalsCount           int    `json:"goals_count"`
	ReadOnly             bool   `json:"read_only"`
	StoresEventData      bool   `json:"stores_event_data"`
	StoresAuditInput     bool   `json:"stores_audit_input"`
	RevertAvailable      bool   `json:"revert_available"`
}

type webACPCapabilitiesSafePolicy struct {
	StoresSecretValue  bool `json:"stores_secret_value"`
	StoresFullStatus   bool `json:"stores_full_status"`
	StoresFullSnapshot bool `json:"stores_full_snapshot"`
	StoresFullOutput   bool `json:"stores_full_output"`
	StoresDiffContent  bool `json:"stores_diff_content"`
	StoresFileContent  bool `json:"stores_file_content"`
	StoresAuditInput   bool `json:"stores_audit_input"`
	ReadOnly           bool `json:"read_only"`
}

func (s *webServer) handleACPCapabilities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID != "" && !validWebSessionID(sessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}

	webJSON(w, http.StatusOK, s.acpCapabilitiesResponse(sessionID))
}

func (s *webServer) acpCapabilitiesResponse(sessionID string) webACPCapabilitiesResponse {
	return webACPCapabilitiesResponse{
		SchemaVersion:   1,
		GeneratedAt:     time.Now().Unix(),
		Status:          "pass",
		FailureCategory: "none",
		ACP: webACPDraft{
			ProtocolVersion:  1,
			CompliantAgent:   false,
			ComplianceReason: "draft only; ACP baseline JSON-RPC methods are not implemented",
			AgentCapabilities: webACPAgentCapabilities{
				Meta: map[string]webACPLocalMeta{
					"alaric.local": {
						Mode:                    "read_only_draft",
						CapabilitiesEndpoint:    "/api/acp/capabilities",
						StatusEndpoint:          "/api/status",
						SessionSnapshotEndpoint: "/api/session/snapshot",
						RevertPlanAvailable:     false,
						StoresDiffContent:       false,
						StoresFileContent:       false,
						StoresAuditInput:        false,
						RemoteWrite:             false,
						DestructiveRestore:      false,
					},
				},
			},
			AgentInfo: webACPAgentInfo{
				Name:    "alaric",
				Title:   "Alaric Local Assistant",
				Version: "local",
			},
			AuthMethods: []string{},
			BaselineMethods: map[string]bool{
				"session/new":    false,
				"session/prompt": false,
				"session/cancel": false,
				"session/update": false,
			},
			OptionalMethods: map[string]bool{
				"session/list":   false,
				"session/load":   false,
				"session/delete": false,
				"terminal/*":     false,
				"fs/write":       false,
			},
			StatusMapping:   s.acpStatusMapping(),
			SnapshotMapping: s.acpSnapshotMapping(sessionID),
		},
		SensitivePolicy: webACPCapabilitiesSafePolicy{
			StoresSecretValue:  false,
			StoresFullStatus:   false,
			StoresFullSnapshot: false,
			StoresFullOutput:   false,
			StoresDiffContent:  false,
			StoresFileContent:  false,
			StoresAuditInput:   false,
			ReadOnly:           true,
		},
	}
}

func (s *webServer) acpStatusMapping() webACPStatusMapping {
	out := webACPStatusMapping{
		Available:      true,
		Provider:       "unknown",
		Model:          "unknown",
		PermissionMode: "default",
		SandboxLevel:   "unknown",
	}
	cfg := s.effectiveConfig()
	if cfg != nil {
		if strings.TrimSpace(string(cfg.DefaultProvider)) != "" {
			out.Provider = webRuntimeLogMessage(string(cfg.DefaultProvider))
		}
		if strings.TrimSpace(string(cfg.DefaultModel)) != "" {
			out.Model = webRuntimeLogMessage(string(cfg.DefaultModel))
		}
		if strings.TrimSpace(string(cfg.PermissionMode)) != "" {
			out.PermissionMode = webRuntimeLogMessage(string(cfg.PermissionMode))
		}
		if strings.TrimSpace(cfg.WorkingDir) != "" {
			out.WorkingDirAvailable = true
		}
		if cfg.SandboxEnabled {
			out.SandboxLevel = "enabled"
		} else {
			out.SandboxLevel = "disabled"
		}
	}

	var mcpSummary commands.MCPSummary
	var lspSummary commands.LSPSummary
	var sandboxSummary commands.SandboxSummary
	if s != nil && s.app != nil && s.app.CommandServices != nil {
		svc := s.app.CommandServices
		if strings.TrimSpace(svc.WorkingDir) != "" {
			out.WorkingDirAvailable = true
		}
		if strings.TrimSpace(string(svc.DefaultProvider)) != "" {
			out.Provider = webRuntimeLogMessage(string(svc.DefaultProvider))
		}
		if strings.TrimSpace(string(svc.DefaultModel)) != "" {
			out.Model = webRuntimeLogMessage(string(svc.DefaultModel))
		}
		if strings.TrimSpace(string(svc.PermissionMode)) != "" {
			out.PermissionMode = webRuntimeLogMessage(string(svc.PermissionMode))
		}
		if strings.TrimSpace(svc.SandboxLevel) != "" {
			out.SandboxLevel = webRuntimeLogMessage(svc.SandboxLevel)
		}
		if svc.MCPSummary != nil {
			mcpSummary = svc.MCPSummary()
		}
		if svc.LSPSummary != nil {
			lspSummary = svc.LSPSummary()
		}
		if svc.SandboxSummary != nil {
			sandboxSummary = svc.SandboxSummary()
		}
		if svc.GoalList != nil {
			out.GoalsCount = len(svc.GoalList())
		}
	}
	if s != nil && s.app != nil {
		if s.app.CommandRegistry != nil {
			out.CommandsCount = len(s.app.CommandRegistry.List())
		}
		if s.app.MCPManager != nil && mcpSummary.Configured == 0 && len(mcpSummary.Servers) == 0 {
			mcpSummary = mcpSummaryForCommands(s.app.MCPManager)
		}
		if s.app.LSPManager != nil && lspSummary.ActiveServers == 0 && len(lspSummary.OpenFiles) == 0 {
			lspSummary = lspSummaryForCommands(s.app.LSPManager)
		}
		if s.app.SandboxManager != nil && sandboxSummary.Driver == "" {
			sandboxSummary = sandboxSummaryForCommands(s.app.SandboxManager)
		}
		if out.GoalsCount == 0 {
			out.GoalsCount = len(s.goalsForStatus())
		}
	}
	out.MCPConfigured = mcpSummary.Configured
	out.LSPActiveServers = lspSummary.ActiveServers
	out.SandboxDriver = webRuntimeLogMessage(sandboxSummary.Driver)
	desktop := webDesktopCapabilities()
	out.DesktopAvailable = desktop.Available
	vision := webVisionCapabilities(cfg)
	out.VisionAvailable = vision.Enabled || vision.NativeVision || vision.SupportsImages
	if latest := s.latestRecoverySession(); latest != nil {
		out.LatestRecoverySessionID = webRuntimeLogMessage(latest.ID)
	}
	out.AgentReviewPendingCount = s.agentReviewSummary("").PendingCount
	return out
}

func (s *webServer) acpSnapshotMapping(sessionID string) webACPSnapshotMapping {
	out := webACPSnapshotMapping{
		Available:       false,
		FailureCategory: "session_unavailable",
		ReadOnly:        true,
		RevertAvailable: false,
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		out.FailureCategory = "db_unavailable"
		return out
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		latest := s.latestRecoverySession()
		if latest == nil || strings.TrimSpace(latest.ID) == "" {
			out.FailureCategory = "session_not_found"
			return out
		}
		sessionID = latest.ID
	}

	sess, err := s.app.DB.GetSession(sessionID)
	if err != nil || sess == nil {
		out.FailureCategory = "session_not_found"
		return out
	}
	out.Available = true
	out.FailureCategory = "none"
	out.SessionID = webRuntimeLogMessage(sess.ID)
	out.MessageCount = int(sess.MessageCount)
	out.TokensUsed = sess.PromptTokens + sess.CompletionTokens

	if stats := s.sessionRuntimeStats(sessionID); stats != nil {
		out.ToolCallCount = stats.ToolCallCount
		out.ErrorCount = stats.ErrorCount
		out.AgentThreads = stats.AgentThreads
	}
	if latestEvent, err := s.app.DB.LatestSessionEvent(sessionID); err == nil && latestEvent != nil {
		out.LatestEventType = webRuntimeLogMessage(string(latestEvent.Type))
		out.LatestEventKeyCount = len(sessionEventDataKeys(latestEvent.Data))
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		out.FailureCategory = "latest_event_unavailable"
	}
	audit := s.sessionSnapshotPermissionAudit(sessionID)
	out.PermissionAuditCount = audit.Count
	out.GoalsCount = len(s.sessionSnapshotGoals(sessionID))
	return out
}

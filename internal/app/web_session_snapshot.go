package app

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

type webSessionSnapshotResponse struct {
	SchemaVersion   int                               `json:"schema_version"`
	GeneratedAt     int64                             `json:"generated_at"`
	Status          string                            `json:"status"`
	FailureCategory string                            `json:"failure_category"`
	Session         webSessionSnapshotSession         `json:"session"`
	Runtime         *webSessionRuntimeStats           `json:"runtime,omitempty"`
	LatestEvent     *webSessionSnapshotEvent          `json:"latest_event,omitempty"`
	PermissionAudit webSessionSnapshotPermissionAudit `json:"permission_audit"`
	Goals           []webSessionSnapshotGoal          `json:"goals"`
	SensitivePolicy webSessionSnapshotSensitivePolicy `json:"sensitive_policy"`
}

type webSessionSnapshotSession struct {
	ID               string  `json:"id"`
	ParentSessionID  string  `json:"parent_session_id,omitempty"`
	Title            string  `json:"title"`
	ModelID          string  `json:"model_id,omitempty"`
	MessageCount     int32   `json:"message_count"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	Cost             float64 `json:"cost"`
	CreatedAt        int64   `json:"created_at"`
	UpdatedAt        int64   `json:"updated_at"`
}

type webSessionSnapshotEvent struct {
	ID           string   `json:"id"`
	ThreadID     string   `json:"thread_id,omitempty"`
	Type         string   `json:"type"`
	Position     int64    `json:"position"`
	CreatedAt    int64    `json:"created_at"`
	ProcessedAt  int64    `json:"processed_at,omitempty"`
	HasData      bool     `json:"has_data"`
	DataKeys     []string `json:"data_keys,omitempty"`
	DataKeyCount int      `json:"data_key_count"`
	StoresData   bool     `json:"stores_data"`
}

type webSessionSnapshotPermissionAudit struct {
	Enabled          bool                                 `json:"enabled"`
	Count            int                                  `json:"count"`
	RecentCount      int                                  `json:"recent_count"`
	LastSequence     int64                                `json:"last_sequence,omitempty"`
	ReplayChecked    int                                  `json:"replay_checked"`
	ReplayDriftCount int                                  `json:"replay_drift_count"`
	Recent           []webSessionSnapshotPermissionRecord `json:"recent"`
	BoundaryCoverage []webPermissionAuditBoundaryCoverage `json:"boundary_coverage"`
}

type webSessionSnapshotPermissionRecord struct {
	Sequence          int64  `json:"sequence"`
	CheckedAt         int64  `json:"checked_at"`
	Mode              string `json:"mode"`
	ToolName          string `json:"tool_name"`
	Behavior          string `json:"behavior"`
	Reason            string `json:"reason,omitempty"`
	Rule              string `json:"rule,omitempty"`
	AgentID           string `json:"agent_id,omitempty"`
	CallID            string `json:"call_id,omitempty"`
	InputWasTruncated bool   `json:"input_was_truncated,omitempty"`
}

type webSessionSnapshotGoal struct {
	ID               string                          `json:"id"`
	ParentID         string                          `json:"parent_id,omitempty"`
	SessionID        string                          `json:"session_id,omitempty"`
	Description      string                          `json:"description"`
	Status           string                          `json:"status"`
	TokenProgress    float64                         `json:"token_progress"`
	TokenCount       uint32                          `json:"token_count,omitempty"`
	TokenBudget      uint32                          `json:"token_budget,omitempty"`
	Checkpoint       uint32                          `json:"checkpoint_token,omitempty"`
	HasCheckpoint    bool                            `json:"has_checkpoint,omitempty"`
	LastActiveAt     int64                           `json:"last_active_at,omitempty"`
	StepCount        int                             `json:"step_count"`
	StepStatusCounts []webSessionSnapshotStatusCount `json:"step_status_counts,omitempty"`
}

type webSessionSnapshotStatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type webSessionSnapshotSensitivePolicy struct {
	StoresSecretValue bool `json:"stores_secret_value"`
	StoresFullOutput  bool `json:"stores_full_output"`
	StoresDiffContent bool `json:"stores_diff_content"`
	StoresFileContent bool `json:"stores_file_content"`
	StoresEventData   bool `json:"stores_event_data"`
	StoresAuditInput  bool `json:"stores_audit_input"`
	ReadOnly          bool `json:"read_only"`
}

func (s *webServer) handleSessionSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID != "" && !validWebSessionID(sessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSONError(w, http.StatusServiceUnavailable, "db not available")
		return
	}
	if sessionID == "" {
		latest := s.latestRecoverySession()
		if latest == nil || strings.TrimSpace(latest.ID) == "" {
			webJSONError(w, http.StatusNotFound, "session not found")
			return
		}
		sessionID = latest.ID
	}

	sess, err := s.app.DB.GetSession(sessionID)
	if err != nil {
		webJSONError(w, http.StatusNotFound, "session not found")
		return
	}

	latestEvent, err := s.app.DB.LatestSessionEvent(sessionID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		webHTTPError(w, err, http.StatusInternalServerError)
		return
	}

	out := webSessionSnapshotResponse{
		SchemaVersion:   1,
		GeneratedAt:     time.Now().Unix(),
		Status:          "pass",
		FailureCategory: "none",
		Session:         webSessionSnapshotSessionFrom(sess),
		Runtime:         s.sessionRuntimeStats(sessionID),
		PermissionAudit: s.sessionSnapshotPermissionAudit(sessionID),
		Goals:           s.sessionSnapshotGoals(sessionID),
		SensitivePolicy: webSessionSnapshotSensitivePolicy{
			StoresSecretValue: false,
			StoresFullOutput:  false,
			StoresDiffContent: false,
			StoresFileContent: false,
			StoresEventData:   false,
			StoresAuditInput:  false,
			ReadOnly:          true,
		},
	}
	if latestEvent != nil {
		out.LatestEvent = webSessionSnapshotEventFrom(*latestEvent)
	}
	webJSON(w, http.StatusOK, out)
}

func webSessionSnapshotSessionFrom(sess *types.Session) webSessionSnapshotSession {
	if sess == nil {
		return webSessionSnapshotSession{}
	}
	parentID := ""
	if sess.ParentSessionID != nil {
		parentID = webRuntimeLogMessage(*sess.ParentSessionID)
	}
	return webSessionSnapshotSession{
		ID:               webRuntimeLogMessage(sess.ID),
		ParentSessionID:  parentID,
		Title:            webRuntimeLogMessage(sess.Title),
		ModelID:          webRuntimeLogMessage(sess.ModelID),
		MessageCount:     sess.MessageCount,
		PromptTokens:     sess.PromptTokens,
		CompletionTokens: sess.CompletionTokens,
		Cost:             sess.Cost,
		CreatedAt:        sess.CreatedAt.Unix(),
		UpdatedAt:        sess.UpdatedAt.Unix(),
	}
}

func webSessionSnapshotEventFrom(evt types.SessionEvent) *webSessionSnapshotEvent {
	out := &webSessionSnapshotEvent{
		ID:         webRuntimeLogMessage(evt.ID),
		ThreadID:   webRuntimeLogMessage(evt.ThreadID),
		Type:       webRuntimeLogMessage(string(evt.Type)),
		Position:   evt.Position,
		CreatedAt:  evt.CreatedAt.Unix(),
		StoresData: false,
	}
	if evt.ProcessedAt != nil {
		out.ProcessedAt = evt.ProcessedAt.Unix()
	}
	keys := sessionEventDataKeys(evt.Data)
	out.HasData = len(keys) > 0 || evt.Data != nil
	out.DataKeys = keys
	out.DataKeyCount = len(keys)
	return out
}

func sessionEventDataKeys(data any) []string {
	m, ok := data.(map[string]any)
	if !ok || len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		if strings.TrimSpace(key) == "" {
			continue
		}
		keys = append(keys, webRuntimeLogMessage(key))
	}
	sort.Strings(keys)
	if len(keys) > 20 {
		keys = keys[:20]
	}
	return keys
}

func (s *webServer) sessionSnapshotPermissionAudit(sessionID string) webSessionSnapshotPermissionAudit {
	summary := s.permissionAuditSummaryForSession(sessionID)
	out := webSessionSnapshotPermissionAudit{
		Enabled:          summary.Enabled,
		Count:            summary.Count,
		ReplayChecked:    summary.Replay.CheckedCount,
		ReplayDriftCount: summary.Replay.DriftCount,
		BoundaryCoverage: append([]webPermissionAuditBoundaryCoverage(nil), summary.BoundaryCoverage...),
		Recent:           []webSessionSnapshotPermissionRecord{},
	}
	recent := summary.Recent
	if len(recent) > 10 {
		recent = recent[len(recent)-10:]
	}
	out.RecentCount = len(recent)
	for _, record := range recent {
		out.Recent = append(out.Recent, webSessionSnapshotPermissionRecordFrom(record))
		out.LastSequence = record.Sequence
	}
	return out
}

func webSessionSnapshotPermissionRecordFrom(record permission.PermissionAuditRecord) webSessionSnapshotPermissionRecord {
	return webSessionSnapshotPermissionRecord{
		Sequence:          record.Sequence,
		CheckedAt:         record.CheckedAt.Unix(),
		Mode:              webRuntimeLogMessage(string(record.Mode)),
		ToolName:          webRuntimeLogMessage(record.ToolName),
		Behavior:          webRuntimeLogMessage(record.Behavior),
		Reason:            webRuntimeLogMessage(record.Reason),
		Rule:              webRuntimeLogMessage(record.Rule),
		AgentID:           webRuntimeLogMessage(record.AgentID),
		CallID:            webRuntimeLogMessage(record.CallID),
		InputWasTruncated: record.InputTruncated,
	}
}

func (s *webServer) sessionSnapshotGoals(sessionID string) []webSessionSnapshotGoal {
	goals := s.goalsForStatus()
	if len(goals) == 0 {
		return []webSessionSnapshotGoal{}
	}
	out := make([]webSessionSnapshotGoal, 0, len(goals))
	for _, goalInfo := range goals {
		if strings.TrimSpace(goalInfo.SessionID) != sessionID {
			continue
		}
		out = append(out, webSessionSnapshotGoalFrom(goalInfo))
	}
	return out
}

func webSessionSnapshotGoalFrom(info commands.GoalInfo) webSessionSnapshotGoal {
	stepCounts := map[string]int{}
	for _, step := range info.Steps {
		status := strings.TrimSpace(step.Status)
		if status == "" {
			status = "unknown"
		}
		stepCounts[status]++
	}
	statusKeys := make([]string, 0, len(stepCounts))
	for status := range stepCounts {
		statusKeys = append(statusKeys, status)
	}
	sort.Strings(statusKeys)
	counts := make([]webSessionSnapshotStatusCount, 0, len(statusKeys))
	for _, status := range statusKeys {
		counts = append(counts, webSessionSnapshotStatusCount{
			Status: webRuntimeLogMessage(status),
			Count:  stepCounts[status],
		})
	}
	return webSessionSnapshotGoal{
		ID:               webRuntimeLogMessage(info.ID),
		ParentID:         webRuntimeLogMessage(info.ParentID),
		SessionID:        webRuntimeLogMessage(info.SessionID),
		Description:      webRuntimeLogMessage(info.Description),
		Status:           webRuntimeLogMessage(info.Status),
		TokenProgress:    info.TokenProgress,
		TokenCount:       info.TokenCount,
		TokenBudget:      info.TokenBudget,
		Checkpoint:       info.Checkpoint,
		HasCheckpoint:    info.HasCheckpoint,
		LastActiveAt:     unixOrZero(info.LastActiveAt),
		StepCount:        len(info.Steps),
		StepStatusCounts: counts,
	}
}

func unixOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

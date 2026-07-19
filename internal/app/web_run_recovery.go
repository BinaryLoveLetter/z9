package app

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/types"
)

const (
	webRunRecoveryEndpoint = "/api/session/recovery"
	webRunResumeEndpoint   = "/api/session/resume"
)

type webRunRecoveryWorkspaceState struct {
	Status             string `json:"status"`
	ConfirmReason      string `json:"confirm_reason,omitempty"`
	FingerprintKnown   bool   `json:"fingerprint_known"`
	Fingerprint        string `json:"fingerprint,omitempty"`
	CurrentFingerprint string `json:"current_fingerprint,omitempty"`
	Algorithm          string `json:"algorithm,omitempty"`
	Branch             string `json:"branch,omitempty"`
	CurrentBranch      string `json:"current_branch,omitempty"`
	DirtyFiles         int    `json:"dirty_files,omitempty"`
	CurrentDirtyFiles  int    `json:"current_dirty_files,omitempty"`
}

type webRunRecoveryDecision struct {
	SessionID       string                       `json:"session_id"`
	RunID           string                       `json:"run_id,omitempty"`
	LastStatus      string                       `json:"last_status,omitempty"`
	CanResume       bool                         `json:"can_resume"`
	ConfirmRequired bool                         `json:"confirm_required"`
	Mode            string                       `json:"mode"`
	Reason          string                       `json:"reason"`
	Summary         string                       `json:"summary,omitempty"`
	SuggestedPrompt string                       `json:"suggested_prompt,omitempty"`
	UpdatedAt       int64                        `json:"updated_at,omitempty"`
	ResumeEndpoint  string                       `json:"resume_endpoint,omitempty"`
	Workspace       webRunRecoveryWorkspaceState `json:"workspace_state"`
	Goal            webRunRecoveryGoalState      `json:"goal,omitempty"`
}

type webRunRecoveryGoalState struct {
	ID       string `json:"id,omitempty"`
	StepID   string `json:"step_id,omitempty"`
	Status   string `json:"status,omitempty"`
	Terminal bool   `json:"terminal,omitempty"`
}

type webRunRecoveryRequest struct {
	SessionID string
	RunID     string
	Events    []types.SessionEvent
	Workspace webRunRecoveryWorkspaceState
}

type webRunRecoveryState struct {
	runID     string
	status    string
	summary   string
	updatedAt int64
	reported  bool
	workspace webRunRecoveryWorkspaceState
	goalID    string
	stepID    string
}

type webRunResumeRequest struct {
	SessionID string `json:"session_id"`
	RunID     string `json:"run_id"`
	Confirm   bool   `json:"confirm"`
	Mode      string `json:"mode,omitempty"`
}

func (s *webServer) handleSessionRecovery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID == "" {
		webJSONError(w, http.StatusBadRequest, "session_id required")
		return
	}
	if !validWebSessionID(sessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
	if runID != "" && !validWebRequestID(runID) {
		webJSONError(w, http.StatusBadRequest, "invalid run_id")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "db not available"})
		return
	}
	if _, err := s.app.DB.GetSession(sessionID); err != nil {
		webJSONError(w, http.StatusNotFound, webFriendlyError(err))
		return
	}
	decision, err := s.webRunRecoveryDecisionFromDB(sessionID, runID)
	if err != nil {
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	webJSON(w, http.StatusOK, map[string]any{"ok": true, "recovery": decision})
}

func (s *webServer) handleSessionResume(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req webRunResumeRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		webJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.SessionID = strings.TrimSpace(req.SessionID)
	req.RunID = strings.TrimSpace(req.RunID)
	req.Mode = strings.TrimSpace(req.Mode)
	if req.SessionID == "" {
		webJSONError(w, http.StatusBadRequest, "session_id required")
		return
	}
	if !validWebSessionID(req.SessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	if req.RunID == "" {
		webJSONError(w, http.StatusBadRequest, "run_id required")
		return
	}
	if !validWebRequestID(req.RunID) {
		webJSONError(w, http.StatusBadRequest, "invalid run_id")
		return
	}
	if req.Mode != "" && req.Mode != "continue" {
		webJSONError(w, http.StatusBadRequest, "unsupported recovery mode")
		return
	}
	if !req.Confirm {
		webJSONError(w, http.StatusConflict, "confirm required before resuming interrupted run")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "db not available"})
		return
	}
	if _, err := s.app.DB.GetSession(req.SessionID); err != nil {
		webJSONError(w, http.StatusNotFound, webFriendlyError(err))
		return
	}
	decision, err := s.webRunRecoveryDecisionFromDB(req.SessionID, req.RunID)
	if err != nil {
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	if !decision.CanResume {
		webJSONError(w, http.StatusConflict, decision.Reason)
		return
	}
	startResp, err := s.startWebRun(r.Context(), webStartRequest{
		SessionID:  req.SessionID,
		Message:    decision.SuggestedPrompt,
		GoalID:     decision.Goal.ID,
		GoalStepID: decision.Goal.StepID,
		Source:     "run_recovery",
		startMetadata: map[string]any{
			"origin":                    "run_recovery",
			"resume_of_run_id":          decision.RunID,
			"recovery_mode":             decision.Mode,
			"recovery_reason":           decision.Reason,
			"recovery_last_status":      decision.LastStatus,
			"recovery_confirmed":        true,
			"recovery_workspace_status": decision.Workspace.Status,
			"recovery_workspace_fingerprint": map[string]any{
				"status":              decision.Workspace.Status,
				"fingerprint":         decision.Workspace.Fingerprint,
				"current_fingerprint": decision.Workspace.CurrentFingerprint,
				"algorithm":           decision.Workspace.Algorithm,
			},
		},
	})
	if err != nil {
		webJSONError(w, http.StatusInternalServerError, webFriendlyError(err))
		return
	}
	webJSON(w, http.StatusOK, map[string]any{
		"ok":                  true,
		"request_id":          startResp.RequestID,
		"run_id":              startResp.RunID,
		"session_id":          startResp.SessionID,
		"resumed_from_run_id": decision.RunID,
	})
}

func (s *webServer) webRunRecoveryDecisionFromDB(sessionID, runID string) (webRunRecoveryDecision, error) {
	events, err := s.app.DB.ListSessionEvents(sessionID, types.SessionEventFilter{Limit: 500})
	if err != nil {
		return webRunRecoveryDecision{}, err
	}
	decision := analyzeWebRunRecovery(webRunRecoveryRequest{
		SessionID: sessionID,
		RunID:     runID,
		Events:    events,
		Workspace: s.currentWebRunRecoveryWorkspaceState(),
	})
	return s.applyWebRunRecoveryGoalConstraint(decision), nil
}

func analyzeWebRunRecovery(req webRunRecoveryRequest) webRunRecoveryDecision {
	workspace := req.Workspace
	if workspace.Status == "" && !workspace.FingerprintKnown {
		workspace = unknownWebRunRecoveryWorkspaceState()
	} else if workspace.Status == "" {
		workspace.Status = "known"
	}
	decision := webRunRecoveryDecision{
		SessionID: strings.TrimSpace(req.SessionID),
		Mode:      "inspect_only",
		Reason:    "没有找到可恢复的中断 run。",
		Workspace: workspace,
	}
	states, order := webRunRecoveryStatesFromSessionEvents(req.Events)
	runID := strings.TrimSpace(req.RunID)
	if runID == "" {
		for i := len(order) - 1; i >= 0; i-- {
			state := states[order[i]]
			candidate := webRunRecoveryDecisionForState(decision.SessionID, state, workspace)
			if candidate.CanResume {
				return candidate
			}
		}
		return decision
	}
	state := states[runID]
	if state == nil {
		decision.RunID = runID
		decision.Reason = "未找到指定 run 的持久事件。"
		return decision
	}
	return webRunRecoveryDecisionForState(decision.SessionID, state, workspace)
}

func webRunRecoveryDecisionForState(sessionID string, state *webRunRecoveryState, workspace webRunRecoveryWorkspaceState) webRunRecoveryDecision {
	workspace = compareWebRunRecoveryWorkspace(state, workspace)
	decision := webRunRecoveryDecision{
		SessionID: strings.TrimSpace(sessionID),
		Mode:      "inspect_only",
		Workspace: workspace,
	}
	if state == nil {
		decision.Reason = "没有找到可恢复的中断 run。"
		return decision
	}
	decision.RunID = state.runID
	decision.LastStatus = state.status
	decision.Summary = state.summary
	decision.UpdatedAt = state.updatedAt
	decision.Goal = webRunRecoveryGoalState{ID: state.goalID, StepID: state.stepID}
	if state.reported {
		decision.Reason = "该 run 已有最终报告，适合作为后续新任务参考，不直接续跑。"
		return decision
	}
	if isTerminalRunStatus(state.status) {
		decision.Reason = "该 run 已进入终止状态，不能作为中断 run 直接续跑。"
		return decision
	}
	if !isInterruptedRunStatus(state.status) {
		decision.Reason = "该 run 的最后状态不属于可恢复的中断状态。"
		return decision
	}
	decision.CanResume = true
	decision.ConfirmRequired = true
	decision.Mode = "continue"
	decision.Reason = "该 run 处于中断状态且没有最终报告；确认后应创建新的 continuation run。"
	decision.ResumeEndpoint = webRunResumeEndpoint
	decision.SuggestedPrompt = webRunRecoveryPromptFor(state)
	return decision
}

func webRunRecoveryStatesFromSessionEvents(events []types.SessionEvent) (map[string]*webRunRecoveryState, []string) {
	states := map[string]*webRunRecoveryState{}
	order := []string{}
	for _, evt := range events {
		data, _ := evt.Data.(map[string]any)
		runID := eventRunID(evt, data)
		if runID == "" {
			continue
		}
		state := states[runID]
		if state == nil {
			state = &webRunRecoveryState{runID: runID}
			states[runID] = state
			order = append(order, runID)
		}
		switch evt.Type {
		case types.SessionEventTaskRun:
			if status, _ := data["status"].(string); strings.TrimSpace(status) != "" {
				state.status = strings.TrimSpace(status)
			}
			state.summary = webRunRecoverySummaryFrom(state.summary, data)
			if workspace := webRunRecoveryWorkspaceFromAny(data["workspace_fingerprint"]); workspace.FingerprintKnown {
				state.workspace = workspace
			}
			state.goalID = firstWebRunRecoveryString(state.goalID, webSafeMapString(data, "goal_id"))
			state.stepID = firstWebRunRecoveryString(state.stepID, webSafeMapString(data, "goal_step_id"))
		case types.SessionEventRunReport:
			state.reported = true
			state.summary = webRunRecoverySummaryFrom(state.summary, data)
			if status, _ := data["status"].(string); strings.TrimSpace(status) != "" {
				state.status = strings.TrimSpace(status)
			}
		}
		if !evt.CreatedAt.IsZero() {
			state.updatedAt = evt.CreatedAt.Unix()
		}
	}
	return states, order
}

func webRunRecoverySummaryFrom(current string, data map[string]any) string {
	if data == nil {
		return current
	}
	for _, key := range []string{"summary", "message"} {
		if value, _ := data[key].(string); strings.TrimSpace(value) != "" {
			return truncateForWebEvent(webRuntimeLogMessage(value), 220)
		}
	}
	return current
}

func webRunRecoveryPromptFor(state *webRunRecoveryState) string {
	if state == nil {
		return ""
	}
	status := strings.TrimSpace(state.status)
	if status == "" {
		status = "unknown"
	}
	summary := strings.TrimSpace(state.summary)
	if summary == "" {
		summary = "无摘要"
	}
	return fmt.Sprintf(
		"继续上次中断的任务。请先复核会话历史、持久 run 事件和当前工作区状态；不要重复已经完成且有证据的步骤。中断 run: %s；最后状态: %s；上次摘要: %s。",
		truncateForWebEvent(webRuntimeLogMessage(state.runID), 80),
		truncateForWebEvent(webRuntimeLogMessage(status), 40),
		truncateForWebEvent(webRuntimeLogMessage(summary), 220),
	)
}

func unknownWebRunRecoveryWorkspaceState() webRunRecoveryWorkspaceState {
	return webRunRecoveryWorkspaceState{
		Status:           "unknown",
		ConfirmReason:    "当前版本尚未记录 run 起点工作区 fingerprint，续跑前必须显式确认并先复核工作区。",
		FingerprintKnown: false,
	}
}

func (s *webServer) currentWebRunRecoveryWorkspaceState() webRunRecoveryWorkspaceState {
	workingDir := strings.TrimSpace(s.webWorkingDir())
	if workingDir == "" {
		return webRunRecoveryWorkspaceState{
			Status:           "unavailable",
			ConfirmReason:    "当前工作区不可用，续跑前必须先复核会话历史。",
			FingerprintKnown: false,
		}
	}
	summary := s.gitSummaryQuickFor(workingDir)
	return webRunRecoveryWorkspaceFromGitSummary(summary)
}

func (s *webServer) webRunRecoveryStartMetadata(metadata map[string]any) map[string]any {
	out := map[string]any{}
	state := s.currentWebRunRecoveryWorkspaceState()
	if state.FingerprintKnown {
		out["workspace_fingerprint"] = map[string]any{
			"status":      state.Status,
			"fingerprint": state.Fingerprint,
			"algorithm":   state.Algorithm,
			"branch":      state.Branch,
			"dirty_files": state.DirtyFiles,
		}
	}
	if goalID := webSafeMapString(metadata, "goal_id"); goalID != "" {
		out["goal_id"] = goalID
	}
	if stepID := webSafeMapString(metadata, "goal_step_id"); stepID != "" {
		out["goal_step_id"] = stepID
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func webRunRecoveryWorkspaceFromGitSummary(summary webGitSummary) webRunRecoveryWorkspaceState {
	if strings.TrimSpace(summary.Error) != "" {
		return webRunRecoveryWorkspaceState{
			Status:           "unavailable",
			ConfirmReason:    "当前工作区 Git 状态不可用，续跑前必须先复核。",
			FingerprintKnown: false,
		}
	}
	fingerprint := webRunRecoveryFingerprintForGitSummary(summary)
	return webRunRecoveryWorkspaceState{
		Status:           "known",
		FingerprintKnown: true,
		Fingerprint:      fingerprint,
		Algorithm:        "git-status-v1",
		Branch:           truncateForWebEvent(webRuntimeLogMessage(summary.Branch), 120),
		DirtyFiles:       summary.DirtyFiles,
	}
}

func webRunRecoveryFingerprintForGitSummary(summary webGitSummary) string {
	files := append([]webGitFileSummary(nil), summary.Files...)
	sort.SliceStable(files, func(i, j int) bool {
		if files[i].Path == files[j].Path {
			return files[i].Group < files[j].Group
		}
		return files[i].Path < files[j].Path
	})
	var sb strings.Builder
	sb.WriteString("branch=")
	sb.WriteString(summary.Branch)
	sb.WriteString(";dirty=")
	sb.WriteString(fmt.Sprint(summary.DirtyFiles))
	sb.WriteString(";staged=")
	sb.WriteString(fmt.Sprint(summary.StagedFiles))
	sb.WriteString(";unstaged=")
	sb.WriteString(fmt.Sprint(summary.UnstagedFiles))
	sb.WriteString(";untracked=")
	sb.WriteString(fmt.Sprint(summary.UntrackedFiles))
	for _, file := range files {
		sb.WriteString("\n")
		sb.WriteString(file.Path)
		sb.WriteString("|")
		sb.WriteString(file.Staged)
		sb.WriteString("|")
		sb.WriteString(file.Unstaged)
		sb.WriteString("|")
		sb.WriteString(file.Group)
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return fmt.Sprintf("sha256:%x", sum[:])
}

func webRunRecoveryWorkspaceFromAny(raw any) webRunRecoveryWorkspaceState {
	data, _ := raw.(map[string]any)
	if len(data) == 0 {
		return webRunRecoveryWorkspaceState{}
	}
	fingerprint, _ := data["fingerprint"].(string)
	fingerprint = strings.TrimSpace(fingerprint)
	if fingerprint == "" {
		return webRunRecoveryWorkspaceState{}
	}
	branch, _ := data["branch"].(string)
	algorithm, _ := data["algorithm"].(string)
	status, _ := data["status"].(string)
	return webRunRecoveryWorkspaceState{
		Status:           firstWebRunRecoveryString(status, "known"),
		FingerprintKnown: true,
		Fingerprint:      truncateForWebEvent(webRuntimeLogMessage(fingerprint), 120),
		Algorithm:        truncateForWebEvent(webRuntimeLogMessage(algorithm), 60),
		Branch:           truncateForWebEvent(webRuntimeLogMessage(branch), 120),
		DirtyFiles:       webRunRecoveryIntFromAny(data["dirty_files"]),
	}
}

func compareWebRunRecoveryWorkspace(state *webRunRecoveryState, current webRunRecoveryWorkspaceState) webRunRecoveryWorkspaceState {
	if state == nil || !state.workspace.FingerprintKnown {
		return unknownWebRunRecoveryWorkspaceState()
	}
	start := state.workspace
	if !current.FingerprintKnown {
		start.Status = "unknown_current"
		start.ConfirmReason = "当前工作区 fingerprint 不可用，续跑前必须先复核。"
		return start
	}
	start.CurrentFingerprint = current.Fingerprint
	start.CurrentBranch = current.Branch
	start.CurrentDirtyFiles = current.DirtyFiles
	if start.Fingerprint == current.Fingerprint {
		start.Status = "same"
		start.ConfirmReason = "工作区状态与该 run 起点一致；仍需显式确认后续跑。"
		return start
	}
	start.Status = "changed"
	start.ConfirmReason = "当前工作区状态与该 run 起点不同；续跑会先复核会话和工作区。"
	return start
}

func firstWebRunRecoveryString(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func webRunRecoveryIntFromAny(raw any) int {
	switch value := raw.(type) {
	case int:
		return value
	case int64:
		return int(value)
	case float64:
		return int(value)
	case json.Number:
		n, _ := value.Int64()
		return int(n)
	default:
		return 0
	}
}

func webSafeMapString(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	value, _ := data[key].(string)
	return strings.TrimSpace(value)
}

func (s *webServer) applyWebRunRecoveryGoalConstraint(decision webRunRecoveryDecision) webRunRecoveryDecision {
	goalID := strings.TrimSpace(decision.Goal.ID)
	if goalID == "" || s == nil || s.app == nil {
		return decision
	}
	g, err := s.app.findGoal(goalID)
	if err != nil {
		decision.CanResume = false
		decision.ConfirmRequired = false
		decision.Mode = "inspect_only"
		decision.Reason = "该 run 关联的 Goal 不可用，不能直接续跑。"
		return decision
	}
	status := g.Snapshot().Status
	decision.Goal.Status = string(status)
	decision.Goal.Terminal = status.IsTerminal()
	if status.IsTerminal() {
		decision.CanResume = false
		decision.ConfirmRequired = false
		decision.Mode = "inspect_only"
		decision.Reason = "该 run 关联的 Goal 已进入终态，不能直接续跑。"
		decision.ResumeEndpoint = ""
		return decision
	}
	if status == goal.StatusActive || status == goal.StatusPaused || status == goal.StatusBudgetLimited {
		return decision
	}
	return decision
}

func isTerminalRunStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "done", "completed", "failed", "aborted", "cancelled":
		return true
	default:
		return false
	}
}

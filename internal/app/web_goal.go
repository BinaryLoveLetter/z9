package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
)

func (s *webServer) handleGoalStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s == nil || s.app == nil || s.app.CommandServices == nil {
		webJSONError(w, http.StatusServiceUnavailable, "goal service is not initialized")
		return
	}
	type request struct {
		GoalID string `json:"goal_id"`
		StepID string `json:"step_id"`
		Action string `json:"action"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		webJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.GoalID = strings.TrimSpace(req.GoalID)
	req.StepID = strings.TrimSpace(req.StepID)
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	req.Title = strings.TrimSpace(req.Title)
	req.Detail = strings.TrimSpace(req.Detail)
	if req.GoalID == "" {
		webJSONError(w, http.StatusBadRequest, "goal_id is required")
		return
	}
	svc := s.app.CommandServices
	var (
		step commands.GoalStepInfo
		err  error
	)
	switch req.Action {
	case "add":
		if svc.GoalStepAdd == nil {
			webJSONError(w, http.StatusServiceUnavailable, "goal step add service is not initialized")
			return
		}
		if req.Title == "" {
			webJSONError(w, http.StatusBadRequest, "title is required")
			return
		}
		step, err = svc.GoalStepAdd(req.GoalID, req.Title)
	case "start", "run", "done", "complete", "fail", "skip", "retry":
		if svc.GoalStepUpdate == nil {
			webJSONError(w, http.StatusServiceUnavailable, "goal step update service is not initialized")
			return
		}
		if req.StepID == "" {
			webJSONError(w, http.StatusBadRequest, "step_id is required")
			return
		}
		step, err = svc.GoalStepUpdate(req.GoalID, req.StepID, req.Action, req.Detail)
	default:
		webJSONError(w, http.StatusBadRequest, "unsupported action")
		return
	}
	if err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}
	var goals []commands.GoalInfo
	if svc.GoalList != nil {
		goals = svc.GoalList()
	}
	webJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"step":    step,
		"goals":   goals,
		"goal_id": req.GoalID,
	})
}

func (s *webServer) handleGoalScheduler(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.app == nil || s.app.GoalScheduler == nil {
		webJSONError(w, http.StatusServiceUnavailable, "scheduler not available")
		return
	}
	switch r.Method {
	case http.MethodGet:
		snap := s.app.GoalScheduler.Snapshot()
		out := map[string]any{
			"state":        string(snap.State),
			"queued":       snap.Queued,
			"running":      nil,
			"last_tick":    snap.LastTickAt,
			"last_run":     snap.LastRunAt,
			"last_error":   snap.LastRunErr,
			"queued_goals": snap.QueuedGoals,
		}
		if snap.RunningGoal != nil {
			out["running"] = snap.RunningGoal
		}
		webJSON(w, http.StatusOK, out)
	case http.MethodPost:
		type req struct {
			Action string `json:"action"`
			GoalID string `json:"goal_id"`
		}
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			webJSONError(w, http.StatusBadRequest, "invalid json")
			return
		}
		body.GoalID = strings.TrimSpace(body.GoalID)
		switch body.Action {
		case "enqueue":
			if body.GoalID == "" {
				webJSONError(w, http.StatusBadRequest, "goal_id required")
				return
			}
			s.app.GoalScheduler.Enqueue(body.GoalID)
			webJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "enqueued", "goal_id": body.GoalID})
		case "stop":
			s.app.GoalScheduler.Stop()
			webJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "stopped"})
		case "start":
			s.app.GoalScheduler.Start()
			webJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "started"})
		default:
			webJSONError(w, http.StatusBadRequest, "unsupported action")
		}
	default:
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *webServer) handleGoalOutcome(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	type req struct {
		GoalID        string            `json:"goal_id"`
		Outcome       string            `json:"outcome_description"`
		Rubric        []goal.RubricItem `json:"rubric"`
		MaxIterations int               `json:"max_iterations"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		webJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if body.GoalID == "" {
		webJSONError(w, http.StatusBadRequest, "goal_id required")
		return
	}
	if s == nil || s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.GoalSetOutcome == nil {
		webJSONError(w, http.StatusServiceUnavailable, "service not available")
		return
	}
	if err := s.app.CommandServices.GoalSetOutcome(body.GoalID, body.Outcome, body.Rubric, body.MaxIterations); err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}
	webJSON(w, http.StatusOK, map[string]any{"ok": true, "goal_id": body.GoalID})
}

func (s *webServer) handleGoalEvaluate(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		goalID := strings.TrimSpace(r.URL.Query().Get("goal_id"))
		if goalID == "" {
			webJSONError(w, http.StatusBadRequest, "goal_id required")
			return
		}
		if s == nil || s.app == nil || s.app.DB == nil {
			webJSONError(w, http.StatusServiceUnavailable, "db not available")
			return
		}
		rec, err := s.app.DB.GetGoal(goalID)
		if err != nil || rec == nil {
			webJSONError(w, http.StatusNotFound, "goal not found")
			return
		}
		g, _, _, _ := goalFromModel(rec)
		result := g.EvaluationResult
		webJSON(w, http.StatusOK, map[string]any{"ok": true, "evaluation": result})
	case http.MethodPost:
		type req struct {
			GoalID string `json:"goal_id"`
		}
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			webJSONError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if body.GoalID == "" {
			webJSONError(w, http.StatusBadRequest, "goal_id required")
			return
		}
		if s == nil || s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.GoalEvaluate == nil {
			webJSONError(w, http.StatusServiceUnavailable, "service not available")
			return
		}
		result, err := s.app.CommandServices.GoalEvaluate(body.GoalID)
		if err != nil {
			webHTTPError(w, err, http.StatusInternalServerError)
			return
		}
		webJSON(w, http.StatusOK, map[string]any{"ok": true, "evaluation": result, "goal_id": body.GoalID})
	default:
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *webServer) startGoalStepRun(metadata map[string]any) map[string]any {
	return s.updateGoalStepRun(metadata, "start", "")
}

func webGoalStepRunMetadata(metadata map[string]any) bool {
	if metadata == nil {
		return false
	}
	run, _ := metadata["goal_step_run"].(bool)
	return run
}

func (s *webServer) finishGoalStepRun(metadata map[string]any, runErr error) map[string]any {
	if runErr == nil {
		return s.updateGoalStepRun(metadata, "done", "自动完成：本轮执行已结束")
	}
	reason := webFriendlyRuntimeError(runErr.Error())
	if isGoalAbortError(runErr) {
		reason = "执行已中止"
	}
	return s.updateGoalStepRun(metadata, "fail", reason)
}

func (s *webServer) finishWebGoalRunState(pr *pollRequest, metadata map[string]any, runErr error) {
	stats := harness.RunStats{}
	if runErr == nil {
		stats.Transition = harness.TransitionComplete
	}
	s.finishWebGoalRunStateWithStats(pr, metadata, stats, runErr)
}

func (s *webServer) finishWebGoalRunStateWithStats(pr *pollRequest, metadata map[string]any, stats harness.RunStats, runErr error) goal.RunResolution {
	stepErr := runErr
	if stepErr == nil && boolMetadata(metadata, "research_completion_failed") {
		_, reason, _ := webResearchCompletionState(metadata)
		if strings.TrimSpace(reason) == "" {
			reason = "研究完成契约仍未满足"
		}
		stepErr = fmt.Errorf("%s", reason)
	}
	stepEvt := s.finishGoalStepRun(metadata, stepErr)
	if stepEvt != nil && pr != nil {
		pr.appendEvent(stepEvt)
	}
	if webGoalStepRunMetadata(metadata) {
		if stepEvt == nil && pr != nil {
			if goalEvt := webGoalEventFromMetadata(metadata, "active"); goalEvt != nil {
				pr.appendEvent(goalEvt)
			}
		}
		return goal.RunResolution{Decision: goal.RunDecisionContinue, Status: goal.StatusActive, ShouldContinue: true}
	}
	resolution := goal.RunResolution{}
	if s != nil && s.app != nil {
		var err error
		resolution, err = s.app.finishGoalRun(metadata, stats, runErr)
		if err != nil {
			s.recordRuntimeLog("error", err.Error())
		}
	}
	status := string(resolution.Status)
	if status == "" {
		status = "complete"
		if isGoalAbortError(runErr) {
			status = "paused"
		} else if runErr != nil {
			status = "failed"
		}
	}
	if pr != nil {
		if goalEvt := webGoalEventFromMetadata(metadata, status); goalEvt != nil {
			pr.appendEvent(goalEvt)
		}
	}
	return resolution
}

func (s *webServer) beginWebGoalRun(metadata map[string]any) error {
	if s == nil || s.app == nil || !webWholeGoalRunMetadata(metadata) {
		return nil
	}
	return s.app.beginGoalRun(metadata)
}

func (s *webServer) concludeWebGoalRun(pr *pollRequest, metadata map[string]any, stats harness.RunStats, checklist release.Checklist, retryCount int) goal.RunResolution {
	validationFailed := webValidationChecklistFailed(checklist)
	researchStatus, researchMessage, researchFailed := webResearchCompletionState(metadata)
	if webWholeGoalRunMetadata(metadata) {
		metadata["goal_validation_failed"] = validationFailed || researchFailed
	}
	resolution := s.finishWebGoalRunStateWithStats(pr, metadata, stats, nil)
	continuing := false
	if webWholeGoalRunMetadata(metadata) && resolution.ShouldContinue && !webResearchBlocked(metadata) && s != nil && s.app != nil && s.app.GoalScheduler != nil {
		goalID := strings.TrimSpace(fmt.Sprint(metadata["goal_id"]))
		s.app.GoalScheduler.Enqueue(goalID)
		continuing = true
	}

	if validationFailed {
		pr.appendTaskRunStatus("failed", "自动验证仍未通过", nil)
		pr.appendFinalReport("failed", checklist, retryCount, "自动验证仍未通过")
		return resolution
	}
	if researchFailed {
		status := researchStatus
		message := researchMessage
		if webWholeGoalRunMetadata(metadata) && resolution.ShouldContinue && continuing {
			status = "continuing"
			message += "，已进入下一轮队列"
		}
		pr.appendTaskRunStatus(status, message, nil)
		finalStatus := researchStatus
		if finalStatus == "" || finalStatus == "continuing" {
			finalStatus = "incomplete"
		}
		pr.appendFinalReport(finalStatus, checklist, retryCount, researchMessage)
		return resolution
	}
	if webWholeGoalRunMetadata(metadata) && resolution.ShouldContinue {
		status := "incomplete"
		message := "验收尚未达标"
		if continuing {
			status = "continuing"
			message = "验收尚未达标，已进入下一轮队列"
		}
		pr.appendTaskRunStatus(status, message, nil)
		pr.appendFinalReport("incomplete", checklist, retryCount, resolution.Reason)
		return resolution
	}
	if webWholeGoalRunMetadata(metadata) && resolution.Status != "" && resolution.Status != goal.StatusComplete {
		message := strings.TrimSpace(resolution.Reason)
		if message == "" {
			message = "Goal 未满足完成条件"
		}
		status := "incomplete"
		if resolution.Status == goal.StatusFailed {
			status = "failed"
		}
		pr.appendTaskRunStatus(status, message, nil)
		pr.appendFinalReport(status, checklist, retryCount, message)
		return resolution
	}
	pr.appendTaskRunStatus("done", "任务已完成", nil)
	pr.appendFinalReport("done", checklist, retryCount, "")
	return resolution
}

func webWholeGoalRunMetadata(metadata map[string]any) bool {
	if metadata == nil || webGoalStepRunMetadata(metadata) {
		return false
	}
	goalID := strings.TrimSpace(fmt.Sprint(metadata["goal_id"]))
	return goalID != "" && goalID != "<nil>"
}

func (s *webServer) updateGoalStepRun(metadata map[string]any, action string, detail string) map[string]any {
	if s == nil || s.app == nil || s.app.CommandServices == nil || metadata == nil {
		return nil
	}
	if run, _ := metadata["goal_step_run"].(bool); !run {
		return nil
	}
	goalID, _ := metadata["goal_id"].(string)
	stepID, _ := metadata["goal_step_id"].(string)
	goalID = strings.TrimSpace(goalID)
	stepID = strings.TrimSpace(stepID)
	if goalID == "" || stepID == "" || s.app.CommandServices.GoalStepUpdate == nil {
		return nil
	}
	step, err := s.app.CommandServices.GoalStepUpdate(goalID, stepID, action, truncateForWebEvent(detail, 220))
	if err != nil {
		s.recordRuntimeLog("error", err.Error())
		return nil
	}
	metadata["goal_step"] = step
	metadata["steps"] = mergeGoalStepMetadata(metadata["steps"], step)
	if goals := s.goalsForStatus(); len(goals) > 0 {
		for _, goalInfo := range goals {
			if goalInfo.ID == goalID {
				metadata["description"] = goalInfo.Description
				metadata["steps"] = goalInfo.Steps
				return webGoalEventFromGoalInfo(goalInfo)
			}
		}
	}
	return webGoalEventFromMetadata(metadata, "active")
}

func mergeGoalStepMetadata(existing any, step commands.GoalStepInfo) []commands.GoalStepInfo {
	steps, ok := existing.([]commands.GoalStepInfo)
	if !ok {
		return []commands.GoalStepInfo{step}
	}
	out := append([]commands.GoalStepInfo(nil), steps...)
	for i := range out {
		if out[i].ID == step.ID {
			out[i] = step
			return out
		}
	}
	return append(out, step)
}

func (s *webServer) webGoalInfo(goalID string) *commands.GoalInfo {
	goals := s.goalsForStatus()
	for i := range goals {
		if goals[i].ID == goalID {
			return &goals[i]
		}
	}
	return nil
}

func (s *webServer) webMessagesForSession(sessionID string) ([]types.Message, error) {
	if sessionID == "" {
		return nil, nil
	}
	if s.app != nil && s.app.DB != nil {
		if _, err := s.app.DB.GetSession(sessionID); err != nil {
			return nil, err
		}
		messages, err := s.app.DB.GetMessages(sessionID)
		if err != nil {
			return nil, err
		}
		return messages, nil
	}
	ws := s.getSession(sessionID)
	ws.mu.Lock()
	defer ws.mu.Unlock()
	messages := make([]types.Message, len(ws.messages))
	copy(messages, ws.messages)
	return messages, nil
}

func webGoalEventFromMetadata(metadata map[string]any, status string) map[string]any {
	if metadata == nil {
		return nil
	}
	id, _ := metadata["goal_id"].(string)
	if strings.TrimSpace(id) == "" {
		return nil
	}
	description, _ := metadata["description"].(string)
	sessionID, _ := metadata["session_id"].(string)
	if restoreID, _ := metadata["restore_session_id"].(string); restoreID != "" {
		sessionID = restoreID
	}
	tokenBudget := 0
	switch v := metadata["token_budget"].(type) {
	case int:
		tokenBudget = v
	case int64:
		tokenBudget = int(v)
	case float64:
		tokenBudget = int(v)
	case uint32:
		tokenBudget = int(v)
	}
	return map[string]any{"event": "goal_update", "data": map[string]any{
		"id":           id,
		"description":  webSafeEventString(description),
		"session_id":   sessionID,
		"status":       status,
		"token_budget": tokenBudget,
		"steps":        metadata["steps"],
		"resume":       metadata["resume_goal"],
		"updated_at":   time.Now().Unix(),
	}}
}

func webGoalEventFromGoalInfo(info commands.GoalInfo) map[string]any {
	return map[string]any{"event": "goal_update", "data": map[string]any{
		"id":             info.ID,
		"description":    webSafeEventString(info.Description),
		"session_id":     info.SessionID,
		"status":         info.Status,
		"token_progress": info.TokenProgress,
		"token_count":    info.TokenCount,
		"token_budget":   info.TokenBudget,
		"steps":          info.Steps,
		"updated_at":     time.Now().Unix(),
	}}
}

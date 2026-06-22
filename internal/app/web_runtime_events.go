package app

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
)

func (pr *pollRequest) appendEvent(evt map[string]any) {
	if pr == nil || evt == nil {
		return
	}
	evt = webSafeRuntimeEvent(pr.withRunMetadata(evt))
	pr.mu.Lock()
	pr.events = append(pr.events, evt)
	pr.mu.Unlock()
	if pr.eventRecorder != nil {
		pr.eventRecorder(evt)
	}
	if pr.notifyCh != nil {
		select {
		case pr.notifyCh <- struct{}{}:
		default:
		}
	}
}

func (pr *pollRequest) withRunMetadata(evt map[string]any) map[string]any {
	if pr == nil || evt == nil {
		return evt
	}
	runID := strings.TrimSpace(pr.runID)
	if runID == "" && pr.metadata != nil {
		runID, _ = pr.metadata["run_id"].(string)
		runID = strings.TrimSpace(runID)
	}
	if runID == "" {
		return evt
	}

	out := make(map[string]any, len(evt))
	for key, val := range evt {
		out[key] = val
	}
	out["run_id"] = runID
	if _, ok := out["request_id"]; !ok && strings.TrimSpace(pr.requestID) != "" {
		out["request_id"] = pr.requestID
	}
	// 顶层也记录 session_id，供 recordRunSessionEvent 在 data 为字符串时回退使用
	if sessionID := strings.TrimSpace(pr.sessionID); sessionID != "" {
		if _, ok := out["session_id"]; !ok {
			out["session_id"] = sessionID
		}
	}

	data, ok := out["data"].(map[string]any)
	if !ok {
		return out
	}
	dataCopy := make(map[string]any, len(data)+2)
	for key, val := range data {
		dataCopy[key] = val
	}
	if _, ok := dataCopy["run_id"]; !ok {
		dataCopy["run_id"] = runID
	}
	if _, ok := dataCopy["request_id"]; !ok && strings.TrimSpace(pr.requestID) != "" {
		dataCopy["request_id"] = pr.requestID
	}
	out["data"] = dataCopy
	return out
}

func webTaskRunEvent(runID, sessionID, status, message string, extra map[string]any) map[string]any {
	runID = strings.TrimSpace(runID)
	status = strings.TrimSpace(status)
	if runID == "" || status == "" {
		return nil
	}
	data := map[string]any{
		"run_id":       runID,
		"session_id":   strings.TrimSpace(sessionID),
		"status":       status,
		"timestamp_ms": time.Now().UnixMilli(),
	}
	if strings.TrimSpace(message) != "" {
		data["message"] = truncateForWebEvent(webRuntimeLogMessage(message), 220)
	}
	for key, val := range extra {
		data[key] = val
	}
	return map[string]any{"event": "task_run", "data": data}
}

func (pr *pollRequest) appendTaskRunStatus(status, message string, extra map[string]any) {
	if pr == nil {
		return
	}
	if evt := webTaskRunEvent(pr.runID, pr.sessionID, status, message, extra); evt != nil {
		pr.appendEvent(evt)
	}
}

func (pr *pollRequest) appendFinalReport(status string, checklist release.Checklist, retryCount int, errText string) {
	if pr == nil {
		return
	}
	reportEvent := webFinalReportEvent(pr, status, checklist, retryCount, errText)
	if reportEvent != nil {
		pr.appendEvent(reportEvent)
		if data, _ := reportEvent["data"].(map[string]any); len(data) > 0 {
			files := webAuditMapList(data["changed_files"])
			if evt := webRunDiffSummaryArtifactEvent(pr, files); evt != nil {
				pr.appendEvent(evt)
			}
			if evt := webRunUnifiedDiffArtifactEvent(pr, webRunUnifiedDiffInputs(pr, files)); evt != nil {
				pr.appendEvent(evt)
			}
		}
	}
	if evt := webRunTimelineArtifactEvent(pr); evt != nil {
		pr.appendEvent(evt)
	}
	if evt := webRunValidationEvidenceArtifactEvent(pr, pr.eventSnapshot()); evt != nil {
		pr.appendEvent(evt)
	}
}

func webRunIDForRequest(reqID string) string {
	reqID = strings.TrimSpace(reqID)
	if reqID == "" {
		return ""
	}
	if strings.HasPrefix(reqID, "req_") {
		return "run_" + strings.TrimPrefix(reqID, "req_")
	}
	return "run_" + reqID
}

func webLocalPlanTaskRunStatus(events []map[string]any) string {
	for _, evt := range events {
		name, _ := evt["event"].(string)
		switch name {
		case "error":
			return "failed"
		case "abort", "exit":
			return "aborted"
		}
	}
	return "done"
}

func (s *webServer) recordRunSessionEvent(evt map[string]any) {
	if s == nil || s.app == nil || s.app.DB == nil || evt == nil {
		return
	}
	eventName, _ := evt["event"].(string)
	var eventType types.SessionEventType
	switch eventName {
	case "task_run":
		eventType = types.SessionEventTaskRun
	case "final_report":
		eventType = types.SessionEventRunReport
	case "run_artifact":
		eventType = types.SessionEventRunArtifact
	case "error":
		eventType = types.SessionEventError
	default:
		return
	}
	data := map[string]any{}
	switch raw := evt["data"].(type) {
	case map[string]any:
		for key, value := range raw {
			data[key] = value
		}
	case string:
		message := strings.TrimSpace(raw)
		if message == "" {
			return
		}
		data["message"] = message
	default:
		return
	}

	if sessionID, _ := evt["session_id"].(string); strings.TrimSpace(sessionID) != "" {
		if _, ok := data["session_id"]; !ok {
			data["session_id"] = strings.TrimSpace(sessionID)
		}
	}
	if runID, _ := evt["run_id"].(string); strings.TrimSpace(runID) != "" {
		if _, ok := data["run_id"]; !ok {
			data["run_id"] = strings.TrimSpace(runID)
		}
	}

	sessionID, _ := data["session_id"].(string)
	runID, _ := data["run_id"].(string)
	sessionID = strings.TrimSpace(sessionID)
	runID = strings.TrimSpace(runID)
	if sessionID == "" || runID == "" {
		return
	}
	if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  runID,
		Type:      eventType,
		Data:      data,
	}); err != nil {
		slog.Error("web.run.record_event_failed",
			"event", eventName,
			"session_id", sessionID,
			"run_id", runID,
			"error", err,
		)
	} else {
		s.clearSessionEventsCache(sessionID)
	}
}

func webSessionMessageCount(ws *webSession) int {
	if ws == nil {
		return 0
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return len(ws.messages)
}

func webStatusEvent(sessionID string, ws *webSession, running bool, extra map[string]any) map[string]any {
	data := map[string]any{
		"session_id":    sessionID,
		"running":       running,
		"message_count": webSessionMessageCount(ws),
		"updated_at":    time.Now().Unix(),
	}
	for key, val := range extra {
		data[key] = val
	}
	return map[string]any{"event": "status", "data": data}
}

func webStatusEventForHarness(sessionID string, ws *webSession, event harness.Event) map[string]any {
	switch event.Type {
	case harness.EventTurnStarted:
		if turn, ok := event.Data.(int); ok {
			return webStatusEvent(sessionID, ws, true, map[string]any{"turn": turn})
		}
	case harness.EventTurnComplete:
		return webStatusEvent(sessionID, ws, false, nil)
	case harness.EventToolCall, harness.EventToolResult:
		return webStatusEvent(sessionID, ws, true, nil)
	case harness.EventUsage:
		return webStatusEvent(sessionID, ws, true, nil)
	case harness.EventError, harness.EventBudgetExceeded:
		return webStatusEvent(sessionID, ws, false, nil)
	}
	return nil
}

func webStepEvent(status, title string) map[string]any {
	status = strings.TrimSpace(status)
	title = strings.TrimSpace(title)
	if status == "" || title == "" {
		return nil
	}
	return map[string]any{"event": "step_update", "data": map[string]any{
		"id":           fmt.Sprintf("step_%d", time.Now().UnixNano()),
		"status":       status,
		"title":        truncateForWebEvent(webRuntimeLogMessage(title), 160),
		"timestamp_ms": time.Now().UnixMilli(),
	}}
}

func webStepEventForHarness(event harness.Event) map[string]any {
	switch event.Type {
	case harness.EventTurnStarted:
		if turn, ok := event.Data.(int); ok {
			return webStepEvent("running", fmt.Sprintf("Turn %d", turn))
		}
	case harness.EventTurnComplete:
		return webStepEvent("complete", "Turn complete")
	case harness.EventToolCall:
		if td, ok := event.Data.(harness.ToolCallData); ok {
			return webStepEvent("running", "Run "+td.Name+": "+webToolTarget(td.Name, td.Input))
		}
	case harness.EventToolResult:
		if tr, ok := event.Data.(harness.ToolResultData); ok {
			status := "complete"
			if tr.IsError {
				status = "failed"
			}
			return webStepEvent(status, "Finish "+tr.Name+": "+webToolResultTarget(tr))
		}
	case harness.EventError:
		if errStr, ok := event.Data.(string); ok {
			return webStepEvent("failed", errStr)
		}
	}
	return nil
}

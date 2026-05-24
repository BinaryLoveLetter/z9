package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/harness"
)

func (pr *pollRequest) appendEvent(evt map[string]any) {
	if pr == nil || evt == nil {
		return
	}
	pr.mu.Lock()
	pr.events = append(pr.events, evt)
	pr.mu.Unlock()
	if pr.notifyCh != nil {
		select {
		case pr.notifyCh <- struct{}{}:
		default:
		}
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
		"title":        truncateForWebEvent(title, 160),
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

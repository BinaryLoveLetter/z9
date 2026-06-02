package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

var webRequestIDRE = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func validWebRequestID(reqID string) bool {
	return webRequestIDRE.MatchString(strings.TrimSpace(reqID))
}

func (s *webServer) handleStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	reqID := strings.TrimSpace(r.URL.Query().Get("request_id"))
	if !validWebRequestID(reqID) {
		http.Error(w, "invalid request_id", http.StatusBadRequest)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	val, ok := s.requests.Load(reqID)
	if !ok {
		fmt.Fprintf(w, "event: done\ndata: {}\n\n")
		flusher.Flush()
		return
	}

	pr := val.(*pollRequest)
	ctx := r.Context()
	after := 0

	// Send existing events first
	pr.mu.Lock()
	for i, evt := range pr.events {
		if i >= after {
			writeSSEEvent(w, evt)
		}
	}
	after = len(pr.events)
	pr.mu.Unlock()
	flusher.Flush()

	// Listen for new events via notifyCh
	// Use standard SSE heartbeat (30s interval) instead of 100ms ticker
	// Reference: Codex SSE heartbeat pattern
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pr.notifyCh:
			pr.mu.Lock()
			for i := after; i < len(pr.events); i++ {
				writeSSEEvent(w, pr.events[i])
			}
			after = len(pr.events)
			isDone := pr.done.Load()
			pr.mu.Unlock()
			flusher.Flush()
			if isDone {
				fmt.Fprintf(w, "event: done\ndata: {}\n\n")
				flusher.Flush()
				return
			}
		case <-heartbeat.C:
			// Send standard SSE heartbeat comment
			// This keeps the connection alive without triggering event handlers
			fmt.Fprintf(w, ":heartbeat\n\n")
			flusher.Flush()

			// Check if done
			pr.mu.Lock()
			isDone := pr.done.Load()
			hasNew := len(pr.events) > after
			pr.mu.Unlock()
			if isDone && !hasNew {
				fmt.Fprintf(w, "event: done\ndata: {}\n\n")
				flusher.Flush()
				return
			}
		}
	}
}

func writeSSEEvent(w io.Writer, evt map[string]any) {
	eventType, _ := evt["event"].(string)
	if eventType == "" {
		eventType = "message"
	}
	data, _ := json.Marshal(evt)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, data)
}

func (s *webServer) handlePoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	reqID := strings.TrimSpace(r.URL.Query().Get("request_id"))
	if !validWebRequestID(reqID) {
		webJSON(w, http.StatusBadRequest, map[string]any{"events": []any{}, "done": true, "error": "invalid request_id"})
		return
	}
	afterStr := r.URL.Query().Get("after")
	after := 0
	if afterStr != "" {
		fmt.Sscanf(afterStr, "%d", &after)
	}

	val, ok := s.requests.Load(reqID)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"events": []any{}, "done": true})
		return
	}

	pr := val.(*pollRequest)
	pr.mu.Lock()
	events := pr.events
	isDone := pr.done.Load()
	pr.mu.Unlock()

	var newEvents []map[string]any
	if after < len(events) {
		newEvents = events[after:]
	}

	if isDone && len(newEvents) == 0 {
		s.requests.Delete(reqID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"events": newEvents,
		"done":   isDone && after >= len(events),
		"next":   len(events),
	})
}

// ============================================================================
// handleAbort — POST 中止请求
// ============================================================================

func (s *webServer) handleAbort(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}
	var req struct {
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}

	if val, ok := s.requests.Load(req.RequestID); ok {
		pr := val.(*pollRequest)
		if pr.cancelFn != nil {
			pr.cancelFn()
		}
		s.recordRuntimeLog("abort", req.RequestID)
		pr.denyPendingPermissions("request aborted")
		if stepEvt := s.finishGoalStepRun(pr.metadata, context.Canceled); stepEvt != nil {
			pr.appendEvent(stepEvt)
		} else if goalEvt := s.pauseGoalFromRequest(pr); goalEvt != nil {
			pr.appendEvent(goalEvt)
		}
		if pr.sessionID != "" {
			pr.appendEvent(webStatusEvent(pr.sessionID, s.getSession(pr.sessionID), false, nil))
		}
		pr.done.Store(true)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *webServer) pauseGoalFromRequest(pr *pollRequest) map[string]any {
	if s == nil || s.app == nil || pr == nil || pr.metadata == nil {
		return nil
	}
	goalID, _ := pr.metadata["goal_id"].(string)
	if strings.TrimSpace(goalID) == "" {
		return nil
	}
	if err := s.app.pauseGoalFromMetadata(pr.metadata); err != nil {
		s.recordRuntimeLog("error", err.Error())
		return nil
	}
	return webGoalEventFromMetadata(pr.metadata, "paused")
}

func (s *webServer) handlePermission(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}

	var req struct {
		RequestID    string `json:"request_id"`
		PermissionID string `json:"permission_id"`
		Action       string `json:"action"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		webHTTPError(w, err, http.StatusBadRequest)
		return
	}

	val, ok := s.requests.Load(req.RequestID)
	if !ok {
		http.Error(w, "request not found", http.StatusNotFound)
		return
	}

	decision := types.PermissionDecision{Behavior: "deny", Reason: "denied by user"}
	cacheSession := false
	switch req.Action {
	case "allow":
		decision = types.PermissionDecision{Behavior: "allow", Reason: "approved by user"}
	case "allow_session":
		decision = types.PermissionDecision{Behavior: "allow", Reason: "approved for session by user"}
		cacheSession = true
	case "deny":
	default:
		http.Error(w, "invalid permission action", http.StatusBadRequest)
		return
	}

	pr := val.(*pollRequest)
	if !pr.resolvePermission(req.PermissionID, decision, cacheSession) {
		http.Error(w, "permission request not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

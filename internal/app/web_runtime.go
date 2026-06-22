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

var webSessionIDRE = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func validWebSessionID(sid string) bool {
	return webSessionIDRE.MatchString(strings.TrimSpace(sid))
}

func (s *webServer) handleStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	reqID := strings.TrimSpace(r.URL.Query().Get("request_id"))
	if !validWebRequestID(reqID) {
		webJSONError(w, http.StatusBadRequest, "invalid request_id")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		webJSONError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	val, ok := s.requests.Load(reqID)
	if !ok {
		_, _ = fmt.Fprintf(w, "event: done\ndata: {}\n\n")
		flusher.Flush()
		return
	}

	pr, ok := val.(*pollRequest)
	if !ok {
		_, _ = fmt.Fprintf(w, "event: done\ndata: {}\n\n")
		flusher.Flush()
		return
	}
	ctx := r.Context()
	after := 0

	pr.mu.Lock()
	pr.lastPollAt = time.Now()
	initialEvents := make([]map[string]any, len(pr.events))
	copy(initialEvents, pr.events)
	after = len(pr.events)
	pr.mu.Unlock()
	for _, evt := range initialEvents {
		writeSSEEvent(w, evt)
	}
	flusher.Flush()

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
				_, _ = fmt.Fprintf(w, "event: done\ndata: {}\n\n")
				flusher.Flush()
				return
			}
		case <-heartbeat.C:
			_, _ = fmt.Fprintf(w, ":heartbeat\n\n")
			flusher.Flush()

			pr.mu.Lock()
			isDone := pr.done.Load()
			hasNew := len(pr.events) > after
			pr.mu.Unlock()
			if isDone && !hasNew {
				_, _ = fmt.Fprintf(w, "event: done\ndata: {}\n\n")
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
	// 过滤换行符防止 SSE 事件注入
	eventType = strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, eventType)
	data, _ := json.Marshal(evt)
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, data)
}

func (s *webServer) handlePoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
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
		if _, err := fmt.Sscanf(afterStr, "%d", &after); err != nil {
			after = 0
		}
	}

	val, ok := s.requests.Load(reqID)
	if !ok {
		webJSON(w, http.StatusOK, map[string]any{"events": []any{}, "done": true})
		return
	}

	pr, ok := val.(*pollRequest)
	if !ok {
		webJSON(w, http.StatusOK, map[string]any{"events": []any{}, "done": true})
		return
	}
	pr.mu.Lock()
	events := pr.events
	isDone := pr.done.Load()
	pr.lastPollAt = time.Now()
	pr.mu.Unlock()

	var newEvents []map[string]any
	if after < len(events) {
		newEvents = events[after:]
	}

	if isDone && len(newEvents) == 0 {
		s.requests.Delete(reqID)
	}

	webJSON(w, http.StatusOK, map[string]any{
		"events": newEvents,
		"done":   isDone && after >= len(events),
		"next":   len(events),
	})
}

func (s *webServer) handleAbort(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	// 全局中间件限制 6MB，此处设置更严格的 64KB 限制
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64*1024))
	if err != nil {
		webJSONError(w, http.StatusBadRequest, webFriendlyError(err))
		return
	}
	var req struct {
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		webJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if val, ok := s.requests.Load(req.RequestID); ok {
		pr, ok := val.(*pollRequest)
		if !ok {
			webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}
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

	webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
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
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64*1024))
	if err != nil {
		webJSONError(w, http.StatusBadRequest, webFriendlyError(err))
		return
	}

	var req struct {
		RequestID    string `json:"request_id"`
		PermissionID string `json:"permission_id"`
		Action       string `json:"action"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		webJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}

	val, ok := s.requests.Load(req.RequestID)
	if !ok {
		webJSONError(w, http.StatusNotFound, "request not found")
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
		webJSONError(w, http.StatusBadRequest, "invalid permission action")
		return
	}

	pr, ok := val.(*pollRequest)
	if !ok {
		webJSONError(w, http.StatusNotFound, "request not found")
		return
	}
	if !pr.resolvePermission(req.PermissionID, decision, cacheSession) {
		webJSONError(w, http.StatusNotFound, "permission request not found")
		return
	}

	webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

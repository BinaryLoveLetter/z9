package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// permissionRequestTimeout 是权限请求的超时时间。
// 如果用户在此时长内未响应权限对话框，请求将自动拒绝。
const permissionRequestTimeout = 5 * time.Minute

func (ws *webSession) hasPermission(key string) bool {
	if ws == nil {
		return false
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.permissionAllows == nil {
		return false
	}
	_, ok := ws.permissionAllows[key]
	return ok
}

func (ws *webSession) allowPermission(key string) {
	if ws == nil || key == "" {
		return
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.permissionAllows == nil {
		ws.permissionAllows = make(map[string]struct{})
	}
	ws.permissionAllows[key] = struct{}{}
}

func (pr *pollRequest) registerPermission(req *webPermissionRequest) {
	if pr == nil || req == nil {
		return
	}
	pr.mu.Lock()
	if pr.permissions == nil {
		pr.permissions = make(map[string]*webPermissionRequest)
	}
	pr.permissions[req.id] = req
	pr.mu.Unlock()
}

func (pr *pollRequest) resolvePermission(id string, decision types.PermissionDecision, cacheSession bool) bool {
	if pr == nil || id == "" {
		return false
	}
	pr.mu.Lock()
	req, ok := pr.permissions[id]
	if ok {
		delete(pr.permissions, id)
	}
	pr.mu.Unlock()
	if !ok || req == nil {
		return false
	}
	if cacheSession && decision.Behavior == "allow" && req.allowSession != nil {
		if err := req.allowSession(req.sessionKey); err != nil {
			slog.Error("web.permission.save_session_approval_failed",
				"request_id", req.id,
				"session_key", req.sessionKey,
				"error", err,
			)
		}
	}
	pr.appendPermissionResolution(req, decision, cacheSession, "resolved")
	select {
	case req.response <- decision:
	default:
	}
	return true
}

func (pr *pollRequest) denyPendingPermissions(reason string) {
	if pr == nil {
		return
	}
	pr.mu.Lock()
	pending := make([]*webPermissionRequest, 0, len(pr.permissions))
	for id, req := range pr.permissions {
		pending = append(pending, req)
		delete(pr.permissions, id)
	}
	pr.mu.Unlock()

	for _, req := range pending {
		pr.appendPermissionResolution(req, types.PermissionDecision{Behavior: "deny", Reason: reason}, false, "canceled")
		select {
		case req.response <- types.PermissionDecision{Behavior: "deny", Reason: reason}:
		default:
		}
	}
}

func (pr *pollRequest) cancelPermission(id string, reason string) bool {
	if pr == nil || id == "" {
		return false
	}
	pr.mu.Lock()
	req, ok := pr.permissions[id]
	if ok {
		delete(pr.permissions, id)
	}
	pr.mu.Unlock()
	if !ok || req == nil {
		return false
	}
	pr.appendPermissionResolution(req, types.PermissionDecision{Behavior: "deny", Reason: reason}, false, "canceled")
	return true
}

func (pr *pollRequest) appendPermissionResolution(req *webPermissionRequest, decision types.PermissionDecision, cacheSession bool, status string) {
	if pr == nil || req == nil {
		return
	}
	if status == "" {
		status = "resolved"
	}
	action := decision.Behavior
	if cacheSession && decision.Behavior == "allow" {
		action = "allow_session"
	}
	pr.appendEvent(map[string]any{
		"event": "permission_resolved",
		"data": map[string]any{
			"id":      req.id,
			"status":  status,
			"action":  action,
			"reason":  webSafeEventString(decision.Reason),
			"allowed": decision.Behavior == "allow",
		},
	})
}

type webPermissionBroker struct {
	server    *webServer
	requestID string
	sessionID string
	pr        *pollRequest
	ws        *webSession
	store     webSessionPermissionStore
}

func newWebPermissionBroker(requestID string, sessionID string, pr *pollRequest, ws *webSession, store webSessionPermissionStore) *webPermissionBroker {
	return newWebPermissionBrokerWithServer(nil, requestID, sessionID, pr, ws, store)
}

func newWebPermissionBrokerWithServer(server *webServer, requestID string, sessionID string, pr *pollRequest, ws *webSession, store webSessionPermissionStore) *webPermissionBroker {
	return &webPermissionBroker{server: server, requestID: requestID, sessionID: sessionID, pr: pr, ws: ws, store: store}
}

func (b *webPermissionBroker) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if b == nil {
		return types.PermissionDecision{Behavior: "deny", Reason: "web permission broker unavailable"}
	}

	key := webPermissionKey(data)
	if b.ws != nil && b.ws.hasPermission(key) {
		return types.PermissionDecision{
			Behavior: "allow",
			Reason:   "allowed for session",
			Rule:     key,
		}
	}
	sessionID := b.sessionID
	if sessionID == "" {
		sessionID = data.SessionID
	}
	if b.store != nil && sessionID != "" {
		allowed, err := b.store.HasSessionPermission(sessionID, key)
		if err != nil {
			slog.Error("web.permission.load_session_approval_failed",
				"request_id", b.requestID,
				"session_id", sessionID,
				"session_key", key,
				"error", err,
			)
		} else if allowed {
			if b.ws != nil {
				b.ws.allowPermission(key)
			}
			return types.PermissionDecision{
				Behavior: "allow",
				Reason:   "allowed for session",
				Rule:     key,
			}
		}
	}

	req := &webPermissionRequest{
		id:         fmt.Sprintf("perm_%d", reqCounter.Add(1)),
		data:       data,
		sessionKey: key,
		response:   make(chan types.PermissionDecision, 1),
	}
	req.allowSession = func(key string) error {
		if b.ws != nil {
			b.ws.allowPermission(key)
		}
		if b.store != nil && sessionID != "" {
			return b.store.SaveSessionPermission(sessionID, key)
		}
		return nil
	}
	if b.pr != nil {
		b.pr.registerPermission(req)
		b.pr.appendEvent(map[string]any{
			"event": "permission",
			"data": map[string]any{
				"request_id": b.requestID,
				"id":         req.id,
				"tool_name":  data.ToolName,
				"reason":     webSafeEventString(data.Reason),
				"rule":       webSafeEventString(data.Rule),
				"input":      webSafeEventValue(data.Input),
				"preview":    webSafeEventString(webPermissionPreview(data)),
				"diff":       webSafePermissionDiff(webPermissionDiffFor(data)),
			},
		})
	}
	if b.server != nil {
		b.server.recordRuntimeLog("permission", data.ToolName)
	}

	select {
	case decision := <-req.response:
		return decision
	case <-time.After(permissionRequestTimeout):
		if b.pr != nil {
			b.pr.cancelPermission(req.id, "permission request timed out")
		}
		return types.PermissionDecision{Behavior: "deny", Reason: "permission request timed out"}
	case <-ctx.Done():
		if b.pr != nil {
			b.pr.cancelPermission(req.id, "permission request canceled")
		}
		return types.PermissionDecision{Behavior: "deny", Reason: "permission request canceled"}
	}
}

func webPermissionKey(data types.PermissionRequestData) string {
	payload := map[string]any{
		"tool":   data.ToolName,
		"input":  data.Input,
		"reason": data.Reason,
		"rule":   data.Rule,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return data.ToolName
	}
	return string(raw)
}

func webPermissionPreview(data types.PermissionRequestData) string {
	switch data.ToolName {
	case "write":
		if content, ok := data.Input["content"]; ok {
			return fmt.Sprintf("%v", content)
		}
	case "edit":
		return fmt.Sprintf("old=%v\nnew=%v", data.Input["old_string"], data.Input["new_string"])
	case "patch":
		return fmt.Sprintf("old=%v\nnew=%v", data.Input["old_lines"], data.Input["new_lines"])
	case "bash":
		if command, ok := data.Input["command"]; ok {
			s := fmt.Sprintf("%v", command)
			if len(s) > 120 {
				s = s[:117] + "..."
			}
			return s
		}
	}
	if reason := strings.TrimSpace(data.Reason); reason != "" {
		return reason
	}
	return fmt.Sprintf("%+v", data.Input)
}

func webPermissionDiffFor(data types.PermissionRequestData) *webPermissionDiff {
	file := webInputString(data.Input, "file_path")
	switch data.ToolName {
	case "write":
		content := webInputString(data.Input, "content")
		lines, truncated := webDiffLines("add", splitWebLines(content), webPermissionDiffLineLimit)
		return &webPermissionDiff{
			File:      file,
			Kind:      "write",
			Summary:   fmt.Sprintf("write %d line(s)", len(splitWebLines(content))),
			Lines:     lines,
			Truncated: truncated,
		}
	case "edit":
		oldLines := splitWebLines(webInputString(data.Input, "old_string"))
		newLines := splitWebLines(webInputString(data.Input, "new_string"))
		lines, truncated := webReplaceDiffLines(oldLines, newLines)
		return &webPermissionDiff{
			File:      file,
			Kind:      "edit",
			Summary:   fmt.Sprintf("replace %d line(s) with %d line(s)", len(oldLines), len(newLines)),
			Lines:     lines,
			Truncated: truncated,
		}
	case "patch":
		oldLines := webInputStringSlice(data.Input, "old_lines")
		newLines := webInputStringSlice(data.Input, "new_lines")
		lines, truncated := webReplaceDiffLines(oldLines, newLines)
		if ctx := webInputString(data.Input, "change_context"); ctx != "" {
			contextLine := webPermissionDiffLine{Type: "context", Text: "@@ " + ctx}
			lines = append([]webPermissionDiffLine{contextLine}, lines...)
		}
		return &webPermissionDiff{
			File:      file,
			Kind:      "patch",
			Summary:   fmt.Sprintf("patch %d line(s) to %d line(s)", len(oldLines), len(newLines)),
			Lines:     lines,
			Truncated: truncated,
		}
	default:
		return nil
	}
}

func webInputString(input map[string]any, key string) string {
	if input == nil {
		return ""
	}
	if val, ok := input[key]; ok && val != nil {
		return fmt.Sprintf("%v", val)
	}
	return ""
}

func webInputStringSlice(input map[string]any, key string) []string {
	if input == nil {
		return nil
	}
	val, ok := input[key]
	if !ok || val == nil {
		return nil
	}
	switch v := val.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, fmt.Sprintf("%v", item))
		}
		return out
	default:
		return splitWebLines(fmt.Sprintf("%v", val))
	}
}

func splitWebLines(text string) []string {
	if text == "" {
		return []string{""}
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func webReplaceDiffLines(oldLines, newLines []string) ([]webPermissionDiffLine, bool) {
	lines := make([]webPermissionDiffLine, 0, len(oldLines)+len(newLines))
	for _, line := range oldLines {
		lines = append(lines, webPermissionDiffLine{Type: "remove", Text: line})
	}
	for _, line := range newLines {
		lines = append(lines, webPermissionDiffLine{Type: "add", Text: line})
	}
	return webLimitDiffLines(lines, webPermissionDiffLineLimit)
}

func webDiffLines(kind string, raw []string, limit int) ([]webPermissionDiffLine, bool) {
	lines := make([]webPermissionDiffLine, 0, len(raw))
	for _, line := range raw {
		lines = append(lines, webPermissionDiffLine{Type: kind, Text: line})
	}
	return webLimitDiffLines(lines, limit)
}

func webLimitDiffLines(lines []webPermissionDiffLine, limit int) ([]webPermissionDiffLine, bool) {
	if limit <= 0 || len(lines) <= limit {
		return lines, false
	}
	return append([]webPermissionDiffLine(nil), lines[:limit]...), true
}

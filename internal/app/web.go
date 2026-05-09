package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/z9-ai/z9/internal/commands"
	"github.com/z9-ai/z9/internal/config"
	"github.com/z9-ai/z9/internal/harness"
	"github.com/z9-ai/z9/internal/types"
)

type webServer struct {
	app      *App
	cfg      *config.Config
	sessions sync.Map
	requests sync.Map
}

type webSession struct {
	mu               sync.Mutex
	messages         []types.Message
	permissionAllows map[string]struct{}
}

type pollRequest struct {
	events      []map[string]any
	permissions map[string]*webPermissionRequest
	done        atomic.Bool
	mu          sync.Mutex
	cancelFn    context.CancelFunc
}

type webPermissionRequest struct {
	id           string
	data         types.PermissionRequestData
	sessionKey   string
	response     chan types.PermissionDecision
	allowSession func(string)
}

type webStartPlan struct {
	runHarness      bool
	messages        []types.Message
	events          []map[string]any
	updateSession   bool
	sessionMessages []types.Message
}

var reqCounter atomic.Int64

func RunWeb(ctx context.Context, a *App, cfg *config.Config) error {
	srv := &webServer{app: a, cfg: cfg}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/start", srv.handleStart)
	mux.HandleFunc("/api/poll", srv.handlePoll)
	mux.HandleFunc("/api/abort", srv.handleAbort)
	mux.HandleFunc("/api/permission", srv.handlePermission)
	mux.HandleFunc("/api/sessions", srv.handleSessions)
	mux.HandleFunc("/api/status", srv.handleStatus)
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", srv.handleIndex)

	addr := ":9876"
	fmt.Printf("Z9 Web: http://localhost%s\n", addr)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		<-ctx.Done()
		server.Close()
	}()

	return server.ListenAndServe()
}

func (s *webServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	io.WriteString(w, chatPage)
}

func (s *webServer) handleSessions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	type sessInfo struct {
		ID    string `json:"id"`
		Count int    `json:"count"`
	}
	var list []sessInfo
	s.sessions.Range(func(key, val any) bool {
		ws := val.(*webSession)
		ws.mu.Lock()
		count := len(ws.messages)
		ws.mu.Unlock()
		list = append(list, sessInfo{ID: key.(string), Count: count})
		return true
	})
	json.NewEncoder(w).Encode(list)
}

func (s *webServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type commandInfo struct {
		Name         string `json:"name"`
		Description  string `json:"description"`
		Type         string `json:"type"`
		Category     string `json:"category"`
		ArgumentHint string `json:"argument_hint"`
		WhenToUse    string `json:"when_to_use"`
		Priority     int    `json:"priority"`
	}
	type statusInfo struct {
		Model          string        `json:"model"`
		Provider       string        `json:"provider"`
		WorkingDir     string        `json:"working_dir"`
		PermissionMode string        `json:"permission_mode"`
		SandboxLevel   string        `json:"sandbox_level"`
		MaxTurns       int           `json:"max_turns"`
		Commands       []commandInfo `json:"commands"`
	}

	out := statusInfo{
		Model:          "unknown",
		Provider:       "unknown",
		PermissionMode: "default",
		SandboxLevel:   "unknown",
	}
	if s.cfg != nil {
		if s.cfg.WorkingDir != "" {
			out.WorkingDir = s.cfg.WorkingDir
		}
		if s.cfg.DefaultModel != "" {
			out.Model = string(s.cfg.DefaultModel)
		}
		if s.cfg.DefaultProvider != "" {
			out.Provider = string(s.cfg.DefaultProvider)
		}
		if s.cfg.PermissionMode != "" {
			out.PermissionMode = string(s.cfg.PermissionMode)
		}
		if s.cfg.MaxTurns > 0 {
			out.MaxTurns = s.cfg.MaxTurns
		}
		if s.cfg.SandboxEnabled {
			out.SandboxLevel = "enabled"
		} else {
			out.SandboxLevel = "disabled"
		}
	}
	if s.app != nil && s.app.CommandServices != nil {
		svc := s.app.CommandServices
		out.Model = string(svc.DefaultModel)
		out.Provider = string(svc.DefaultProvider)
		out.WorkingDir = svc.WorkingDir
		out.PermissionMode = string(svc.PermissionMode)
		out.SandboxLevel = svc.SandboxLevel
		out.MaxTurns = svc.MaxTurns
	}
	if s.app != nil && s.app.SandboxManager != nil {
		out.SandboxLevel = s.app.SandboxManager.Level().String()
	}
	if s.app != nil && s.app.CommandRegistry != nil {
		for _, def := range s.app.CommandRegistry.List() {
			out.Commands = append(out.Commands, commandInfo{
				Name:         def.Name,
				Description:  def.Description,
				Type:         string(def.Type),
				Category:     string(def.Category),
				ArgumentHint: def.ArgumentHint,
				WhenToUse:    def.WhenToUse,
				Priority:     def.Priority,
			})
		}
	}

	json.NewEncoder(w).Encode(out)
}

func (s *webServer) getSession(id string) *webSession {
	if val, ok := s.sessions.Load(id); ok {
		return val.(*webSession)
	}
	ws := &webSession{permissionAllows: make(map[string]struct{})}
	s.sessions.Store(id, ws)
	return ws
}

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

func (pr *pollRequest) appendEvent(evt map[string]any) {
	if pr == nil || evt == nil {
		return
	}
	pr.mu.Lock()
	pr.events = append(pr.events, evt)
	pr.mu.Unlock()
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
		req.allowSession(req.sessionKey)
	}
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
		select {
		case req.response <- types.PermissionDecision{Behavior: "deny", Reason: reason}:
		default:
		}
	}
}

type webPermissionBroker struct {
	requestID string
	pr        *pollRequest
	ws        *webSession
}

func newWebPermissionBroker(requestID string, pr *pollRequest, ws *webSession) *webPermissionBroker {
	return &webPermissionBroker{requestID: requestID, pr: pr, ws: ws}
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

	req := &webPermissionRequest{
		id:         fmt.Sprintf("perm_%d", reqCounter.Add(1)),
		data:       data,
		sessionKey: key,
		response:   make(chan types.PermissionDecision, 1),
	}
	if b.ws != nil {
		req.allowSession = b.ws.allowPermission
	}
	if b.pr != nil {
		b.pr.registerPermission(req)
		b.pr.appendEvent(map[string]any{
			"event": "permission",
			"data": map[string]any{
				"request_id": b.requestID,
				"id":         req.id,
				"tool_name":  data.ToolName,
				"reason":     data.Reason,
				"rule":       data.Rule,
				"input":      data.Input,
				"preview":    webPermissionPreview(data),
			},
		})
	}

	select {
	case decision := <-req.response:
		return decision
	case <-ctx.Done():
		return types.PermissionDecision{Behavior: "deny", Reason: "permission request canceled"}
	}
}

func webPermissionKey(data types.PermissionRequestData) string {
	payload := map[string]any{
		"tool":  data.ToolName,
		"input": data.Input,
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

// ============================================================================
// handleStart — POST 启动一次 AI 对话，返回 request_id
// 前端拿到 request_id 后通过 GET /api/poll 轮询获取事件
// ============================================================================

func (s *webServer) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req struct {
		Message   string `json:"message"`
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.SessionID == "" {
		req.SessionID = "default"
	}

	log.Printf("[start] session=%s msg=%q", req.SessionID, req.Message)

	ws := s.getSession(req.SessionID)
	ws.mu.Lock()
	plan := s.planWebStart(req.SessionID, ws, req.Message)
	ws.mu.Unlock()

	reqID := fmt.Sprintf("req_%d", reqCounter.Add(1))
	ctx, cancel := context.WithCancel(context.Background())
	pr := &pollRequest{cancelFn: cancel}
	s.requests.Store(reqID, pr)

	if !plan.runHarness {
		if plan.updateSession {
			ws.mu.Lock()
			ws.messages = plan.sessionMessages
			ws.mu.Unlock()
			s.sessions.Store(req.SessionID, ws)
		}
		for _, evt := range plan.events {
			pr.appendEvent(evt)
		}
		pr.done.Store(true)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"request_id": reqID})
		log.Printf("[start] created req=%s", reqID)
		return
	}

	h, _, err := s.app.NewHarness(nil, s.app.Config.MaxTurns)
	if err != nil {
		log.Printf("[start] NewHarness error: %v", err)
		s.requests.Delete(reqID)
		cancel()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.SetPermissionRequester(newWebPermissionBroker(reqID, pr, ws))

	go func() {
		defer func() {
			pr.done.Store(true)
			log.Printf("[start] req=%s done", reqID)
		}()

		go func() {
			defer h.CloseEvents()
			msgs, runErr := h.Run(ctx, plan.messages)
			if runErr != nil {
				pr.appendEvent(map[string]any{"event": "error", "data": runErr.Error()})
			} else {
				ws.mu.Lock()
				ws.messages = msgs
				ws.mu.Unlock()
				s.sessions.Store(req.SessionID, ws)
			}
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-h.Events():
				if !ok {
					return
				}
				evt := harnessEventToMap(event)
				if evt != nil {
					pr.appendEvent(evt)
				}
			}
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"request_id": reqID})
	log.Printf("[start] created req=%s", reqID)
}

// ============================================================================
// handlePoll — GET 轮询获取事件
// 参数: ?request_id=xxx&after=0  (after 是上次已消费的事件索引)
// ============================================================================

func (s *webServer) planWebStart(sessionID string, ws *webSession, input string) webStartPlan {
	messages := make([]types.Message, len(ws.messages))
	copy(messages, ws.messages)

	makeUserMessage := func(text string) types.Message {
		return types.Message{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: text}},
		}
	}

	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "/") {
		return webStartPlan{
			runHarness: true,
			messages:   append(messages, makeUserMessage(input)),
		}
	}

	command, args, ok := s.parseWebSlashCommand(trimmed)
	if !ok {
		return webStartPlan{
			events: []map[string]any{{"event": "error", "data": "command system is not initialized"}},
		}
	}
	if command == nil {
		name := trimmed
		if fields := strings.Fields(trimmed); len(fields) > 0 {
			name = fields[0]
		}
		return webStartPlan{
			events: []map[string]any{{"event": "error", "data": fmt.Sprintf("unknown command: %s", name)}},
		}
	}

	result, err := command.Handler.Handle(context.Background(), args, s.webCommandContext(sessionID, ws, messages))
	if err != nil {
		return webStartPlan{
			events: []map[string]any{{"event": "error", "data": fmt.Sprintf("command failed: %v", err)}},
		}
	}

	if command.Def.Type == commands.PromptCommand && result.Content != "" {
		return webStartPlan{
			runHarness: true,
			messages:   append(messages, makeUserMessage(result.Content)),
		}
	}

	events := make([]map[string]any, 0, 3)
	updateSession := false
	sessionMessages := messages
	if clear, _ := result.Metadata["clear"].(bool); clear {
		events = append(events, map[string]any{"event": "clear", "data": true})
		sessionMessages = nil
		updateSession = true
	}
	if result.Content != "" && result.Action != commands.ActionCompact {
		events = append(events,
			map[string]any{"event": "delta", "data": result.Content},
			map[string]any{"event": "content_done", "data": result.Content},
		)
	}
	if result.Action == commands.ActionCompact {
		events = append(events, map[string]any{"event": "compact", "data": result.Content})
	}
	return webStartPlan{
		events:          events,
		updateSession:   updateSession,
		sessionMessages: sessionMessages,
	}
}

func (s *webServer) parseWebSlashCommand(input string) (*commands.Command, []string, bool) {
	if s.app == nil || s.app.CommandRegistry == nil {
		return nil, nil, false
	}
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, nil, true
	}
	cmd, ok := s.app.CommandRegistry.Get(fields[0])
	if !ok {
		return nil, fields[1:], true
	}
	return cmd, fields[1:], true
}

func (s *webServer) webCommandContext(sessionID string, ws *webSession, messages []types.Message) commands.CommandContext {
	workingDir := ""
	services := (*commands.ServiceContext)(nil)
	if s.app != nil {
		if s.app.CommandServices != nil {
			svcCopy := *s.app.CommandServices
			services = &svcCopy
		}
		if s.app.Config != nil {
			workingDir = s.app.Config.WorkingDir
		}
	}
	if services != nil {
		if services.WorkingDir != "" {
			workingDir = services.WorkingDir
		}
		services.OnCompact = func() error {
			return s.compactWebSession(sessionID, ws)
		}
	}
	return commands.CommandContext{
		SessionID:  sessionID,
		WorkingDir: workingDir,
		Messages:   messages,
		Services:   services,
	}
}

func (s *webServer) compactWebSession(sessionID string, ws *webSession) error {
	if ws == nil {
		ws = s.getSession(sessionID)
	}
	if len(ws.messages) == 0 {
		return nil
	}
	summary := types.Message{
		Role: types.RoleSystem,
		Parts: []types.ContentPart{types.TextContent{
			Text: summarizeWebMessages(ws.messages),
		}},
	}
	keepFrom := webCompactKeepFrom(ws.messages, 5)
	recent := append([]types.Message(nil), ws.messages[keepFrom:]...)
	ws.messages = append([]types.Message{summary}, recent...)
	s.sessions.Store(sessionID, ws)
	return nil
}

func webCompactKeepFrom(messages []types.Message, keepUsers int) int {
	if keepUsers <= 0 {
		return len(messages)
	}
	userCount := 0
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == types.RoleUser {
			userCount++
			if userCount >= keepUsers {
				return i
			}
		}
	}
	return len(messages)
}

func summarizeWebMessages(messages []types.Message) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[context compact summary]\n%d earlier messages were compacted.\n", len(messages)))
	for i, msg := range messages {
		if i >= 8 {
			sb.WriteString("...\n")
			break
		}
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				content := text.Text
				if len(content) > 160 {
					content = content[:160] + "..."
				}
				sb.WriteString(fmt.Sprintf("[%s] %s\n", msg.Role, content))
			}
		}
	}
	return sb.String()
}

func (s *webServer) handlePoll(w http.ResponseWriter, r *http.Request) {
	reqID := r.URL.Query().Get("request_id")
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

	body, _ := io.ReadAll(r.Body)
	var req struct {
		RequestID string `json:"request_id"`
	}
	json.Unmarshal(body, &req)

	if val, ok := s.requests.Load(req.RequestID); ok {
		pr := val.(*pollRequest)
		if pr.cancelFn != nil {
			pr.cancelFn()
		}
		pr.denyPendingPermissions("request aborted")
		pr.done.Store(true)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *webServer) handlePermission(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req struct {
		RequestID    string `json:"request_id"`
		PermissionID string `json:"permission_id"`
		Action       string `json:"action"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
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

// ============================================================================
// 事件转换
// ============================================================================

func harnessEventToMap(event harness.Event) map[string]any {
	switch event.Type {
	case harness.EventTurnStarted:
		if turn, ok := event.Data.(int); ok {
			return map[string]any{"event": "turn_start", "data": map[string]int{"turn": turn}}
		}
	case harness.EventTurnComplete:
		return map[string]any{"event": "turn_done", "data": "{}"}
	case harness.EventContentDelta:
		if delta, ok := event.Data.(string); ok {
			return map[string]any{"event": "delta", "data": delta}
		}
	case harness.EventContentDone:
		if text, ok := event.Data.(string); ok {
			return map[string]any{"event": "content_done", "data": text}
		}
	case harness.EventToolCall:
		if td, ok := event.Data.(harness.ToolCallData); ok {
			return map[string]any{"event": "tool", "data": map[string]any{
				"id": td.ID, "name": td.Name, "input": td.Input, "status": td.Status,
			}}
		}
	case harness.EventToolResult:
		if tr, ok := event.Data.(harness.ToolResultData); ok {
			return map[string]any{"event": "tool_result", "data": map[string]any{
				"name": tr.Name, "content": tr.Content, "isError": tr.IsError,
				"callId": tr.CallID, "file": tr.File,
			}}
		}
	case harness.EventError:
		if errStr, ok := event.Data.(string); ok {
			return map[string]any{"event": "error", "data": errStr}
		}
	case harness.EventBudgetExceeded:
		return map[string]any{"event": "budget", "data": "budget exceeded"}
	case harness.EventCompact:
		if info, ok := event.Data.(string); ok {
			return map[string]any{"event": "compact", "data": info}
		}
	case harness.EventThinking:
		if delta, ok := event.Data.(string); ok {
			return map[string]any{"event": "thinking", "data": delta}
		}
	case harness.EventUsage:
		if u, ok := event.Data.(harness.UsageData); ok {
			return map[string]any{"event": "usage", "data": map[string]any{
				"input": u.InputTokens, "output": u.OutputTokens,
			}}
		}
	}
	return nil
}

// ============================================================================
// 前端页面
// ============================================================================

const chatPage = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Z9 AI</title>
<style>
:root{--bg:#0d1117;--bg2:#161b22;--bg3:#21262d;--border:#30363d;--text:#c9d1d9;--text2:#8b949e;--accent:#58a6ff;--green:#3fb950;--red:#f85149;--orange:#d2991d;--purple:#a371f7;--radius:8px;--font:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;--mono:'Consolas','Courier New',monospace}
*{margin:0;padding:0;box-sizing:border-box}
html{width:100%;height:100%;overflow:hidden}
body{font-family:var(--font);background:var(--bg);color:var(--text);width:100vw;height:100vh;display:flex;flex-direction:column;overflow:hidden}
.header{background:var(--bg2);border-bottom:1px solid var(--border);padding:0 16px;height:44px;display:flex;align-items:center;justify-content:space-between;gap:12px;flex-shrink:0}
.logo{font-size:18px;font-weight:700;color:var(--accent);flex:0 0 auto}.logo span{color:var(--text2);font-weight:400}
.header-right{display:flex;align-items:center;justify-content:flex-end;gap:6px;min-width:0;overflow:hidden;flex:1}
.badge{display:flex;align-items:center;gap:5px;padding:3px 10px;border-radius:12px;font-size:11px;background:var(--bg3);border:1px solid var(--border);white-space:nowrap;max-width:260px;overflow:hidden;text-overflow:ellipsis}
.main{flex:1;display:grid;grid-template-columns:260px minmax(0,1fr) 340px;overflow:hidden;min-height:0}
.sidebar{background:var(--bg2);border-right:1px solid var(--border);display:flex;flex-direction:column;min-width:0}
.sidebar-hd{padding:12px 16px;border-bottom:1px solid var(--border);font-size:11px;font-weight:600;text-transform:uppercase;color:var(--text2);display:flex;align-items:center;justify-content:space-between}
.sidebar-list{flex:1;overflow-y:auto;padding:4px}
.si{padding:8px 12px;border-radius:6px;cursor:pointer;font-size:13px;margin:2px 4px;display:flex;align-items:center;gap:8px;color:var(--text2)}.si:hover{background:var(--bg3);color:var(--text)}.si.active{background:var(--bg3);color:var(--text);border:1px solid var(--border)}
.si span:first-child{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.si .sc{margin-left:auto;font-size:11px;color:var(--text2);font-family:var(--mono)}
.side-act{display:flex;align-items:center;gap:6px}.icon{width:24px;height:24px;border:1px solid var(--border);border-radius:6px;background:var(--bg3);color:var(--text2);cursor:pointer;font-size:14px;line-height:1}.icon:hover{border-color:var(--accent);color:var(--text)}
.chat{flex:1;display:flex;flex-direction:column;min-width:0}
.quickbar{display:flex;align-items:center;gap:8px;padding:8px 16px;background:var(--bg2);border-bottom:1px solid var(--border);min-height:42px;overflow-x:auto;flex-shrink:0}.quickbar .qt{font-size:11px;font-weight:600;text-transform:uppercase;color:var(--text2);white-space:nowrap}#quickList{display:flex;align-items:center;gap:8px;flex-wrap:wrap}.qbtn{border:1px solid var(--border);background:var(--bg3);color:var(--text);border-radius:6px;padding:5px 9px;font-size:12px;cursor:pointer;white-space:nowrap}.qbtn:hover{border-color:var(--accent);color:#fff}
.inspector{background:var(--bg2);border-left:1px solid var(--border);display:flex;flex-direction:column;overflow-y:auto;min-width:0}.sec{border-bottom:1px solid var(--border);padding:12px 14px}.sec-hd{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:10px;font-size:11px;font-weight:700;text-transform:uppercase;color:var(--text2);letter-spacing:0}.kv{display:grid;gap:8px}.kv-row{display:grid;grid-template-columns:92px minmax(0,1fr);gap:10px;align-items:start;font-size:12px}.kv-k{color:var(--text2)}.kv-v{color:var(--text);font-family:var(--mono);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.kv-v.wrap{white-space:normal;word-break:break-all}.metric-grid{display:grid;grid-template-columns:1fr 1fr;gap:8px}.metric{border:1px solid var(--border);border-radius:6px;padding:8px;background:var(--bg)}.metric .m-k{font-size:11px;color:var(--text2);margin-bottom:4px}.metric .m-v{font-size:13px;font-family:var(--mono);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.cmd-list{display:flex;flex-direction:column;gap:8px}.cmd-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:6px}.cmd-top{display:flex;align-items:center;gap:8px}.cmd-name{font-family:var(--mono);font-size:12px;color:var(--accent)}.cmd-type{margin-left:auto;font-size:10px;color:var(--text2);border:1px solid var(--border);border-radius:999px;padding:1px 6px}.cmd-desc{font-size:12px;color:var(--text2);line-height:1.45}.cmd-actions{display:flex;gap:6px}.mini{border:1px solid var(--border);background:var(--bg3);color:var(--text);border-radius:6px;padding:4px 8px;font-size:11px;cursor:pointer}.mini:hover{border-color:var(--accent)}.mini.primary{background:var(--accent);border-color:var(--accent);color:#fff}.empty{font-size:12px;color:var(--text2);line-height:1.5}
.msgs{flex:1;overflow-y:auto;padding:16px 24px}
.welcome{display:flex;flex-direction:column;align-items:center;justify-content:center;height:100%;text-align:center;gap:16px}
.welcome h2{font-size:24px;font-weight:600}.welcome p{color:var(--text2);font-size:14px;max-width:400px;line-height:1.6}
.hints{display:flex;flex-wrap:wrap;gap:8px;justify-content:center;max-width:480px;margin-top:8px}
.hint{padding:6px 14px;border-radius:16px;font-size:13px;background:var(--bg3);border:1px solid var(--border);cursor:pointer;color:var(--text2)}.hint:hover{background:var(--accent);color:#fff;border-color:var(--accent)}
.mb{margin-bottom:16px;animation:fadeIn .2s ease}
.mb.user{display:flex;justify-content:flex-end}
.mb.user .ct{max-width:75%;background:var(--bg3);border:1px solid var(--border);border-radius:var(--radius);padding:10px 14px;font-size:14px;line-height:1.55}
.mb.asst{max-width:90%}
.mb.asst .ct{font-size:14px;line-height:1.6}.mb.asst .ct p{margin:6px 0}.mb.asst .ct a{color:var(--accent)}.mb.asst .ct blockquote{border-left:3px solid var(--border);padding-left:12px;color:var(--text2);margin:8px 0}
.code-block{position:relative;margin:10px 0;border:1px solid var(--border);border-radius:var(--radius);overflow:hidden}
.code-block .lang{position:absolute;top:0;right:0;padding:2px 8px;font-size:11px;color:var(--text2);background:rgba(0,0,0,.3);font-family:var(--mono)}
.code-block .cpb{position:absolute;top:4px;right:50px;padding:2px 8px;font-size:11px;color:var(--text2);background:rgba(0,0,0,.3);border:none;border-radius:4px;cursor:pointer;opacity:0;transition:opacity .15s}
.code-block:hover .cpb{opacity:1}
.code-block pre{margin:0;padding:14px 16px;overflow-x:auto;font-family:var(--mono);font-size:13px;line-height:1.5;background:#0d1117}
.code-block pre code{background:transparent;padding:0}
.ic{font-family:var(--mono);font-size:13px;padding:2px 6px;border-radius:4px;background:var(--bg3);border:1px solid var(--border)}
.tc{margin:8px 0;border:1px solid var(--border);border-radius:var(--radius);overflow:hidden;max-width:95%}
.tc-hd{display:flex;align-items:center;gap:8px;padding:8px 12px;background:var(--bg3);cursor:pointer;font-size:13px;font-weight:500;user-select:none}
.tc-hd .nm{color:var(--accent)}.tc-hd .dt{color:var(--text2);font-family:var(--mono);font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1}
.tc-hd .ch{color:var(--text2);font-size:12px;transition:transform .2s}
.tc-bd{display:none;padding:10px 14px;font-size:13px;line-height:1.55;color:var(--text2);max-height:300px;overflow-y:auto;background:var(--bg)}
.tc.open .tc-bd{display:block}.tc.open .ch{transform:rotate(90deg)}
.tc.call{border-left:3px solid var(--accent)}.tc.result{border-left:3px solid var(--green)}.tc.err{border-left:3px solid var(--red)}
.tc .sp{display:inline-block;width:14px;height:14px;border:2px solid var(--border);border-top-color:var(--accent);border-radius:50%;animation:spin .6s linear infinite;vertical-align:middle;margin-right:6px}
.tc-bd pre{font-family:var(--mono);font-size:12px;margin:0;white-space:pre-wrap;word-break:break-all}
.perm{border-left:3px solid var(--orange)}.perm .tc-bd{display:block}.perm-actions{display:flex;gap:8px;flex-wrap:wrap;margin-top:10px}.perm-actions button{padding:6px 10px;border:1px solid var(--border);border-radius:6px;background:var(--bg3);color:var(--text);cursor:pointer;font-size:12px}.perm-actions button:hover{border-color:var(--accent)}.perm-actions button.deny:hover{border-color:var(--red);color:var(--red)}.perm-res{margin-top:8px;font-size:12px;color:var(--text2)}
.tb{display:flex;align-items:center;gap:10px;margin:14px 0;color:var(--text2)}.tb::before,.tb::after{content:'';flex:1;height:1px;background:var(--border)}.tb span{font-size:11px;font-weight:600;white-space:nowrap}
.eb{background:rgba(248,81,73,.08);border:1px solid rgba(248,81,73,.3);border-radius:var(--radius);padding:10px 14px;margin:8px 0;font-size:13px;color:var(--red)}
.thk{margin:6px 0;border:1px solid var(--border);border-radius:var(--radius);overflow:hidden}
.thk-hd{padding:6px 12px;background:var(--bg3);cursor:pointer;font-size:12px;color:var(--text2);display:flex;align-items:center;gap:6px;user-select:none}
.thk-bd{display:none;padding:8px 14px;font-size:13px;color:var(--text2);line-height:1.55;background:var(--bg);font-style:italic;max-height:250px;overflow-y:auto}
.thk.open .thk-bd{display:block}
.ia{background:var(--bg2);border-top:1px solid var(--border);padding:12px 16px;display:flex;gap:10px;align-items:flex-end;flex-shrink:0}
.ia textarea{flex:1;background:var(--bg);border:1px solid var(--border);border-radius:var(--radius);padding:10px 14px;color:var(--text);font-size:14px;font-family:var(--font);resize:none;min-height:40px;max-height:150px;outline:none;line-height:1.5}.ia textarea:focus{border-color:var(--accent)}.ia textarea::placeholder{color:var(--border)}
.btn{padding:8px 18px;border:none;border-radius:var(--radius);font-size:14px;font-weight:600;cursor:pointer;white-space:nowrap}
.btn-p{background:var(--accent);color:#fff}.btn-p:hover{filter:brightness(1.15)}.btn-p:disabled{opacity:.35;cursor:not-allowed}
.btn-d{background:var(--red);color:#fff}.btn-d:hover{filter:brightness(1.15)}
.sb{background:var(--bg2);border-top:1px solid var(--border);padding:4px 16px;display:flex;align-items:center;gap:16px;font-size:11px;color:var(--text2);flex-shrink:0}
.dbg{position:fixed;bottom:40px;right:8px;background:var(--bg3);border:1px solid var(--border);border-radius:6px;padding:6px 10px;font-size:11px;color:var(--text2);max-width:300px;max-height:120px;overflow-y:auto;z-index:999;font-family:var(--mono);display:none}
@keyframes fadeIn{from{opacity:0;transform:translateY(4px)}to{opacity:1;transform:translateY(0)}}
@keyframes spin{to{transform:rotate(360deg)}}
@keyframes blink{0%,100%{opacity:1}50%{opacity:0}}
.cursor{display:inline-block;width:8px;height:16px;background:var(--accent);animation:blink .8s infinite;vertical-align:text-bottom;margin-left:2px}
::-webkit-scrollbar{width:6px;height:6px}::-webkit-scrollbar-track{background:transparent}::-webkit-scrollbar-thumb{background:var(--border);border-radius:3px}
@media(max-width:1200px){.main{grid-template-columns:220px minmax(0,1fr) 300px}.kv-row{grid-template-columns:80px minmax(0,1fr)}}
@media(max-width:980px){.header{padding:0 10px}.header-right{justify-content:flex-start;overflow-x:auto}.header-right .badge{flex:0 0 auto;max-width:130px}.main{grid-template-columns:minmax(0,1fr)}.sidebar{display:none}.inspector{display:none}.mb.asst{max-width:100%}.quickbar{padding:8px 12px;align-items:flex-start;overflow-x:hidden}#quickList{min-width:0}.msgs{padding:14px}.welcome{padding:0 12px}.welcome p{max-width:100%}.hints{max-width:100%;padding:0 8px;flex-direction:column;align-items:stretch}.hint{max-width:100%;width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;text-align:center}.ia{padding:12px}.btn{padding:8px 12px}}
@media(max-width:480px){#bProvider,#bPerm,#bToken,#bTurn{display:none}.header-right .badge{max-width:150px}}
</style>
</head>
<body>
<div class="header">
  <div class="logo">Z9<span>.ai</span></div>
  <div class="header-right">
    <div class="badge" id="bModel">model unknown</div>
    <div class="badge" id="bProvider">provider unknown</div>
    <div class="badge" id="bPerm">perm default</div>
    <div class="badge" id="bToken">0 tok</div>
    <div class="badge" id="bTurn">Turn 0</div>
  </div>
</div>
<div class="main">
  <div class="sidebar">
    <div class="sidebar-hd">
      <span>Sessions <span id="sessCount">0</span></span>
      <div class="side-act">
        <button class="icon" onclick="refreshSessions()" title="Refresh sessions">R</button>
        <button class="icon" onclick="newSess()" title="New session">+</button>
      </div>
    </div>
    <div class="sidebar-list" id="sList"></div>
  </div>
  <div class="chat">
    <div class="quickbar">
      <span class="qt">Shortcuts</span>
      <div id="quickList"></div>
    </div>
    <div class="msgs" id="msgs">
      <div class="welcome" id="wel">
        <h2>Z9 Workbench</h2>
        <p>Run coding tasks, inspect tool events, approve permissions, and use slash commands from one workspace.</p>
        <div class="hints">
          <div class="hint" onclick="qs(this)">help me create a React component</div>
          <div class="hint" onclick="qs(this)">find and fix bugs</div>
          <div class="hint" onclick="qs(this)">refactor this file</div>
          <div class="hint" onclick="qs(this)">run tests</div>
        </div>
      </div>
    </div>
    <div class="ia">
      <textarea id="inp" rows="1" placeholder="Describe your task..." onkeydown="hk(event)"></textarea>
      <button class="btn btn-p" id="sBtn" onclick="doSend()">Send</button>
      <button class="btn btn-d" id="xBtn" onclick="doStop()" style="display:none">Stop</button>
    </div>
    <div class="sb"><span id="sInfo">Ready</span></div>
  </div>
  <div class="inspector">
    <div class="sec">
      <div class="sec-hd"><span>Runtime</span><button class="mini" onclick="refreshStatus()">Refresh</button></div>
      <div class="metric-grid">
        <div class="metric"><div class="m-k">Model</div><div class="m-v" id="rtModel">unknown</div></div>
        <div class="metric"><div class="m-k">Provider</div><div class="m-v" id="rtProvider">unknown</div></div>
        <div class="metric"><div class="m-k">Permission</div><div class="m-v" id="rtPerm">default</div></div>
        <div class="metric"><div class="m-k">Sandbox</div><div class="m-v" id="rtSandbox">unknown</div></div>
      </div>
    </div>
    <div class="sec">
      <div class="sec-hd"><span>Workspace</span></div>
      <div class="kv">
        <div class="kv-row"><div class="kv-k">Path</div><div class="kv-v wrap" id="rtWorkdir">-</div></div>
        <div class="kv-row"><div class="kv-k">Max turns</div><div class="kv-v" id="rtTurns">0</div></div>
        <div class="kv-row"><div class="kv-k">Session</div><div class="kv-v" id="rtSession">-</div></div>
        <div class="kv-row"><div class="kv-k">Messages</div><div class="kv-v" id="rtMessages">0</div></div>
      </div>
    </div>
    <div class="sec">
      <div class="sec-hd"><span>Commands</span><span id="cmdCount">0</span></div>
      <div class="cmd-list" id="cmdList"><div class="empty">Loading commands...</div></div>
    </div>
  </div>
</div>
<div class="dbg" id="dbg"></div>
<script>
var M,I,sB,xB;
var running=false,curReq=null,pollTimer=null,curBlock=null,streamBuf='',totalTok=0;
var sid='s_'+Date.now().toString(36);
var sess={},SK='z9_s';
var statusData={commands:[]};
var serverSessions={};

function init(){
  M=document.getElementById('msgs');I=document.getElementById('inp');
  sB=document.getElementById('sBtn');xB=document.getElementById('xBtn');
  if(!M||!I||!sB||!xB){setTimeout(init,50);return;}
  loadS();I.focus();refreshStatus();refreshSessions();
  setInterval(refreshStatus,15000);setInterval(refreshSessions,12000);
}
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',init);else init();

function safeText(v){return v==null||v===''?'-':String(v);}
function setText(id,v){var el=document.getElementById(id);if(el)el.textContent=safeText(v);}
function xhrJSON(method,url,body,cb){
  var x=new XMLHttpRequest();
  x.open(method,url,true);
  if(method!=='GET')x.setRequestHeader('Content-Type','application/json');
  x.onload=function(){
    if(x.status!==200){if(cb)cb(null);return;}
    try{cb(JSON.parse(x.responseText));}catch(e){if(cb)cb(null);}
  };
  x.onerror=function(){if(cb)cb(null);};
  x.send(body?JSON.stringify(body):null);
}
function sessionMsgCount(s){return s&&s.msgs?s.msgs.length:0;}
function serverMsgCount(id){return serverSessions&&serverSessions[id]!=null?serverSessions[id]:0;}
function preferredCommands(){
  return ['/help','/review','/doctor','/model','/history','/compact','/clear','/init','/goal'];
}
function refreshStatus(){
  xhrJSON('GET','/api/status',null,function(data){
    statusData=data&&typeof data==='object'?data:{commands:[]};
    if(!statusData.commands)statusData.commands=[];
    renderStatus();
    renderQuickActions();
    renderCommands();
  });
}
function refreshSessions(){
  xhrJSON('GET','/api/sessions',null,function(data){
    serverSessions={};
    if(data&&data.length){
      for(var i=0;i<data.length;i++){
        var item=data[i]||{};
        serverSessions[String(item.id||'')]=item.count||0;
      }
    }
    renderSL();
    renderRuntime();
  });
}
function renderStatus(){
  var d=statusData||{};
  setText('bModel','model '+safeText(d.model));
  setText('bProvider','provider '+safeText(d.provider));
  setText('bPerm','perm '+safeText(d.permission_mode));
  setText('rtModel',d.model);
  setText('rtProvider',d.provider);
  setText('rtPerm',d.permission_mode);
  setText('rtSandbox',d.sandbox_level);
  setText('rtWorkdir',d.working_dir);
  setText('rtTurns',d.max_turns||0);
  setText('cmdCount',(d.commands&&d.commands.length)||0);
  renderRuntime();
}
function renderRuntime(){
  var s=curS();
  setText('rtSession',sid);
  var liveCount=M?M.querySelectorAll('.mb').length:sessionMsgCount(s);
  setText('rtMessages',liveCount+' local / '+serverMsgCount(sid)+' remote');
  setText('sessCount',Object.keys(sess).length);
}
function renderQuickActions(){
  var host=document.getElementById('quickList');if(!host)return;
  host.innerHTML='';
  var cmds=statusData&&statusData.commands?statusData.commands:[];
  var map={};
  for(var i=0;i<cmds.length;i++){map[cmds[i].name]=cmds[i];}
  var list=preferredCommands();
  var shown=0;
  for(var j=0;j<list.length;j++){
    var cmd=map[list[j]];
    if(!cmd)continue;
    var b=document.createElement('button');
    b.className='qbtn';
    b.textContent=cmd.name;
    b.onclick=(function(v){return function(){fillCmd(v);};})(cmd.name);
    host.appendChild(b);
    shown++;
  }
  if(!shown){
    var empty=document.createElement('span');
    empty.className='empty';
    empty.textContent='No shortcuts loaded';
    host.appendChild(empty);
  }
}
function renderCommands(){
  var host=document.getElementById('cmdList');if(!host)return;
  var cmds=statusData&&statusData.commands?statusData.commands:[];
  setText('cmdCount',cmds.length);
  host.innerHTML='';
  if(!cmds.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='No commands loaded';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<cmds.length;i++){
    var cmd=cmds[i]||{};
    var row=document.createElement('div');
    row.className='cmd-row';

    var top=document.createElement('div');
    top.className='cmd-top';
    var name=document.createElement('div');
    name.className='cmd-name';
    name.textContent=cmd.name||'';
    top.appendChild(name);

    var type=document.createElement('div');
    type.className='cmd-type';
    type.textContent=((cmd.type||'').toString()).toUpperCase();
    top.appendChild(type);
    row.appendChild(top);

    if(cmd.description){
      var desc=document.createElement('div');
      desc.className='cmd-desc';
      desc.textContent=cmd.description;
      row.appendChild(desc);
    }
    if(cmd.argument_hint){
      var hint=document.createElement('div');
      hint.className='cmd-desc';
      hint.textContent='Args: '+cmd.argument_hint;
      row.appendChild(hint);
    }
    if(cmd.when_to_use){
      var usage=document.createElement('div');
      usage.className='cmd-desc';
      usage.textContent=cmd.when_to_use;
      row.appendChild(usage);
    }

    var actions=document.createElement('div');
    actions.className='cmd-actions';
    var fillBtn=document.createElement('button');
    fillBtn.className='mini';
    fillBtn.textContent='Fill';
    fillBtn.onclick=(function(v){return function(){fillCmd(v);};})(cmd.name||'');
    actions.appendChild(fillBtn);

    var runBtn=document.createElement('button');
    runBtn.className='mini primary';
    runBtn.textContent='Run';
    runBtn.onclick=(function(v){return function(){runCmd(v);};})(cmd.name||'');
    actions.appendChild(runBtn);

    row.appendChild(actions);
    host.appendChild(row);
  }
}
function fillCmd(text){if(!I||!text)return;I.value=text;I.focus();setInfo('Ready '+text);}
function runCmd(text){if(!text)return;fillCmd(text);doSend();}

function loadS(){
  try{sess=JSON.parse(localStorage.getItem(SK))||{};}catch(e){sess={}}
  if(!Object.keys(sess).length){var id='s_'+Date.now().toString(36);sess['default']={id:id,msgs:[]};saveS();}
  sid=sess[Object.keys(sess)[0]].id;renderSL();restoreC();renderRuntime();
}
function saveS(){try{localStorage.setItem(SK,JSON.stringify(sess))}catch(e){}}
function curS(){for(var k in sess)if(sess[k].id===sid)return sess[k];return null;}
function restoreC(){
  M.innerHTML='';var s=curS();
  if(s&&s.msgs&&s.msgs.length){for(var i=0;i<s.msgs.length;i++){var m=s.msgs[i];if(m.role==='user')addBlk('user',m.content);else if(m.role==='assistant')addBlk('assistant',md(m.content));else if(m.role==='turn')addTB(m.content);}}
  else{M.innerHTML='<div class="welcome" id="wel"><h2>Z9 Workbench</h2><p>Run coding tasks, inspect tool events, approve permissions, and use slash commands from one workspace.</p><div class="hints"><div class="hint" onclick="qs(this)">help me create a React component</div><div class="hint" onclick="qs(this)">find and fix bugs</div><div class="hint" onclick="qs(this)">refactor this file</div><div class="hint" onclick="qs(this)">run tests</div></div></div>';}
  M.scrollTop=M.scrollHeight;renderRuntime();
}
function persistC(){
  var s=curS();if(!s)return;s.msgs=[];var ch=M.children;
  for(var i=0;i<ch.length;i++){var el=ch[i];
    if(el.classList.contains('mb')){var c=el.querySelector('.ct');var t=c?c.textContent:'';
      if(el.classList.contains('user'))s.msgs.push({role:'user',content:t});else s.msgs.push({role:'assistant',content:t});}
    else if(el.classList.contains('tb'))s.msgs.push({role:'turn',content:el.textContent.trim()});}
  saveS();renderSL();renderRuntime();
}
function renderSL(){
  var L=document.getElementById('sList');if(!L)return;L.innerHTML='';
  var keys=Object.keys(sess).sort();
  for(var n=0;n<keys.length;n++){
    var k=keys[n];
    var s=sess[k];
    var localCount=sessionMsgCount(s);
    var remoteCount=serverMsgCount(s.id);
    var d=document.createElement('div');
    d.className='si'+(s.id===sid?' active':'');
    d.innerHTML='<span>'+esc(k)+'</span><span class="sc">'+localCount+'/'+remoteCount+'</span>';
    d.title=k;
    d.onclick=(function(id){return function(){switchS(id)}})(s.id);
    L.appendChild(d);
  }
  setText('sessCount',keys.length);
}
function switchS(id){persistC();sid=id;totalTok=0;restoreC();renderSL();renderRuntime();if(I)I.focus();}
function newSess(){var n='sess '+new Date().toLocaleTimeString();var id='s_'+Date.now().toString(36);sess[n]={id:id,msgs:[]};sid=id;totalTok=0;saveS();restoreC();renderSL();renderRuntime();if(I)I.focus();}
function setR(v){running=v;sB.style.display=v?'none':'';xB.style.display=v?'':'none';if(!v){curBlock=null;streamBuf='';}}
function sd(){if(M)M.scrollTop=M.scrollHeight;}
function qs(el){if(I)I.value=el.textContent;doSend();}
function hk(e){if(e.key==='Enter'&&!e.shiftKey){e.preventDefault();doSend();}}

function doStop(){
  if(curBlock)endBlk();
  if(pollTimer){clearInterval(pollTimer);pollTimer=null;}
  if(curReq){
    var x=new XMLHttpRequest();x.open('POST','/api/abort',true);x.setRequestHeader('Content-Type','application/json');
    x.send(JSON.stringify({request_id:curReq}));curReq=null;
  }
  setR(false);setInfo('Stopped');
}

function doSend(){
  if(!I)return;var text=I.value.trim();if(!text||running)return;
  setR(true);I.value='';setInfo('Sending...');
  var wel=document.getElementById('wel');if(wel)wel.remove();
  addBlk('user',text);streamBuf='';
  if(text.charAt(0)==='/')curBlock=null;else curBlock=createAsstBlk();

  var x=new XMLHttpRequest();x.open('POST','/api/start',true);x.setRequestHeader('Content-Type','application/json');
  x.onload=function(){
    if(x.status!==200){addErr('Start failed: '+x.status);setR(false);return;}
    try{var r=JSON.parse(x.responseText);curReq=r.request_id;startPoll(r.request_id);setInfo('Running...');}
    catch(e){addErr('Parse error');setR(false);}
  };
  x.onerror=function(){addErr('Network error');setR(false);};
  x.send(JSON.stringify({message:text,session_id:sid}));
}

function startPoll(reqID){
  var after=0;
  pollTimer=setInterval(function(){
    var x=new XMLHttpRequest();
    x.open('GET','/api/poll?request_id='+encodeURIComponent(reqID)+'&after='+after,true);
    x.onload=function(){
      if(x.status!==200)return;
      try{
        var r=JSON.parse(x.responseText);
        if(r.events&&r.events.length){for(var i=0;i<r.events.length;i++)handleEv(r.events[i]);sd();}
        after=r.next||after;
        if(r.done){
          clearInterval(pollTimer);pollTimer=null;curReq=null;
          if(curBlock)endBlk();persistC();refreshSessions();setR(false);setInfo('Done');
        }
      }catch(e){}
    };
    x.send();
  },300);
}

function handleEv(d){
  if(!d||!d.event)return;
	switch(d.event){
    case 'clear':clearChat();break;
    case 'delta':if(!curBlock)curBlock=createAsstBlk();appendS(d.data);break;
    case 'content_done':if(d.data){if(!curBlock)curBlock=createAsstBlk();streamBuf=d.data;renderS();}break;
    case 'tool':addTC(d.data);break;
    case 'tool_result':addTR(d.data);break;
    case 'permission':addPerm(d.data);break;
    case 'error':addErr(typeof d.data==='string'?d.data:JSON.stringify(d.data));break;
    case 'turn_start':var td=d.data;if(td&&td.turn)addTB(td.turn);else addTB(d.data);break;
    case 'turn_done':break;
    case 'budget':addBud(d.data);break;
    case 'compact':addComp(d.data);break;
    case 'abort':addComp(d.data||'Command aborted');break;
    case 'thinking':appendThk(d.data);break;
    case 'usage':updU(d.data);break;
  }
}

function setInfo(t){var el=document.getElementById('sInfo');if(el)el.textContent=t;}

function clearChat(){M.innerHTML='';streamBuf='';curBlock=null;persistC();sd();}

function createAsstBlk(){var b=document.createElement('div');b.className='mb asst';b.innerHTML='<div class="ct"><span class="cursor"></span></div>';M.appendChild(b);return b;}
function appendS(t){if(!curBlock)return;streamBuf+=t;var c=curBlock.querySelector('.ct');if(c)c.innerHTML=md(streamBuf)+'<span class="cursor"></span>';}
function renderS(){if(!curBlock)return;var c=curBlock.querySelector('.ct');if(c)c.innerHTML=md(streamBuf);}
function endBlk(){if(!curBlock)return;var c=curBlock.querySelector('.ct');if(c)c.innerHTML=md(streamBuf);curBlock=null;streamBuf='';}

function addBlk(role,txt){var d=document.createElement('div');d.className='mb '+role;d.innerHTML='<div class="ct">'+(role==='user'?esc(txt):txt)+'</div>';M.appendChild(d);renderRuntime();sd();}
function addErr(msg){var el=document.createElement('div');el.className='eb';el.textContent='X '+msg;M.appendChild(el);sd();}

function addPerm(data){
  endBlk();
  var reqID=data&&data.request_id?String(data.request_id):curReq;
  var permID=data&&data.id?String(data.id):'';
  var tool=data&&data.tool_name?String(data.tool_name):'tool';
  var reason=data&&data.reason?String(data.reason):'';
  var preview=data&&data.preview?String(data.preview):'';
  var input=data&&data.input?data.input:null;

  var c=document.createElement('div');
  c.className='tc call perm';

  var hd=document.createElement('div');
  hd.className='tc-hd';
  hd.innerHTML='<span class="sp"></span><span class="nm">permission</span><span class="dt">'+esc(tool)+'</span><span class="ch">&#x25B6;</span>';

  var bd=document.createElement('div');
  bd.className='tc-bd';

  var title=document.createElement('div');
  title.innerHTML='<strong>'+esc(tool)+' requires approval</strong>';
  bd.appendChild(title);

  if(reason){
    var reasonEl=document.createElement('div');
    reasonEl.className='perm-res';
    reasonEl.textContent='Reason: '+reason;
    bd.appendChild(reasonEl);
  }

  var previewEl=document.createElement('pre');
  previewEl.textContent=preview || (input ? JSON.stringify(input,null,2) : '');
  bd.appendChild(previewEl);

  var actions=document.createElement('div');
  actions.className='perm-actions';

  var allowBtn=document.createElement('button');
  allowBtn.textContent='Allow';
  allowBtn.onclick=function(){sendPerm(reqID,permID,'allow',c,allowBtn);};
  actions.appendChild(allowBtn);

  var allowSessionBtn=document.createElement('button');
  allowSessionBtn.textContent='Allow Session';
  allowSessionBtn.onclick=function(){sendPerm(reqID,permID,'allow_session',c,allowSessionBtn);};
  actions.appendChild(allowSessionBtn);

  var denyBtn=document.createElement('button');
  denyBtn.textContent='Deny';
  denyBtn.className='deny';
  denyBtn.onclick=function(){sendPerm(reqID,permID,'deny',c,denyBtn);};
  actions.appendChild(denyBtn);

  bd.appendChild(actions);
  c.appendChild(hd);
  c.appendChild(bd);
  M.appendChild(c);
  sd();
}

function sendPerm(reqID,permID,action,card,btn){
  if(!reqID||!permID)return;
  var buttons=card.querySelectorAll('button');
  for(var i=0;i<buttons.length;i++)buttons[i].disabled=true;
  var x=new XMLHttpRequest();
  x.open('POST','/api/permission',true);
  x.setRequestHeader('Content-Type','application/json');
  x.onload=function(){
    if(x.status!==200){
      addErr('Permission failed: '+x.status);
      for(var i=0;i<buttons.length;i++)buttons[i].disabled=false;
      return;
    }
    var res=card.querySelector('.perm-res');
    if(!res){
      res=document.createElement('div');
      res.className='perm-res';
      card.querySelector('.tc-bd').appendChild(res);
    }
    res.textContent=action==='allow_session'?'Allowed for session':'Permission '+action;
    if(action==='deny'){res.textContent='Denied';}
  };
  x.onerror=function(){
    addErr('Permission network error');
    for(var i=0;i<buttons.length;i++)buttons[i].disabled=false;
  };
  x.send(JSON.stringify({request_id:reqID,permission_id:permID,action:action}));
}

function addTC(data){
  endBlk();var name='',input={},detail='';
  if(data&&typeof data==='object'){name=data.name||'';input=data.input||{};}
  if(input.file_path)detail=input.file_path;else if(input.command)detail=input.command.length>80?input.command.substring(0,77)+'...':input.command;else if(input.pattern)detail=input.pattern;else if(input.path)detail=input.path;
  var bh=Object.keys(input).length?'<pre>'+esc(JSON.stringify(input,null,2))+'</pre>':'(no params)';
  var c=document.createElement('div');c.className='tc call';
  c.innerHTML='<div class="tc-hd" onclick="this.parentElement.classList.toggle(\'open\')"><span class="sp"></span><span class="nm">'+esc(name)+'</span><span class="dt">'+esc(detail)+'</span><span class="ch">&#x25B6;</span></div><div class="tc-bd">'+bh+'</div>';
  M.appendChild(c);sd();
}

function addTR(data){
  var name='',content='',isErr=false;
  if(data&&typeof data==='object'){name=data.name||'';content=data.content||'';isErr=!!data.isError;}
  var c=document.createElement('div');c.className='tc result'+(isErr?' err':'');
  c.innerHTML='<div class="tc-hd" onclick="this.parentElement.classList.toggle(\'open\')"><span>'+(isErr?'X':'V')+'</span><span class="nm">'+esc(name)+'</span><span class="dt" style="color:'+(isErr?'var(--red)':'var(--green)')+'">'+(isErr?'failed':'done')+'</span><span class="ch">&#x25B6;</span></div><div class="tc-bd">'+toolOut(content)+'</div>';
  M.appendChild(c);sd();
}

function toolOut(t){if(!t)return'(no output)';if(t.length>4000)t=t.substring(0,4000)+'\n...';return'<pre>'+esc(t)+'</pre>';}

function addTB(n){var bl=M.querySelectorAll('.thk:not(.done)');for(var i=0;i<bl.length;i++){bl[i].classList.add('done');var sp=bl[i].querySelector('.thk-hd span:first-child');if(sp)sp.textContent='Thought';}var b=document.createElement('div');b.className='tb';b.innerHTML='<span>Turn '+n+'</span>';M.appendChild(b);var el=document.getElementById('bTurn');if(el)el.textContent='Turn '+n;sd();}
function addBud(msg){var el=document.createElement('div');el.className='eb';el.textContent='Budget: '+msg;M.appendChild(el);sd();}
function addComp(msg){var el=document.createElement('div');el.className='eb';el.style.borderColor='var(--purple)';el.style.color='var(--purple)';el.textContent=msg;M.appendChild(el);sd();}

function appendThk(delta){
  var b=M.querySelector('.thk:last-child');
  if(!b||b.classList.contains('done')){b=document.createElement('div');b.className='thk';b.innerHTML='<div class="thk-hd" onclick="this.parentElement.classList.toggle(\'open\')"><span>Thinking...</span><span class="ch" style="color:var(--text2);font-size:11px">&#x25B6;</span></div><div class="thk-bd"></div>';M.appendChild(b);}
  var bd=b.querySelector('.thk-bd');bd.textContent+=delta;sd();
}

function updU(d){
  if(!d)return;var t=(d.input||0)+(d.output||0);totalTok+=t;
  var el=document.getElementById('bToken');if(el)el.textContent=totalTok+' tok';
  var bl=M.querySelectorAll('.thk:not(.done)');for(var i=0;i<bl.length;i++){bl[i].classList.add('done');var sp=bl[i].querySelector('.thk-hd span:first-child');if(sp)sp.textContent='Thought';}
}

function md(text){
  if(!text)return'';var h=esc(text);
  h=h.replace(/\x60\x60\x60(\w*)\n([\s\S]*?)\x60\x60\x60/g,function(_,lang,code){return'<div class="code-block"><span class="lang">'+(lang||'text')+'</span><button class="cpb" onclick="cpC(this)">copy</button><pre><code>'+code+'</code></pre></div>';});
  h=h.replace(/^### (.+)$/gm,'<h3>$1</h3>');h=h.replace(/^## (.+)$/gm,'<h2>$1</h2>');h=h.replace(/^# (.+)$/gm,'<h1>$1</h1>');
  h=h.replace(/^&gt; (.+)$/gm,'<blockquote>$1</blockquote>');h=h.replace(/^- (.+)$/gm,'<li>$1</li>');
  h=h.replace(/\*\*(.+?)\*\*/g,'<strong>$1</strong>');h=h.replace(/\*(.+?)\*/g,'<em>$1</em>');
  h=h.replace(/\x60([^\x60]+)\x60/g,'<code class="ic">$1</code>');
  h=h.replace(/\n\n/g,'</p><p>');h=h.replace(/\n/g,'<br>');h='<p>'+h+'</p>';return h;
}

function cpC(btn){var code=btn.parentElement.querySelector('code').textContent;
  if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(code).then(function(){btn.textContent='ok';setTimeout(function(){btn.textContent='copy'},1500)});}
  else{var ta=document.createElement('textarea');ta.value=code;document.body.appendChild(ta);ta.select();document.execCommand('copy');document.body.removeChild(ta);btn.textContent='ok';setTimeout(function(){btn.textContent='copy'},1500);}
}

function esc(s){if(s==null)return'';var d=document.createElement('div');d.textContent=String(s);return d.innerHTML;}
</script>
</body>
</html>`

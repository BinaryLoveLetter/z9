package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

type webSessionMessageInfo struct {
	ID            string                `json:"id"`
	Role          string                `json:"role"`
	Content       string                `json:"content"`
	CreatedAt     int64                 `json:"created_at"`
	ToolName      string                `json:"tool_name,omitempty"`
	ToolInput     string                `json:"tool_input,omitempty"`
	ToolCallID    string                `json:"tool_call_id,omitempty"`
	ToolError     string                `json:"tool_error,omitempty"`
	IsError       bool                  `json:"is_error,omitempty"`
	RunID         string                `json:"run_id,omitempty"`
	RequestID     string                `json:"request_id,omitempty"`
	RunStatus     string                `json:"run_status,omitempty"`
	StatusMessage string                `json:"status_message,omitempty"`
	Images        []webSessionImageInfo `json:"images,omitempty"`

	sourceMessageID string
}

type webSessionRunEventInfo struct {
	ID        string `json:"id"`
	Event     string `json:"event"`
	RunID     string `json:"run_id"`
	RequestID string `json:"request_id,omitempty"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
	CreatedAt int64  `json:"created_at"`
}

type webSessionImageInfo struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

func (s *webServer) handleSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	type sessInfo struct {
		ID           string `json:"id"`
		Title        string `json:"title"`
		ModelID      string `json:"model_id,omitempty"`
		WorkingDir   string `json:"working_dir,omitempty"`
		Pinned       bool   `json:"pinned,omitempty"`
		Archived     bool   `json:"archived,omitempty"`
		Count        int32  `json:"count"`
		MessageCount int32  `json:"message_count"`
		LastOpenedAt int64  `json:"last_opened_at,omitempty"`
		CreatedAt    int64  `json:"created_at"`
		UpdatedAt    int64  `json:"updated_at"`
	}
	sessionInfo := func(sess types.Session) sessInfo {
		var lastOpenedAt int64
		if !sess.LastOpenedAt.IsZero() {
			lastOpenedAt = sess.LastOpenedAt.Unix()
		}
		return sessInfo{
			ID:           sess.ID,
			Title:        sess.Title,
			ModelID:      sess.ModelID,
			WorkingDir:   sess.WorkingDir,
			Pinned:       sess.Pinned,
			Archived:     sess.Archived,
			Count:        sess.MessageCount,
			MessageCount: sess.MessageCount,
			LastOpenedAt: lastOpenedAt,
			CreatedAt:    sess.CreatedAt.Unix(),
			UpdatedAt:    sess.UpdatedAt.Unix(),
		}
	}
	var list []sessInfo
	if s.app != nil && s.app.DB != nil {
		limit := webSessionListPositiveInt(r.URL.Query().Get("limit"), 100, 200)
		offset := webSessionListPositiveInt(r.URL.Query().Get("offset"), 0, 100000)
		archivedParam := strings.TrimSpace(r.URL.Query().Get("archived"))
		includeArchived := webBoolQuery(r.URL.Query().Get("include_archived"))
		archivedOnly := archivedParam == "1" || strings.EqualFold(archivedParam, "true")
		workingDir, _ := s.configuredWorkingDir()
		sessions, hasMore, err := s.app.DB.ListSessionsPage(db.SessionListOptions{
			WorkingDir:      workingDir,
			Query:           r.URL.Query().Get("q"),
			IncludeArchived: includeArchived,
			ArchivedOnly:    archivedOnly,
			Limit:           limit,
			Offset:          offset,
		})
		if err != nil {
			webHTTPError(w, err, http.StatusInternalServerError)
			return
		}
		for _, sess := range sessions {
			list = append(list, sessionInfo(sess))
		}
		if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("format")), "page") {
			payload := map[string]any{
				"sessions":    list,
				"limit":       limit,
				"offset":      offset,
				"has_more":    hasMore,
				"working_dir": workingDir,
			}
			if offset == 0 && strings.TrimSpace(r.URL.Query().Get("q")) == "" && !archivedOnly {
				current, err := s.app.DB.LatestOpenedSession(db.SessionListOptions{WorkingDir: workingDir})
				if err != nil {
					webHTTPError(w, err, http.StatusInternalServerError)
					return
				}
				if current != nil {
					info := sessionInfo(*current)
					payload["current_session"] = info
				}
			}
			webJSON(w, http.StatusOK, payload)
			return
		}
		webJSON(w, http.StatusOK, list)
		return
	}
	s.sessions.Range(func(key, val any) bool {
		ws, ok := val.(*webSession)
		if !ok {
			return true
		}
		ws.mu.Lock()
		count := int32Saturating(len(ws.messages))
		ws.mu.Unlock()
		id, _ := key.(string)
		list = append(list, sessInfo{ID: id, Title: id, Count: count})
		return true
	})
	webJSON(w, http.StatusOK, list)
}

func webSessionListPositiveInt(raw string, fallback int, max int) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return fallback
	}
	if max > 0 && n > max {
		return max
	}
	return n
}

func webBoolQuery(raw string) bool {
	raw = strings.TrimSpace(raw)
	return raw == "1" || strings.EqualFold(raw, "true") || strings.EqualFold(raw, "yes")
}

func (s *webServer) handleSessionRecommend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	currentID := strings.TrimSpace(r.URL.Query().Get("current_session_id"))
	if currentID != "" && !validWebSessionID(currentID) {
		webJSONError(w, http.StatusBadRequest, "invalid current_session_id")
		return
	}
	limit := 5
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 10 {
		limit = 10
	}
	if s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.SessionRecommend == nil {
		webJSON(w, http.StatusOK, []webSessionRecommendationInfo{})
		return
	}
	recs, err := s.app.CommandServices.SessionRecommend(query, currentID, limit)
	if err != nil {
		webHTTPError(w, err, http.StatusInternalServerError)
		return
	}
	out := make([]webSessionRecommendationInfo, 0, len(recs))
	for _, rec := range recs {
		out = append(out, webSessionRecommendationInfo{
			ID:           rec.Session.ID,
			Title:        rec.Session.Title,
			Count:        rec.Session.MessageCount,
			MessageCount: rec.Session.MessageCount,
			CreatedAt:    rec.Session.CreatedAt.Unix(),
			UpdatedAt:    rec.Session.UpdatedAt.Unix(),
			Score:        rec.Score,
			Reason:       rec.Reason,
		})
	}
	webJSON(w, http.StatusOK, out)
}

func (s *webServer) handleNewSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		webJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04"))
	}

	type resp struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Count     int32  `json:"count"`
		CreatedAt int64  `json:"created_at"`
		UpdatedAt int64  `json:"updated_at"`
	}
	if s.app != nil && s.app.DB != nil {
		workingDir, _ := s.configuredWorkingDir()
		sess, err := s.app.DB.CreateSessionInWorkingDir(nil, title, "", workingDir)
		if err != nil {
			webHTTPError(w, err, http.StatusInternalServerError)
			return
		}
		s.getSession(sess.ID)
		webJSON(w, http.StatusOK, resp{
			ID:        sess.ID,
			Title:     sess.Title,
			Count:     sess.MessageCount,
			CreatedAt: sess.CreatedAt.Unix(),
			UpdatedAt: sess.UpdatedAt.Unix(),
		})
		return
	}

	id := db.NewUUID()
	s.sessions.Store(id, &webSession{permissionAllows: make(map[string]struct{})})
	now := time.Now().Unix()
	webJSON(w, http.StatusOK, resp{ID: id, Title: title, CreatedAt: now, UpdatedAt: now})
}

func (s *webServer) handleSessionEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID == "" {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "session_id required"})
		return
	}
	if !validWebSessionID(sessionID) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}
	var after int64
	if v := r.URL.Query().Get("after"); v != "" {
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			after = n
		}
	}
	limitStr := strings.TrimSpace(r.URL.Query().Get("limit"))
	limit := 50
	if limitStr != "" {
		if n, err := strconv.Atoi(limitStr); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if s.app == nil || s.app.DB == nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "db not available"})
		return
	}
	if cached, ok := s.cachedSessionEventsResponse(sessionID, after, limit); ok {
		_, _ = w.Write(cached)
		return
	}
	events, err := s.app.DB.ReadEventsFrom(sessionID, after, limit)
	if err != nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	if events == nil {
		events = []types.SessionEvent{}
	}
	var latestPos int64
	if len(events) > 0 {
		latestPos = events[len(events)-1].Position
	} else {
		latestPos = after
	}
	payload := map[string]any{
		"ok":              true,
		"events":          events,
		"latest_position": latestPos,
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(payload); err != nil {
		webHTTPError(w, err, http.StatusInternalServerError)
		return
	}
	body := buf.Bytes()
	s.storeSessionEventsResponse(sessionID, after, limit, body)
	_, _ = w.Write(body)
}

const webSessionEventsCacheTTL = time.Second

type webSessionEventsCacheEntry struct {
	SessionID string
	After     int64
	Limit     int
	ExpiresAt int64
	Body      []byte
}

func (s *webServer) cachedSessionEventsResponse(sessionID string, after int64, limit int) ([]byte, bool) {
	if s == nil {
		return nil, false
	}
	now := time.Now().UnixNano()
	s.sessionEventsMu.Lock()
	defer s.sessionEventsMu.Unlock()
	cached := s.sessionEventsCache
	if cached.SessionID != sessionID || cached.After != after || cached.Limit != limit || cached.ExpiresAt <= now || len(cached.Body) == 0 {
		return nil, false
	}
	body := make([]byte, len(cached.Body))
	copy(body, cached.Body)
	return body, true
}

func (s *webServer) storeSessionEventsResponse(sessionID string, after int64, limit int, body []byte) {
	if s == nil || len(body) == 0 {
		return
	}
	cached := make([]byte, len(body))
	copy(cached, body)
	s.sessionEventsMu.Lock()
	defer s.sessionEventsMu.Unlock()
	s.sessionEventsCache = webSessionEventsCacheEntry{
		SessionID: sessionID,
		After:     after,
		Limit:     limit,
		ExpiresAt: time.Now().Add(webSessionEventsCacheTTL).UnixNano(),
		Body:      cached,
	}
}

func (s *webServer) clearSessionEventsCache(sessionID string) {
	if s == nil {
		return
	}
	s.sessionEventsMu.Lock()
	defer s.sessionEventsMu.Unlock()
	if sessionID == "" || s.sessionEventsCache.SessionID == sessionID {
		s.sessionEventsCache = webSessionEventsCacheEntry{}
	}
}

func (s *webServer) handleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodDelete && r.Method != http.MethodPut {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		webJSONError(w, http.StatusBadRequest, "id required")
		return
	}
	if !validWebSessionID(id) {
		webJSONError(w, http.StatusBadRequest, "invalid session_id")
		return
	}

	if r.Method == "DELETE" {
		if s.app == nil || s.app.DB == nil {
			webJSON(w, http.StatusOK, map[string]string{"error": "db not available"})
			return
		}
		if err := s.app.DB.DeleteSession(id); err != nil {
			webJSON(w, http.StatusOK, map[string]string{"error": webFriendlyError(err)})
			return
		}
		webJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	if r.Method == http.MethodPut {
		if s.app == nil || s.app.DB == nil {
			webJSON(w, http.StatusOK, map[string]string{"error": "db not available"})
			return
		}
		var req struct {
			Pinned      *bool `json:"pinned"`
			Archived    *bool `json:"archived"`
			LastOpened  bool  `json:"last_opened"`
			BindCurrent bool  `json:"bind_current_workspace"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			webJSONError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		patch := db.SessionUpdatePatch{
			Pinned:   req.Pinned,
			Archived: req.Archived,
		}
		if req.LastOpened {
			now := time.Now()
			patch.LastOpenedAt = &now
			req.BindCurrent = true
		}
		if req.BindCurrent {
			if workingDir, ok := s.configuredWorkingDir(); ok {
				patch.WorkingDir = &workingDir
			}
		}
		if err := s.app.DB.UpdateSessionMeta(id, patch); err != nil {
			webJSON(w, http.StatusOK, map[string]string{"error": webFriendlyError(err)})
			return
		}
		webJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}

	type resp struct {
		ID        string                   `json:"id"`
		Title     string                   `json:"title"`
		Count     int32                    `json:"count"`
		CreatedAt int64                    `json:"created_at"`
		UpdatedAt int64                    `json:"updated_at"`
		Messages  []webSessionMessageInfo  `json:"messages"`
		RunEvents []webSessionRunEventInfo `json:"run_events,omitempty"`
	}

	if s.app != nil && s.app.DB != nil {
		sess, err := s.app.DB.GetSession(id)
		if err != nil {
			webJSONError(w, http.StatusNotFound, "session not found")
			return
		}
		messages, err := s.app.DB.GetMessages(id)
		if err != nil {
			webHTTPError(w, err, http.StatusInternalServerError)
			return
		}
		events, err := webSessionEventsForRestore(s.app.DB, id)
		if err != nil {
			webHTTPError(w, err, http.StatusInternalServerError)
			return
		}
		out := resp{
			ID:        sess.ID,
			Title:     sess.Title,
			Count:     sess.MessageCount,
			CreatedAt: sess.CreatedAt.Unix(),
			UpdatedAt: sess.UpdatedAt.Unix(),
			Messages:  webMessageInfosWithEvents(messages, events),
			RunEvents: webSessionRunEvents(events),
		}
		ws := s.getSession(id)
		ws.mu.Lock()
		ws.messages = append([]types.Message(nil), messages...)
		ws.mu.Unlock()
		webJSON(w, http.StatusOK, out)
		return
	}

	ws := s.getSession(id)
	ws.mu.Lock()
	messages := append([]types.Message(nil), ws.messages...)
	ws.mu.Unlock()
	webJSON(w, http.StatusOK, resp{ID: id, Title: id, Count: int32Saturating(len(messages)), Messages: webMessageInfos(messages)})
}

func webSessionEventsForRestore(database *db.DB, sessionID string) ([]types.SessionEvent, error) {
	const pageSize = 200
	events := make([]types.SessionEvent, 0)
	after := int64(0)
	for {
		page, err := database.ReadEventsFrom(sessionID, after, pageSize)
		if err != nil {
			return nil, err
		}
		if len(page) == 0 {
			return events, nil
		}
		events = append(events, page...)
		next := page[len(page)-1].Position
		if next <= after {
			return nil, fmt.Errorf("session event pagination did not advance")
		}
		after = next
		if len(page) < pageSize {
			return events, nil
		}
	}
}

const maxInt32Value = int64(1<<31 - 1)

func int32Saturating(n int) int32 {
	if int64(n) > maxInt32Value {
		return 1<<31 - 1
	}
	return int32(int64(n)) // #nosec G115 -- n is clamped to int32 range above.
}

func webMessageInfos(messages []types.Message) []webSessionMessageInfo {
	out := make([]webSessionMessageInfo, 0, len(messages))
	toolNames := make(map[string]string)
	for _, msg := range messages {
		for _, part := range msg.Parts {
			if call, ok := part.(types.ToolCall); ok && call.ID != "" {
				toolNames[call.ID] = call.Name
			}
		}
	}
	for messageIndex, msg := range messages {
		createdAt := int64(0)
		if !msg.CreatedAt.IsZero() {
			createdAt = msg.CreatedAt.Unix()
		}
		base := webSessionMessageInfo{
			Role:            string(msg.Role),
			CreatedAt:       createdAt,
			sourceMessageID: msg.ID,
		}
		parts := make([]webSessionMessageInfo, 0, len(msg.Parts)+1)
		for _, part := range msg.Parts {
			switch p := part.(type) {
			case types.TextContent:
				base.Content = p.Text
			case types.ImageURLContent:
				base.Images = append(base.Images, webSessionImageInfo{URL: p.URL, Detail: p.Detail})
			case types.ToolCall:
				parts = append(parts, webSessionMessageInfo{
					Role:            "tool",
					CreatedAt:       createdAt,
					ToolName:        p.Name,
					ToolInput:       string(p.Input),
					ToolCallID:      p.ID,
					sourceMessageID: msg.ID,
				})
			case types.ToolResult:
				result := webSessionMessageInfo{
					Role:            "tool_result",
					Content:         p.Content,
					CreatedAt:       createdAt,
					ToolCallID:      p.ToolCallID,
					ToolName:        toolNames[p.ToolCallID],
					ToolError:       p.Error,
					IsError:         p.IsError,
					sourceMessageID: msg.ID,
				}
				for _, image := range p.Images {
					if image.DataURL != "" {
						result.Images = append(result.Images, webSessionImageInfo{URL: image.DataURL, Detail: "auto"})
					}
				}
				parts = append(parts, result)
			}
		}
		if base.Content != "" || len(base.Images) > 0 {
			parts = append([]webSessionMessageInfo{base}, parts...)
		}
		if len(parts) == 0 {
			continue
		}
		for partIndex := range parts {
			parts[partIndex].ID = webSessionMessagePartID(msg.ID, messageIndex, partIndex, len(parts))
		}
		out = append(out, parts...)
	}
	return out
}

func webSessionMessagePartID(messageID string, messageIndex, partIndex, partCount int) string {
	if partCount == 1 {
		return messageID
	}
	if messageID != "" {
		return fmt.Sprintf("%s:part:%d", messageID, partIndex+1)
	}
	return fmt.Sprintf("message:%d:part:%d", messageIndex+1, partIndex+1)
}

type webSessionRunState struct {
	RunID         string
	RequestID     string
	Status        string
	StatusMessage string
}

type webSessionToolState struct {
	RunID     string
	RequestID string
	ToolName  string
	ToolInput string
	IsError   bool
	ToolError string
}

func webMessageInfosWithEvents(messages []types.Message, events []types.SessionEvent) []webSessionMessageInfo {
	infos := webMessageInfos(messages)
	runs, tools, messageRuns := webSessionRunMetadata(events)
	for i := range infos {
		info := &infos[i]
		messageID := info.sourceMessageID
		if messageID == "" {
			messageID = info.ID
		}
		runID := messageRuns[messageID]
		if info.ToolCallID != "" {
			tool := tools[info.ToolCallID]
			if info.ToolName == "" {
				info.ToolName = tool.ToolName
			}
			if info.ToolInput == "" {
				info.ToolInput = tool.ToolInput
			}
			if info.ToolError == "" {
				info.ToolError = tool.ToolError
			}
			if tool.IsError {
				info.IsError = true
			}
			if tool.RunID != "" {
				runID = tool.RunID
			}
			info.RequestID = tool.RequestID
		}
		info.RunID = runID
		if run, ok := runs[runID]; ok {
			if info.RequestID == "" {
				info.RequestID = run.RequestID
			}
			info.RunStatus = run.Status
			info.StatusMessage = run.StatusMessage
		}
	}
	return infos
}

func webSessionRunEvents(events []types.SessionEvent) []webSessionRunEventInfo {
	out := make([]webSessionRunEventInfo, 0)
	for _, event := range events {
		if event.Type != types.SessionEventTaskRun {
			continue
		}
		data, _ := event.Data.(map[string]any)
		runID := webSessionEventString(data, "run_id")
		if runID == "" {
			runID = strings.TrimSpace(event.ThreadID)
		}
		status := webSessionEventString(data, "status")
		if runID == "" || status == "" {
			continue
		}
		out = append(out, webSessionRunEventInfo{
			ID:        event.ID,
			Event:     "task_run",
			RunID:     runID,
			RequestID: webSessionEventString(data, "request_id"),
			Status:    status,
			Message:   webSessionEventString(data, "message"),
			CreatedAt: event.CreatedAt.Unix(),
		})
	}
	return out
}

func webSessionRunMetadata(events []types.SessionEvent) (map[string]webSessionRunState, map[string]webSessionToolState, map[string]string) {
	runs := make(map[string]webSessionRunState)
	tools := make(map[string]webSessionToolState)
	messageRuns := make(map[string]string)
	activeRunID := ""
	for _, event := range events {
		data, _ := event.Data.(map[string]any)
		switch event.Type {
		case types.SessionEventTaskRun:
			runID := webSessionEventString(data, "run_id")
			if runID == "" {
				runID = strings.TrimSpace(event.ThreadID)
			}
			if runID == "" {
				continue
			}
			state := runs[runID]
			state.RunID = runID
			if requestID := webSessionEventString(data, "request_id"); requestID != "" {
				state.RequestID = requestID
			}
			if status := webSessionEventString(data, "status"); status != "" {
				state.Status = status
			}
			if message := webSessionEventString(data, "message"); message != "" {
				state.StatusMessage = message
			}
			runs[runID] = state
			activeRunID = runID
		case types.SessionEventUserMessage, types.SessionEventAgentMessage:
			messageID := webSessionEventString(data, "message_id")
			if messageID == "" {
				continue
			}
			if runID := webSessionAssociatedRunID(event, data, activeRunID); runID != "" {
				messageRuns[messageID] = runID
			}
		case types.SessionEventAgentToolUse, types.SessionEventAgentToolResult:
			callID := webSessionEventString(data, "call_id")
			if callID == "" {
				callID = webSessionEventString(data, "tool_call_id")
			}
			if callID == "" {
				continue
			}
			tool := tools[callID]
			runID := webSessionAssociatedRunID(event, data, activeRunID)
			if runID != "" {
				tool.RunID = runID
				tool.RequestID = runs[runID].RequestID
			}
			if name := webSessionEventString(data, "name"); name != "" {
				tool.ToolName = name
			}
			if input, ok := data["input"]; ok && tool.ToolInput == "" {
				if encoded, err := json.Marshal(input); err == nil {
					tool.ToolInput = string(encoded)
				}
			}
			if event.Type == types.SessionEventAgentToolResult {
				if isError, ok := data["is_error"].(bool); ok {
					tool.IsError = isError
				}
				tool.ToolError = webSessionEventString(data, "error")
			}
			tools[callID] = tool
		}
	}
	return runs, tools, messageRuns
}

func webSessionAssociatedRunID(event types.SessionEvent, data map[string]any, activeRunID string) string {
	runID := webSessionEventString(data, "run_id")
	if runID == "" {
		runID = strings.TrimSpace(event.ThreadID)
	}
	if runID == "" || runID == "main" {
		runID = activeRunID
	}
	return runID
}

func webSessionEventString(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	value, ok := data[key].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

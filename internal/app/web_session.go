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
	ID        string                `json:"id"`
	Role      string                `json:"role"`
	Content   string                `json:"content"`
	CreatedAt int64                 `json:"created_at"`
	ToolName  string                `json:"tool_name,omitempty"`
	ToolInput string                `json:"tool_input,omitempty"`
	IsError   bool                  `json:"is_error,omitempty"`
	Images    []webSessionImageInfo `json:"images,omitempty"`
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
		ID        string `json:"id"`
		Title     string `json:"title"`
		ModelID   string `json:"model_id,omitempty"`
		Count     int32  `json:"count"`
		CreatedAt int64  `json:"created_at"`
		UpdatedAt int64  `json:"updated_at"`
	}
	var list []sessInfo
	if s.app != nil && s.app.DB != nil {
		sessions, err := s.app.DB.ListSessions()
		if err != nil {
			webHTTPError(w, err, http.StatusInternalServerError)
			return
		}
		for _, sess := range sessions {
			list = append(list, sessInfo{
				ID:        sess.ID,
				Title:     sess.Title,
				ModelID:   sess.ModelID,
				Count:     sess.MessageCount,
				CreatedAt: sess.CreatedAt.Unix(),
				UpdatedAt: sess.UpdatedAt.Unix(),
			})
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
		count := int32(len(ws.messages))
		ws.mu.Unlock()
		id, _ := key.(string)
		list = append(list, sessInfo{ID: id, Title: id, Count: count})
		return true
	})
	webJSON(w, http.StatusOK, list)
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
		sess, err := s.app.DB.CreateSession(nil, title, "")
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
		w.Write(cached)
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
	w.Write(body)
}

const webSessionEventsCacheTTL = time.Second

type webSessionEventsCacheEntry struct {
	SessionID string
	After    int64
	Limit    int
	ExpiresAt int64
	Body     []byte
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
		After:    after,
		Limit:    limit,
		ExpiresAt: time.Now().Add(webSessionEventsCacheTTL).UnixNano(),
		Body:     cached,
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
	if r.Method != http.MethodGet && r.Method != http.MethodDelete {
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

	type resp struct {
		ID        string                  `json:"id"`
		Title     string                  `json:"title"`
		Count     int32                   `json:"count"`
		CreatedAt int64                   `json:"created_at"`
		UpdatedAt int64                   `json:"updated_at"`
		Messages  []webSessionMessageInfo `json:"messages"`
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
		out := resp{
			ID:        sess.ID,
			Title:     sess.Title,
			Count:     sess.MessageCount,
			CreatedAt: sess.CreatedAt.Unix(),
			UpdatedAt: sess.UpdatedAt.Unix(),
			Messages:  webMessageInfos(messages),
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
	webJSON(w, http.StatusOK, resp{ID: id, Title: id, Count: int32(len(messages)), Messages: webMessageInfos(messages)})
}

func webMessageInfos(messages []types.Message) []webSessionMessageInfo {
	out := make([]webSessionMessageInfo, 0, len(messages))
	for _, msg := range messages {
		createdAt := int64(0)
		if !msg.CreatedAt.IsZero() {
			createdAt = msg.CreatedAt.Unix()
		}
		info := webSessionMessageInfo{
			ID:        msg.ID,
			Role:      string(msg.Role),
			CreatedAt: createdAt,
		}
		// Extract tool info from parts
		for _, part := range msg.Parts {
			switch p := part.(type) {
			case types.TextContent:
				info.Content = p.Text
			case types.ImageURLContent:
				info.Images = append(info.Images, webSessionImageInfo{URL: p.URL, Detail: p.Detail})
			case types.ToolCall:
				info.Role = "tool"
				info.ToolName = p.Name
				info.ToolInput = string(p.Input)
			case types.ToolResult:
				info.Role = "tool_result"
				info.Content = p.Content
				info.IsError = p.IsError
			}
		}
		// Only skip truly empty messages (no content and no tool info)
		if info.Content == "" && info.ToolName == "" && len(info.Images) == 0 {
			continue
		}
		out = append(out, info)
	}
	return out
}

func webMessageText(msg types.Message) string {
	var sb strings.Builder
	for _, part := range msg.Parts {
		switch p := part.(type) {
		case types.TextContent:
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString(p.Text)
		case types.ToolResult:
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			if p.IsError {
				sb.WriteString("Error: ")
			}
			sb.WriteString(p.Content)
		}
	}
	return sb.String()
}

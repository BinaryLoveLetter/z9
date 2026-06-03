package app

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

const triggerWebhookMaxBodyBytes int64 = 1 * 1024 * 1024

type triggerWebhookRequest struct {
	Source         string         `json:"source"`
	EventType      string         `json:"event_type"`
	DedupeKey      string         `json:"dedupe_key"`
	PayloadSummary map[string]any `json:"payload_summary"`
}

func triggerIntakeToken() string {
	return strings.TrimSpace(os.Getenv("ALARIC_TRIGGER_TOKEN"))
}

func requestHasTriggerToken(r *http.Request) bool {
	token := triggerIntakeToken()
	if token == "" || r == nil {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Alaric-Trigger-Token")), []byte(token)) == 1 {
		return true
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) == 1 {
		return true
	}
	return false
}

func (s *webServer) handleTriggerWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if triggerIntakeToken() == "" {
		webJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "trigger token not configured"})
		return
	}
	if !requestHasTriggerToken(r) {
		webJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "unauthorized"})
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "db not available"})
		return
	}

	var body triggerWebhookRequest
	// 全局中间件限制 6MB，此处设置更严格的 1MB 限制（triggerWebhookMaxBodyBytes）
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, triggerWebhookMaxBodyBytes))
	if err := decoder.Decode(&body); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			webJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "error": "payload too large"})
			return
		}
		webJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	body.Source = strings.TrimSpace(body.Source)
	body.EventType = strings.TrimSpace(body.EventType)
	body.DedupeKey = strings.TrimSpace(body.DedupeKey)
	if body.Source == "" {
		body.Source = "webhook"
	}
	if body.EventType == "" {
		body.EventType = strings.TrimSpace(r.Header.Get("X-Alaric-Event-Type"))
	}
	if body.EventType == "" {
		webJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "event_type required"})
		return
	}

	event := &types.TriggerEvent{
		Source:         body.Source,
		EventType:      body.EventType,
		DedupeKey:      body.DedupeKey,
		PayloadSummary: body.PayloadSummary,
		Status:         types.TriggerEventReceived,
	}
	if err := s.app.DB.SaveTriggerEvent(event); err != nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	webJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"event":    event,
		"executed": false,
	})
}

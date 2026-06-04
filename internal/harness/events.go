package harness

import (
	"log/slog"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

// Events returns the runtime event channel.
func (h *Harness) Events() <-chan Event {
	return h.eventCh
}

// CloseEvents closes the runtime event channel.
func (h *Harness) CloseEvents() {
	close(h.eventCh)
}

func (h *Harness) emitEvent(eventType EventType, data any) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("harness.emit_event_panic", "event_type", eventType, "panic", r)
		}
	}()
	select {
	case h.eventCh <- Event{Type: eventType, Data: data}:
	default:
		slog.Warn("harness.emit_event_dropped", "event_type", eventType, "reason", "channel full")
	}
}

func (h *Harness) recordMessages(eventType types.SessionEventType, messages []types.Message) {
	for _, msg := range messages {
		h.recordSessionEvent(eventType, sessionMessageEventData(msg))
	}
}

func (h *Harness) recordSessionEvent(eventType types.SessionEventType, data any) {
	if h == nil || eventType == "" {
		return
	}
	h.mu.Lock()
	sessionID := h.state.SessionID
	threadID := h.state.ThreadID
	recorder := h.state.eventRecorder
	h.mu.Unlock()
	if recorder == nil || sessionID == "" {
		return
	}
	if _, err := recorder.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  threadID,
		Type:      eventType,
		Data:      sanitizeEventData(data),
	}); err != nil {
		slog.Error("harness.record_session_event_failed",
			"session_id", sessionID,
			"thread_id", threadID,
			"event_type", string(eventType),
			"error", err,
		)
	}
}

func sessionMessageEventData(msg types.Message) map[string]any {
	return map[string]any{
		"message_id": msg.ID,
		"role":       string(msg.Role),
		"model":      msg.Model,
		"summary":    messageSummary(msg),
		"parts":      len(msg.Parts),
	}
}

func messageSummary(msg types.Message) string {
	var parts []string
	for _, part := range msg.Parts {
		switch p := part.(type) {
		case types.TextContent:
			parts = append(parts, p.Text)
		case types.ToolCall:
			parts = append(parts, "tool_call:"+p.Name)
		case types.ToolResult:
			if p.IsError {
				parts = append(parts, "tool_result:error")
			} else {
				parts = append(parts, "tool_result")
			}
		case types.ReasoningContent:
			parts = append(parts, "thinking")
		case types.Finish:
			parts = append(parts, "finish:"+p.Reason)
		}
	}
	summary := sanitizeEventString(strings.Join(parts, "\n"))
	if len(summary) > 800 {
		summary = summary[:800] + "..."
	}
	return summary
}

func sanitizeEventData(value any) any {
	return vault.ScrubEventData(value)
}

func sanitizeEventString(text string) string {
	return vault.ScrubSecrets(text)
}

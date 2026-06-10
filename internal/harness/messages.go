package harness

import (
	"log/slog"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
	"github.com/google/uuid"
)

func (h *Harness) copyMessages() []types.Message {
	result := make([]types.Message, len(h.state.Messages))
	copy(result, h.state.Messages)
	return result
}

func (h *Harness) appendMessagesLocked(messages []types.Message) []types.Message {
	if len(messages) == 0 {
		return nil
	}

	copied := make([]types.Message, len(messages))
	copy(copied, messages)
	for i := range copied {
		ensureMessageIdentity(&copied[i])
	}

	if len(h.state.Messages) == 0 {
		h.state.Messages = copied
		return copied
	}
	h.state.Messages = append(h.state.Messages, copied...)

	// 第一次用户+助手对完成后，锁定前缀（保证缓存命中）
	if h.state.PrefixLockCount == 0 {
		userCount := 0
		assistantCount := 0
		for _, m := range h.state.Messages {
			switch m.Role {
			case types.RoleUser:
				userCount++
			case types.RoleAssistant:
				assistantCount++
			}
		}
		if userCount >= 1 && assistantCount >= 1 {
			// 找到第一个助手消息的位置作为锁边界
			for i, m := range h.state.Messages {
				if m.Role == types.RoleAssistant {
					h.state.PrefixLockCount = i + 1
					break
				}
			}
		}
	}
	return copied
}

func ensureMessageIdentity(msg *types.Message) {
	now := time.Now()
	if msg.ID == "" {
		msg.ID = uuid.NewString()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = now
	}
	if msg.UpdatedAt.IsZero() {
		msg.UpdatedAt = now
	}
}

// persistMessages 将当前消息持久化到数据库
func (h *Harness) persistMessages() {
	if h.state.DB == nil || h.state.SessionID == "" {
		return
	}

	h.mu.Lock()
	for i := range h.state.Messages {
		ensureMessageIdentity(&h.state.Messages[i])
	}
	msgs := h.copyMessages()
	sessionID := h.state.SessionID
	h.mu.Unlock()

	for _, msg := range msgs {
		if msg.SessionID == "" {
			msg.SessionID = sessionID
		}
		if err := h.state.DB.SaveMessage(&msg); err != nil {
			slog.Error("harness.persist_message_failed",
				"session_id", h.state.SessionID,
				"message_id", msg.ID,
				"role", string(msg.Role),
				"error", err,
			)
		}
	}

	promptTokens := int64(0)
	completionTokens := int64(0)
	for _, msg := range msgs {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				if msg.Role == types.RoleAssistant {
					completionTokens += estimateTextTokens(text.Text)
				} else {
					promptTokens += estimateTextTokens(text.Text)
				}
			}
		}
	}
	if _, err := h.state.DB.Conn().Exec(
		"UPDATE sessions SET prompt_tokens=?, completion_tokens=?, message_count=(SELECT COUNT(*) FROM messages WHERE session_id=?), updated_at=strftime('%s', 'now') WHERE id=?",
		promptTokens, completionTokens, sessionID, sessionID); err != nil {
		slog.Warn("harness.session_stats_update_failed", "session_id", sessionID, "error", err)
	}
}

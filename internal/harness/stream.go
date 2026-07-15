package harness

import (
	"context"
	"log/slog"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// processStream — 处理 LLM 流式响应
// ============================================================================

func (h *Harness) processStream(ctx context.Context, eventCh <-chan types.ProviderEvent) (types.Message, []types.ToolCall, error) {
	msg := types.Message{
		Role: types.RoleAssistant,
	}
	var toolCalls []types.ToolCall
	var textBuf string
	var reasoningBuf string
	var totalUsage types.TokenUsage
	textFinalized := false

	for event := range eventCh {
		select {
		case <-ctx.Done():
			return msg, toolCalls, ctx.Err()
		default:
		}

		switch event.Type {
		case types.EventContentDelta:
			textBuf += event.Delta
			h.emitEvent(EventContentDelta, event.Delta)

		case types.EventContentStop:
			if textBuf != "" && !textFinalized {
				msg.Parts = append(msg.Parts, types.TextContent{Text: textBuf})
				textFinalized = true
			}
			if reasoningBuf != "" {
				msg.Parts = append(msg.Parts, types.ReasoningContent{Content: reasoningBuf})
				reasoningBuf = ""
			}
			h.emitEvent(EventContentDone, textBuf)

		case types.EventThinkingDelta:
			reasoningBuf += event.Delta
			h.emitEvent(EventThinking, event.Delta)

		case types.EventToolUseStart:
			if event.Tool != nil {
				toolCalls = append(toolCalls, *event.Tool)
			}

		case types.EventComplete:
			if event.Usage != nil {
				totalUsage = *event.Usage
				h.mu.Lock()
				h.runStats.InputTokens += totalUsage.TotalInputTokens()
				h.runStats.OutputTokens += totalUsage.OutputTokens
				h.mu.Unlock()
				h.emitEvent(EventUsage, UsageData{
					InputTokens:  totalUsage.TotalInputTokens(),
					OutputTokens: totalUsage.OutputTokens,
				})
				h.recordSessionEvent(types.SessionEventUsage, map[string]any{
					"input_tokens":          totalUsage.TotalInputTokens(),
					"output_tokens":         totalUsage.OutputTokens,
					"cache_read_tokens":     totalUsage.CacheReadTokens,
					"cache_creation_tokens": totalUsage.CacheCreationTokens,
				})
				// Record cost to usage_logs
				if h.state.DB != nil && h.state.SessionID != "" {
					modelName := string(h.state.Provider.Model().ID)
					cost := h.state.Provider.Model().CostInDollars(totalUsage)
					safego.Go("harness.record_usage", func() {
						if err := h.state.DB.RecordUsage(h.state.SessionID, modelName,
							totalUsage.TotalInputTokens(), totalUsage.OutputTokens,
							totalUsage.CacheReadTokens, totalUsage.CacheCreationTokens, cost); err != nil {
							slog.Warn("harness.record_usage_failed", "session_id", h.state.SessionID, "error", err)
						}
					})
				}
			}
			if textBuf != "" && !textFinalized {
				msg.Parts = append(msg.Parts, types.TextContent{Text: textBuf})
				h.emitEvent(EventContentDone, textBuf)
			}
			finish := types.Finish{
				Reason:       "stop",
				InputTokens:  totalUsage.TotalInputTokens(),
				OutputTokens: totalUsage.OutputTokens,
			}
			msg.Parts = append(msg.Parts, finish)

			for _, tc := range toolCalls {
				msg.Parts = append(msg.Parts, tc)
			}
			return msg, toolCalls, nil

		case types.EventError:
			return msg, toolCalls, event.Error
		}
	}

	if textBuf != "" && !textFinalized {
		msg.Parts = append(msg.Parts, types.TextContent{Text: textBuf})
	}

	return msg, toolCalls, nil
}

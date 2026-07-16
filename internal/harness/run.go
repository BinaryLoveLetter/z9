package harness

import (
	"context"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Run — 主编排循环
// ============================================================================

// Run 启动编排循环
func (h *Harness) Run(ctx context.Context, messages []types.Message) ([]types.Message, error) {
	startedAt := time.Now()
	h.mu.Lock()
	h.runStats = RunStats{}
	appended := h.appendMessagesLocked(messages)
	h.resetResearchObservationBudgetLocked()
	if len(messages) > 0 && h.state.Transition != TransitionContinue {
		h.state.Transition = TransitionContinue
	}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		elapsed := time.Since(startedAt)
		if elapsed <= 0 {
			elapsed = time.Nanosecond
		}
		h.runStats.Elapsed = elapsed
		h.runStats.Transition = h.state.Transition
		h.mu.Unlock()
	}()
	h.recordMessages(types.SessionEventUserMessage, appended)

	// 入口处检查 context 是否已取消
	if err := ctx.Err(); err != nil {
		h.state.Transition = TransitionAborted
		return h.copyMessages(), err
	}

	for {
		h.mu.Lock()
		transition := h.state.Transition
		h.mu.Unlock()
		if transition != TransitionContinue {
			break
		}

		select {
		case <-ctx.Done():
			h.mu.Lock()
			h.state.Transition = TransitionAborted
			msgs := h.copyMessages()
			turnCount := h.state.TurnCount
			h.mu.Unlock()
			h.persistMessages()
			h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{
				"status":        string(TransitionAborted),
				"reason":        ctx.Err().Error(),
				"turn_count":    turnCount,
				"message_count": len(msgs),
				"needs_review":  true,
			})
			return msgs, ctx.Err()
		case <-h.abortChan:
			h.mu.Lock()
			h.state.Transition = TransitionAborted
			msgs := h.copyMessages()
			turnCount := h.state.TurnCount
			h.mu.Unlock()
			h.persistMessages()
			h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{
				"status":        string(TransitionAborted),
				"reason":        "aborted",
				"turn_count":    turnCount,
				"message_count": len(msgs),
				"needs_review":  true,
			})
			return msgs, fmt.Errorf("aborted")
		default:
		}

		if err := h.runTurn(ctx); err != nil {
			if recoveryErr := h.attemptRecovery(ctx, err); recoveryErr != nil {
				h.mu.Lock()
				h.state.ConsecutiveFailures++
				failures := h.state.ConsecutiveFailures
				h.mu.Unlock()

				// Circuit breaker: stop after N consecutive unrecoverable failures
				if failures >= maxConsecutiveFailures {
					h.mu.Lock()
					h.state.Transition = TransitionError
					msgs := h.copyMessages()
					turnCount := h.state.TurnCount
					h.mu.Unlock()
					h.persistMessages()
					h.recordSessionEvent(types.SessionEventError, map[string]any{
						"error":                sanitizeEventString(recoveryErr.Error()),
						"original_error":       sanitizeEventString(err.Error()),
						"turn_count":           turnCount,
						"message_count":        len(msgs),
						"circuit_breaker":      true,
						"consecutive_failures": failures,
					})
					return msgs, fmt.Errorf("circuit breaker: %d consecutive failures, last error: %w", failures, recoveryErr)
				}
				// Under threshold: report error and stop (don't continue looping)
				h.mu.Lock()
				h.state.Transition = TransitionError
				msgs := h.copyMessages()
				turnCount := h.state.TurnCount
				h.mu.Unlock()
				h.persistMessages()
				h.recordSessionEvent(types.SessionEventError, map[string]any{
					"error":          sanitizeEventString(recoveryErr.Error()),
					"original_error": sanitizeEventString(err.Error()),
					"turn_count":     turnCount,
					"message_count":  len(msgs),
					"needs_review":   true,
				})
				return msgs, fmt.Errorf("unrecoverable error: %w", recoveryErr)
			}
			continue
		}

		// Reset circuit breaker on successful turn
		h.mu.Lock()
		h.state.ConsecutiveFailures = 0
		h.mu.Unlock()

		h.persistMessages()
	}

	h.extractSessionMemory()
	h.extractSkill()
	h.mu.Lock()
	msgs := h.copyMessages()
	h.mu.Unlock()
	return msgs, nil
}

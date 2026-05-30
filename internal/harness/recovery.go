package harness

import (
	"context"
	"fmt"
)

// ============================================================================
// 恢复路径 — 处理各种错误并尝试恢复
// 参考: Claude Code 恢复链: collapse → compact → escalation
// 参考: Codex 结构化错误码分类
// ============================================================================

// attemptRecovery 尝试错误恢复
func (h *Harness) attemptRecovery(ctx context.Context, originalErr error) error {
	errMsg := originalErr.Error()

	// Classify error using structured error codes
	// Priority: HTTP status code > error type > string matching
	errCode := classifyError(0, errMsg) // TODO: pass actual HTTP status code

	// Emit error event with user-friendly message
	errMsgObj := GetErrorMessage(errCode, true)
	h.emitEvent(EventError, map[string]any{
		"code":        string(errCode),
		"title":       errMsgObj.Title,
		"description": errMsgObj.Description,
		"suggestion":  errMsgObj.Suggestion,
		"is_retryable": errMsgObj.IsRetryable,
	})

	switch errCode {
	case ErrContextOverflow:
		return h.reactiveCompact(ctx)

	case ErrTokenLimit:
		return h.escalateOutputTokens()

	case ErrRateLimit:
		// Rate limit errors are transient, will be retried by provider
		return originalErr

	case ErrTimeout:
		// Timeout errors may be retried
		return originalErr

	case ErrCancellation:
		h.state.Transition = TransitionAborted
		return originalErr

	case ErrNetworkError:
		// Network errors may be retried
		return originalErr

	case ErrAuthError:
		// Auth errors cannot be recovered
		return originalErr

	default:
		// Unknown errors cannot be recovered
		return originalErr
	}
}

// GetFormattedErrorMessage returns a formatted error message for display
func GetFormattedErrorMessage(errCode ErrorCode) string {
	msg := GetErrorMessage(errCode, true)
	return fmt.Sprintf("%s: %s\n%s", msg.Title, msg.Description, msg.Suggestion)
}

// reactiveCompact 响应式压缩
func (h *Harness) reactiveCompact(ctx context.Context) error {
	if h.state.HasAttemptedReactiveCompact {
		return fmt.Errorf("reactive compact already attempted")
	}
	h.state.HasAttemptedReactiveCompact = true

	h.emitEvent(EventCompact, "reactive")

	// 压缩策略：保留最近的消息，用摘要替换早期消息
	return h.compact(ctx)
}

// escalateOutputTokens 逐步提升输出 Token 限制
func (h *Harness) escalateOutputTokens() error {
	h.state.MaxOutputTokensRecoveryCount++
	if h.state.MaxOutputTokensRecoveryCount > 3 {
		return fmt.Errorf("max output token escalation exhausted (%d attempts)", h.state.MaxOutputTokensRecoveryCount)
	}
	// 每次提升 50%，base 默认取模型 DefaultMaxTokens
	base := int64(h.state.Provider.Model().DefaultMaxTokens)
	if h.state.MaxOutputTokensOverride > 0 {
		base = h.state.MaxOutputTokensOverride
	}
	h.state.MaxOutputTokensOverride = int64(float64(base) * 1.5)
	h.state.Provider.SetMaxTokens(h.state.MaxOutputTokensOverride)
	h.state.Transition = TransitionContinue
	return nil
}

package harness

import (
	"context"
	"fmt"
)

// ============================================================================
// 恢复路径 — 处理各种错误并尝试恢复
// ============================================================================

// attemptRecovery 尝试错误恢复
// 参考: Claude Code 恢复链: collapse → compact → escalation
func (h *Harness) attemptRecovery(ctx context.Context, originalErr error) error {
	errMsg := originalErr.Error()

	// 1. 上下文过长 — 尝试压缩
	if isContextOverflow(errMsg) {
		return h.reactiveCompact(ctx)
	}

	// 2. 输出 Token 超限 — 逐步提升限制
	if isOutputTokenLimit(errMsg) {
		return h.escalateOutputTokens()
	}

	// 3. 取消 — 保存当前状态并返回
	if isCancellation(errMsg) {
		h.state.Transition = TransitionAborted
		return originalErr
	}

	// 4. 不可恢复的错误
	return originalErr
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
		base = int64(h.state.MaxOutputTokensOverride)
	}
	h.state.MaxOutputTokensOverride = int(float64(base) * 1.5)
	// 生效：推送至 Provider
	h.state.Provider.SetMaxTokens(int64(h.state.MaxOutputTokensOverride))
	h.state.Transition = TransitionContinue
	return nil
}

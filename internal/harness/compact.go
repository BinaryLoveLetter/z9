package harness

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// CompactTracking 自动压缩追踪
// 参考: Claude Code AutoCompactTracking + Codex compact.rs
type CompactTracking struct {
	Enabled       bool
	TokenBudget   int64
	TaskBudget    int
	CompactCount  int
	LastCompactAt time.Time
}

// ============================================================================
// Context Compaction — 上下文压缩
// 参考: Codex compact.rs + Claude Code autoCompactTracking
// ============================================================================

// compact 执行上下文压缩（分层策略）
// 三层保留规则:
//  1. 系统 prompt（首条 system 消息）— 永久保留
//  2. 首条用户消息（任务定义）— 永久保留
//  3. 最近 N 条用户消息及其上下文 — 保留
//
// 中间层压缩为结构化摘要：用户消息保留全文，工具调用折叠为单行，工具结果提取关键行
func (h *Harness) compact(ctx context.Context) error {
	h.state.AutoCompactTracking.CompactCount++
	h.state.AutoCompactTracking.LastCompactAt = time.Now()

	lockCount := h.state.PrefixLockCount
	unlockedLen := len(h.state.Messages) - lockCount

	// 至少 6 条可压缩消息才触发
	if unlockedLen < 6 {
		return nil
	}

	// 只统计可压缩区域的 user 消息数
	totalUsers := 0
	for i := lockCount; i < len(h.state.Messages); i++ {
		if h.state.Messages[i].Role == types.RoleUser {
			totalUsers++
		}
	}
	retainUser := 10
	if totalUsers/2 < retainUser {
		retainUser = totalUsers / 2
	}
	if retainUser < 2 {
		retainUser = 2
	}

	// 倒序扫描可压缩区域，找到保留起始位置（但不会低于 lockCount）
	userCount := 0
	keepFrom := len(h.state.Messages)
	for i := len(h.state.Messages) - 1; i >= lockCount; i-- {
		if h.state.Messages[i].Role == types.RoleUser {
			userCount++
			if userCount >= retainUser {
				keepFrom = i
				break
			}
		}
	}

	// 确保至少压缩了部分消息（且不碰锁定的前缀）
	if keepFrom <= lockCount || keepFrom >= len(h.state.Messages)-2 {
		// Fallback: compress the middle half of the unlocked region
		mid := lockCount + unlockedLen/2
		keepFrom = mid
		if keepFrom >= len(h.state.Messages) {
			keepFrom = len(h.state.Messages) - 1
		}
		for i := keepFrom; i < len(h.state.Messages); i++ {
			if h.state.Messages[i].Role == types.RoleUser {
				keepFrom = i
				break
			}
		}
	}
	if keepFrom <= lockCount {
		return nil
	}

	if keepFrom <= 0 {
		return nil
	}

	summaryText := h.buildCompactSummaryV2(keepFrom)
	compactMsg := types.Message{
		Role: types.RoleSystem,
		Parts: []types.ContentPart{
			types.TextContent{Text: "[上下文压缩摘要]\n" + summaryText},
		},
	}
	ensureMessageIdentity(&compactMsg)

	// 保留锁定前缀 + 压缩摘要 + 最近消息
	lockedPrefix := h.state.Messages[:lockCount]
	recentMsgs := h.state.Messages[keepFrom:]
	newMessages := make([]types.Message, 0, len(lockedPrefix)+1+len(recentMsgs))
	newMessages = append(newMessages, lockedPrefix...)
	newMessages = append(newMessages, compactMsg)
	newMessages = append(newMessages, recentMsgs...)
	h.state.Messages = newMessages

	// 压缩后锁往前移到包含摘要，后续压缩不再触碰这个摘要
	h.state.PrefixLockCount = len(lockedPrefix) + 1

	// Token 预算衰减（每次压缩减少 10%，最低保留 40%）
	decayFactor := 1.0 - float64(h.state.AutoCompactTracking.CompactCount)*0.1
	if decayFactor < 0.4 {
		decayFactor = 0.4
	}
	// If we freed significant context, reset the decay counter
	if float64(len(h.state.Messages))/float64(len(recentMsgs)+keepFrom) < 0.3 {
		h.state.AutoCompactTracking.CompactCount = 0
		h.state.AutoCompactTracking.TokenBudget = h.state.Provider.Model().ContextWindow
	} else {
		h.state.AutoCompactTracking.TokenBudget = int64(float64(h.state.Provider.Model().ContextWindow) * decayFactor)
	}

	h.emitEvent(EventCompact, fmt.Sprintf("compact #%d: %d → %d 条消息 (保留最近 %d 条用户消息)",
		h.state.AutoCompactTracking.CompactCount, len(recentMsgs)+keepFrom, len(newMessages), retainUser))
	h.recordSessionEvent(types.SessionEventContextTransform, map[string]any{
		"type":          "compact",
		"compact_count": h.state.AutoCompactTracking.CompactCount,
		"before":        len(recentMsgs) + keepFrom,
		"after":         len(newMessages),
		"retain_user":   retainUser,
	})
	return nil
}

func (h *Harness) buildCompactSummaryV2(keepFrom int) string {
	if keepFrom <= 0 {
		return "对话开始"
	}

	// 只压缩锁定的前缀之后的中间段
	lockCount := h.state.PrefixLockCount
	if lockCount >= keepFrom {
		return "对话开始"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("历史上下文摘要（第 %d 到 %d 条消息）:\n\n", lockCount+1, keepFrom))

	userCount := 0
	toolCount := 0
	errorCount := 0
	totalChars := 0
	maxChars := 6000

	for i := lockCount; i < keepFrom; i++ {
		msg := h.state.Messages[i]
		switch msg.Role {
		case types.RoleUser:
			userCount++
			sb.WriteString("### 用户\n")
			for _, part := range msg.Parts {
				if text, ok := part.(types.TextContent); ok {
					sb.WriteString(text.Text)
					totalChars += len(text.Text)
					sb.WriteString("\n\n")
				}
			}

		case types.RoleAssistant:
			var toolCalls []string
			for _, part := range msg.Parts {
				if tc, ok := part.(types.ToolCall); ok {
					toolCount++
					toolCalls = append(toolCalls, summarizeToolCall(tc))
				}
				if text, ok := part.(types.TextContent); ok {
					content := text.Text
					if len(content) > 300 {
						content = content[:300] + "..."
					}
					sb.WriteString(fmt.Sprintf("[助手] %s\n", content))
					totalChars += len(content)
				}
			}
			if len(toolCalls) > 0 {
				sb.WriteString("工具调用:\n")
				for _, tc := range toolCalls {
					sb.WriteString("  - " + tc + "\n")
				}
			}
			sb.WriteString("\n")

		case types.RoleTool:
			for _, part := range msg.Parts {
				if tr, ok := part.(types.ToolResult); ok {
					summary := summarizeToolResult(tr)
					sb.WriteString(summary + "\n")
					totalChars += len(summary)
					if tr.IsError {
						errorCount++
					}
				}
			}
		}

		if totalChars > maxChars {
			sb.WriteString("\n... [摘要截断，已保留关键信息]\n")
			break
		}
	}

	sb.WriteString(fmt.Sprintf("\n---\n统计: %d 条用户消息 | %d 次工具调用 | %d 个错误", userCount, toolCount, errorCount))
	return sb.String()
}

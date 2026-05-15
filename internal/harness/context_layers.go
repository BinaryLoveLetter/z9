package harness

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 5-Layer Context Shaping (Claude Code 风格)
// 在每次模型调用前按优先级执行，从最便宜到最贵
// ============================================================================

// Layer 1: Budget Reduction — cap per-message size (always active, near-zero cost)
func (h *Harness) applyBudgetReduction(msgs []types.Message, cfg config.CompactionConfig) []types.Message {
	if !cfg.BudgetReduction.Enabled {
		return msgs
	}
	result := make([]types.Message, 0, len(msgs))
	for _, msg := range msgs {
		capped := msg
		capped.Parts = make([]types.ContentPart, len(msg.Parts))
		for i, part := range msg.Parts {
			switch p := part.(type) {
			case types.TextContent:
				text := p.Text
				limit := cfg.BudgetReduction.MaxAssistantChars
				if msg.Role == types.RoleUser {
					limit = cfg.BudgetReduction.MaxUserMsgChars
				}
				if len(text) > limit {
					text = text[:limit] + "\n...[truncated]"
				}
				capped.Parts[i] = types.TextContent{Text: text}
			case types.ToolResult:
				content := p.Content
				if len(content) > cfg.BudgetReduction.MaxToolResultChars {
					p.Content = content[:cfg.BudgetReduction.MaxToolResultChars] + "\n...[truncated]"
				}
				capped.Parts[i] = p
			default:
				capped.Parts[i] = part
			}
		}
		result = append(result, capped)
	}
	return result
}

// Layer 2: Snip — trim oldest messages beyond limit
func (h *Harness) applySnip(msgs []types.Message, cfg config.CompactionConfig) []types.Message {
	if !cfg.Snip.Enabled || len(msgs) <= cfg.Snip.MaxMessages {
		return msgs
	}
	userCount := 0
	keepFrom := len(msgs) - cfg.Snip.MaxMessages
	for i := len(msgs) - 1; i >= 0 && userCount < cfg.Snip.MinKeepTurns; i-- {
		if msgs[i].Role == types.RoleUser {
			userCount++
		}
		if i < keepFrom {
			keepFrom = i
		}
	}
	if keepFrom <= 0 {
		return msgs
	}
	note := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: fmt.Sprintf("[%d earlier messages snipped]", keepFrom)},
		},
	}
	return append([]types.Message{note}, msgs[keepFrom:]...)
}

// Layer 3: Microcompact — condense consecutive tool results into summaries
func (h *Harness) applyMicrocompact(msgs []types.Message, cfg config.CompactionConfig) []types.Message {
	if !cfg.Microcompact.Enabled || h.state.TurnCount%cfg.Microcompact.IntervalTurns != 0 {
		return msgs
	}
	result := make([]types.Message, 0, len(msgs))
	i := 0
	for i < len(msgs) {
		if msgs[i].Role == types.RoleTool || isToolResultMsg(msgs[i]) {
			start := i
			toolCount := 0
			for i < len(msgs) && (msgs[i].Role == types.RoleTool || isToolResultMsg(msgs[i])) {
				if msgs[i].Role == types.RoleTool {
					toolCount++
				}
				i++
			}
			if toolCount >= cfg.Microcompact.MaxConsecutiveTools {
				var sb strings.Builder
				sb.WriteString(fmt.Sprintf("[Microcompact: %d tool calls condensed]\n", toolCount))
				for j := start; j < i && j < start+3; j++ {
					for _, part := range msgs[j].Parts {
						if text, ok := part.(types.TextContent); ok {
							s := text.Text
							if len(s) > 200 {
								s = s[:200] + "..."
							}
							sb.WriteString("- " + s + "\n")
						}
					}
				}
				note := types.Message{
					Role:  types.RoleUser,
					Parts: []types.ContentPart{types.TextContent{Text: sb.String()}},
				}
				result = append(result, note)
				continue
			}
			for j := start; j < i; j++ {
				result = append(result, msgs[j])
			}
			continue
		}
		result = append(result, msgs[i])
		i++
	}
	return result
}

// Layer 4: Context Collapse — virtual projection when over token limit
func (h *Harness) applyContextCollapse(msgs []types.Message, cfg config.CompactionConfig) []types.Message {
	if !cfg.ContextCollapse.Enabled {
		return msgs
	}
	estimated := estimateTokenCount(msgs)
	if estimated <= cfg.ContextCollapse.MaxTokens {
		return msgs
	}
	var recentMsgs []types.Message
	var recentTokens int64
	keepFrom := len(msgs)
	for i := len(msgs) - 1; i >= 0; i-- {
		t := estimateMessageTokens(msgs[i])
		if recentTokens+t > cfg.ContextCollapse.CollapseTo {
			keepFrom = i + 1
			break
		}
		recentTokens += t
		recentMsgs = append([]types.Message{msgs[i]}, recentMsgs...)
	}
	if keepFrom <= 0 {
		return recentMsgs
	}
	older := msgs[:keepFrom]
	userCount, assistantCount, toolCount := 0, 0, 0
	for _, m := range older {
		switch m.Role {
		case types.RoleUser: userCount++
		case types.RoleAssistant: assistantCount++
		default: toolCount++
		}
	}
	collapseNote := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: fmt.Sprintf(
				"[Context Collapse: %d earlier messages (%d user, %d assistant, %d tools) folded]\nEstimated tokens saved: %d",
				len(older), userCount, assistantCount, toolCount, estimated-recentTokens)},
		},
	}
	return append([]types.Message{collapseNote}, recentMsgs...)
}

func estimateTokenCount(msgs []types.Message) int64 {
	var total int64
	for _, m := range msgs {
		total += estimateMessageTokens(m)
	}
	return total
}

func estimateMessageTokens(msg types.Message) int64 {
	var t int64
	for _, part := range msg.Parts {
		if text, ok := part.(types.TextContent); ok {
			t += estimateTextTokens(text.Text)
		} else {
			t += 50
		}
	}
	return t
}

func isToolResultMsg(msg types.Message) bool {
	for _, part := range msg.Parts {
		if _, ok := part.(types.ToolResult); ok {
			return true
		}
	}
	return false
}

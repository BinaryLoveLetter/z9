package harness

import (
	"context"
	"fmt"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// runTurn — 执行一个完整的 Turn
// ============================================================================

func (h *Harness) runTurn(ctx context.Context) error {
	h.mu.Lock()
	if h.state.TurnCount >= h.state.MaxTurns {
		h.state.Transition = TransitionMaxTurns
		h.mu.Unlock()
		return nil
	}

	// Per-turn recovery budget reset
	h.state.HasAttemptedReactiveCompact = false
	h.state.MaxOutputTokensRecoveryCount = 0

	// Pre-turn context check: proactive compaction if over 80% budget
	// Reference: Codex auto-compact v2 pre-sampling check
	h.mu.Unlock()
	h.checkAndCompactPreTurn(ctx)
	h.mu.Lock()

	if h.state.AutoCompactTracking.Enabled {
		if exceeded := h.checkTokenBudget(); exceeded {
			h.state.Transition = TransitionTokenBudgetExceeded
			h.mu.Unlock()
			h.emitEvent(EventBudgetExceeded, nil)
			return fmt.Errorf("token budget exceeded")
		}
	}

	h.state.TurnCount++
	h.runStats.TurnCount++
	turnCount := h.state.TurnCount
	pendingSummary := h.state.PendingToolSummary
	h.state.PendingToolSummary = ""
	goalProvider := h.state.GoalContextProvider
	agentProvider := h.state.AgentContextProvider
	taskTrackerEnabled := h.state.TaskTracker.Enabled
	h.mu.Unlock()

	h.emitEvent(EventTurnStarted, turnCount)

	if pendingSummary != "" {
		summaryMsg := types.Message{
			Role: types.RoleUser,
			Parts: []types.ContentPart{
				types.TextContent{Text: "[Tool Use Summary]\n" + pendingSummary},
			},
		}
		ensureMessageIdentity(&summaryMsg)
		h.mu.Lock()
		h.state.Messages = append(h.state.Messages, summaryMsg)
		h.mu.Unlock()
	}

	// Inject goal context (every turn if available)
	if goalProvider != nil {
		if goalCtx := goalProvider(); goalCtx != "" {
			goalMsg := types.Message{Role: types.RoleSystem, Parts: []types.ContentPart{types.TextContent{Text: "[Current Goals]\n" + goalCtx}}}
			ensureMessageIdentity(&goalMsg)
			h.mu.Lock()
			h.state.Messages = append(h.state.Messages, goalMsg)
			h.mu.Unlock()
		}
	}

	// Inject completed agent results (every 3 turns)
	if turnCount%3 == 0 {
		provider := agentProvider
		if provider == nil {
			provider = h.defaultAgentContextProvider
		}
		if agentCtx := provider(); agentCtx != "" {
			agentMsg := types.Message{Role: types.RoleSystem, Parts: []types.ContentPart{types.TextContent{Text: "[Agent Results]\n" + agentCtx}}}
			ensureMessageIdentity(&agentMsg)
			h.mu.Lock()
			h.state.Messages = append(h.state.Messages, agentMsg)
			h.mu.Unlock()
		}
	}

	// 每 3 轮注入一次任务追踪状态
	if taskTrackerEnabled && turnCount%3 == 0 {
		if taskSummary := h.state.TaskTracker.Summary(); taskSummary != "" {
			taskMsg := types.Message{
				Role: types.RoleUser,
				Parts: []types.ContentPart{
					types.TextContent{Text: "[Task Tracker]\n" + taskSummary + "\n继续推进未完成的任务。"},
				},
			}
			ensureMessageIdentity(&taskMsg)
			h.mu.Lock()
			h.state.Messages = append(h.state.Messages, taskMsg)
			h.mu.Unlock()
		}
	}

	// TDD/Build 修复模式：注入失败详情和修复指令
	h.mu.Lock()
	tddActive := h.state.TDDLoop.Active
	tddRetry := h.state.TDDLoop.RetryCount
	tddMax := h.state.TDDLoop.MaxRetries
	tddMode := h.state.TDDLoop.Mode
	tddErrOut := h.state.TDDLoop.ErrorOutput
	tddFailed := make([]string, len(h.state.TDDLoop.FailedTests))
	copy(tddFailed, h.state.TDDLoop.FailedTests)
	h.mu.Unlock()

	if tddActive && tddRetry <= tddMax {
		var tddPrompt string
		if tddMode == "build" {
			tddPrompt = fmt.Sprintf("[Build Fix Mode] 第 %d/%d 次修复\n编译错误:\n%s\n请分析错误原因并修复代码。只修改必要的文件。",
				tddRetry, tddMax, tddErrOut)
		} else {
			tddPrompt = fmt.Sprintf("[TDD Fix Mode] 第 %d/%d 次修复\n以下测试失败:\n",
				tddRetry, tddMax)
			for _, ft := range tddFailed {
				tddPrompt += ft + "\n"
			}
			if tddErrOut != "" {
				out := tddErrOut
				if len(out) > 1500 {
					out = out[:1500] + "...(truncated)"
				}
				tddPrompt += "\n详细输出:\n" + out + "\n"
			}
			tddPrompt += "\n请分析失败原因并修复代码。只修改必要的文件。"
		}
		tddMsg := types.Message{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: tddPrompt}}}
		ensureMessageIdentity(&tddMsg)
		h.mu.Lock()
		h.state.Messages = append(h.state.Messages, tddMsg)
		h.mu.Unlock()
	}
	// Inject session memory + chronicle context (System role, every 5 turns)
	h.injectMemoryContext()

	// 4. 构建工具定义列表（智能分发：长对话时只发送最近使用的工具 + 核心工具）
	toolDefs := h.buildToolDefs()

	// 5. 5-Layer Context Shaping (cheapest first)
	h.mu.Lock()
	currentMsgs := h.copyMessages()
	cfg := h.state.CompactionCfg
	h.mu.Unlock()

	currentMsgs = h.applyBudgetReduction(currentMsgs, cfg) // L1: cap per-message size
	currentMsgs = h.applySnip(currentMsgs, cfg)            // L2: trim oldest messages
	currentMsgs = h.applyMicrocompact(currentMsgs, cfg)    // L3: condense tool results
	currentMsgs = h.applyContextCollapse(currentMsgs, cfg) // L4: virtual projection
	if budgetPrompt := h.takeResearchObservationBudgetPrompt(); budgetPrompt != nil {
		// 预算提示只投影到当前 provider turn。它不进入持久历史，避免下一个 Run
		// 已重置预算后仍被旧 system 指令要求停止探索。
		currentMsgs = append(currentMsgs, *budgetPrompt)
	}

	provider := h.routeForTask(currentMsgs)
	eventCh := provider.StreamResponse(ctx, currentMsgs, h.state.SystemPrompt, toolDefs)

	// 6. 流式处理事件
	assistantMsg, toolCalls, err := h.processStream(ctx, eventCh)
	if err != nil {
		return fmt.Errorf("stream processing error: %w", err)
	}

	// 7. 追加 assistant 消息
	h.mu.Lock()
	ensureMessageIdentity(&assistantMsg)
	h.state.Messages = append(h.state.Messages, assistantMsg)
	// 更新任务追踪
	h.state.TaskTracker.UpdateFromMessages([]types.Message{assistantMsg})
	h.mu.Unlock()
	h.recordMessages(types.SessionEventAgentMessage, []types.Message{assistantMsg})

	// 8. 处理工具调用
	if len(toolCalls) > 0 {
		return h.processToolCalls(ctx, toolCalls)
	}

	// 9. Turn 成功完成
	h.mu.Lock()
	h.state.Transition = TransitionComplete
	h.mu.Unlock()
	h.emitEvent(EventTurnComplete, nil)
	h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{"status": string(TransitionComplete), "turn": h.state.TurnCount})
	return nil
}

package harness

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/executor"
	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

// ============================================================================
// processToolCalls — 处理工具调用
// ============================================================================

func (h *Harness) processToolCalls(ctx context.Context, toolCalls []types.ToolCall) error {
	toolMap := make(map[string]tools.Tool)
	for _, t := range h.state.Tools {
		toolMap[t.Info().Name] = t
	}

	// 事务性编辑：写操作前创建 git stash checkpoint
	hasWriteOps := false
	for _, call := range toolCalls {
		if call.Name == "write" || call.Name == "edit" || call.Name == "patch" || call.Name == "bash" {
			hasWriteOps = true
			break
		}
	}
	if hasWriteOps {
		h.startTransaction()
	}

	// 依赖分析：按文件路径分组，同一文件的读必须在写之前
	groups := groupToolCallsByDependency(toolCalls, toolMap)
	allResults := make(map[string]*executor.ToolTaskResult)

	for _, group := range groups {
		for _, call := range group {
			tool, ok := toolMap[call.Name]
			if !ok {
				allResults[call.ID] = &executor.ToolTaskResult{
					CallID: call.ID,
					Result: types.ToolResult{
						Content: fmt.Sprintf("Unknown tool '%s'", call.Name),
						Error:   fmt.Sprintf("Unknown tool '%s'", call.Name),
						IsError: true,
					},
				}
				continue
			}

			input, err := executor.ParseToolInput(call)
			if err != nil {
				allResults[call.ID] = &executor.ToolTaskResult{
					CallID: call.ID,
					Result: types.ToolResult{
						Content: vault.ScrubSecrets(err.Error()),
						Error:   vault.ScrubSecrets(err.Error()),
						IsError: true,
					},
				}
				continue
			}

			if !tool.Info().IsReadOnly {
				h.markMutatingToolCall()
			}

			task := executor.ToolTask{
				Call:    call,
				Tool:    tool,
				Input:   input,
				Context: h.state.ToolContext,
			}
			h.executor.QueueTask(ctx, task)
			h.mu.Lock()
			h.runStats.ToolCallCount++
			h.mu.Unlock()
			h.emitEvent(EventToolCall, ToolCallData{
				ID:     call.ID,
				Name:   call.Name,
				Input:  input,
				Status: "running",
			})
			h.recordSessionEvent(types.SessionEventAgentToolUse, map[string]any{
				"call_id": call.ID,
				"name":    call.Name,
				"input":   sanitizeEventData(input),
				"status":  "running",
			})
		}
		// 等待当前组完成后再执行下一组
		groupResults := h.executor.WaitAll(ctx)
		for k, v := range groupResults {
			allResults[k] = v
		}
	}
	results := allResults

	orderedResults := executor.OrderedToolTaskResultsForCalls(toolCalls, results)
	h.recordSuccessfulResearchObservations(toolCalls, orderedResults)
	toolMsgs := executor.BuildToolResultMessagesForCalls(toolCalls, results)
	// 截断过长的工具输出，节省上下文
	for i := range toolMsgs {
		for j, part := range toolMsgs[i].Parts {
			if tr, ok := part.(types.ToolResult); ok {
				tr.Content = truncateToolResult(tr.Content)
				toolMsgs[i].Parts[j] = tr
			}
		}
		ensureMessageIdentity(&toolMsgs[i])
	}
	h.mu.Lock()
	h.state.Messages = append(h.state.Messages, toolMsgs...)
	h.mu.Unlock()

	var desktopCircuitBreakerErr error
	for _, r := range orderedResults {
		toolName := ""
		content := r.Result.Content
		for _, call := range toolCalls {
			if call.ID == r.CallID {
				toolName = call.Name
				break
			}
		}
		for _, msg := range toolMsgs {
			for _, part := range msg.Parts {
				if tr, ok := part.(types.ToolResult); ok && tr.ToolCallID == r.CallID {
					content = tr.Content
					if tr.IsError {
						content = "Error: " + content
					}
				}
			}
		}

		h.emitEvent(EventToolResult, ToolResultData{
			CallID:     r.CallID,
			Name:       toolName,
			Content:    content,
			IsError:    r.Result.IsError,
			ErrorCause: classifyToolErrorCause(r),
		})
		h.recordSessionEvent(types.SessionEventAgentToolResult, map[string]any{
			"call_id":     r.CallID,
			"name":        toolName,
			"content":     sanitizeEventString(content),
			"is_error":    r.Result.IsError,
			"error_cause": classifyToolErrorCause(r),
		})
		h.recordDesktopToolEvidence(toolName, r.CallID, r.Result)
		if strings.HasPrefix(toolName, "desktop") {
			if r.Result.IsError {
				h.mu.Lock()
				h.state.DesktopConsecutiveFailures++
				failures := h.state.DesktopConsecutiveFailures
				h.mu.Unlock()
				if failures >= maxDesktopConsecutiveFailures {
					h.recordSessionEvent(types.SessionEventError, map[string]any{
						"error":                "desktop circuit breaker triggered",
						"tool_name":            toolName,
						"call_id":              r.CallID,
						"consecutive_failures": failures,
					})
					desktopCircuitBreakerErr = fmt.Errorf("desktop circuit breaker: %d consecutive failures", failures)
				}
			} else {
				h.mu.Lock()
				h.state.DesktopConsecutiveFailures = 0
				h.mu.Unlock()
			}
		}
	}
	h.recordToolBatchSummary(toolCalls, toolMap, orderedResults)

	// 事务提交或回滚
	h.mu.Lock()
	txActive := h.state.Transaction.Active
	h.mu.Unlock()
	if txActive {
		hasErrors := false
		for _, r := range results {
			if r.Result.IsError {
				hasErrors = true
				break
			}
		}
		if hasErrors {
			h.rollbackTransaction()
		} else {
			h.commitTransaction()
		}
	}

	h.generateToolSummary(results)

	h.mu.Lock()
	h.state.Transition = TransitionContinue
	h.mu.Unlock()
	return desktopCircuitBreakerErr
}

func classifyToolErrorCause(r *executor.ToolTaskResult) string {
	if !isToolTaskResultError(r) {
		return ""
	}
	errorText := strings.ToLower(strings.TrimSpace(toolResultContent(r)))
	if r.Result.Error != "" {
		errorText = strings.ToLower(strings.TrimSpace(r.Result.Error + "\n" + errorText))
	}
	switch {
	case strings.Contains(errorText, "unknown tool"):
		return "unknown_tool"
	case strings.Contains(errorText, "invalid tool input json"):
		return "invalid_input"
	case strings.Contains(errorText, "permission denied"):
		return "permission_denied"
	case strings.Contains(errorText, "requires user approval"):
		return "permission_required"
	case isMCPSessionExpiredError(errorText):
		return "mcp_session_expired"
	case strings.Contains(errorText, "target page, context or browser has been closed") ||
		strings.Contains(errorText, "browser context has been closed") ||
		strings.Contains(errorText, "page has been closed"):
		return "browser_context_closed"
	case containsBrowserAccessChallengeError(errorText):
		return "browser_access_challenge"
	case strings.Contains(errorText, "not found in the current page snapshot") &&
		strings.Contains(errorText, "try capturing new snapshot"):
		return "browser_stale_ref"
	case strings.Contains(errorText, "interrupted") || strings.Contains(errorText, "aborted") || strings.Contains(errorText, "context canceled"):
		return "interrupted"
	case r.Error != nil && strings.Contains(strings.ToLower(r.Error.Error()), "panic"):
		return "panic"
	case r.Error != nil:
		return "tool_error"
	default:
		return "tool_result_error"
	}
}

func isMCPSessionExpiredError(text string) bool {
	return strings.Contains(text, "404") &&
		(strings.Contains(text, "session not found") ||
			strings.Contains(text, "session expired") ||
			strings.Contains(text, "invalid session"))
}

func containsBrowserAccessChallengeError(text string) bool {
	for _, marker := range []string{
		"slider", "captcha", "verification required", "login required",
		"滑块", "验证码", "需要登录",
	} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func isToolTaskResultError(r *executor.ToolTaskResult) bool {
	return r != nil && (r.Result.IsError || r.Error != nil)
}

func (h *Harness) recordToolBatchSummary(toolCalls []types.ToolCall, toolMap map[string]tools.Tool, orderedResults []*executor.ToolTaskResult) {
	if len(toolCalls) == 0 && len(orderedResults) == 0 {
		return
	}
	h.recordSessionEvent(types.SessionEventAgentToolBatch, buildToolBatchSummary(toolCalls, toolMap, orderedResults))
}

func buildToolBatchSummary(toolCalls []types.ToolCall, toolMap map[string]tools.Tool, orderedResults []*executor.ToolTaskResult) map[string]any {
	byTool := make(map[string]int)
	resultByCallID := make(map[string]*executor.ToolTaskResult, len(orderedResults))
	errorCauses := make(map[string]int)
	primaryErrorCause := ""
	errorCount := 0
	for _, r := range orderedResults {
		if r == nil {
			continue
		}
		resultByCallID[r.CallID] = r
		if !isToolTaskResultError(r) {
			continue
		}
		errorCount++
		cause := classifyToolErrorCause(r)
		if cause == "" {
			cause = "unknown"
		}
		if primaryErrorCause == "" {
			primaryErrorCause = cause
		}
		errorCauses[cause]++
	}

	mutatingCount := 0
	readOnlyCount := 0
	unknownToolCount := 0
	validationCount := 0
	calls := make([]map[string]any, 0, min(len(toolCalls), 20))
	validationCommands := make([]string, 0, 5)
	for _, call := range toolCalls {
		byTool[call.Name]++
		tool, knownTool := toolMap[call.Name]
		readOnly := false
		mutating := false
		if knownTool {
			info := tool.Info()
			readOnly = info.IsReadOnly
			mutating = !info.IsReadOnly
		}
		validation := isValidationToolCall(call)
		if mutating {
			mutatingCount++
		} else if readOnly {
			readOnlyCount++
		} else {
			unknownToolCount++
		}
		if validation {
			validationCount++
			if len(validationCommands) < 5 {
				validationCommands = append(validationCommands, safeToolCallSummary(call, 180))
			}
		}
		if len(calls) >= 20 {
			continue
		}
		item := map[string]any{
			"call_id":    call.ID,
			"name":       call.Name,
			"summary":    safeToolCallSummary(call, 220),
			"mutating":   mutating,
			"read_only":  readOnly,
			"validation": validation,
			"status":     "ok",
		}
		if r, ok := resultByCallID[call.ID]; ok && isToolTaskResultError(r) {
			item["status"] = "error"
			if cause := classifyToolErrorCause(r); cause != "" {
				item["error_cause"] = cause
			}
		} else if _, ok := resultByCallID[call.ID]; !ok {
			item["status"] = "missing_result"
		}
		calls = append(calls, item)
	}

	status := "ok"
	if errorCount > 0 {
		status = "error"
	}
	summary := fmt.Sprintf(
		"tools=%d read_only=%d mutating=%d validation=%d errors=%d",
		len(toolCalls),
		readOnlyCount,
		mutatingCount,
		validationCount,
		errorCount,
	)
	if unknownToolCount > 0 {
		summary += fmt.Sprintf(" unknown=%d", unknownToolCount)
	}
	if primaryErrorCause != "" {
		summary += " primary_error=" + primaryErrorCause
	}

	data := map[string]any{
		"summary":                    summary,
		"status":                     status,
		"tool_call_count":            len(toolCalls),
		"read_only_tool_call_count":  readOnlyCount,
		"mutating_tool_call_count":   mutatingCount,
		"validation_tool_call_count": validationCount,
		"error_count":                errorCount,
		"by_tool":                    byTool,
		"calls":                      calls,
	}
	if unknownToolCount > 0 {
		data["unknown_tool_call_count"] = unknownToolCount
	}
	if len(errorCauses) > 0 {
		data["error_causes"] = errorCauses
		data["primary_error_cause"] = primaryErrorCause
	}
	if len(validationCommands) > 0 {
		data["validation_commands"] = validationCommands
	}
	if len(toolCalls) > len(calls) {
		data["truncated_calls"] = len(toolCalls) - len(calls)
	}
	return data
}

func isValidationToolCall(call types.ToolCall) bool {
	if call.Name != "bash" {
		return false
	}
	input, err := executor.ParseToolInput(call)
	if err != nil {
		return false
	}
	cmd, ok := input["command"]
	if !ok {
		return false
	}
	command := strings.ToLower(fmt.Sprint(cmd))
	markers := []string{
		"go test", "go vet", "go build",
		"cargo test", "cargo clippy", "cargo build",
		"npm test", "npm run test", "npm run lint", "npm run build",
		"pnpm test", "pnpm lint", "pnpm build",
		"yarn test", "yarn lint", "yarn build",
		"pytest", "vitest", "tsc", "eslint",
	}
	for _, marker := range markers {
		if strings.Contains(command, marker) {
			return true
		}
	}
	return false
}

func safeToolCallSummary(call types.ToolCall, limit int) string {
	summary := sanitizeEventString(summarizeToolCall(call))
	if limit <= 0 || len(summary) <= limit {
		return summary
	}
	return summary[:limit] + "..."
}

// buildCompactSummaryV2 分层构建结构化压缩摘要
// - 用户消息: 保留全文（任务指令是关键上下文）
// - 助手文本: 超过 300 字符则截断
// - 工具调用: 折叠为 1 行（工具名 + 关键参数）
// - 工具结果: 提取关键行（错误、文件路径、测试结果）
// buildToolDefs 智能工具分发：长对话时发送核心工具、MCP 工具和最近使用过的工具
// 短对话或前 3 轮发送全部工具，保证模型有完整的工具上下文
func (h *Harness) buildToolDefs() []tools.ToolDef {
	allTools := h.state.Tools
	turnCount := h.state.TurnCount

	// 始终按名称排序，保证工具定义字节序列稳定（对 Prompt Caching 关键）
	sort.Slice(allTools, func(i, j int) bool {
		return allTools[i].Info().Name < allTools[j].Info().Name
	})

	// 前 3 轮或工具数不多时，发送全部
	if turnCount <= 3 || len(allTools) <= 5 {
		defs := make([]tools.ToolDef, len(allTools))
		for i, t := range allTools {
			defs[i] = t.Info()
		}
		return h.filterResearchObservationTools(defs)
	}

	// 核心工具：始终发送
	coreTools := map[string]bool{
		"bash": true, "read": true, "write": true, "edit": true,
		// 深度研究可能在多轮浏览后才收敛；完成工具必须始终可见，
		// 否则模型只能继续调用 MCP 工具而无法提交结构化结果。
		"research_report_submit": true,
	}
	// 统计最近使用过的工具
	recentTools := make(map[string]bool)
	msgs := h.state.Messages
	scanStart := len(msgs) - 10
	if scanStart < 0 {
		scanStart = 0
	}
	for i := scanStart; i < len(msgs); i++ {
		for _, part := range msgs[i].Parts {
			if tc, ok := part.(types.ToolCall); ok {
				recentTools[tc.Name] = true
			}
			if tr, ok := part.(types.ToolResult); ok && tr.Error != "" {
				// 工具出错时扩大工具集，方便模型排查
				recentTools["grep"] = true
				recentTools["glob"] = true
			}
		}
	}

	// 过滤工具
	var defs []tools.ToolDef
	for _, t := range allTools {
		name := t.Info().Name
		if coreTools[name] || strings.HasPrefix(name, "mcp_") || recentTools[name] {
			defs = append(defs, t.Info())
		}
	}
	if len(defs) == 0 {
		// fallback: 至少发送核心工具
		for _, t := range allTools {
			if coreTools[t.Info().Name] {
				defs = append(defs, t.Info())
			}
		}
	}
	return h.filterResearchObservationTools(defs)
}

// ============================================================================
// 工具摘要 — 异步生成工具使用摘要
// 参考: Claude Code Tool Use Summary 系统
// ============================================================================

// generateToolSummary 异步生成工具摘要 + TDD 检测
func (h *Harness) generateToolSummary(results map[string]*executor.ToolTaskResult) {
	turnCount := h.state.TurnCount
	safego.Go("harness.generate_tool_summary", func() {
		summaryBody, testCmd, testOutput := buildToolSummaryBody(turnCount, results)
		var sb strings.Builder
		sb.WriteString(summaryBody)

		// TDD 循环: 检测到测试失败时激活自动修复模式
		// 所有 TDDLoop 操作在锁内执行
		h.mu.Lock()
		if testOutput != "" && strings.Contains(testOutput, "--- FAIL") {
			h.state.TDDLoop.Active = true
			h.state.TDDLoop.Mode = "test"
			if h.state.TDDLoop.MaxRetries == 0 {
				h.state.TDDLoop.MaxRetries = 3
			}
			h.state.TDDLoop.RetryCount++
			h.state.TDDLoop.LastTestCmd = testCmd
			h.state.TDDLoop.ErrorOutput = testOutput

			// 提取失败测试名称
			h.state.TDDLoop.FailedTests = nil
			for _, line := range strings.Split(testOutput, "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "--- FAIL:") {
					h.state.TDDLoop.FailedTests = append(h.state.TDDLoop.FailedTests, line)
				}
			}

			sb.WriteString(fmt.Sprintf("\n[TDD Fix Mode] 第 %d/%d 次修复\n", h.state.TDDLoop.RetryCount, h.state.TDDLoop.MaxRetries))
			if h.state.TDDLoop.RetryCount >= h.state.TDDLoop.MaxRetries {
				sb.WriteString("已达到最大重试次数，请手动介入。\n")
				h.state.TDDLoop.Reset()
			}
			// Build 循环: 检测到编译/构建错误时激活自动修复
		} else if hasBuildErrors(results) {
			h.state.TDDLoop.Active = true
			h.state.TDDLoop.Mode = "build"
			if h.state.TDDLoop.MaxRetries == 0 {
				h.state.TDDLoop.MaxRetries = 3
			}
			h.state.TDDLoop.RetryCount++
			h.state.TDDLoop.ErrorOutput = extractBuildErrors(results)

			sb.WriteString(fmt.Sprintf("\n[Build Fix Mode] 第 %d/%d 次修复\n", h.state.TDDLoop.RetryCount, h.state.TDDLoop.MaxRetries))
			sb.WriteString(h.state.TDDLoop.ErrorOutput)
			if h.state.TDDLoop.RetryCount >= h.state.TDDLoop.MaxRetries {
				sb.WriteString("已达到最大重试次数，请手动介入。\n")
				h.state.TDDLoop.Reset()
			}
		} else if testOutput != "" && !strings.Contains(testOutput, "FAIL") {
			// 测试全部通过，清除 TDD 状态
			if h.state.TDDLoop.Active {
				sb.WriteString("\n[TDD] 全部测试通过! 修复成功。\n")
				h.state.TDDLoop.Reset()
			}
		}
		h.state.PendingToolSummary = sb.String()
		h.mu.Unlock()
	})
}

// ============================================================================
// 控制方法
// ============================================================================

// ============================================================================
// 错误检测辅助函数
// ============================================================================

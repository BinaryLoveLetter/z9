package harness

import (
	"strings"

	"github.com/alaric-ai/alaric/internal/executor"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

const researchBudgetPromptMarker = "[Alaric research observation budget reached]"

const researchBudgetPrompt = researchBudgetPromptMarker + `
本 Run 的研究探索预算已经用尽。停止继续调用浏览器、网页搜索、网页抓取等探索工具；请立即整理当前 Run 已取得的证据，并调用 research_report_submit 提交完整结构化报告。不要只输出自然语言总结。`

type researchObservationBudgetState struct {
	limit      int
	count      int
	reached    bool
	promptSent bool
}

// SetResearchObservationBudget 为每次 Run 设置成功研究探索调用的上限。
// limit <= 0 时关闭该机制；设置只影响显式启用它的 Harness。
func (h *Harness) SetResearchObservationBudget(limit int) {
	if h == nil {
		return
	}
	if limit < 0 {
		limit = 0
	}
	h.mu.Lock()
	h.researchObservationBudget = researchObservationBudgetState{limit: limit}
	h.mu.Unlock()
}

// resetResearchObservationBudgetLocked 在 Run 输入已经追加后调用。
// 配置的 limit 跨 Run 保留，计数、收缩状态和一次性提示按 Run 重置。
func (h *Harness) resetResearchObservationBudgetLocked() {
	limit := h.researchObservationBudget.limit
	h.researchObservationBudget = researchObservationBudgetState{limit: limit}
}

func (h *Harness) recordSuccessfulResearchObservations(calls []types.ToolCall, results []*executor.ToolTaskResult) {
	if h == nil || len(calls) == 0 || len(results) == 0 {
		return
	}
	h.mu.Lock()
	enabled := h.researchObservationBudget.limit > 0
	h.mu.Unlock()
	if !enabled {
		return
	}

	resultByCallID := make(map[string]*executor.ToolTaskResult, len(results))
	for _, result := range results {
		if result != nil {
			resultByCallID[result.CallID] = result
		}
	}
	successCount := 0
	for _, call := range calls {
		result, ok := resultByCallID[call.ID]
		if !ok || isToolTaskResultError(result) || !isResearchObservationToolCall(call) {
			continue
		}
		successCount++
	}
	if successCount == 0 {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.researchObservationBudget.limit <= 0 {
		return
	}
	h.researchObservationBudget.count += successCount
	if h.researchObservationBudget.count >= h.researchObservationBudget.limit {
		h.researchObservationBudget.reached = true
	}
}

func (h *Harness) takeResearchObservationBudgetPrompt() *types.Message {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	budget := &h.researchObservationBudget
	if budget.limit <= 0 || !budget.reached || budget.promptSent {
		return nil
	}
	budget.promptSent = true
	message := types.Message{
		Role:  types.RoleSystem,
		Parts: []types.ContentPart{types.TextContent{Text: researchBudgetPrompt}},
	}
	ensureMessageIdentity(&message)
	return &message
}

func (h *Harness) filterResearchObservationTools(definitions []tools.ToolDef) []tools.ToolDef {
	if h == nil || len(definitions) == 0 {
		return definitions
	}
	h.mu.Lock()
	exhausted := h.researchObservationBudget.limit > 0 && h.researchObservationBudget.reached
	h.mu.Unlock()
	if !exhausted {
		return definitions
	}
	filtered := make([]tools.ToolDef, 0, len(definitions))
	for _, definition := range definitions {
		if isResearchObservationToolName(definition.Name) {
			continue
		}
		filtered = append(filtered, definition)
	}
	return filtered
}

func isResearchObservationToolCall(call types.ToolCall) bool {
	name := strings.ToLower(strings.TrimSpace(call.Name))
	if name == "research_report_submit" {
		return false
	}
	input, _ := executor.ParseToolInput(call)
	switch name {
	case "browser":
		action := strings.ToLower(strings.TrimSpace(stringValueForResearchBudget(input["action"])))
		if action == "" {
			action = "screenshot"
		}
		return isBrowserObservationAction(action)
	case "mcp_call_tool":
		toolName := stringValueForResearchBudget(input["tool_name"])
		if toolName == "" {
			toolName = stringValueForResearchBudget(input["tool"])
		}
		return isResearchObservationToolName(toolName)
	default:
		return isResearchObservationToolName(name)
	}
}

func isResearchObservationToolName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "", "research_report_submit":
		return false
	case "browser", "web_fetch", "web_search", "mcp_call_tool":
		return true
	}
	if !strings.Contains(name, "browser") && !strings.Contains(name, "chrome") && !strings.Contains(name, "playwright") {
		return false
	}
	for _, action := range []string{"navigate", "snapshot", "screenshot", "read", "evaluate", "tabs", "wait", "find"} {
		if strings.Contains(name, action) {
			return true
		}
	}
	return false
}

func isBrowserObservationAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "navigate", "snapshot", "screenshot", "screenshot_analyze", "read", "read_page", "evaluate", "tabs", "wait", "find", "back", "forward":
		return true
	default:
		return false
	}
}

func stringValueForResearchBudget(value any) string {
	text, _ := value.(string)
	return text
}

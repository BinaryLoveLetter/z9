package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/z9-ai/z9/internal/db"
	"github.com/z9-ai/z9/internal/executor"
	"github.com/z9-ai/z9/internal/tools"
	"github.com/z9-ai/z9/internal/types"
)

// ============================================================================
// Harness — Agent 编排循环
// 参考: Claude Code queryLoop + Codex ThreadManager + Harness 模式
// 核心能力: State 跨轮次传递 + 恢复路径 + Token Budget + 工具摘要
// ============================================================================

// State 编排状态（跨轮次持久化）
// 参考: Claude Code queryLoop State 结构体
type State struct {
	Messages     []types.Message
	SystemPrompt string
	ToolContext  types.ToolContext
	Tools        []tools.Tool
	Provider     LLMProvider

	// 压缩追踪
	AutoCompactTracking CompactTracking

	// 恢复计数器
	MaxOutputTokensRecoveryCount int
	HasAttemptedReactiveCompact  bool
	MaxOutputTokensOverride      int

	// 工具摘要
	PendingToolSummary string

	// 流控制
	TurnCount           int
	MaxTurns            int
	MaxToolCallsPerTurn int
	Transition          Transition

	// Session 持久化
	SessionID     string
	ThreadID      string
	DB            *db.DB
	eventRecorder SessionEventRecorder
}

// SessionEventRecorder persists append-only session runtime events.
type SessionEventRecorder interface {
	AppendSessionEvent(event *types.SessionEvent) (int64, error)
}

// CompactTracking 自动压缩追踪
// 参考: Claude Code AutoCompactTracking + Codex compact.rs
type CompactTracking struct {
	Enabled       bool
	TokenBudget   int64
	TaskBudget    int
	CompactCount  int
	LastCompactAt time.Time
}

// Transition 状态转换标记
type Transition string

const (
	TransitionContinue            Transition = "continue"
	TransitionComplete            Transition = "complete"
	TransitionAborted             Transition = "aborted"
	TransitionTokenBudgetExceeded Transition = "token_budget_exceeded"
	TransitionMaxTurns            Transition = "max_turns"
	TransitionError               Transition = "error"
)

// LLMProvider LLM 提供商接口
type LLMProvider interface {
	StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent
	Model() types.Model
}

// Harness 编排引擎
type Harness struct {
	mu       sync.Mutex
	state    *State
	executor *executor.StreamingExecutor

	// 中止信号
	abortChan chan struct{}
	aborted   bool

	// 事件流
	eventCh chan Event
}

// Event 编排事件
type Event struct {
	Type EventType
	Data any
}

// ToolCallData 工具调用事件数据
type ToolCallData struct {
	ID     string
	Name   string
	Input  map[string]any
	Status string // "running" | "done" | "error"
}

// ToolResultData 工具结果事件数据
type ToolResultData struct {
	CallID  string
	Name    string
	Content string
	IsError bool
	File    string // 关联文件路径
}

// UsageData Token 用量事件数据
type UsageData struct {
	InputTokens  int64
	OutputTokens int64
}

// EventType 编排事件类型
type EventType string

const (
	EventTurnStarted    EventType = "turn_started"
	EventTurnComplete             = "turn_complete"
	EventToolCall                 = "tool_call"
	EventToolResult               = "tool_result"
	EventError                    = "error"
	EventCompact                  = "compact"
	EventBudgetExceeded           = "budget_exceeded"
	EventContentDelta             = "content_delta"
	EventContentDone              = "content_done"
	EventThinking                 = "thinking"
	EventUsage                    = "usage"
)

// Option 编排引擎可选配置
type Option func(*Harness)

// WithThreadID 设置 Agent 线程 ID
func WithThreadID(threadID string) Option {
	if threadID == "" {
		threadID = "main"
	}
	return func(h *Harness) {
		h.state.ThreadID = threadID
	}
}

// WithMaxTurns 覆盖最大轮次
func WithMaxTurns(n int) Option {
	return func(h *Harness) {
		if n > 0 {
			h.state.MaxTurns = n
		}
	}
}

// New 创建编排引擎
func New(provider LLMProvider, systemPrompt string, tls []tools.Tool, database *db.DB, sessionID string, maxTurns, maxToolCallsPerTurn int, permMode types.PermissionMode, permChecker types.PermissionChecker, opts ...Option) *Harness {
	if maxTurns <= 0 {
		maxTurns = 50
	}
	if maxToolCallsPerTurn <= 0 {
		maxToolCallsPerTurn = 8
	}
	if permMode == "" {
		permMode = types.ModeAcceptEdits
	}
	h := &Harness{
		state: &State{
			SystemPrompt:        systemPrompt,
			Tools:               tls,
			Provider:            provider,
			MaxTurns:            maxTurns,
			MaxToolCallsPerTurn: maxToolCallsPerTurn,
			Transition:          TransitionContinue,
			SessionID:           sessionID,
			ThreadID:            "main",
			eventRecorder:       database,
			DB:                  database,
			ToolContext: types.ToolContext{
				Permissions: &types.PermissionContext{Mode: permMode},
				PermChecker: permChecker,
			},
			AutoCompactTracking: CompactTracking{
				Enabled:     true,
				TokenBudget: provider.Model().ContextWindow,
				TaskBudget:  10,
			},
		},
		executor:  executor.NewStreamingExecutor(),
		abortChan: make(chan struct{}),
		eventCh:   make(chan Event, 100),
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// ============================================================================
// Run — 主编排循环
// ============================================================================

// Run 启动编排循环
func (h *Harness) Run(ctx context.Context, messages []types.Message) ([]types.Message, error) {
	h.mu.Lock()
	appended := h.appendMessagesLocked(messages)
	if len(messages) > 0 && h.state.Transition != TransitionContinue {
		h.state.Transition = TransitionContinue
	}
	h.mu.Unlock()
	h.recordMessages(types.SessionEventUserMessage, appended)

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
			h.mu.Unlock()
			h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{"status": string(TransitionAborted), "reason": ctx.Err().Error()})
			return msgs, ctx.Err()
		case <-h.abortChan:
			h.mu.Lock()
			h.state.Transition = TransitionAborted
			msgs := h.copyMessages()
			h.mu.Unlock()
			h.recordSessionEvent(types.SessionEventSessionStatus, map[string]any{"status": string(TransitionAborted), "reason": "aborted"})
			return msgs, fmt.Errorf("aborted")
		default:
		}

		if err := h.runTurn(ctx); err != nil {
			if recoveryErr := h.attemptRecovery(ctx, err); recoveryErr != nil {
				h.mu.Lock()
				h.state.Transition = TransitionError
				msgs := h.copyMessages()
				h.mu.Unlock()
				h.recordSessionEvent(types.SessionEventError, map[string]any{"error": sanitizeEventString(recoveryErr.Error()), "original_error": sanitizeEventString(err.Error())})
				return msgs, fmt.Errorf("unrecoverable error: %w", recoveryErr)
			}
			continue
		}

		h.persistMessages()
	}

	h.mu.Lock()
	msgs := h.copyMessages()
	h.mu.Unlock()
	return msgs, nil
}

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
			_ = err
		}
	}

	promptTokens := int64(0)
	completionTokens := int64(0)
	for _, msg := range msgs {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				if msg.Role == types.RoleAssistant {
					completionTokens += int64(len(text.Text) / 4)
				} else {
					promptTokens += int64(len(text.Text) / 4)
				}
			}
		}
	}
	h.state.DB.Conn().Exec(
		"UPDATE sessions SET prompt_tokens=?, completion_tokens=?, message_count=(SELECT COUNT(*) FROM messages WHERE session_id=?), updated_at=strftime('%s', 'now') WHERE id=?",
		promptTokens, completionTokens, sessionID, sessionID)
}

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

	if h.state.AutoCompactTracking.Enabled {
		if exceeded := h.checkTokenBudget(); exceeded {
			h.state.Transition = TransitionTokenBudgetExceeded
			h.mu.Unlock()
			h.emitEvent(EventBudgetExceeded, nil)
			return fmt.Errorf("token budget exceeded")
		}
	}

	h.state.TurnCount++
	h.mu.Unlock()
	h.emitEvent(EventTurnStarted, h.state.TurnCount)

	if h.state.PendingToolSummary != "" {
		summaryMsg := types.Message{
			Role: types.RoleUser,
			Parts: []types.ContentPart{
				types.TextContent{Text: "[Tool Use Summary]\n" + h.state.PendingToolSummary},
			},
		}
		ensureMessageIdentity(&summaryMsg)
		h.mu.Lock()
		h.state.Messages = append(h.state.Messages, summaryMsg)
		h.state.PendingToolSummary = ""
		h.mu.Unlock()
	}

	// 4. 构建工具定义列表
	toolDefs := make([]tools.ToolDef, len(h.state.Tools))
	for i, t := range h.state.Tools {
		toolDefs[i] = t.Info()
	}

	// 5. API 流式调用
	h.mu.Lock()
	currentMsgs := h.copyMessages()
	h.mu.Unlock()
	eventCh := h.state.Provider.StreamResponse(ctx, currentMsgs, h.state.SystemPrompt, toolDefs)

	// 6. 流式处理事件
	assistantMsg, toolCalls, err := h.processStream(ctx, eventCh)
	if err != nil {
		return fmt.Errorf("stream processing error: %w", err)
	}

	// 7. 追加 assistant 消息
	h.mu.Lock()
	ensureMessageIdentity(&assistantMsg)
	h.state.Messages = append(h.state.Messages, assistantMsg)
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

// ============================================================================
// processStream — 处理 LLM 流式响应
// ============================================================================

func (h *Harness) processStream(ctx context.Context, eventCh <-chan types.ProviderEvent) (types.Message, []types.ToolCall, error) {
	msg := types.Message{
		Role: types.RoleAssistant,
	}
	var toolCalls []types.ToolCall
	var textBuf string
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
			h.emitEvent(EventContentDone, textBuf)

		case types.EventThinkingDelta:
			msg.Parts = append(msg.Parts, types.ReasoningContent{Content: event.Delta})
			h.emitEvent(EventThinking, event.Delta)

		case types.EventToolUseStart:
			if event.Tool != nil {
				toolCalls = append(toolCalls, *event.Tool)
			}

		case types.EventComplete:
			if event.Usage != nil {
				totalUsage = *event.Usage
				h.emitEvent(EventUsage, UsageData{
					InputTokens:  totalUsage.InputTokens,
					OutputTokens: totalUsage.OutputTokens,
				})
				h.recordSessionEvent(types.SessionEventUsage, map[string]any{
					"input_tokens":  totalUsage.InputTokens,
					"output_tokens": totalUsage.OutputTokens,
				})
			}
			if textBuf != "" && !textFinalized {
				msg.Parts = append(msg.Parts, types.TextContent{Text: textBuf})
				textFinalized = true
				h.emitEvent(EventContentDone, textBuf)
			}
			finish := types.Finish{
				Reason:       "stop",
				InputTokens:  totalUsage.InputTokens,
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

// ============================================================================
// processToolCalls — 处理工具调用
// ============================================================================

func (h *Harness) processToolCalls(ctx context.Context, toolCalls []types.ToolCall) error {
	toolMap := make(map[string]tools.Tool)
	for _, t := range h.state.Tools {
		toolMap[t.Info().Name] = t
	}

	for _, call := range toolCalls {
		tool, ok := toolMap[call.Name]
		if !ok {
			errMsg := types.Message{
				Role: types.RoleTool,
				Parts: []types.ContentPart{
					types.ToolResult{
						ToolCallID: call.ID,
						Content:    fmt.Sprintf("Error: Unknown tool '%s'", call.Name),
						IsError:    true,
					},
				},
			}
			ensureMessageIdentity(&errMsg)
			h.state.Messages = append(h.state.Messages, errMsg)
			continue
		}

		input, err := executor.ParseToolInput(call)
		if err != nil {
			msg := types.Message{
				Role: types.RoleTool,
				Parts: []types.ContentPart{
					types.ToolResult{ToolCallID: call.ID, Content: err.Error(), IsError: true},
				},
			}
			ensureMessageIdentity(&msg)
			h.state.Messages = append(h.state.Messages, msg)
			continue
		}

		task := executor.ToolTask{
			Call:    call,
			Tool:    tool,
			Input:   input,
			Context: h.state.ToolContext,
		}
		h.executor.QueueTask(ctx, task)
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

	results := h.executor.WaitAll(ctx)

	toolMsgs := executor.BuildToolResultMessages(results)
	for i := range toolMsgs {
		ensureMessageIdentity(&toolMsgs[i])
	}
	h.state.Messages = append(h.state.Messages, toolMsgs...)

	for _, r := range results {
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
			CallID:  r.CallID,
			Name:    toolName,
			Content: content,
			IsError: r.Result.IsError,
		})
		h.recordSessionEvent(types.SessionEventAgentToolResult, map[string]any{
			"call_id":  r.CallID,
			"name":     toolName,
			"content":  sanitizeEventString(content),
			"is_error": r.Result.IsError,
		})
	}

	h.generateToolSummary(results)

	h.state.Transition = TransitionContinue
	return nil
}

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
	// 每次提升 50%
	h.state.MaxOutputTokensOverride = int(float64(h.state.MaxOutputTokensOverride) * 1.5)
	if h.state.MaxOutputTokensOverride == 0 {
		h.state.MaxOutputTokensOverride = int(float64(h.state.Provider.Model().DefaultMaxTokens) * 1.5)
	}
	h.state.Transition = TransitionContinue
	return nil
}

// ============================================================================
// Context Compaction — 上下文压缩
// 参考: Codex compact.rs + Claude Code autoCompactTracking
// ============================================================================

// compact 执行上下文压缩
func (h *Harness) compact(ctx context.Context) error {
	h.state.AutoCompactTracking.CompactCount++
	h.state.AutoCompactTracking.LastCompactAt = time.Now()

	// 保留最近 5 条用户消息
	keepRecent := 5
	if len(h.state.Messages) <= keepRecent {
		return nil
	}

	// 找到最近 5 条 user 消息的起始位置
	userCount := 0
	keepFrom := len(h.state.Messages)
	for i := len(h.state.Messages) - 1; i >= 0; i-- {
		if h.state.Messages[i].Role == types.RoleUser {
			userCount++
			if userCount >= keepRecent {
				keepFrom = i
				break
			}
		}
	}

	// 构建压缩历史：[摘要消息] + [保留的最近消息]
	summaryText := h.buildCompactSummary(keepFrom)
	compactMsg := types.Message{
		Role: types.RoleSystem,
		Parts: []types.ContentPart{
			types.TextContent{Text: "[上下文压缩摘要]\n" + summaryText},
		},
	}
	ensureMessageIdentity(&compactMsg)

	recentMsgs := h.state.Messages[keepFrom:]
	newMessages := make([]types.Message, 0, len(recentMsgs)+1)
	newMessages = append(newMessages, compactMsg)
	newMessages = append(newMessages, recentMsgs...)
	h.state.Messages = newMessages

	// Token 预算衰减
	decayFactor := 1.0 - float64(h.state.AutoCompactTracking.CompactCount)*0.1
	if decayFactor < 0.5 {
		decayFactor = 0.5
	}
	h.state.AutoCompactTracking.TokenBudget = int64(float64(h.state.Provider.Model().ContextWindow) * decayFactor)

	h.emitEvent(EventCompact, fmt.Sprintf("compact #%d: %d → %d 条消息", h.state.AutoCompactTracking.CompactCount, len(recentMsgs)+keepFrom, len(newMessages)))
	h.recordSessionEvent(types.SessionEventContextTransform, map[string]any{
		"type":          "compact",
		"compact_count": h.state.AutoCompactTracking.CompactCount,
		"before":        len(recentMsgs) + keepFrom,
		"after":         len(newMessages),
	})
	return nil
}

// buildCompactSummary 为早期消息构建摘要
func (h *Harness) buildCompactSummary(keepFrom int) string {
	if keepFrom <= 0 {
		return "对话开始"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("对话前 %d 条消息的摘要:\n\n", keepFrom))

	userMsgCount := 0
	toolCallCount := 0
	for i := 0; i < keepFrom; i++ {
		msg := h.state.Messages[i]
		switch msg.Role {
		case types.RoleUser:
			userMsgCount++
			for _, part := range msg.Parts {
				if text, ok := part.(types.TextContent); ok {
					content := text.Text
					if len(content) > 200 {
						content = content[:200] + "..."
					}
					sb.WriteString(fmt.Sprintf("[用户] %s\n", content))
				}
			}
		case types.RoleAssistant:
			for _, part := range msg.Parts {
				if text, ok := part.(types.TextContent); ok {
					content := text.Text
					if len(content) > 300 {
						content = content[:300] + "..."
					}
					sb.WriteString(fmt.Sprintf("[助手] %s\n", content))
				}
				if _, ok := part.(types.ToolCall); ok {
					toolCallCount++
				}
			}
		}
		if sb.Len() > 4000 {
			sb.WriteString("\n... [摘要已截断]")
			break
		}
	}

	sb.WriteString(fmt.Sprintf("\n共计 %d 条用户消息, %d 次工具调用", userMsgCount, toolCallCount))
	return sb.String()
}

// checkTokenBudget 检查 Token 预算（使用更精确的估算）
func (h *Harness) checkTokenBudget() bool {
	estimatedTokens := h.estimateTotalTokens()
	threshold := int64(float64(h.state.AutoCompactTracking.TokenBudget) * 0.95)
	return estimatedTokens >= threshold
}

// estimateTotalTokens 估算消息总 token 数
func (h *Harness) estimateTotalTokens() int64 {
	var total int64
	for _, msg := range h.state.Messages {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				total += int64(len(text.Text)/4 + 1) // 英文 4 char/token
			} else {
				total += 50 // 工具调用/结果占用约 50 token
			}
		}
	}
	return total
}

// ============================================================================
// 工具摘要 — 异步生成工具使用摘要
// 参考: Claude Code Tool Use Summary 系统
// ============================================================================

// generateToolSummary 异步生成工具摘要
func (h *Harness) generateToolSummary(results map[string]*executor.ToolTaskResult) {
	turnCount := h.state.TurnCount
	go func() {
		summary := fmt.Sprintf("Tools used in turn %d:\n", turnCount)
		for id, r := range results {
			status := "success"
			if r.Result.IsError {
				status = "failed: " + r.Result.Error
			}
			content := r.Result.Content
			if len(content) > 500 {
				content = content[:500] + "..."
			}
			summary += fmt.Sprintf("- [%s] status=%s output=%s\n", id, status, content)
		}

		h.mu.Lock()
		h.state.PendingToolSummary = summary
		h.mu.Unlock()
	}()
}

// ============================================================================
// 控制方法
// ============================================================================

// Abort 中止编排循环
func (h *Harness) Abort() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.aborted {
		h.aborted = true
		close(h.abortChan)
		h.executor.Interrupt()
	}
}

// State 获取当前状态（只读副本）
func (h *Harness) State() State {
	h.mu.Lock()
	defer h.mu.Unlock()
	return *h.state
}

// Messages 获取当前消息列表
func (h *Harness) Messages() []types.Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.Messages
}

// SetMessages replaces the in-memory conversation history without running a turn.
func (h *Harness) SetMessages(messages []types.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	copied := make([]types.Message, len(messages))
	copy(copied, messages)
	for i := range copied {
		ensureMessageIdentity(&copied[i])
	}
	h.state.Messages = copied
}

// Compact 压缩当前上下文
func (h *Harness) Compact(ctx context.Context) error {
	return h.compact(ctx)
}

// Model 返回当前使用的模型信息
func (h *Harness) Model() types.Model {
	return h.state.Provider.Model()
}

// Tools returns the registered tool list.
func (h *Harness) Tools() []tools.Tool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.Tools
}

// SystemPrompt returns the current system prompt.
func (h *Harness) SystemPrompt() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.SystemPrompt
}

// SetRuntime 注入工具执行运行时扩展
func (h *Harness) SetRuntime(runtime types.ToolRuntime) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.state.ToolContext.Runtime = runtime
}

// SetPermissionRequester installs an interactive approval bridge on top of the
// current runtime. If no requester is provided, the runtime is left unchanged.
func (h *Harness) SetPermissionRequester(requester types.PermissionRequester) {
	if requester == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	base := h.state.ToolContext.Runtime
	if wrapper, ok := base.(*permissionRuntime); ok {
		wrapper.requester = requester
		return
	}

	h.state.ToolContext.Runtime = &permissionRuntime{
		base:      base,
		requester: requester,
	}
}

type permissionRuntime struct {
	base      types.ToolRuntime
	requester types.PermissionRequester
}

func (r *permissionRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	if r != nil && r.base != nil {
		return r.base.PrepareCommand(ctx, cmd)
	}
	return cmd, nil
}

func (r *permissionRuntime) CleanupCommand(cmd *exec.Cmd) {
	if r != nil && r.base != nil {
		r.base.CleanupCommand(cmd)
	}
}

func (r *permissionRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	if r != nil && r.base != nil {
		return r.base.PreToolUse(ctx, data)
	}
	return types.HookDecision{Outcome: "allow"}
}

func (r *permissionRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
	if r != nil && r.base != nil {
		r.base.PostToolUse(ctx, data, result)
	}
}

func (r *permissionRuntime) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if r != nil && r.requester != nil {
		return r.requester.RequestPermission(ctx, data)
	}
	if r != nil && r.base != nil {
		return r.base.RequestPermission(ctx, data)
	}
	return types.PermissionDecision{
		Behavior: "deny",
		Reason:   "interactive permission approval is unavailable",
	}
}

// Events 获取事件通道
func (h *Harness) Events() <-chan Event {
	return h.eventCh
}

// CloseEvents 关闭事件通道，通知消费者不再有新事件
func (h *Harness) CloseEvents() {
	close(h.eventCh)
}

// emitEvent 发送事件
func (h *Harness) emitEvent(eventType EventType, data any) {
	defer func() { recover() }()
	select {
	case h.eventCh <- Event{Type: eventType, Data: data}:
	default:
	}
}

func (h *Harness) recordMessages(eventType types.SessionEventType, messages []types.Message) {
	for _, msg := range messages {
		h.recordSessionEvent(eventType, sessionMessageEventData(msg))
	}
}

func (h *Harness) recordSessionEvent(eventType types.SessionEventType, data any) {
	if h == nil || eventType == "" {
		return
	}
	h.mu.Lock()
	sessionID := h.state.SessionID
	threadID := h.state.ThreadID
	recorder := h.state.eventRecorder
	h.mu.Unlock()
	if recorder == nil || sessionID == "" {
		return
	}
	_, _ = recorder.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  threadID,
		Type:      eventType,
		Data:      sanitizeEventData(data),
	})
}

func sessionMessageEventData(msg types.Message) map[string]any {
	return map[string]any{
		"message_id": msg.ID,
		"role":       string(msg.Role),
		"model":      msg.Model,
		"summary":    messageSummary(msg),
		"parts":      len(msg.Parts),
	}
}

func messageSummary(msg types.Message) string {
	var parts []string
	for _, part := range msg.Parts {
		switch p := part.(type) {
		case types.TextContent:
			parts = append(parts, p.Text)
		case types.ToolCall:
			parts = append(parts, "tool_call:"+p.Name)
		case types.ToolResult:
			if p.IsError {
				parts = append(parts, "tool_result:error")
			} else {
				parts = append(parts, "tool_result")
			}
		case types.ReasoningContent:
			parts = append(parts, "thinking")
		case types.Finish:
			parts = append(parts, "finish:"+p.Reason)
		}
	}
	summary := sanitizeEventString(strings.Join(parts, "\n"))
	if len(summary) > 800 {
		summary = summary[:800] + "..."
	}
	return summary
}

func sanitizeEventData(value any) any {
	switch v := value.(type) {
	case nil:
		return nil
	case bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return v
	case string:
		return sanitizeEventString(v)
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = sanitizeEventData(item)
		}
		return out
	case map[string]string:
		out := make(map[string]string, len(v))
		for k, item := range v {
			out[k] = sanitizeEventString(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = sanitizeEventData(item)
		}
		return out
	case []string:
		out := make([]string, len(v))
		for i, item := range v {
			out[i] = sanitizeEventString(item)
		}
		return out
	default:
		data, err := json.Marshal(v)
		if err != nil {
			return sanitizeEventString(fmt.Sprint(v))
		}
		var decoded any
		if err := json.Unmarshal(data, &decoded); err != nil {
			return sanitizeEventString(string(data))
		}
		return sanitizeEventData(decoded)
	}
}

var (
	eventCredentialRE = regexp.MustCompile(`(?i)\b([a-z0-9_.-]*(?:api[_-]?key|secret|token|password)[a-z0-9_.-]*)\b\s*[:=]\s*("[^"]*"|'[^']*'|[^\s,;]+)`)
	eventBearerRE     = regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/-]+=*`)
	eventKeyRE        = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{8,}\b`)
)

func sanitizeEventString(text string) string {
	text = eventCredentialRE.ReplaceAllString(text, "$1=<redacted>")
	text = eventBearerRE.ReplaceAllString(text, "bearer <redacted>")
	text = eventKeyRE.ReplaceAllString(text, "sk-<redacted>")
	return text
}

// ============================================================================
// 错误检测辅助函数
// ============================================================================

func isContextOverflow(errMsg string) bool {
	keywords := []string{"prompt too long", "context length exceeded", "maximum context length", "token limit exceeded", "too many tokens"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isOutputTokenLimit(errMsg string) bool {
	keywords := []string{"max_tokens", "maximum output", "output length exceeded"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isCancellation(errMsg string) bool {
	keywords := []string{"aborted", "cancelled", "canceled", "timeout", "context canceled"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

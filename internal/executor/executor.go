package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

// ============================================================================
// StreamingExecutor — 流式工具执行器
// 参考: Claude Code StreamingToolExecutor
// 核心能力: 并发执行工具 + 非并发安全工具串行化 + 独立 abort
// ============================================================================

// ToolTask 单个工具的执行任务
type ToolTask struct {
	Call    types.ToolCall
	Tool    tools.Tool
	Input   map[string]any
	Context types.ToolContext
}

// ToolTaskResult 工具执行结果
type ToolTaskResult struct {
	CallID string
	Result types.ToolResult
	Error  error
}

// StreamingExecutor 流式工具执行器
type StreamingExecutor struct {
	mu           sync.Mutex
	completed    map[string]*ToolTaskResult
	pending      map[string]context.CancelFunc
	pendingCount int
	done         chan struct{}
}

// NewStreamingExecutor 创建流式执行器
func NewStreamingExecutor() *StreamingExecutor {
	return &StreamingExecutor{
		completed: make(map[string]*ToolTaskResult),
		pending:   make(map[string]context.CancelFunc),
		done:      make(chan struct{}, 1),
	}
}

// ============================================================================
// QueueTask — 入队一个工具任务
// ============================================================================

// QueueTask 入队工具任务并异步执行
func (e *StreamingExecutor) QueueTask(ctx context.Context, task ToolTask) {
	// 非并发安全工具 — 先等待所有 pending 任务完成
	if !task.Tool.Info().IsConcurrencySafe {
		e.waitPending(ctx)
	}

	// 为每个工具创建独立的 cancel context
	toolCtx, cancel := context.WithCancel(ctx)

	e.mu.Lock()
	e.pending[task.Call.ID] = cancel
	e.pendingCount++
	e.mu.Unlock()

	go func() {
		defer func() {
			e.mu.Lock()
			if _, ok := e.pending[task.Call.ID]; ok {
				delete(e.pending, task.Call.ID)
				e.pendingCount--
			}
			e.mu.Unlock()
			cancel()
			// 通知等待者
			e.notifyDone()
		}()

		// 执行工具（通过模板方法确保安全顺序）
		defer safego.RecoverFunc("executor.tool_task", func(err error) {
			e.mu.Lock()
			if _, stillPending := e.pending[task.Call.ID]; stillPending {
				e.completed[task.Call.ID] = &ToolTaskResult{
					CallID: task.Call.ID,
					Result: normalizeToolErrorResult(types.ToolResult{}, err),
					Error:  err,
				}
			}
			e.mu.Unlock()
		})

		task.Context.CallID = task.Call.ID
		result, err := tools.ExecuteTool(toolCtx, task.Tool, task.Input, task.Context)

		taskResult := &ToolTaskResult{
			CallID: task.Call.ID,
			Result: normalizeToolErrorResult(result, err),
			Error:  err,
		}

		e.mu.Lock()
		if _, stillPending := e.pending[task.Call.ID]; stillPending {
			e.completed[task.Call.ID] = taskResult
		}
		e.mu.Unlock()
	}()
}

// ============================================================================
// QueueTaskSync — 同步入队（阻塞直到完成）
// 用于非并发安全工具
// ============================================================================

// QueueTaskSync 同步入队工具任务
func (e *StreamingExecutor) QueueTaskSync(ctx context.Context, task ToolTask) *ToolTaskResult {
	toolCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	task.Context.CallID = task.Call.ID
	result, err := tools.ExecuteTool(toolCtx, task.Tool, task.Input, task.Context)

	taskResult := &ToolTaskResult{
		CallID: task.Call.ID,
		Result: normalizeToolErrorResult(result, err),
		Error:  err,
	}

	e.mu.Lock()
	e.completed[task.Call.ID] = taskResult
	e.mu.Unlock()

	return taskResult
}

// ============================================================================
// GetCompleted — 获取已完成的工具结果（非阻塞）
// ============================================================================

// GetCompleted 获取所有已完成的任务结果
func (e *StreamingExecutor) GetCompleted() map[string]*ToolTaskResult {
	e.mu.Lock()
	defer e.mu.Unlock()

	result := make(map[string]*ToolTaskResult)
	for id, r := range e.completed {
		result[id] = r
	}
	return result
}

// GetCompletedResult 获取单个已完成任务的结果
func (e *StreamingExecutor) GetCompletedResult(callID string) (*ToolTaskResult, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	r, ok := e.completed[callID]
	return r, ok
}

// ============================================================================
// WaitAll — 等待所有 pending 任务完成
// ============================================================================

// WaitAll 等待所有 pending 任务完成并返回结果，完成后清理 completed 状态
func (e *StreamingExecutor) WaitAll(ctx context.Context) map[string]*ToolTaskResult {
	e.waitPending(ctx)
	e.mu.Lock()
	defer e.mu.Unlock()

	result := make(map[string]*ToolTaskResult)
	for id, r := range e.completed {
		result[id] = r
	}
	e.completed = make(map[string]*ToolTaskResult) // 清理，防止跨轮次污染
	return result
}

// ============================================================================
// Interrupt — 中断：取消所有 pending 任务并收集已完成结果
// ============================================================================

// Interrupt 中断执行：取消所有 pending 任务
func (e *StreamingExecutor) Interrupt() {
	e.mu.Lock()
	defer e.mu.Unlock()

	for id, cancel := range e.pending {
		cancel()
		e.completed[id] = &ToolTaskResult{
			CallID: id,
			Result: types.ToolResult{
				Error:   "interrupted",
				IsError: true,
			},
		}
	}
	e.pending = make(map[string]context.CancelFunc)
	e.pendingCount = 0
}

// ============================================================================
// HasPending — 检查是否还有待处理的任务
// ============================================================================

// HasPending 检查是否还有待处理的任务
func (e *StreamingExecutor) HasPending() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.pendingCount > 0
}

// HasCompleted 检查是否有已完成的任务
func (e *StreamingExecutor) HasCompleted() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.completed) > 0
}

// ============================================================================
// BuildToolResultMessages — 将工具结果转换为消息
// ============================================================================

// BuildToolResultMessages 将执行结果转换为 ToolResult 消息
func BuildToolResultMessages(results map[string]*ToolTaskResult) []types.Message {
	return buildToolResultMessages(OrderedToolTaskResultsForCalls(nil, results))
}

// BuildToolResultMessagesForCalls keeps tool results aligned with the original tool call order.
func BuildToolResultMessagesForCalls(calls []types.ToolCall, results map[string]*ToolTaskResult) []types.Message {
	return buildToolResultMessages(OrderedToolTaskResultsForCalls(calls, results))
}

// OrderedToolTaskResultsForCalls returns results in call order and appends orphan results deterministically.
func OrderedToolTaskResultsForCalls(calls []types.ToolCall, results map[string]*ToolTaskResult) []*ToolTaskResult {
	ordered := make([]*ToolTaskResult, 0, len(results))
	seen := make(map[string]bool, len(calls))
	for _, call := range calls {
		r, ok := results[call.ID]
		if !ok || r == nil {
			continue
		}
		ordered = append(ordered, r)
		seen[call.ID] = true
	}

	orphanIDs := make([]string, 0, len(results))
	for id, r := range results {
		if seen[id] || r == nil {
			continue
		}
		orphanIDs = append(orphanIDs, id)
	}
	sort.Strings(orphanIDs)
	for _, id := range orphanIDs {
		ordered = append(ordered, results[id])
	}
	return ordered
}

func buildToolResultMessages(results []*ToolTaskResult) []types.Message {
	var msgs []types.Message
	for _, r := range results {
		content := r.Result.Content
		if r.Result.IsError {
			// Preserve original content alongside error message for debugging context
			errMsg := r.Result.Error
			if errMsg == "" {
				errMsg = "unknown error"
			}
			if content != "" && content != errMsg {
				content = fmt.Sprintf("Error: %s\n---\n%s", errMsg, content)
			} else {
				content = fmt.Sprintf("Error: %s", errMsg)
			}
		}
		msgs = append(msgs, types.Message{
			Role: types.RoleTool,
			Parts: []types.ContentPart{
				types.ToolResult{
					ToolCallID: r.CallID,
					Content:    content,
					Error:      r.Result.Error,
					IsError:    r.Result.IsError,
					Images:     r.Result.Images,
					Vision:     r.Result.Vision,
				},
			},
		})
	}
	return msgs
}

func normalizeToolErrorResult(result types.ToolResult, err error) types.ToolResult {
	if err == nil {
		return result
	}
	if result.Error == "" {
		result.Error = vault.ScrubSecrets(err.Error())
	}
	if result.Content == "" {
		result.Content = vault.ScrubSecrets(err.Error())
	}
	result.IsError = true
	return result
}

// ============================================================================
// waitPending — 内部：等待所有 pending 任务完成
// ============================================================================

func (e *StreamingExecutor) waitPending(ctx context.Context) {
	for {
		e.mu.Lock()
		count := e.pendingCount
		e.mu.Unlock()

		if count == 0 {
			return
		}

		select {
		case <-ctx.Done():
			e.Interrupt()
			return
		case <-e.done:
			// 一个任务完成，继续检查
		}
	}
}

func (e *StreamingExecutor) notifyDone() {
	select {
	case e.done <- struct{}{}:
	default:
		// 已有通知在等待，跳过
	}
}

// ============================================================================
// ParseToolInput — 解析工具调用的 JSON 输入
// ============================================================================

// ParseToolInput 将 JSON 字符串解析为 map
func ParseToolInput(call types.ToolCall) (map[string]any, error) {
	if len(call.Input) == 0 {
		return map[string]any{}, nil
	}
	var input map[string]any
	if err := json.Unmarshal(call.Input, &input); err != nil {
		return nil, fmt.Errorf("invalid tool input JSON: %w", err)
	}
	return input, nil
}

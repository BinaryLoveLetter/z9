package executor

import (
	"context"
	"fmt"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// ToolOrchestrator — 工具编排器
// 参考: Claude Code toolOrchestration.ts
// 核心能力: 自动分类工具 + 只读并行 + 写入串行
// ============================================================================

// ToolOrchestrator 工具编排器
type ToolOrchestrator struct {
	executor *StreamingExecutor
}

// NewToolOrchestrator 创建工具编排器
func NewToolOrchestrator() *ToolOrchestrator {
	return &ToolOrchestrator{
		executor: NewStreamingExecutor(),
	}
}

// ============================================================================
// ExecuteToolCalls — 执行工具调用列表
// 自动分类：只读工具并行，写入工具串行
// ============================================================================

// ExecuteToolCalls 执行工具调用列表
func (o *ToolOrchestrator) ExecuteToolCalls(
	ctx context.Context,
	calls []types.ToolCall,
	toolMap map[string]tools.Tool,
	toolCtx types.ToolContext,
) map[string]*ToolTaskResult {
	if len(calls) == 0 {
		return nil
	}

	// 1. 分类工具调用
	readOnly, write := o.classifyToolCalls(calls, toolMap)

	// 2. 并行执行只读工具
	if len(readOnly) > 0 {
		o.executeReadOnly(ctx, readOnly, toolMap, toolCtx)
	}

	// 3. 串行执行写入工具
	if len(write) > 0 {
		o.executeWrite(ctx, write, toolMap, toolCtx)
	}

	// 4. 等待所有任务完成并返回结果
	return o.executor.WaitAll(ctx)
}

// ============================================================================
// classifyToolCalls — 分类工具调用
// ============================================================================

// classifyToolCalls 分类工具调用为只读和写入
func (o *ToolOrchestrator) classifyToolCalls(
	calls []types.ToolCall,
	toolMap map[string]tools.Tool,
) (readOnly []types.ToolCall, write []types.ToolCall) {
	for _, call := range calls {
		tool, ok := toolMap[call.Name]
		if !ok {
			// 未知工具当作写入处理（安全考虑）
			write = append(write, call)
			continue
		}

		if tool.Info().IsConcurrencySafe {
			readOnly = append(readOnly, call)
		} else {
			write = append(write, call)
		}
	}
	return
}

// ============================================================================
// executeReadOnly — 并行执行只读工具
// ============================================================================

// executeReadOnly 并行执行只读工具
func (o *ToolOrchestrator) executeReadOnly(
	ctx context.Context,
	calls []types.ToolCall,
	toolMap map[string]tools.Tool,
	toolCtx types.ToolContext,
) {
	for _, call := range calls {
		tool, ok := toolMap[call.Name]
		if !ok {
			continue
		}

		input, err := ParseToolInput(call)
		if err != nil {
			// 解析失败，记录错误
			o.executor.mu.Lock()
			o.executor.completed[call.ID] = &ToolTaskResult{
				CallID: call.ID,
				Error:  fmt.Errorf("parse tool input: %w", err),
			}
			o.executor.mu.Unlock()
			continue
		}

		task := ToolTask{
			Call:    call,
			Tool:    tool,
			Input:   input,
			Context: toolCtx,
		}

		// 异步执行（并行）
		o.executor.QueueTask(ctx, task)
	}
}

// ============================================================================
// executeWrite — 串行执行写入工具
// ============================================================================

// executeWrite 串行执行写入工具
func (o *ToolOrchestrator) executeWrite(
	ctx context.Context,
	calls []types.ToolCall,
	toolMap map[string]tools.Tool,
	toolCtx types.ToolContext,
) {
	for _, call := range calls {
		tool, ok := toolMap[call.Name]
		if !ok {
			continue
		}

		input, err := ParseToolInput(call)
		if err != nil {
			o.executor.mu.Lock()
			o.executor.completed[call.ID] = &ToolTaskResult{
				CallID: call.ID,
				Error:  fmt.Errorf("parse tool input: %w", err),
			}
			o.executor.mu.Unlock()
			continue
		}

		task := ToolTask{
			Call:    call,
			Tool:    tool,
			Input:   input,
			Context: toolCtx,
		}

		// 同步执行（串行）
		o.executor.QueueTaskSync(ctx, task)
	}
}

// ============================================================================
// Interrupt — 中断执行
// ============================================================================

// Interrupt 中断所有正在执行的任务
func (o *ToolOrchestrator) Interrupt() {
	o.executor.Interrupt()
}

// ============================================================================
// HasPending — 检查是否有待处理任务
// ============================================================================

// HasPending 检查是否有待处理任务
func (o *ToolOrchestrator) HasPending() bool {
	return o.executor.HasPending()
}

// ============================================================================
// GetCompleted — 获取已完成的结果
// ============================================================================

// GetCompleted 获取所有已完成的结果
func (o *ToolOrchestrator) GetCompleted() map[string]*ToolTaskResult {
	return o.executor.GetCompleted()
}

// BuildToolResultMessages 将结果转换为消息
func (o *ToolOrchestrator) BuildToolResultMessages(results map[string]*ToolTaskResult) []types.Message {
	return BuildToolResultMessages(results)
}

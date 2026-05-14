package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Tool 抽象接口 — 模板方法模式
// 参考: Claude Code Tool 抽象类 (Tool.ts)
// 强制安全执行顺序: validateInput → checkPermissions → execute
// ============================================================================

// ToolDef 工具定义（用户注册时提供）
type ToolDef struct {
	Name              string
	Description       string
	Parameters        []schema.Field // 运行时 schema
	IsReadOnly        bool
	IsConcurrencySafe bool // 是否可与其他工具并发执行
}

// Tool 工具接口 — 所有工具必须实现此接口
type Tool interface {
	// Info 返回工具定义
	Info() ToolDef

	// ValidateInput 验证输入参数（ZOD 风格运行时校验）
	ValidateInput(input map[string]any) error

	// CheckPermissions 检查执行权限
	// 返回 Allow/Deny/Ask 三级决策
	CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision

	// Execute 执行工具逻辑 — 此时已通过校验和权限检查
	Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error)
}

// ============================================================================
// ExecuteTool — 模板方法：强制安全执行顺序
// 这是整个工具系统的安全保证入口，不可绕过
// ============================================================================

// ExecuteTool 安全执行工具（模板方法）
// 执行顺序: 1.ValidateInput → 2.CheckPermissions → 3.Execute
// 参考: Claude Code Tool.call() 中的自动校验
func ExecuteTool(ctx context.Context, tool Tool, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	// Step 1: 验证输入参数 — ZOD 风格运行时校验
	if err := tool.ValidateInput(input); err != nil {
		return types.ToolResult{
			Error:   err.Error(),
			IsError: true,
		}, nil
	}

	// Step 2: 检查权限 — 三级决策
	decision := tool.CheckPermissions(input, toolCtx)
	switch decision.Behavior {
	case "deny":
		return types.ToolResult{
			Error:   fmt.Sprintf("permission denied: %s", decision.Reason),
			IsError: true,
		}, nil
	case "ask":
		if toolCtx.Runtime == nil {
			return types.ToolResult{
				Error:   fmt.Sprintf("requires user approval: %s", decision.Reason),
				IsError: true,
			}, nil
		}
		approval := toolCtx.Runtime.RequestPermission(ctx, types.PermissionRequestData{
			ToolName:  tool.Info().Name,
			Input:     input,
			Reason:    decision.Reason,
			Rule:      decision.Rule,
			SessionID: toolCtx.SessionID,
			CallID:    toolCtx.CallID,
		})
		if approval.Behavior != "allow" {
			reason := approval.Reason
			if reason == "" {
				reason = "user denied permission"
			}
			return types.ToolResult{
				Error:   fmt.Sprintf("permission denied: %s", reason),
				IsError: true,
			}, nil
		}
		break
	}

	if toolCtx.Runtime != nil {
		hookDecision := toolCtx.Runtime.PreToolUse(ctx, types.ToolHookData{
			ToolName:  tool.Info().Name,
			Input:     input,
			SessionID: toolCtx.SessionID,
			CallID:    toolCtx.CallID,
		})
		if hookDecision.Outcome == "deny" {
			return types.ToolResult{
				Error:   fmt.Sprintf("blocked by hook: %s", hookDecision.Message),
				IsError: true,
			}, nil
		}
	}

	// Step 3: 执行工具（带超时保护，默认 2 分钟）
	execCtx, execCancel := context.WithTimeout(ctx, 120*time.Second)
	defer execCancel()
	result, err := tool.Execute(execCtx, input, toolCtx)
	if toolCtx.Runtime != nil {
		toolCtx.Runtime.PostToolUse(ctx, types.ToolHookData{
			ToolName:  tool.Info().Name,
			Input:     input,
			SessionID: toolCtx.SessionID,
			CallID:    toolCtx.CallID,
		}, result)
	}
	return result, err
}

// ============================================================================
// ToolExecutor 辅助 — 批量执行与验证
// ============================================================================

// ToolExecutor 工具执行辅助器
type ToolExecutor struct {
	tools map[string]Tool
}

// NewToolExecutor 创建工具执行器
func NewToolExecutor(tools []Tool) *ToolExecutor {
	e := &ToolExecutor{
		tools: make(map[string]Tool),
	}
	for _, t := range tools {
		e.tools[t.Info().Name] = t
	}
	return e
}

// Get 按名称获取工具
func (e *ToolExecutor) Get(name string) (Tool, bool) {
	t, ok := e.tools[name]
	return t, ok
}

// Add 动态添加工具（用于插件加载）
func (e *ToolExecutor) Add(t Tool) {
	e.tools[t.Info().Name] = t
}

// List 列出所有工具名称
func (e *ToolExecutor) List() []string {
	names := make([]string, 0, len(e.tools))
	for name := range e.tools {
		names = append(names, name)
	}
	return names
}

// ValidateAll 批量验证输入 — 用于流式响应的 tool_use 事件后验证
func (e *ToolExecutor) ValidateAll(calls []types.ToolCall) []error {
	errors := make([]error, len(calls))
	for i, call := range calls {
		tool, ok := e.tools[call.Name]
		if !ok {
			errors[i] = fmt.Errorf("unknown tool: %s", call.Name)
			continue
		}
		// 简单的 JSON 解析检查（完整 schema 验证在 ExecuteTool 中完成）
		if len(call.Input) == 0 || string(call.Input) == "{}" {
			errors[i] = tool.ValidateInput(map[string]any{})
		}
	}
	return errors
}

// ============================================================================
// BaseTool — 提供默认实现的基类
// 参考: Claude Code TOOL_DEFAULTS
// ============================================================================

// BaseTool 提供除 Execute 外所有方法的默认实现
type BaseTool struct {
	def ToolDef
}

// NewBaseTool 创建基础工具
func NewBaseTool(name, description string, isReadOnly, isConcurrencySafe bool, params []schema.Field) BaseTool {
	return BaseTool{
		def: ToolDef{
			Name:              name,
			Description:       description,
			Parameters:        params,
			IsReadOnly:        isReadOnly,
			IsConcurrencySafe: isConcurrencySafe,
		},
	}
}

// Info 返回工具定义
func (b BaseTool) Info() ToolDef {
	return b.def
}

// ValidateInput 默认实现 — 使用 Schema 系统验证
func (b BaseTool) ValidateInput(input map[string]any) error {
	if len(b.def.Parameters) == 0 {
		return nil
	}
	return schema.Validate(b.def.Parameters, input)
}

// CheckPermissions 默认实现 — 根据 IsReadOnly 决定
func (b BaseTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	if b.def.IsReadOnly {
		return types.PermissionDecision{Behavior: "allow"}
	}
	// 写入类工具默认询问
	if ctx.Permissions != nil && ctx.Permissions.Mode == types.ModeAcceptEdits {
		return types.PermissionDecision{Behavior: "allow"}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "write operation requires confirmation"}
}

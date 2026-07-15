package tools

import (
	"context"
	"fmt"
	"strings"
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
// 类型别名，等价于 types.ToolInfo，保持向后兼容
type ToolDef = types.ToolInfo

// Tool 工具接口 — 类型别名，等价于 types.Tool
// 上层包应优先使用 types.Tool，避免依赖 tools 包
type Tool = types.Tool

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

	runtimeInput := safeToolRuntimeInput(tool.Info().Name, input)

	// Step 2: 检查权限 — 三级决策
	toolDecision := tool.CheckPermissions(input, toolCtx)
	switch toolDecision.Behavior {
	case "deny":
		return types.ToolResult{
			Error:   fmt.Sprintf("permission denied: %s", safePermissionText(toolDecision.Reason)),
			IsError: true,
		}, nil
	}

	hookDecision := types.HookDecision{Outcome: "allow"}
	if toolCtx.Runtime != nil {
		hookDecision = toolCtx.Runtime.PreToolUse(ctx, types.ToolHookData{
			ToolName:  tool.Info().Name,
			Input:     runtimeInput,
			SessionID: toolCtx.SessionID,
			CallID:    toolCtx.CallID,
		})
		switch hookDecision.Outcome {
		case "deny":
			return types.ToolResult{
				Error:   fmt.Sprintf("blocked by hook: %s", safePermissionText(hookDecision.Message)),
				IsError: true,
			}, nil
		}
	}

	toolAsks := toolDecision.Behavior == "ask"
	hookAsks := hookDecision.Outcome == "ask"
	if toolAsks || hookAsks {
		if toolCtx.Runtime == nil {
			return types.ToolResult{
				Error:   fmt.Sprintf("requires user approval: %s", safePermissionText(toolDecision.Reason)),
				IsError: true,
			}, nil
		}
		rule := ""
		if toolAsks {
			rule = safePermissionText(toolDecision.Rule)
		}
		approval := toolCtx.Runtime.RequestPermission(ctx, types.PermissionRequestData{
			ToolName:  tool.Info().Name,
			Input:     runtimeInput,
			Reason:    combinedPermissionReason(toolDecision, hookDecision),
			Rule:      rule,
			SessionID: toolCtx.SessionID,
			CallID:    toolCtx.CallID,
		})
		if approval.Behavior != "allow" {
			reason := approval.Reason
			if reason == "" {
				reason = "user denied permission"
			}
			return types.ToolResult{
				Error:   fmt.Sprintf("permission denied: %s", safePermissionText(reason)),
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
			Input:     runtimeInput,
			SessionID: toolCtx.SessionID,
			CallID:    toolCtx.CallID,
		}, result)
	}
	return result, err
}

func safePermissionText(text string) string {
	return redactCommandOutput(text)
}

func combinedPermissionReason(toolDecision types.PermissionDecision, hookDecision types.HookDecision) string {
	toolReason := ""
	if toolDecision.Behavior == "ask" {
		toolReason = strings.TrimSpace(toolDecision.Reason)
		if toolReason == "" {
			toolReason = "tool permission requires user approval"
		}
	}
	hookReason := ""
	if hookDecision.Outcome == "ask" {
		hookReason = strings.TrimSpace(hookDecision.Message)
		if hookReason == "" {
			hookReason = "pre-tool hook requires user approval"
		}
	}
	if toolReason != "" && hookReason != "" {
		return safePermissionText("tool permission: " + toolReason + "; pre-tool hook: " + hookReason)
	}
	return safePermissionText(toolReason + hookReason)
}

func safeToolRuntimeInput(toolName string, input map[string]any) map[string]any {
	if len(input) == 0 {
		return input
	}
	safe := make(map[string]any, len(input))
	for key, value := range input {
		safe[key] = value
	}
	switch toolName {
	case "bash":
		if command, ok := safe["command"]; ok {
			safe["command"] = redactCommandOutput(fmt.Sprintf("%v", command))
		}
	case "write":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
		redactRuntimeInputFields(safe, "content")
	case "create_directory":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "path")
	case "delete_file":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "path")
	case "copy_file", "move_file":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "source", "destination")
	case "export_to_file":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
		redactRuntimeInputFields(safe, "content")
	case "edit":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
		redactRuntimeInputFields(safe, "old_string", "new_string")
	case "patch":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
		redactRuntimeInputFields(safe, "change_context", "old_lines", "new_lines")
	case "search_replace":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
		redactRuntimeInputFields(safe, "old_text", "new_text")
	case "code_generate", "format_code":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
	case "batch_rename":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "files", "pattern", "replacement")
	case "batch_replace":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "files")
		redactRuntimeInputFields(safe, "old_text", "new_text")
	case "batch_delete":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "files")
	case "batch_copy", "batch_move":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "files", "destination")
	case "explain", "summarize":
		redactRuntimeInputFields(safe, "content")
	case "test_generate":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
	case "code_complete":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
		redactRuntimeInputFields(safe, "context")
	case "refactor":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path", "function")
	case "secret_scan":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
		redactRuntimeInputFields(safe, "content")
	case "sql_injection", "xss_detection", "path_traversal", "command_injection", "dependency_vuln":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path")
	case "security_report":
		redactRuntimeInputFields(safe, "scan_results")
	case "security_fix":
		redactRuntimeInputFields(safe, "vulnerability")
	case "git_commit":
		redactRuntimeInputFields(safe, "message")
	case "git_auto_commit":
		redactRuntimeInputFields(safe, "message", "files")
	case "git_analyze_change":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "files")
	case "git_smart_push", "git_smart_pull":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "remote", "branch")
	case "git_branch":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "name")
	case "git_conflict_resolver":
		redactRuntimeInputFieldsWithCommandRedactor(safe, "file_path", "strategy")
	case "agent_spawn":
		redactRuntimeInputFields(safe, "prompt")
	case "agent_send_message":
		redactRuntimeInputFields(safe, "message")
	case "think":
		redactRuntimeInputFields(safe, "thought")
	case "task_create":
		redactRuntimeInputFields(safe, "subject", "description", "active_form")
	case "task_update":
		redactRuntimeInputFields(safe, "subject", "description", "owner")
	case "todo":
		redactRuntimeInputFields(safe, "title")
	case "tool_combo", "tool_recommend":
		redactRuntimeInputFields(safe, "task")
	case "workflow_run":
		redactRuntimeInputFields(safe, "params")
	case "workflow_search":
		redactRuntimeInputFields(safe, "keyword")
	case "mcp_call_tool":
		if _, ok := safe["arguments"]; ok {
			safe["arguments"] = "<redacted>"
		}
	case "mcp_read_resource":
		redactRuntimeInputFields(safe, "resource_uri")
	case "web_fetch":
		if rawURL, ok := safe["url"]; ok {
			safe["url"] = safeWebFetchRuntimeURL(rawURL)
		}
	case "web_search":
		if _, ok := safe["query"]; ok {
			safe["query"] = "<redacted>"
		}
	case "research_report_submit":
		redactRuntimeInputFields(safe, "coverage", "facts", "inferences", "missing_data", "samples", "synthesis", "recommendations")
	case "browser":
		if rawURL, ok := safe["url"]; ok {
			safe["url"] = safeBrowserRuntimeURL(rawURL)
		}
		redactRuntimeInputFields(safe, "text", "selector", "prompt", "query", "keys")
	case "desktop":
		redactRuntimeInputFields(safe, "text", "keys", "prompt", "observe_prompt")
	}
	if isRemoteMCPToolName(toolName) {
		return safeRemoteMCPRuntimeInput(toolName, input)
	}
	redactRuntimeInputSensitiveShapes(safe)
	return safe
}

func redactRuntimeInputFields(safe map[string]any, keys ...string) {
	for _, key := range keys {
		if value, ok := safe[key]; ok {
			safe[key] = redactedRuntimeValueSummary(value)
		}
	}
}

func redactRuntimeInputFieldsWithCommandRedactor(safe map[string]any, keys ...string) {
	for _, key := range keys {
		if value, ok := safe[key]; ok {
			safe[key] = redactCommandOutput(fmt.Sprintf("%v", value))
		}
	}
}

func redactRuntimeInputSensitiveShapes(safe map[string]any) {
	for key, value := range safe {
		text := fmt.Sprintf("%v", value)
		redacted := redactCommandOutput(text)
		if redacted != text {
			safe[key] = redacted
		}
	}
}

func redactedRuntimeValueSummary(value any) string {
	switch v := value.(type) {
	case string:
		return fmt.Sprintf("<redacted, bytes=%d>", len(v))
	case []string:
		return fmt.Sprintf("<redacted, items=%d>", len(v))
	case []any:
		return fmt.Sprintf("<redacted, items=%d>", len(v))
	default:
		return "<redacted>"
	}
}

func isRemoteMCPToolName(toolName string) bool {
	switch toolName {
	case "mcp_list_servers", "mcp_list_tools", "mcp_call_tool", "mcp_list_resources", "mcp_read_resource":
		return false
	default:
		return strings.HasPrefix(toolName, "mcp_")
	}
}

func safeRemoteMCPRuntimeInput(toolName string, input map[string]any) map[string]any {
	if !strings.HasSuffix(toolName, "_browser_navigate") {
		return map[string]any{"arguments": "<redacted>"}
	}
	target := "<redacted>"
	if rawURL, ok := input["url"].(string); ok {
		value := strings.TrimSpace(rawURL)
		lower := strings.ToLower(value)
		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
			target = safeBrowserRuntimeURL(value)
		}
	}
	return map[string]any{"url": target}
}

func safeWebFetchRuntimeURL(rawURL any) string {
	parsed, err := parseWebFetchURL(fmt.Sprintf("%v", rawURL))
	if err != nil {
		return "<redacted>"
	}
	target := strings.TrimSpace(networkPermissionURLTarget(parsed))
	if target == "" {
		return "<redacted>"
	}
	return target
}

func safeBrowserRuntimeURL(rawURL any) string {
	value := strings.TrimSpace(fmt.Sprintf("%v", rawURL))
	switch strings.ToLower(value) {
	case "back", "forward":
		return strings.ToLower(value)
	}
	if !strings.HasPrefix(strings.ToLower(value), "http://") && !strings.HasPrefix(strings.ToLower(value), "https://") {
		value = "https://" + value
	}
	return safeWebFetchRuntimeURL(value)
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
	switch permissionMode(ctx) {
	case types.ModePlan:
		return types.PermissionDecision{Behavior: "deny", Reason: "write operations not allowed in plan mode"}
	case types.ModeDontAsk:
		return types.PermissionDecision{Behavior: "deny", Reason: "side-effect operation requires confirmation"}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "side-effect operation requires confirmation"}
}

package app

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"

	"github.com/alaric-ai/alaric/internal/hooks"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// allTools returns builtin tools plus connected MCP tools.
func (a *App) AllTools() []tools.Tool {
	if a == nil || a.Config == nil {
		return nil
	}
	tls := tools.BuiltinTools(a.Config.WorkingDir)
	a.injectVisionService(tls)
	if a.MCPManager != nil {
		tls = append(tls, a.MCPManager.Tools()...)
	}
	return tls
}

// AllToolsForDir is the factory used by the orchestrator to create per-agent
// tool instances bound to a specific worktree directory. MCP tools are shared
// (they don't depend on a working directory).
func (a *App) AllToolsForDir(workDir string) []tools.Tool {
	if a == nil {
		return nil
	}
	tls := tools.BuiltinTools(workDir)
	a.injectVisionService(tls)
	if a.MCPManager != nil {
		tls = append(tls, a.MCPManager.Tools()...)
	}
	return tls
}

// ApplyEnvironmentProfile 应用指定环境配置到当前沙箱
func (a *App) ApplyEnvironmentProfile(profileID string) error {
	if a.DB == nil {
		return fmt.Errorf("database not available")
	}
	profile, err := a.DB.GetEnvironmentProfile(profileID)
	if err != nil {
		return fmt.Errorf("get profile failed: %w", err)
	}
	if err := a.DB.ActivateEnvironmentProfile(profileID); err != nil {
		return fmt.Errorf("activate profile failed: %w", err)
	}
	sboxConfig := sandbox.ConfigFromProfile(*profile)
	sboxConfig.Enabled = a.SandboxManager != nil && a.SandboxManager.Status().Enabled
	a.SandboxManager = sandbox.NewManager(sboxConfig)
	if a.ToolRuntime != nil {
		a.ToolRuntime.SandboxManager = a.SandboxManager
	}
	return nil
}

// ToolRuntime bridges app-level services into tool execution without coupling tools to App.
type ToolRuntime struct {
	SandboxManager *sandbox.Manager
	HookEngine     *hooks.Engine
	Diagnostics    interface {
		RefreshFromTool(context.Context, types.ToolHookData, types.ToolResult) error
	}
	Permission  types.PermissionRequester
	FileChecker interface {
		IsSensitivePath(path string) bool
	}
}

func (r *ToolRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	if r == nil || r.SandboxManager == nil {
		return cmd, nil
	}
	return r.SandboxManager.Prepare(ctx, cmd)
}

func (r *ToolRuntime) CleanupCommand(cmd *exec.Cmd) {
	if r == nil || r.SandboxManager == nil {
		return
	}
	r.SandboxManager.CleanupCommand(cmd)
}

func (r *ToolRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	if r == nil {
		return types.HookDecision{Outcome: "allow"}
	}
	sensitiveDecision := types.HookDecision{Outcome: "allow"}
	if r.FileChecker != nil && data.Input != nil {
		if sensitive := r.checkSensitiveToolPaths(data.ToolName, data.Input); sensitive != "" {
			sensitiveDecision = types.HookDecision{
				Outcome: "ask",
				Message: fmt.Sprintf("目标路径可能敏感: %s，需要确认", sensitive),
			}
		}
	}
	if r.HookEngine == nil {
		return sensitiveDecision
	}
	decision := r.HookEngine.OnPreToolUse(ctx, hooks.PreToolUseData{
		ToolName:  data.ToolName,
		Input:     data.Input,
		SessionID: data.SessionID,
	})
	hookDecision := types.HookDecision{
		Outcome:      string(decision.Outcome),
		Message:      decision.Message,
		ModifiedData: decision.ModifiedData,
	}
	if hookDecision.Outcome == "deny" {
		return hookDecision
	}
	if sensitiveDecision.Outcome != "ask" {
		return hookDecision
	}
	sensitiveDecision.ModifiedData = hookDecision.ModifiedData
	if hookDecision.Outcome == "ask" {
		sensitiveDecision.Message = mergePreToolAskMessages(sensitiveDecision.Message, hookDecision.Message)
	}
	return sensitiveDecision
}

func mergePreToolAskMessages(sensitiveMessage, hookMessage string) string {
	sensitiveMessage = strings.TrimSpace(sensitiveMessage)
	hookMessage = strings.TrimSpace(hookMessage)
	if sensitiveMessage == "" {
		sensitiveMessage = "敏感路径需要确认"
	}
	if hookMessage == "" {
		hookMessage = "Hook 要求确认"
	}
	return sensitiveMessage + "; Hook: " + hookMessage
}

// pathKeys 列出工具 Input 中可能包含路径的键名
var pathKeys = []string{"path", "file", "file_path", "file1", "file2", "source", "destination", "files"}

func (r *ToolRuntime) checkSensitiveToolPaths(toolName string, input map[string]any) string {
	if sensitive := r.checkSensitivePaths(input); sensitive != "" {
		return sensitive
	}
	if r.FileChecker == nil {
		return ""
	}
	selectorKey := ""
	switch toolName {
	case "grep":
		selectorKey = "glob"
	case "glob":
		selectorKey = "pattern"
	}
	if selector, _ := input[selectorKey].(string); selectorKey != "" && selector != "" && r.FileChecker.IsSensitivePath(selector) {
		return selector
	}
	return ""
}

// checkSensitivePaths 检查工具 Input 中所有路径键名对应的值是否为敏感路径
func (r *ToolRuntime) checkSensitivePaths(input map[string]any) string {
	if r.FileChecker == nil {
		return ""
	}
	for _, key := range pathKeys {
		if val, _ := input[key].(string); val != "" && r.FileChecker.IsSensitivePath(val) {
			return val
		}
		// 处理 files 数组（batch_* 工具）
		if arr, ok := input[key].([]any); ok {
			for _, item := range arr {
				if s, _ := item.(string); s != "" && r.FileChecker.IsSensitivePath(s) {
					return s
				}
			}
		}
	}
	return ""
}

func (r *ToolRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
	if r == nil {
		return
	}
	if r.HookEngine != nil {
		output := result.Content
		if result.IsError && result.Error != "" {
			output = result.Error
		}
		if err := r.HookEngine.OnPostToolUse(ctx, hooks.PostToolUseData{
			ToolName:  data.ToolName,
			Input:     data.Input,
			Output:    output,
			IsError:   result.IsError,
			SessionID: data.SessionID,
		}); err != nil {
			slog.Warn("hook: post-tool-use failed", "tool", data.ToolName, "error", err)
		}
	}
	if r.Diagnostics != nil {
		if err := r.Diagnostics.RefreshFromTool(ctx, data, result); err != nil {
			slog.Warn("diagnostics: refresh from tool failed", "tool", data.ToolName, "error", err)
		}
	}
}

func (r *ToolRuntime) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if r != nil && r.Permission != nil {
		return r.Permission.RequestPermission(ctx, data)
	}
	return types.PermissionDecision{
		Behavior: "deny",
		Reason:   "interactive permission approval is unavailable",
	}
}

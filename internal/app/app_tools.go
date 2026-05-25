package app

import (
	"context"
	"fmt"
	"os/exec"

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
	Permission types.PermissionRequester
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
	if r == nil || r.HookEngine == nil {
		return types.HookDecision{Outcome: "allow"}
	}
	decision := r.HookEngine.OnPreToolUse(ctx, hooks.PreToolUseData{
		ToolName:  data.ToolName,
		Input:     data.Input,
		SessionID: data.SessionID,
	})
	return types.HookDecision{
		Outcome:      string(decision.Outcome),
		Message:      decision.Message,
		ModifiedData: decision.ModifiedData,
	}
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
		_ = r.HookEngine.OnPostToolUse(ctx, hooks.PostToolUseData{
			ToolName:  data.ToolName,
			Input:     data.Input,
			Output:    output,
			IsError:   result.IsError,
			SessionID: data.SessionID,
		})
	}
	if r.Diagnostics != nil {
		_ = r.Diagnostics.RefreshFromTool(ctx, data, result)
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

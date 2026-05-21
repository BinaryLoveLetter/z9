package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// /config — 查看/修改配置
// ============================================================================

type configHandler struct{ svc *ServiceContext }

func (h *configHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	if h.svc == nil {
		return CommandResult{Content: "配置服务未初始化", Action: ActionContinue}, nil
	}

	if len(args) == 0 {
		var sb strings.Builder
		sb.WriteString("📋 当前配置:\n\n")
		sb.WriteString(fmt.Sprintf("  模型:        %s\n", h.svc.DefaultModel))
		sb.WriteString(fmt.Sprintf("  Provider:    %s\n", h.svc.DefaultProvider))
		sb.WriteString(fmt.Sprintf("  权限模式:    %s\n", h.svc.PermissionMode))
		sb.WriteString(fmt.Sprintf("  沙箱层级:    %s\n", h.svc.SandboxLevel))
		sb.WriteString(fmt.Sprintf("  最大轮次:    %d\n", h.svc.MaxTurns))
		sb.WriteString(fmt.Sprintf("  工作目录:    %s\n", h.svc.WorkingDir))
		sb.WriteString("\n使用 /config <key> <value> 修改配置\n")
		sb.WriteString("可用的 key: model, provider, permission_mode\n")
		return CommandResult{Content: sb.String(), Action: ActionContinue}, nil
	}

	key, val := args[0], ""
	if len(args) > 1 {
		val = args[1]
	}

	switch key {
	case "model":
		if h.svc.OnModelSwitch == nil {
			return CommandResult{Content: "模型切换尚未接入运行时，仅支持查看可用模型。", Action: ActionContinue}, nil
		}
		id := types.ModelID(val)
		if _, ok := models.GetModel(id); !ok {
			return CommandResult{Content: fmt.Sprintf("未知模型: %s。使用 /model list 查看可用模型。", val), Action: ActionContinue}, nil
		}
		if h.svc.OnModelSwitch != nil {
			if err := h.svc.OnModelSwitch(id); err != nil {
				return CommandResult{Content: fmt.Sprintf("切换模型失败: %v", err), Action: ActionContinue}, nil
			}
		}
		return CommandResult{Content: fmt.Sprintf("✅ 模型已切换为: %s", val), Action: ActionContinue}, nil

	case "permission_mode", "perm":
		switch strings.ToLower(val) {
		case "auto", "accept", "accept-edits", "allow":
			h.svc.PermissionMode = "accept_edits"
			return CommandResult{Content: "✅ 权限模式已切换为: 自动接受编辑", Action: ActionContinue}, nil
		case "manual", "ask", "default":
			h.svc.PermissionMode = "default"
			return CommandResult{Content: "✅ 权限模式已切换为: 手动确认", Action: ActionContinue}, nil
		case "review", "review-only":
			h.svc.PermissionMode = "default"
			return CommandResult{Content: "✅ 权限模式已切换为: 仅审查", Action: ActionContinue}, nil
		default:
			return CommandResult{Content: fmt.Sprintf("未知权限模式: %s。可用: auto, manual, review", val), Action: ActionContinue}, nil
		}

	default:
		return CommandResult{Content: fmt.Sprintf("未知配置项: %s。可用: model, permission_mode", key), Action: ActionContinue}, nil
	}
}

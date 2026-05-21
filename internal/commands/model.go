package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// /model — 切换模型
// ============================================================================

type modelHandler struct{ svc *ServiceContext }

func (h *modelHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	if h.svc == nil {
		return CommandResult{Content: "模型服务未初始化", Action: ActionContinue}, nil
	}

	if len(args) == 0 || (len(args) == 1 && args[0] == "list") {
		var sb strings.Builder
		sb.WriteString("📋 可用模型:\n\n")
		for _, p := range h.svc.ProviderList {
			models := models.ListModelsByProvider(p)
			if len(models) == 0 {
				continue
			}
			sb.WriteString(fmt.Sprintf("── %s ──\n", strings.ToUpper(string(p))))
			for _, m := range models {
				marker := "  "
				if m.ID == h.svc.DefaultModel {
					marker = "★ "
				}
				reason := ""
				if m.CanReason {
					reason = " 🧠"
				}
				sb.WriteString(fmt.Sprintf("%s%s (%s)%s — $%.2f/$%.2f per 1M\n",
					marker, m.Name, m.ID, reason, m.CostPer1MInput, m.CostPer1MOutput))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("★ = 当前模型\n使用 /model <model-id> 切换模型\n")
		return CommandResult{Content: sb.String(), Action: ActionContinue}, nil
	}

	if h.svc.OnModelSwitch != nil {
		id := types.ModelID(args[0])
		if err := h.svc.OnModelSwitch(id); err != nil {
			return CommandResult{Content: fmt.Sprintf("切换失败: %v", err), Action: ActionContinue}, nil
		}
	}
	return CommandResult{Content: fmt.Sprintf("✅ 模型已切换为: %s", args[0]), Action: ActionContinue}, nil
}

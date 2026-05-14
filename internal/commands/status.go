package commands

import (
	"context"
	"fmt"
	"strings"
)

// statusHandler shows a quick runtime snapshot.
type statusHandler struct{ svc *ServiceContext }

func (h *statusHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if sessionCtx.Services != nil {
		svc = sessionCtx.Services
	}
	if svc == nil {
		return CommandResult{Content: "Status unavailable — services not initialized"}, nil
	}

	var sb strings.Builder
	sb.WriteString("== Alaric Runtime Status ==\n\n")

	sb.WriteString(fmt.Sprintf("Model:     %s (%s)\n", svc.DefaultModel, svc.DefaultProvider))
	sb.WriteString(fmt.Sprintf("Sandbox:   %s\n", svc.SandboxLevel))
	sb.WriteString(fmt.Sprintf("PermMode:  %s\n", svc.PermissionMode))
	sb.WriteString(fmt.Sprintf("MaxTurns:  %d\n", svc.MaxTurns))

	if svc.HookSummary != nil {
		hs := svc.HookSummary()
		sb.WriteString(fmt.Sprintf("Hooks:     %d handlers\n", hs.TotalHandlers))
	}
	if svc.SkillSummary != nil {
		ss := svc.SkillSummary()
		sb.WriteString(fmt.Sprintf("Skills:    %d loaded\n", ss.TotalSkills))
	}
	if svc.MCPSummary != nil {
		ms := svc.MCPSummary()
		sb.WriteString(fmt.Sprintf("MCP:       %d/%d connected, %d tools\n", ms.Connected, ms.Configured, ms.ToolCount))
	}
	if svc.LSPSummary != nil {
		ls := svc.LSPSummary()
		sb.WriteString(fmt.Sprintf("LSP:       %d active, %d errors/%d warnings\n", ls.ActiveServers, ls.ErrorCount, ls.WarningCount))
	}

	// Git quick status
	gitBranch := runGitCmd(sessionCtx.WorkingDir, "branch", "--show-current")
	gitBranch = strings.TrimSpace(gitBranch)
	if gitBranch != "" {
		gitStatus := runGitCmd(sessionCtx.WorkingDir, "status", "--short")
		changed := len(strings.Split(strings.TrimSpace(gitStatus), "\n"))
		if gitStatus == "" {
			changed = 0
		}
		sb.WriteString(fmt.Sprintf("\nGit:       branch=%s, changed=%d files\n", gitBranch, changed))
	}

	if svc.GoalScheduler != nil {
		gs := svc.GoalScheduler()
		sb.WriteString(fmt.Sprintf("Goals:     %s, queued=%d\n", gs.State, gs.Queued))
	}

	return CommandResult{Content: sb.String(), Action: ActionContinue}, nil
}

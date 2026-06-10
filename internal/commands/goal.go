package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// /goal — 目标驱动自主循环
// ============================================================================

type goalHandler struct{ svc *ServiceContext }

func (h *goalHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if sessionCtx.Services != nil {
		svc = sessionCtx.Services
	}
	if svc == nil {
		return localCommandResult("Goal 服务未初始化。"), nil
	}

	if len(args) > 0 {
		switch strings.ToLower(args[0]) {
		case "list", "ls":
			if svc.GoalList == nil {
				return localCommandResult("Goal 列表服务未初始化。"), nil
			}
			return localCommandResult(formatGoalList(svc.GoalList())), nil
		case "step", "steps":
			return h.handleStepCommand(args[1:], svc), nil
		case "resume", "continue":
			if svc.GoalResume == nil {
				return localCommandResult("Goal 恢复服务未初始化。"), nil
			}
			if len(args) < 2 || strings.TrimSpace(args[1]) == "" {
				return localCommandResult("用法: /goal resume <goal id>"), nil
			}
			id, err := resolveGoalID(args[1], svc.GoalList)
			if err != nil {
				return localCommandResult(err.Error()), nil
			}
			info, err := svc.GoalResume(id)
			if err != nil {
				return localCommandResult(fmt.Sprintf("恢复 Goal 失败: %v", err)), nil
			}
			desc := strings.TrimSpace(info.Description)
			if desc == "" {
				desc = "执行编程任务"
			}
			prompt := goalResumePrompt(info.ID, desc)
			tokenBudget := info.TokenBudget
			if tokenBudget == 0 {
				tokenBudget = 100000
			}
			metadata := map[string]any{
				"goal_id":      info.ID,
				"description":  desc,
				"resume_goal":  true,
				"run_harness":  true,
				"token_budget": tokenBudget,
			}
			if info.SessionID != "" {
				metadata["session_id"] = info.SessionID
				metadata["restore_session_id"] = info.SessionID
			}
			return CommandResult{
				Content:  prompt,
				Action:   ActionContinue,
				Metadata: metadata,
			}, nil
		}
	}

	if svc.GoalCreate == nil {
		return localCommandResult("Goal 服务未初始化。"), nil
	}

	desc := strings.Join(args, " ")
	if desc == "" {
		desc = "执行编程任务"
	}

	id, err := svc.GoalCreate(desc, 100000, sessionCtx.SessionID)
	if err != nil {
		return CommandResult{Content: fmt.Sprintf("创建 Goal 失败: %v", err), Action: ActionContinue}, nil
	}

	prompt := goalExecutionPrompt(id, desc)
	metadata := map[string]any{"goal_id": id, "description": desc, "token_budget": 100000}
	if sessionCtx.SessionID != "" {
		metadata["session_id"] = sessionCtx.SessionID
	}
	return CommandResult{
		Content:  prompt,
		Action:   ActionContinue,
		Metadata: metadata,
	}, nil
}

func localCommandResult(content string) CommandResult {
	return CommandResult{
		Content:  content,
		Action:   ActionContinue,
		Metadata: map[string]any{"run_harness": false},
	}
}

func (h *goalHandler) handleStepCommand(args []string, svc *ServiceContext) CommandResult {
	if len(args) < 1 {
		return localCommandResult(goalStepUsage())
	}
	action := strings.ToLower(strings.TrimSpace(args[0]))
	switch action {
	case "add":
		if svc.GoalStepAdd == nil {
			return localCommandResult("Goal step service is not initialized.")
		}
		if len(args) < 3 {
			return localCommandResult("Usage: /goal step add <goal id|index> <title>")
		}
		goalID, err := resolveGoalID(args[1], svc.GoalList)
		if err != nil {
			return localCommandResult(err.Error())
		}
		step, err := svc.GoalStepAdd(goalID, strings.Join(args[2:], " "))
		if err != nil {
			return localCommandResult(fmt.Sprintf("Goal step add failed: %v", err))
		}
		return localCommandResult(fmt.Sprintf("Step added: [%s] %s  id:%s", step.Status, step.Title, shortGoalIDForDisplay(step.ID)))
	case "start", "run", "done", "complete", "fail", "skip", "retry":
		if svc.GoalStepUpdate == nil {
			return localCommandResult("Goal step service is not initialized.")
		}
		if len(args) < 3 {
			return localCommandResult("Usage: /goal step <start|done|fail|skip|retry> <goal id|index> <step id|index> [detail]")
		}
		goalID, err := resolveGoalID(args[1], svc.GoalList)
		if err != nil {
			return localCommandResult(err.Error())
		}
		stepID, err := resolveGoalStepID(args[2], goalID, svc.GoalList)
		if err != nil {
			return localCommandResult(err.Error())
		}
		detail := ""
		if len(args) > 3 {
			detail = strings.Join(args[3:], " ")
		}
		step, err := svc.GoalStepUpdate(goalID, stepID, action, detail)
		if err != nil {
			return localCommandResult(fmt.Sprintf("Goal step update failed: %v", err))
		}
		return localCommandResult(fmt.Sprintf("Step updated: [%s] %s  id:%s", step.Status, step.Title, shortGoalIDForDisplay(step.ID)))
	default:
		return localCommandResult(goalStepUsage())
	}
}

func goalStepUsage() string {
	return strings.Join([]string{
		"Usage:",
		"  /goal step add <goal id|index> <title>",
		"  /goal step start <goal id|index> <step id|index>",
		"  /goal step done <goal id|index> <step id|index>",
		"  /goal step fail <goal id|index> <step id|index> <reason>",
		"  /goal step skip <goal id|index> <step id|index> <reason>",
		"  /goal step retry <goal id|index> <step id|index>",
	}, "\n")
}

func formatGoalList(goals []GoalInfo) string {
	if len(goals) == 0 {
		return "Goal 历史为空。"
	}
	var b strings.Builder
	b.WriteString("Goal 历史\n\n")
	limit := len(goals)
	if limit > 20 {
		limit = 20
	}
	for i := 0; i < limit; i++ {
		g := goals[i]
		shortID := g.ID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		session := "-"
		if g.SessionID != "" {
			session = g.SessionID
			if len(session) > 8 {
				session = session[:8]
			}
		}
		desc := strings.TrimSpace(g.Description)
		if desc == "" {
			desc = "未命名 Goal"
		}
		fmt.Fprintf(&b, "%2d. [%s] %s  id:%s  session:%s  token:%.1f%%\n",
			i+1, g.Status, desc, shortID, session, g.TokenProgress)
		if summary := goalStepSummary(g.Steps); summary != "" {
			fmt.Fprintf(&b, "    steps: %s\n", summary)
		}
	}
	if len(goals) > limit {
		fmt.Fprintf(&b, "\n仅显示最近 %d 个，Goal 总数: %d。\n", limit, len(goals))
	}
	b.WriteString("\n使用 /goal resume <序号或 goal id> 继续一个可恢复 Goal。")
	return b.String()
}

func shortGoalIDForDisplay(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func goalStepSummary(steps []GoalStepInfo) string {
	if len(steps) == 0 {
		return ""
	}
	complete := 0
	var current string
	for i, step := range steps {
		switch step.Status {
		case "complete":
			complete++
		case "running", "retrying", "failed":
			if current == "" {
				current = fmt.Sprintf("%s #%d %s", step.Status, i+1, step.Title)
			}
		}
	}
	summary := fmt.Sprintf("%d/%d complete", complete, len(steps))
	if current != "" {
		summary += ", " + current
	}
	return summary
}

func resolveGoalID(arg string, list func() []GoalInfo) (string, error) {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return "", fmt.Errorf("用法: /goal resume <goal id>")
	}
	if list == nil {
		return arg, nil
	}
	goals := list()
	if idx, err := strconv.Atoi(arg); err == nil {
		if idx >= 1 && idx <= len(goals) {
			return goals[idx-1].ID, nil
		}
		return "", fmt.Errorf("goal 序号超出范围: %d", idx)
	}
	for _, g := range goals {
		if g.ID == arg {
			return g.ID, nil
		}
	}
	var match string
	for _, g := range goals {
		if strings.HasPrefix(g.ID, arg) {
			if match != "" {
				return "", fmt.Errorf("goal ID 前缀不唯一: %s", arg)
			}
			match = g.ID
		}
	}
	if match != "" {
		return match, nil
	}
	return arg, nil
}

func resolveGoalStepID(arg, goalID string, list func() []GoalInfo) (string, error) {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return "", fmt.Errorf("step id is required")
	}
	if list == nil {
		return arg, nil
	}
	for _, g := range list() {
		if g.ID != goalID {
			continue
		}
		if idx, err := strconv.Atoi(arg); err == nil {
			if idx >= 1 && idx <= len(g.Steps) {
				return g.Steps[idx-1].ID, nil
			}
			return "", fmt.Errorf("goal step index out of range: %d", idx)
		}
		for _, step := range g.Steps {
			if step.ID == arg {
				return step.ID, nil
			}
		}
		var match string
		for _, step := range g.Steps {
			if strings.HasPrefix(step.ID, arg) {
				if match != "" {
					return "", fmt.Errorf("goal step ID prefix is ambiguous: %s", arg)
				}
				match = step.ID
			}
		}
		if match != "" {
			return match, nil
		}
		return arg, nil
	}
	return arg, nil
}

func goalExecutionPrompt(id, description string) string {
	return fmt.Sprintf(`你正在执行 Alaric Goal。

Goal ID: %s
目标: %s

请围绕这个目标自主完成一次完整的编程任务闭环：
1. 先检查当前仓库状态和相关文件，理解现有实现。
2. 将目标拆成必要的子步骤，并按顺序推进。
3. 需要修改代码时，保持变更范围聚焦，并遵循项目现有风格。
4. 完成后运行相关测试或自检命令。
5. 最后用简洁总结说明完成内容、验证结果和剩余风险。

如果目标信息不足，请明确指出缺少什么输入，不要编造需求。`, id, description)
}

func goalResumePrompt(id, description string) string {
	return fmt.Sprintf(`你正在继续一个已存在的 Alaric Goal。

Goal ID: %s
目标: %s

请先阅读当前对话历史和仓库状态，判断此前进展，然后从中断点继续推进：
1. 不要重复已经完成的工作，优先识别剩余任务。
2. 需要修改代码时保持变更范围聚焦，并遵循项目现有风格。
3. 完成后运行相关测试或自检命令。
4. 最后用简洁总结说明本次继续完成了什么、验证结果和剩余风险。`, id, description)
}

// ============================================================================

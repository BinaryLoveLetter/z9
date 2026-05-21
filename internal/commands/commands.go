package commands

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 命令系统 — 三种命令类型 + 优先级加载
// 参考: Claude Code commands.ts + loadAllCommands()
// ============================================================================

// ============================================================================
// System and miscellaneous command handlers
// ============================================================================

type compactHandler struct{ svc *ServiceContext }

func (h *compactHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if sessionCtx.Services != nil {
		svc = sessionCtx.Services
	}
	if svc == nil || svc.OnCompact == nil {
		return CommandResult{
			Content: "Context Compaction 未初始化。请先启动对话。",
			Action:  ActionContinue,
		}, nil
	}

	if err := svc.OnCompact(); err != nil {
		return CommandResult{
			Content: fmt.Sprintf("压缩失败: %v", err),
			Action:  ActionContinue,
		}, nil
	}

	return CommandResult{
		Content:  "✅ 对话上下文已压缩。\n历史消息已被摘要替换，新的上下文窗口有更多空间。",
		Action:   ActionCompact,
		Metadata: map[string]any{"compacted": true},
	}, nil
}

// ============================================================================
// /init — 初始化项目
// ============================================================================

type initHandler struct{}

func (h *initHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	projectName := strings.Join(args, " ")
	if projectName == "" {
		projectName = "alaric-project"
	}

	wd := sessionCtx.WorkingDir
	if wd == "" {
		wd, _ = os.Getwd()
	}

	prompt := fmt.Sprintf(`你正在初始化一个新项目：「%s」

请完成以下步骤：
1. 分析当前目录 "%s" 的内容（调用 ls 工具）
2. 如果目录为空，创建项目基础结构（README、main 源文件等）
3. 生成符合项目规范的 .gitignore 文件
4. 如果检测到 Go/C/Rust/JS/Python 项目特征，创建对应的构建配置
5. 最后执行 /doctor 检查环境是否正常

注意：优先使用项目已有的文件结构和配置，不要覆盖现有的构建文件。`, projectName, wd)

	return CommandResult{
		Content: prompt,
		Action:  ActionContinue,
	}, nil
}

// ============================================================================
// /doctor — 系统诊断
// ============================================================================

type doctorHandler struct{ svc *ServiceContext }

func (h *doctorHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	var sb strings.Builder
	sb.WriteString("┌─────────────────────────────────────────┐\n")
	sb.WriteString("│          Alaric 系统诊断报告                  │\n")
	sb.WriteString("├─────────────────────────────────────────┤\n\n")

	sb.WriteString(fmt.Sprintf("Go 版本:     %s\n", runtime.Version()))
	sb.WriteString(fmt.Sprintf("操作系统:    %s/%s\n", runtime.GOOS, runtime.GOARCH))
	sb.WriteString(fmt.Sprintf("CPU 核心:    %d\n", runtime.NumCPU()))
	sb.WriteString(fmt.Sprintf("工作目录:    %s\n", sessionCtx.WorkingDir))

	if h.svc != nil {
		sb.WriteString(fmt.Sprintf("\n默认模型:    %s\n", h.svc.DefaultModel))
		sb.WriteString(fmt.Sprintf("默认 Provider: %s\n", h.svc.DefaultProvider))
		sb.WriteString(fmt.Sprintf("权限模式:    %s\n", h.svc.PermissionMode))
		sb.WriteString(fmt.Sprintf("沙箱层级:    %s\n", h.svc.SandboxLevel))
		if h.svc.SandboxSummary != nil {
			summary := h.svc.SandboxSummary()
			sb.WriteString(fmt.Sprintf("沙箱驱动:    %s\n", summary.Driver))
			sb.WriteString(fmt.Sprintf("原生可用:    %t\n", summary.NativeAvailable))
			if summary.FallbackReason != "" {
				sb.WriteString(fmt.Sprintf("沙箱降级:    %s\n", summary.FallbackReason))
			}
		}
		sb.WriteString(fmt.Sprintf("数据目录:    %s\n", h.svc.DBPath))
		sb.WriteString(fmt.Sprintf("最大轮次:    %d\n", h.svc.MaxTurns))

		sb.WriteString("\n可用 Provider:\n")
		for _, p := range h.svc.ProviderList {
			models := models.ListModelsByProvider(p)
			sb.WriteString(fmt.Sprintf("  ✅ %-12s (%d 模型)\n", p, len(models)))
		}

		if h.svc.HookSummary != nil {
			summary := h.svc.HookSummary()
			sb.WriteString(fmt.Sprintf("\nHooks:       %d 已加载\n", summary.TotalHandlers))
			if len(summary.ByEvent) > 0 {
				events := make([]string, 0, len(summary.ByEvent))
				for eventName := range summary.ByEvent {
					events = append(events, eventName)
				}
				sort.Strings(events)
				for _, eventName := range events {
					sb.WriteString(fmt.Sprintf("  %-18s %d\n", eventName+":", summary.ByEvent[eventName]))
				}
			}
			if len(summary.Recent) > 0 {
				latest := summary.Recent[0]
				sb.WriteString(fmt.Sprintf("最近 Hook:   %s %s %dms", latest.EventName, latest.Outcome, latest.DurationMS))
				if latest.Error != "" {
					sb.WriteString(fmt.Sprintf(" error=%s", latest.Error))
				}
				sb.WriteString("\n")
			}
		}

		if h.svc.GoalScheduler != nil {
			summary := h.svc.GoalScheduler()
			state := strings.TrimSpace(summary.State)
			if state == "" {
				state = "unknown"
			}
			sb.WriteString(fmt.Sprintf("\nGoal 调度器: %s, 队列 %d\n", state, summary.Queued))
			if !summary.LastTickAt.IsZero() {
				sb.WriteString(fmt.Sprintf("最近扫描:    %s\n", summary.LastTickAt.Format("2006-01-02 15:04:05")))
			}
			if summary.RunningGoal != nil {
				item := summary.RunningGoal
				desc := strings.TrimSpace(item.Description)
				if desc == "" {
					desc = "未命名 Goal"
				}
				sb.WriteString(fmt.Sprintf("正在执行:      [%s] %s id:%s\n", item.Status, desc, shortGoalIDForDisplay(item.ID)))
			}
			if !summary.LastRunAt.IsZero() {
				sb.WriteString(fmt.Sprintf("最近执行:      %s\n", summary.LastRunAt.Format("2006-01-02 15:04:05")))
			}
			if summary.LastRunErr != "" {
				sb.WriteString(fmt.Sprintf("最近错误:      %s\n", summary.LastRunErr))
			}
			limit := len(summary.QueuedGoals)
			if limit > 5 {
				limit = 5
			}
			for i := 0; i < limit; i++ {
				item := summary.QueuedGoals[i]
				desc := strings.TrimSpace(item.Description)
				if desc == "" {
					desc = "未命名 Goal"
				}
				sb.WriteString(fmt.Sprintf("  - [%s] %s id:%s\n", item.Status, desc, shortGoalIDForDisplay(item.ID)))
			}
		}

		if h.svc.LSPSummary != nil {
			summary := h.svc.LSPSummary()
			sb.WriteString(fmt.Sprintf("\nLSP:         %d servers, %d files, %d errors, %d warnings\n",
				summary.ActiveServers, len(summary.OpenFiles), summary.ErrorCount, summary.WarningCount))
			if summary.LastRefreshErr != "" {
				sb.WriteString(fmt.Sprintf("LSP refresh:  error=%s\n", summary.LastRefreshErr))
			} else if !summary.LastRefreshAt.IsZero() {
				sb.WriteString(fmt.Sprintf("LSP refresh:  %s\n", summary.LastRefreshAt.Format("2006-01-02 15:04:05")))
			}
			if len(summary.Disabled) > 0 {
				keys := make([]string, 0, len(summary.Disabled))
				for key := range summary.Disabled {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				for _, key := range keys {
					sb.WriteString(fmt.Sprintf("  - disabled %s: %s\n", key, summary.Disabled[key]))
				}
			}
			limit := len(summary.Servers)
			if limit > 5 {
				limit = 5
			}
			for i := 0; i < limit; i++ {
				server := summary.Servers[i]
				state := "disabled"
				if server.Enabled {
					state = "available"
				}
				if server.Active {
					state = "active"
				}
				name := strings.TrimSpace(server.Name)
				if name == "" {
					name = "-"
				}
				source := strings.TrimSpace(server.Source)
				if source == "" {
					source = "-"
				}
				command := strings.TrimSpace(server.Command)
				if command == "" {
					command = "-"
				}
				sb.WriteString(fmt.Sprintf("  - %s [%s] source:%s command:%s\n", name, state, source, command))
				if server.LastError != "" {
					sb.WriteString(fmt.Sprintf("    error: %s\n", server.LastError))
				}
			}
		}

		if h.svc.MCPSummary != nil {
			summary := h.svc.MCPSummary()
			sb.WriteString(fmt.Sprintf("\nMCP:         %d configured, %d connected, %d tools\n",
				summary.Configured, summary.Connected, summary.ToolCount))
			if summary.LastError != "" {
				sb.WriteString(fmt.Sprintf("MCP error:   %s\n", summary.LastError))
			}
			limit := len(summary.Servers)
			if limit > 5 {
				limit = 5
			}
			for i := 0; i < limit; i++ {
				server := summary.Servers[i]
				state := "disabled"
				if server.Enabled {
					state = "failed"
				}
				if server.Connected {
					state = "connected"
				}
				name := strings.TrimSpace(server.Name)
				if name == "" {
					name = "-"
				}
				command := strings.TrimSpace(server.Command)
				if command == "" {
					command = "-"
				}
				sb.WriteString(fmt.Sprintf("  - %s [%s] tools:%d command:%s\n", name, state, server.ToolCount, command))
				if server.LastError != "" {
					sb.WriteString(fmt.Sprintf("    error: %s\n", server.LastError))
				}
			}
		}

		if h.svc.SkillSummary != nil {
			summary := h.svc.SkillSummary()
			sb.WriteString(fmt.Sprintf("\nSkills:      %d 已加载\n", summary.TotalSkills))
			if len(summary.ByScope) > 0 {
				scopes := make([]string, 0, len(summary.ByScope))
				for scope := range summary.ByScope {
					scopes = append(scopes, scope)
				}
				sort.Strings(scopes)
				for _, scope := range scopes {
					sb.WriteString(fmt.Sprintf("  %-18s %d\n", scope+":", summary.ByScope[scope]))
				}
			}
			limit := len(summary.Skills)
			if limit > 5 {
				limit = 5
			}
			for i := 0; i < limit; i++ {
				skill := summary.Skills[i]
				name := strings.TrimSpace(skill.Name)
				if name == "" {
					name = "-"
				}
				scope := strings.TrimSpace(skill.Scope)
				if scope == "" {
					scope = "unknown"
				}
				sb.WriteString(fmt.Sprintf("  - %s [%s]", name, scope))
				if desc := strings.TrimSpace(skill.Description); desc != "" {
					sb.WriteString(fmt.Sprintf(" - %s", desc))
				}
				sb.WriteString("\n")
			}
			if len(summary.Skills) > limit {
				sb.WriteString(fmt.Sprintf("  ... 另有 %d 个 Skill\n", len(summary.Skills)-limit))
			}
		}
	}

	sb.WriteString("\n└─────────────────────────────────────────┘\n")
	return CommandResult{Content: sb.String(), Action: ActionContinue}, nil
}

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

// ============================================================================
// /history — 会话历史
// ============================================================================

type historyHandler struct{ svc *ServiceContext }

func (h *historyHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if svc == nil {
		svc = sessionCtx.Services
	}
	if svc == nil || svc.SessionList == nil {
		return CommandResult{
			Content: "会话历史服务未初始化。\n当前会话: " + sessionCtx.SessionID,
			Action:  ActionContinue,
		}, nil
	}
	sessions, err := svc.SessionList()
	if err != nil {
		return CommandResult{Content: fmt.Sprintf("读取会话历史失败: %v", err), Action: ActionContinue}, nil
	}
	if len(args) > 0 {
		arg := strings.TrimSpace(args[0])
		if isHistoryRecommendArg(arg) {
			query := strings.TrimSpace(strings.Join(args[1:], " "))
			recommendations, err := recommendHistorySessions(svc, query, sessionCtx.SessionID, sessions, 5)
			if err != nil {
				return CommandResult{}, err
			}
			return CommandResult{Content: formatSessionRecommendations(query, recommendations), Action: ActionContinue}, nil
		}
		if arg == "" || arg == "list" {
			return CommandResult{Content: formatSessionHistory(sessions, sessionCtx.SessionID), Action: ActionContinue}, nil
		}
		if !looksLikeHistorySelector(arg, sessions) {
			return CommandResult{
				Content: formatSessionHistoryWithRecommendations(svc, sessions, sessionCtx),
				Action:  ActionContinue,
			}, nil
		}
		session, reason := resolveHistorySession(arg, sessions)
		if session == nil {
			return CommandResult{Content: reason, Action: ActionContinue}, nil
		}
		restorePrompt := strings.TrimSpace(strings.Join(args[1:], " "))
		metadata := map[string]any{
			"restore_session_id": session.ID,
		}
		if restorePrompt != "" {
			metadata["restore_prompt"] = restorePrompt
		}
		return CommandResult{
			Content:  fmt.Sprintf("恢复会话: %s\nID: %s", session.Title, session.ID),
			Metadata: metadata,
			Action:   ActionContinue,
		}, nil
	}
	return CommandResult{
		Content: formatSessionHistoryWithRecommendations(svc, sessions, sessionCtx),
		Action:  ActionContinue,
	}, nil
}

func isHistoryRecommendArg(arg string) bool {
	arg = strings.ToLower(strings.TrimSpace(arg))
	return arg == "recommend" || arg == "rec" || arg == "suggest" || arg == "match"
}

func looksLikeHistorySelector(arg string, sessions []types.Session) bool {
	if _, err := strconv.Atoi(arg); err == nil {
		return true
	}
	for _, session := range sessions {
		if session.ID == arg {
			return true
		}
	}
	if len(arg) < 8 {
		return false
	}
	for _, session := range sessions {
		if strings.HasPrefix(session.ID, arg) {
			return true
		}
	}
	return false
}

func recommendHistorySessions(svc *ServiceContext, query string, currentID string, sessions []types.Session, limit int) ([]SessionRecommendation, error) {
	if limit <= 0 {
		limit = 5
	}
	if svc != nil && svc.SessionRecommend != nil {
		return svc.SessionRecommend(query, currentID, limit)
	}
	return rankSessionsByQuery(query, currentID, sessions, limit), nil
}

func rankSessionsByQuery(query string, currentID string, sessions []types.Session, limit int) []SessionRecommendation {
	terms := historyTerms(query)
	out := make([]SessionRecommendation, 0, len(sessions))
	now := time.Now()
	for _, session := range sessions {
		if session.ID == currentID {
			continue
		}
		score := 0.0
		lowerTitle := strings.ToLower(session.Title)
		matches := 0
		for _, term := range terms {
			if strings.Contains(lowerTitle, term) {
				matches++
				score += 8
			}
		}
		if len(terms) > 0 && matches == 0 {
			continue
		}
		if session.MessageCount > 0 {
			score += 1
		}
		ageHours := now.Sub(session.UpdatedAt).Hours()
		if session.UpdatedAt.IsZero() {
			ageHours = 24 * 365
		}
		recency := 4.0 / (1.0 + ageHours/24.0)
		score += recency
		out = append(out, SessionRecommendation{
			Session: session,
			Score:   score,
			Reason:  recommendationReason(matches, len(terms), recency),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Session.UpdatedAt.After(out[j].Session.UpdatedAt)
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func historyTerms(query string) []string {
	fields := strings.Fields(strings.ToLower(query))
	seen := map[string]struct{}{}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.Trim(field, " \t\r\n.,;:!?()[]{}<>\"'`/\\|")
		if len([]rune(field)) < 2 {
			continue
		}
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		out = append(out, field)
	}
	return out
}

func recommendationReason(matches int, total int, recency float64) string {
	parts := []string{}
	if total > 0 && matches > 0 {
		parts = append(parts, fmt.Sprintf("关键词匹配 %d/%d", matches, total))
	}
	if recency >= 2 {
		parts = append(parts, "最近更新")
	}
	if len(parts) == 0 {
		return "按最近会话排序"
	}
	return strings.Join(parts, "，")
}

func formatSessionRecommendations(query string, recommendations []SessionRecommendation) string {
	if len(recommendations) == 0 {
		if strings.TrimSpace(query) == "" {
			return "没有可推荐的历史会话。"
		}
		return fmt.Sprintf("没有找到与 %q 相关的历史会话。", query)
	}
	var b strings.Builder
	if strings.TrimSpace(query) == "" {
		b.WriteString("推荐历史会话\n\n")
	} else {
		fmt.Fprintf(&b, "与 %q 最相关的历史会话\n\n", query)
	}
	for i, rec := range recommendations {
		session := rec.Session
		title := strings.TrimSpace(session.Title)
		if title == "" {
			title = "未命名会话"
		}
		shortID := session.ID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		updated := session.UpdatedAt.Format("2006-01-02 15:04")
		fmt.Fprintf(&b, "%2d. %s  [%s]  分数:%.1f  消息:%d  更新:%s\n", i+1, title, shortID, rec.Score, session.MessageCount, updated)
		if rec.Reason != "" {
			fmt.Fprintf(&b, "    %s\n", rec.Reason)
		}
	}
	b.WriteString("\n使用 /sessions <序号或 session id> 恢复会话，或 /sessions <序号> <新任务> 直接继续。")
	return b.String()
}

func formatSessionHistoryWithRecommendations(svc *ServiceContext, sessions []types.Session, sessionCtx CommandContext) string {
	content := formatSessionHistory(sessions, sessionCtx.SessionID)
	query := historyDefaultQuery(sessionCtx)
	if query == "" {
		return content
	}
	recommendations, err := recommendHistorySessions(svc, query, sessionCtx.SessionID, sessions, 3)
	if err != nil || len(recommendations) == 0 {
		return content
	}
	return content + "\n\n" + formatSessionRecommendations(query, recommendations)
}

func historyDefaultQuery(sessionCtx CommandContext) string {
	input := strings.TrimSpace(sessionCtx.Input)
	fields := strings.Fields(input)
	if len(fields) > 1 {
		sub := strings.ToLower(strings.TrimSpace(fields[1]))
		if sub == "list" || sub == "ls" || isHistoryRecommendArg(sub) {
			input = ""
		} else {
			input = strings.Join(fields[1:], " ")
		}
	} else {
		input = ""
	}
	if input != "" {
		return input
	}
	for i := len(sessionCtx.Messages) - 1; i >= 0; i-- {
		msg := sessionCtx.Messages[i]
		if msg.Role != types.RoleUser {
			continue
		}
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				if query := strings.TrimSpace(text.Text); query != "" {
					return query
				}
			}
		}
	}
	return ""
}

func formatSessionHistory(sessions []types.Session, currentID string) string {
	if len(sessions) == 0 {
		return "会话历史为空。"
	}
	var b strings.Builder
	b.WriteString("会话历史\n\n")
	limit := len(sessions)
	if limit > 20 {
		limit = 20
	}
	for i := 0; i < limit; i++ {
		session := sessions[i]
		marker := " "
		if session.ID == currentID {
			marker = "*"
		}
		title := strings.TrimSpace(session.Title)
		if title == "" {
			title = "未命名会话"
		}
		updated := session.UpdatedAt.Format("2006-01-02 15:04")
		shortID := session.ID
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		fmt.Fprintf(&b, "%s %2d. %s  [%s]  消息:%d  更新:%s\n", marker, i+1, title, shortID, session.MessageCount, updated)
	}
	if len(sessions) > limit {
		fmt.Fprintf(&b, "\n仅显示最近 %d 个，会话总数: %d。\n", limit, len(sessions))
	}
	b.WriteString("\n使用 /sessions <序号或 session id> 恢复会话。")
	return b.String()
}

func resolveHistorySession(arg string, sessions []types.Session) (*types.Session, string) {
	if idx, err := strconv.Atoi(arg); err == nil {
		if idx >= 1 && idx <= len(sessions) {
			return &sessions[idx-1], ""
		}
		return nil, fmt.Sprintf("会话序号超出范围: %d", idx)
	}

	for i := range sessions {
		if sessions[i].ID == arg {
			return &sessions[i], ""
		}
	}

	var match *types.Session
	for i := range sessions {
		if strings.HasPrefix(sessions[i].ID, arg) {
			if match != nil {
				return nil, fmt.Sprintf("会话 ID 前缀不唯一: %s", arg)
			}
			match = &sessions[i]
		}
	}
	if match != nil {
		return match, ""
	}
	return nil, fmt.Sprintf("未找到会话: %s", arg)
}

// ============================================================================
// /skills — 已加载 Skills
// ============================================================================

type skillsHandler struct{ svc *ServiceContext }

func (h *skillsHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	svc := h.svc
	if sessionCtx.Services != nil {
		svc = sessionCtx.Services
	}
	if svc == nil || svc.SkillSummary == nil {
		return localCommandResult("Skills 服务未初始化。"), nil
	}
	return localCommandResult(formatSkillSummary(svc.SkillSummary(), 20)), nil
}

func formatSkillSummary(summary SkillSummary, limit int) string {
	if summary.TotalSkills == 0 || len(summary.Skills) == 0 {
		return "Skills: 0 已加载。"
	}
	if limit <= 0 || limit > len(summary.Skills) {
		limit = len(summary.Skills)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Skills: %d 已加载\n\n", summary.TotalSkills)
	if len(summary.ByScope) > 0 {
		scopes := make([]string, 0, len(summary.ByScope))
		for scope := range summary.ByScope {
			scopes = append(scopes, scope)
		}
		sort.Strings(scopes)
		b.WriteString("Scope 分布:\n")
		for _, scope := range scopes {
			fmt.Fprintf(&b, "  %-10s %d\n", scope, summary.ByScope[scope])
		}
		b.WriteString("\n")
	}
	b.WriteString("已加载列表:\n")
	for i := 0; i < limit; i++ {
		skill := summary.Skills[i]
		name := strings.TrimSpace(skill.Name)
		if name == "" {
			name = "-"
		}
		scope := strings.TrimSpace(skill.Scope)
		if scope == "" {
			scope = "unknown"
		}
		fmt.Fprintf(&b, "%2d. %s [%s]", i+1, name, scope)
		if desc := strings.TrimSpace(skill.Description); desc != "" {
			fmt.Fprintf(&b, " - %s", desc)
		}
		if path := strings.TrimSpace(skill.Path); path != "" {
			fmt.Fprintf(&b, "\n    %s", path)
		}
		b.WriteString("\n")
	}
	if len(summary.Skills) > limit {
		fmt.Fprintf(&b, "\n仅显示前 %d 个，另有 %d 个 Skill。", limit, len(summary.Skills)-limit)
	}
	return b.String()
}

// ============================================================================
// /help — 帮助
// ============================================================================

type helpHandler struct{}

func (h *helpHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	return CommandResult{
		Content: `Alaric

命令列表:
  /goal     <描述>   启动目标驱动的自主编程循环
  /review            代码审查当前变更
  /compact           压缩对话上下文
  /init     [名称]   初始化项目配置
  /doctor            诊断系统状态
  /skills            查看已加载 Skills
  /config   [key] [val] 查看或修改配置
  /model    [名称]   切换或查看当前模型
  /history           查看会话历史
  /help              显示此帮助
  /exit              退出程序

快捷键:
  Ctrl+C             中断当前操作 / 退出
  Ctrl+H             显示帮助`,
		Action: ActionContinue,
	}, nil
}

// ============================================================================
// /clear — 清空当前 UI 消息
// ============================================================================

type clearHandler struct{}

func (h *clearHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	return CommandResult{
		Content:  "当前界面消息已清空。",
		Action:   ActionContinue,
		Metadata: map[string]any{"clear": true},
	}, nil
}

// ============================================================================
// /exit — 退出
// ============================================================================

type exitHandler struct{}

func (h *exitHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	return CommandResult{Content: "再见！👋", Action: ActionAbort}, nil
}

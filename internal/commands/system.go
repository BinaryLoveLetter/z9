package commands

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/models"
)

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
		if h.svc.ModelRuntime != nil {
			runtime := h.svc.ModelRuntime()
			sb.WriteString(fmt.Sprintf("Model routing: %t\n", runtime.RoutingEnabled))
			sb.WriteString(fmt.Sprintf("Effective route: %s -> %s (%s)\n", runtime.Route, runtime.ModelID, runtime.Source))
			if runtime.FallbackReason != "" {
				sb.WriteString(fmt.Sprintf("Route fallback: %s\n", runtime.FallbackReason))
			}
			effort := runtime.ReasoningEffortEffective
			if effort == "" {
				effort = "disabled"
				if runtime.ReasoningEffortConfigured != "" && !runtime.SupportsReasoningEffort {
					effort = runtime.ReasoningEffortConfigured + " (unsupported)"
				}
			}
			sb.WriteString(fmt.Sprintf("Reasoning effort: %s\n", effort))
			sb.WriteString(fmt.Sprintf("Capabilities: max_completion_tokens=%t reasoning_effort=%t thinking_budget=%t attachments=%t\n",
				runtime.UsesMaxCompletionTokens,
				runtime.SupportsReasoningEffort,
				runtime.SupportsThinkingBudget,
				runtime.SupportsAttachments,
			))
			if len(runtime.Routes) > 0 {
				sb.WriteString("Model routes:\n")
				for _, route := range runtime.Routes {
					modelID := route.ModelID
					if modelID == "" {
						modelID = "unresolved"
					}
					provider := route.Provider
					if provider == "" {
						provider = "unknown"
					}
					sb.WriteString(fmt.Sprintf("  - %s -> %s [%s] (%s)", route.Route, modelID, provider, route.Source))
					if route.FallbackReason != "" {
						sb.WriteString(fmt.Sprintf(" fallback=%s", route.FallbackReason))
					}
					if route.ReasoningEffortConfigured != "" || route.ReasoningEffortEffective != "" {
						effort := route.ReasoningEffortEffective
						if effort == "" {
							effort = route.ReasoningEffortConfigured
							if !route.SupportsReasoningEffort {
								effort += " (unsupported)"
							}
						}
						sb.WriteString(fmt.Sprintf(" effort=%s", effort))
					}
					sb.WriteString(fmt.Sprintf(" caps:max_completion_tokens=%t reasoning_effort=%t thinking_budget=%t attachments=%t\n",
						route.UsesMaxCompletionTokens,
						route.SupportsReasoningEffort,
						route.SupportsThinkingBudget,
						route.SupportsAttachments,
					))
				}
			}
		}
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

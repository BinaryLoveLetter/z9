package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) renderSidebar(w int) string {
	var sb strings.Builder

	headerStyle := lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Bold(true).
		Width(w).
		Align(lipgloss.Center).
		Padding(0, 0, 1, 0)
	sb.WriteString(headerStyle.Render("Alaric 控制台") + "\n")

	tabs := []struct {
		name string
		tab  SidebarTab
	}{
		{"会话", SidebarSessions},
		{"状态", SidebarStatus},
		{"文件", SidebarFiles},
		{"智能体", SidebarAgent},
	}
	var tabRenders []string
	for _, t := range tabs {
		style := lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(MutedColor)
		if m.sidebarTab == t.tab {
			style = style.
				Foreground(PrimaryColor).
				Bold(true).
				BorderBottom(true).
				BorderForeground(PrimaryColor)
		}
		tabRenders = append(tabRenders, style.Render(t.name))
	}
	tabLine := lipgloss.JoinHorizontal(lipgloss.Top, tabRenders...)
	sb.WriteString(lipgloss.NewStyle().Width(w).Render(tabLine) + "\n\n")

	switch m.sidebarTab {
	case SidebarSessions:
		sb.WriteString(m.renderSidebarSessions(w))
	case SidebarStatus:
		sb.WriteString(m.renderSidebarStatus(w))
	case SidebarFiles:
		sb.WriteString(m.renderSidebarFiles(w))
	case SidebarAgent:
		sb.WriteString(m.renderSidebarAgent(w))
	}

	return sb.String()
}

func (m *Model) renderSidebarSessions(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	if m.session != nil {
		sb.WriteString(labelStyle.Render("当前会话") + "\n")
		sb.WriteString(mutedStyle.Render(truncateStr(m.session.Title, w-4)) + "\n")
		sb.WriteString(mutedStyle.Render("ID: "+truncateStr(m.session.ID, w-8)) + "\n")
		if m.session.MessageCount > 0 {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("消息: %d 条", m.session.MessageCount)) + "\n")
		}
	} else {
		sb.WriteString(mutedStyle.Render("无活跃会话") + "\n")
	}

	sb.WriteString("\n" + mutedStyle.Render("快捷键") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+B 切换侧栏") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+1/2/3 切标签") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+H 帮助") + "\n")
	sb.WriteString(mutedStyle.Render("Ctrl+C 退出") + "\n")

	if m.activeGoalID != "" {
		sb.WriteString("\n" + labelStyle.Render("活跃 Goal") + "\n")
		sb.WriteString(mutedStyle.Render(m.activeGoalID) + "\n")
	}

	return sb.String()
}

func (m *Model) renderSidebarStatus(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	valStyle := lipgloss.NewStyle().Foreground(TextColor)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	sb.WriteString(labelStyle.Render("模型") + "\n")
	sb.WriteString(valStyle.Render(m.statusModel) + "\n\n")

	sb.WriteString(labelStyle.Render("Token 用量") + "\n")
	sb.WriteString(valStyle.Render(fmt.Sprintf("%d tokens", m.statusTokens)) + "\n\n")

	sb.WriteString(labelStyle.Render("成本") + "\n")
	sb.WriteString(valStyle.Render(fmt.Sprintf("$%.4f", m.statusCost)) + "\n\n")

	sb.WriteString(labelStyle.Render("权限模式") + "\n")
	sb.WriteString(valStyle.Render(m.statusMode) + "\n\n")

	if m.statusSkills > 0 {
		sb.WriteString(labelStyle.Render("注入技能") + "\n")
		sb.WriteString(valStyle.Render(fmt.Sprintf("%d 个已加载", m.statusSkills)) + "\n\n")
	}

	sb.WriteString(labelStyle.Render("消息") + "\n")
	sb.WriteString(valStyle.Render(fmt.Sprintf("%d 条", len(m.messages))) + "\n\n")

	sb.WriteString(mutedStyle.Render(fmt.Sprintf("窗口: %dx%d", m.width, m.height)) + "\n")

	return sb.String()
}

func (m *Model) renderSidebarFiles(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	sb.WriteString(labelStyle.Render("工作目录") + "\n")
	sb.WriteString(mutedStyle.Render(truncateStr(m.workingDir, w-4)) + "\n\n")

	files := FilterDirFiles(m.workingDir)
	count := len(files)
	sb.WriteString(labelStyle.Render(fmt.Sprintf("Go 文件 (%d)", count)) + "\n")
	for i, f := range files {
		if i >= 15 {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("... 还有 %d 个文件", count-15)) + "\n")
			break
		}
		rel, _ := filepath.Rel(m.workingDir, f)
		if rel == "" {
			rel = f
		}
		sb.WriteString(mutedStyle.Render("📄 "+rel) + "\n")
	}

	sb.WriteString("\n" + mutedStyle.Render("Ctrl+F 文件树 Ctrl+G Goal") + "\n")

	return sb.String()
}

func (m *Model) renderSidebarAgent(w int) string {
	var sb strings.Builder
	labelStyle := lipgloss.NewStyle().Foreground(SecondaryColor).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(MutedColor)

	sb.WriteString(labelStyle.Render("系统提示词") + "\n")
	sb.WriteString(mutedStyle.Render("Alaric — 帮助完成软件工程任务，使用简体中文回复。") + "\n\n")

	sb.WriteString(labelStyle.Render("注入技能") + "\n")
	if m.services != nil && m.services.SkillSummary != nil {
		skillSum := m.services.SkillSummary()
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("%d 个已加载", skillSum.TotalSkills)) + "\n")
		for _, s := range skillSum.Skills {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("· %s", s.Name)) + "\n")
		}
	} else {
		sb.WriteString(mutedStyle.Render("0 个已加载") + "\n")
	}

	sb.WriteString("\n" + labelStyle.Render("工具清单") + "\n")
	if m.harness != nil {
		tools := m.harness.Tools()
		for _, t := range tools {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("· %s", t.Info().Name)) + "\n")
		}
	} else {
		sb.WriteString(mutedStyle.Render("未初始化") + "\n")
	}

	sb.WriteString("\n" + labelStyle.Render("LSP 服务器") + "\n")
	if m.services != nil && m.services.LSPSummary != nil {
		lspSum := m.services.LSPSummary()
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("%d 活跃 / %d 已配置", lspSum.ActiveServers, len(lspSum.Servers))) + "\n")
	} else {
		sb.WriteString(mutedStyle.Render("未初始化") + "\n")
	}

	sb.WriteString("\n" + labelStyle.Render("MCP 服务器") + "\n")
	if m.services != nil && m.services.MCPSummary != nil {
		mcpSum := m.services.MCPSummary()
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("%d 连接 / %d 配置", mcpSum.Connected, mcpSum.Configured)) + "\n")
		sb.WriteString(mutedStyle.Render(fmt.Sprintf("工具: %d  资源: %d  提示: %d", mcpSum.ToolCount, mcpSum.ResourceCount, mcpSum.PromptCount)) + "\n")
	} else {
		sb.WriteString(mutedStyle.Render("未初始化") + "\n")
	}

	return sb.String()
}

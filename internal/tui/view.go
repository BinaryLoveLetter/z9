package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ============================================================================
// View — 渲染
// ============================================================================

func (m *Model) View() string {
	switch m.page {
	case PageHelp:
		return m.help.View(m.width, m.height)
	case PageLogs:
		return m.logs.View(m.width, m.height)
	case PageDialog:
		return m.dialog.View(m.width, m.height)

	case PagePermDialog:
		return m.permDialog.View(m.width, m.height)
	case PageFileTree:
		return m.fileTree.View()
	case PageAgents:
		return m.agentsTable.View()
	case PageGoal:
		return m.goalProg.View()

	default:
		return m.chatView()
	}
}

func (m *Model) chatView() string {
	if m.showSidebar && m.width >= 80 {
		return m.chatViewWithSidebar()
	}
	return m.chatViewPlain()
}

func (m *Model) chatViewPlain() string {
	var sb strings.Builder

	messagesStr := m.renderMessages()
	sb.WriteString(messagesStr)

	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			streamContent := AssistantBlockStyle.Width(m.width - 6).Render(bufStr)
			sb.WriteString(streamContent)
			sb.WriteString("\n")
		}
	}

	inputLine := m.renderInputLine()
	sb.WriteString(inputLine)

	statusBar := StatusStyle.Width(m.width).Render(m.statusBar)
	sb.WriteString("\n" + statusBar)

	return sb.String()
}

func (m *Model) chatViewWithSidebar() string {
	sidebarWidth := 28
	chatWidth := m.width - sidebarWidth
	if chatWidth < 30 {
		sidebarWidth = m.width - 30
		chatWidth = 30
	}

	sidebarContent := m.renderSidebar(sidebarWidth)

	chatContent := m.renderMessagesWithWidth(chatWidth)

	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			chatContent += "\n" + AssistantBlockStyle.Width(chatWidth-4).Render(bufStr)
		} else {
			chatContent += "\n" + SpinnerStyle.Render("● 思考中...")
		}
	}

	inputLine := InputPromptStyle.Render("> ")
	cursorDisplay := m.input
	if m.cursorPos >= len(m.input) {
		cursorDisplay += "█"
	} else {
		cursorDisplay = m.input[:m.cursorPos] + "|" + m.input[m.cursorPos:]
	}
	if m.running {
		cursorDisplay = "[处理中...按 Ctrl+C 中断]"
	}
	hint := HelpTextStyle.Render(" [Ctrl+H 帮助] [Ctrl+B 侧栏]")
	inputLine = InputPromptStyle.Render("> ") + cursorDisplay + hint
	inputLine = lipgloss.NewStyle().Width(chatWidth).Render(inputLine)

	chatFull := chatContent + "\n" + inputLine

	sidebarStyle := lipgloss.NewStyle().
		Width(sidebarWidth).
		BorderRight(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(DimColor).
		Padding(0, 1)

	sidebarRendered := sidebarStyle.Render(sidebarContent)
	chatRendered := lipgloss.NewStyle().Width(chatWidth).Render(chatFull)

	statusBar := StatusStyle.Width(m.width).Render(m.statusBar)

	return lipgloss.JoinHorizontal(lipgloss.Top, sidebarRendered, chatRendered) + "\n" + statusBar
}

func (m *Model) renderMessagesWithWidth(w int) string {
	var sb strings.Builder
	startIdx := len(m.messages) - m.scrollOffset
	maxVisible := m.height - 5
	if startIdx < 0 {
		startIdx = 0
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.messages) {
		endIdx = len(m.messages)
	}

	if m.scrollOffset > 0 {
		hint := HelpTextStyle.Render(fmt.Sprintf("[↑ 历史 %d/%d ↑]", len(m.messages)-endIdx, len(m.messages)))
		sb.WriteString(hint + "\n")
	}

	for i := startIdx; i < endIdx; i++ {
		msg := m.messages[i]
		var rendered string

		switch msg.Role {
		case "user":
			rendered = UserBlockStyle.Width(w - 4).Render("> " + msg.Content)
		case "assistant", "system":
			rendered = RenderMarkdown(msg.Content, w-6)
			rendered = AssistantBlockStyle.Width(w - 6).Render(rendered)
		case "tool":
			rendered = ToolBlockStyle.Width(w - 6).Render(msg.Content)
		case "tool_result":
			rendered = RenderMarkdown(msg.Content, w-6)
			rendered = ToolResultStyle.Width(w - 6).Render(rendered)
		case "error":
			rendered = ErrorBlockStyle.Width(w - 6).Render("[错误] " + msg.Content)
		default:
			rendered = msg.Content
		}

		sb.WriteString(rendered)
		sb.WriteString("\n")
	}

	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			rendered := RenderStreamingMarkdown(bufStr, w-6)
			rendered = AssistantBlockStyle.Width(w - 6).Render(rendered)
			sb.WriteString(rendered)
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func (m *Model) renderMessages() string {
	var sb strings.Builder
	startIdx := len(m.messages) - m.scrollOffset
	maxVisible := m.height - 5
	if startIdx < 0 {
		startIdx = 0
	}
	endIdx := startIdx + maxVisible
	if endIdx > len(m.messages) {
		endIdx = len(m.messages)
	}

	if m.scrollOffset > 0 {
		hint := HelpTextStyle.Render(fmt.Sprintf("[↑ 历史 %d/%d ↑]", len(m.messages)-endIdx, len(m.messages)))
		sb.WriteString(hint + "\n")
	}

	for i := startIdx; i < endIdx; i++ {
		msg := m.messages[i]
		var rendered string

		switch msg.Role {
		case "user":
			rendered = UserBlockStyle.Width(m.width - 4).Render("> " + msg.Content)
		case "assistant", "system":
			rendered = RenderMarkdown(msg.Content, m.width-6)
			rendered = AssistantBlockStyle.Width(m.width - 6).Render(rendered)
		case "tool":
			rendered = ToolBlockStyle.Width(m.width - 6).Render(msg.Content)
		case "tool_result":
			rendered = RenderMarkdown(msg.Content, m.width-6)
			rendered = ToolResultStyle.Width(m.width - 6).Render(rendered)
		case "error":
			rendered = ErrorBlockStyle.Width(m.width - 6).Render("[错误] " + msg.Content)
		default:
			rendered = msg.Content
		}

		sb.WriteString(rendered)
		sb.WriteString("\n")
	}

	// 流式时显示实时内容
	if m.streaming {
		m.streamMu.Lock()
		bufLen := m.streamBuf.Len()
		bufStr := m.streamBuf.String()
		m.streamMu.Unlock()
		if bufLen > 0 {
			rendered := RenderStreamingMarkdown(bufStr, m.width-6)
			rendered = AssistantBlockStyle.Width(m.width - 6).Render(rendered)
			sb.WriteString(rendered)
			sb.WriteString("\n")
		} else {
			spinner := SpinnerStyle.Render("● 思考中...")
			sb.WriteString(spinner)
		}
	}

	return sb.String()
}

func (m *Model) renderInputLine() string {
	prompt := InputPromptStyle.Render("> ")

	var inputLine string
	if m.cursorPos >= len(m.input) {
		inputLine = m.input + "█"
	} else {
		inputLine = m.input[:m.cursorPos] + "|" + m.input[m.cursorPos:]
	}

	if m.running {
		inputLine = "[处理中...按 Ctrl+C 中断]"
	}

	hint := HelpTextStyle.Render("  [Ctrl+H 帮助] [Ctrl+C 退出]")
	fullLine := prompt + inputLine + hint

	return fullLine
}

func (d DialogModel) View(width, height int) string {
	boxStyle := lipgloss.NewStyle().
		Width(width-10).
		Padding(2, 3).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(PrimaryColor)

	title := TitleStyle.Render(d.Title)
	content := d.Message + "\n\n[y] 确认  [n] 取消"

	return lipgloss.Place(
		width, height,
		lipgloss.Center, lipgloss.Center,
		boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, title, content)),
	)
}

// ============================================================================
// HelpModel — 帮助页面
// ============================================================================

type HelpModel struct{}

func NewHelpModel() HelpModel {
	return HelpModel{}
}

func (h HelpModel) View(width, height int) string {
	boxStyle := lipgloss.NewStyle().
		Width(width-10).
		Padding(2, 3).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(PrimaryColor)

	var sb strings.Builder
	sb.WriteString(HeaderStyle.Render("Alaric"))
	sb.WriteString("\n\n")

	items := [][2]string{
		{KeyStyle.Render("Ctrl+C"), "退出程序（运行中则中断当前操作）"},
		{KeyStyle.Render("Ctrl+H / ?"), "显示此帮助"},
		{KeyStyle.Render("Enter"), "发送消息"},
		{KeyStyle.Render("Ctrl+A"), "光标移动到行首"},
		{KeyStyle.Render("Ctrl+E"), "光标移动到行尾"},
		{KeyStyle.Render("Ctrl+K"), "删除光标后的内容"},
		{KeyStyle.Render("← →"), "移动光标"},
		{KeyStyle.Render("Backspace"), "删除光标前的字符"},
	}

	sb.WriteString(TitleStyle.Render("快捷键") + "\n\n")
	for _, item := range items {
		sb.WriteString(fmt.Sprintf("  %-20s %s\n", item[0], item[1]))
	}

	sb.WriteString("\n")
	sb.WriteString(TitleStyle.Render("斜杠命令") + "\n\n")
	cmds := [][2]string{
		{"/help", "显示帮助信息"},
		{"/exit / /quit", "退出程序"},
		{"/clear", "清空对话"},
	}
	for _, cmd := range cmds {
		sb.WriteString(fmt.Sprintf("  %-20s %s\n", KeyStyle.Render(cmd[0]), cmd[1]))
	}

	sb.WriteString("\n按任意键返回")

	return lipgloss.Place(
		width, height,
		lipgloss.Center, lipgloss.Center,
		boxStyle.Render(sb.String()),
	)
}

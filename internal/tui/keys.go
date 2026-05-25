package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/alaric-ai/alaric/internal/types"
)

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch m.page {
	case PageHelp:
		m.page = PageChat
		return m, m.listenEvents()

	case PageLogs:
		if key == "ctrl+l" || key == "esc" {
			m.page = PageChat
		}
		return m, m.listenEvents()

	case PageDialog:
		return m.handleDialogKey(key)

	case PagePermDialog:
		return m.handlePermDialogKey(key)

	case PageFileTree, PageAgents, PageGoal:
		if key == "esc" {
			m.page = PageChat
		}
		return m, m.listenEvents()

	default:
		return m.handleChatKey(key)
	}
}

func (m *Model) handleChatKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		if m.running {
			m.eventCh <- EventCancel
			m.running = false
			m.streaming = false
			return m, m.listenEvents()
		}
		m.page = PageDialog
		m.dialog = NewConfirmDialog("确认退出", "确定要退出 Alaric 吗？(y/n)")
		return m, m.listenEvents()

	case "ctrl+h", "?":
		m.page = PageHelp
		return m, m.listenEvents()

	case "ctrl+l":
		m.page = PageLogs
		return m, m.listenEvents()

	case "ctrl+b":
		m.showSidebar = !m.showSidebar
		return m, m.listenEvents()

	case "ctrl+1":
		m.sidebarTab = SidebarSessions
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+2":
		m.sidebarTab = SidebarStatus
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+3":
		m.sidebarTab = SidebarFiles
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+4":
		m.sidebarTab = SidebarAgent
		m.showSidebar = true
		return m, m.listenEvents()

	case "ctrl+f":
		m.page = PageFileTree
		return m, m.listenEvents()

	case "ctrl+g":
		m.page = PageGoal
		return m, m.listenEvents()

	case "ctrl+t":
		m.page = PageAgents
		return m, m.listenEvents()

	case "ctrl+p":
		return m.showCommandPalette()

	case "up":
		return m.navigateHistory(-1)

	case "down":
		return m.navigateHistory(1)

	case "pgup":
		m.scrollOffset += 10
		if m.scrollOffset > len(m.messages) {
			m.scrollOffset = len(m.messages)
		}
		return m, m.listenEvents()

	case "pgdown":
		m.scrollOffset -= 10
		if m.scrollOffset < 0 {
			m.scrollOffset = 0
		}
		return m, m.listenEvents()

	case "home":
		m.scrollOffset = len(m.messages)
		return m, m.listenEvents()

	case "end":
		m.scrollOffset = 0
		return m, m.listenEvents()

	case "enter":
		if m.input == "" {
			return m, m.listenEvents()
		}
		return m.submitInput()

	case "backspace":
		if m.cursorPos > 0 {
			m.input = m.input[:m.cursorPos-1] + m.input[m.cursorPos:]
			m.cursorPos--
		}
		return m, m.listenEvents()

	case "left":
		if m.cursorPos > 0 {
			m.cursorPos--
		}
		return m, m.listenEvents()

	case "right":
		if m.cursorPos < len(m.input) {
			m.cursorPos++
		}
		return m, m.listenEvents()

	case "ctrl+a":
		m.cursorPos = 0
		return m, m.listenEvents()

	case "ctrl+e":
		m.cursorPos = len(m.input)
		return m, m.listenEvents()

	case "ctrl+k":
		if m.cursorPos <= len(m.input) {
			m.input = m.input[:m.cursorPos]
		}
		return m, m.listenEvents()

	default:
		if len(key) == 1 {
			m.input = m.input[:m.cursorPos] + key + m.input[m.cursorPos:]
			m.cursorPos++
		} else if key == "space" {
			m.input = m.input[:m.cursorPos] + " " + m.input[m.cursorPos:]
			m.cursorPos++
		}
		return m, m.listenEvents()
	}
}

func (m *Model) handleDialogKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y", "Y", "enter":
		if m.dialog.IsQuit {
			return m, tea.Quit
		}
		if m.dialog.IsPermission {
			m.eventCh <- EventConfirm
		}
		m.page = PageChat
		return m, m.listenEvents()

	case "n", "N", "esc":
		if m.dialog.IsPermission {
			m.eventCh <- EventCancel
		}
		m.page = PageChat
		return m, m.listenEvents()
	}
	return m, m.listenEvents()
}

func (m *Model) handlePermDialogKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "a", "A":
		m.permDialog.SelectedOption = 0
		return m.confirmPermAction()

	case "s", "S":
		m.permDialog.SelectedOption = 1
		return m.confirmPermAction()

	case "d", "D":
		m.permDialog.SelectedOption = 2
		return m.confirmPermAction()

	case "left":
		m.permDialog.Prev()
		return m, m.listenEvents()

	case "right":
		m.permDialog.Next()
		return m, m.listenEvents()

	case "enter", " ":
		return m.confirmPermAction()

	case "esc":
		m.permDialog.SelectedOption = 2 // Deny
		return m.confirmPermAction()
	}
	return m, m.listenEvents()
}

func (m *Model) confirmPermAction() (tea.Model, tea.Cmd) {
	m.page = PageChat
	switch m.permDialog.Action() {
	case PermAllow:
		if m.activePermission != nil {
			m.activePermission.respond(types.PermissionDecision{
				Behavior: "allow",
				Reason:   "approved by user",
			})
			m.activePermission = nil
		} else {
			m.eventCh <- EventConfirm
		}
	case PermAllowSession:
		if m.activePermission != nil {
			if m.permissionBroker != nil {
				m.permissionBroker.AllowSession(m.activePermission)
			} else {
				m.activePermission.respond(types.PermissionDecision{
					Behavior: "allow",
					Reason:   "approved for session by user",
				})
			}
			m.activePermission = nil
		} else {
			m.eventCh <- EventConfirm
		}
	case PermDeny:
		if m.activePermission != nil {
			m.activePermission.respond(types.PermissionDecision{
				Behavior: "deny",
				Reason:   "denied by user",
			})
			m.activePermission = nil
		} else {
			m.eventCh <- EventCancel
		}
	}
	return m, m.listenEvents()
}

func (m *Model) showCommandPalette() (tea.Model, tea.Cmd) {
	m.dialog = DialogModel{
		Title:   "命令面板",
		Message: "Ctrl+F 文件 | Ctrl+G Goal | Ctrl+T Agent\nCtrl+L 日志 | Ctrl+1-4 侧栏 | Ctrl+H 帮助\nCtrl+P 面板 | Esc 返回",
		IsQuit:  false,
	}
	m.page = PageDialog
	return m, m.listenEvents()
}

func (m *Model) navigateHistory(direction int) (tea.Model, tea.Cmd) {
	if len(m.history) == 0 {
		return m, m.listenEvents()
	}

	// 首次进入历史时保存当前输入
	if m.historyIdx == len(m.history) {
		m.tempInput = m.input
	}

	m.historyIdx += direction
	if m.historyIdx < 0 {
		m.historyIdx = 0
	}
	if m.historyIdx >= len(m.history) {
		// 回到最底部，恢复当前临时输入
		m.historyIdx = len(m.history)
		m.input = m.tempInput
		m.cursorPos = len(m.input)
		return m, m.listenEvents()
	}

	m.input = m.history[m.historyIdx]
	m.cursorPos = len(m.input)
	return m, m.listenEvents()
}

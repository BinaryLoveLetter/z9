package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alaric-ai/alaric/internal/safego"
)

// ============================================================================
// Update — 事件处理
// ============================================================================

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.chat.SetSize(msg.Width, msg.Height-3)
		m.fileTree.SetSize(msg.Width-4, msg.Height-4)
		m.diffView.SetSize(msg.Width-4, msg.Height-4)
		m.agentsTable.SetSize(msg.Width-4, msg.Height-4)
		m.goalProg.SetSize(msg.Width-4, msg.Height-4)
		// Delegate to sub-models based on current page
		switch m.page {
		case PageFileTree:
			ft, cmd := m.fileTree.Update(msg)
			m.fileTree = ft
			return m, cmd
		case PageAgents:
			at, cmd := m.agentsTable.Update(msg)
			m.agentsTable = at
			return m, cmd
		case PageGoal:
			gp, cmd := m.goalProg.Update(msg)
			m.goalProg = gp
			return m, cmd
		}

		return m, nil

	case Event:
		return m.handleEvent(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m *Model) submitInput() (tea.Model, tea.Cmd) {
	input := strings.TrimSpace(m.input)

	if strings.HasPrefix(input, "/") {
		return m.handleSlashCommand(input)
	}

	m.history = append(m.history, input)
	m.historyIdx = len(m.history)
	m.messages = append(m.messages, ChatMessage{Role: "user", Content: input})
	m.input = ""
	m.cursorPos = 0
	m.scrollOffset = 0
	m.running = true
	m.streaming = true
	m.streamMu.Lock()
	m.streamBuf.Reset()
	m.streamMu.Unlock()

	if m.demoMode {
		safego.Go("tui.demo_respond", func() { m.demoRespond(input) })
	} else if m.harness != nil {
		safego.Go("tui.real_respond", func() { m.realRespond(input) })
	} else {
		m.messages = append(m.messages, ChatMessage{
			Role: "error", Content: "未配置 AI Provider。请设置 API Key 环境变量后重启。",
			IsError: true,
		})
		m.running = false
		m.streaming = false
	}

	return m, nil
}

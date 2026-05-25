package tui

import (
	"fmt"
)

func (m *Model) SetStatus(model string, tokens int, cost float64, mode string) {
	m.statusModel = model
	m.statusTokens = tokens
	m.statusCost = cost
	m.statusMode = mode
	m.refreshStatusBar()
}

func (m *Model) refreshStatusBar() {
	m.statusBar = statusBarContentWithSkills(m.statusModel, m.statusTokens, m.statusCost, m.statusMode, m.statusSkills)
}

func (m *Model) Error(format string, args ...any) {
	m.messages = append(m.messages, ChatMessage{
		Role:    "error",
		Content: fmt.Sprintf(format, args...),
		IsError: true,
	})
	m.running = false
	m.streaming = false
}

func (m *Model) Info(format string, args ...any) {
	m.messages = append(m.messages, ChatMessage{
		Role:    "system",
		Content: fmt.Sprintf(format, args...),
	})
}

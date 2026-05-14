package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// AgentsTable displays multi-agent thread status in a table.
type AgentsTable struct {
	table  table.Model
	width  int
	height int
}

func NewAgentsTable() AgentsTable {
	cols := []table.Column{
		{Title: "ID", Width: 8},
		{Title: "角色", Width: 12},
		{Title: "状态", Width: 10},
		{Title: "步骤", Width: 8},
		{Title: "摘要", Width: 30},
	}

	rows := []table.Row{
		{"---", "---", "---", "---", "暂无 Agent 线程"},
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	s := table.DefaultStyles()
	s.Header = lipgloss.NewStyle().
		Bold(true).
		Foreground(PrimaryColor).
		BorderBottom(true).
		BorderForeground(DimColor)
	s.Selected = lipgloss.NewStyle().
		Foreground(TextColor).
		Background(lipgloss.Color("#2D2D44")).
		Bold(true)
	t.SetStyles(s)

	return AgentsTable{table: t}
}

func (a *AgentsTable) SetSize(w, h int) {
	a.width = w
	a.height = h
	a.table.SetHeight(h - 3)
	a.table.SetWidth(w - 2)
}

func (a AgentsTable) Update(msg tea.Msg) (AgentsTable, tea.Cmd) {
	var cmd tea.Cmd
	a.table, cmd = a.table.Update(msg)
	return a, cmd
}

func (a AgentsTable) View() string {
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(DimColor).
		Width(a.width).
		Render(a.table.View())
}

// SetThreads updates the table rows with agent thread data.
func (a *AgentsTable) SetThreads(threads []AgentThreadInfo) {
	if len(threads) == 0 {
		a.table.SetRows([]table.Row{{"---", "---", "---", "---", "暂无"}})
		return
	}
	rows := make([]table.Row, len(threads))
	for i, t := range threads {
		rows[i] = table.Row{
			truncateForTable(t.ID, 8),
			t.Role,
			t.Status,
			fmt.Sprintf("%d/%d", t.Done, t.Total),
			truncateForTable(t.Summary, 30),
		}
	}
	a.table.SetRows(rows)
}

type AgentThreadInfo struct {
	ID      string
	Role    string
	Status  string
	Done    int
	Total   int
	Summary string
}

func truncateForTable(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}

package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// GoalProgress shows goal completion progress.
type GoalProgress struct {
	progress progress.Model
	goals    []GoalInfo
	width    int
	height   int
}

type GoalInfo struct {
	Title      string
	Status     string
	StepsDone  int
	StepsTotal int
}

func NewGoalProgress() GoalProgress {
	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(30),
		progress.WithoutPercentage(),
	)
	return GoalProgress{progress: p}
}

func (g *GoalProgress) SetSize(w, h int) {
	g.width = w
	g.height = h
	g.progress.Width = w - 8
}

func (g GoalProgress) Update(msg tea.Msg) (GoalProgress, tea.Cmd) {
	switch msg := msg.(type) {
	case progress.FrameMsg:
		progressModel, cmd := g.progress.Update(msg)
		if next, ok := progressModel.(progress.Model); ok {
			g.progress = next
		}
		return g, cmd
	}
	return g, nil
}

func (g GoalProgress) View() string {
	if len(g.goals) == 0 {
		return lipgloss.NewStyle().
			Width(g.width).
			Border(lipgloss.NormalBorder()).
			BorderForeground(DimColor).
			Padding(1, 2).
			Render("暂无 Goal")
	}

	labelStyle := lipgloss.NewStyle().Foreground(TextColor).Bold(true)
	statStyle := lipgloss.NewStyle().Foreground(MutedColor)
	statusColors := map[string]lipgloss.Color{
		"complete": SuccessColor,
		"running":  PrimaryColor,
		"pending":  MutedColor,
		"failed":   ErrorColor,
	}

	var sb strings.Builder
	for _, goal := range g.goals {
		ratio := 0.0
		if goal.StepsTotal > 0 {
			ratio = float64(goal.StepsDone) / float64(goal.StepsTotal)
		}

		color, ok := statusColors[goal.Status]
		if !ok {
			color = MutedColor
		}
		statusDot := lipgloss.NewStyle().Foreground(color).Render("●")

		sb.WriteString(fmt.Sprintf("%s %s\n", statusDot, labelStyle.Render(goal.Title)))
		sb.WriteString(g.progress.ViewAs(ratio))
		sb.WriteString("\n")
		sb.WriteString(statStyle.Render(fmt.Sprintf("%d/%d 步骤 · %s", goal.StepsDone, goal.StepsTotal, goal.Status)))
		sb.WriteString("\n\n")
	}

	return lipgloss.NewStyle().
		Width(g.width).
		Border(lipgloss.NormalBorder()).
		BorderForeground(DimColor).
		Padding(1, 2).
		Render(sb.String())
}

func (g *GoalProgress) SetGoals(goals []GoalInfo) {
	g.goals = goals
}

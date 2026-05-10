package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var (
	PrimaryColor   = lipgloss.Color("#6C5CE7")
	SecondaryColor = lipgloss.Color("#A29BFE")
	SuccessColor   = lipgloss.Color("#00B894")
	ErrorColor     = lipgloss.Color("#FF7675")
	WarningColor   = lipgloss.Color("#FDCB6E")
	DimColor       = lipgloss.Color("#636E72")
	BgColor        = lipgloss.Color("#1E1E2E")
	TextColor      = lipgloss.Color("#DFE6E9")
	MutedColor     = lipgloss.Color("#B2BEC3")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(PrimaryColor).
			Padding(0, 1)

	StatusStyle = lipgloss.NewStyle().
			Foreground(DimColor).
			Italic(true)

	ErrorBlockStyle = lipgloss.NewStyle().
			Foreground(ErrorColor).
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ErrorColor)

	SuccessBlockStyle = lipgloss.NewStyle().
				Foreground(SuccessColor).
				Padding(1, 2).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(SuccessColor)

	AssistantBlockStyle = lipgloss.NewStyle().
				Padding(0, 1).
				BorderLeft(true).
				BorderStyle(lipgloss.ThickBorder()).
				BorderForeground(PrimaryColor)

	UserBlockStyle = lipgloss.NewStyle().
			Padding(0, 1).
			BorderLeft(true).
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(SecondaryColor)

	ToolBlockStyle = lipgloss.NewStyle().
			Padding(0, 1).
			BorderLeft(true).
			BorderForeground(WarningColor)

	ToolBlockStyleBold = ToolBlockStyle.Bold(true)

	InputPromptStyle = lipgloss.NewStyle().
				Foreground(PrimaryColor).
				Bold(true)

	HelpTextStyle = lipgloss.NewStyle().
			Foreground(DimColor)

	KeyStyle = lipgloss.NewStyle().
			Foreground(SuccessColor).
			Bold(true)

	HeaderStyle = lipgloss.NewStyle().
			Foreground(PrimaryColor).
			Bold(true).
			Padding(1, 2).
			Background(lipgloss.Color("#2D2D44")).
			Width(80).
			Align(lipgloss.Center)
)

func statusBarContent(model string, tokens int, cost float64, mode string) string {
	return statusBarContentWithSkills(model, tokens, cost, mode, 0)
}

func statusBarContentWithSkills(model string, tokens int, cost float64, mode string, skills int) string {
	status := lipgloss.NewStyle().Foreground(MutedColor)
	items := []string{
		statusBarItem("模型", model),
		statusBarItem("Token", formatTokens(tokens)),
		statusBarItem("费用", formatCost(cost)),
		statusBarItem("模式", mode),
	}
	items = append(items, statusBarItem("Skills", fmt.Sprintf("%d", skills)))
	return status.Render(lipgloss.JoinHorizontal(lipgloss.Left, items...))
}

func statusBarItem(label, value string) string {
	labelStyle := lipgloss.NewStyle().Foreground(DimColor).Italic(true)
	valueStyle := lipgloss.NewStyle().Foreground(TextColor)
	return lipgloss.JoinHorizontal(lipgloss.Left,
		labelStyle.Render(label+": "),
		valueStyle.Render(value),
		"  ",
	)
}

func formatTokens(n int) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fK", float64(n)/1e3)
	}
	return fmt.Sprintf("%d", n)
}

func formatCost(c float64) string {
	if c == 0 {
		return "$0.00"
	}
	if c < 0.01 {
		return fmt.Sprintf("$%.5f", c)
	}
	return fmt.Sprintf("$%.2f", c)
}

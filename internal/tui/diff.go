package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DiffView renders git-style diffs with color.
type DiffView struct {
	viewport viewport.Model
	content  string
	width    int
	height   int
	visible  bool
}

func NewDiffView() DiffView {
	vp := viewport.New(60, 20)
	vp.Style = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(DimColor)
	return DiffView{viewport: vp}
}

func (d *DiffView) SetSize(w, h int) {
	d.width = w
	d.height = h
	d.viewport.Width = w - 4
	d.viewport.Height = h - 2
}

func (d DiffView) Update(msg tea.Msg) (DiffView, tea.Cmd) {
	var cmd tea.Cmd
	d.viewport, cmd = d.viewport.Update(msg)
	return d, cmd
}

func (d DiffView) View() string {
	if d.content == "" {
		return lipgloss.NewStyle().
			Width(d.width).
			Height(d.height).
			Border(lipgloss.NormalBorder()).
			BorderForeground(DimColor).
			Render("无差异")
	}
	d.viewport.SetContent(d.content)
	return d.viewport.View()
}

// SetDiff parses a unified diff string and colors it.
func (d *DiffView) SetDiff(diffText string) {
	if diffText == "" {
		d.content = ""
		return
	}
	var sb strings.Builder
	lines := strings.Split(diffText, "\n")
	addStyle := lipgloss.NewStyle().Foreground(SuccessColor)
	delStyle := lipgloss.NewStyle().Foreground(ErrorColor)
	hdrStyle := lipgloss.NewStyle().Foreground(PrimaryColor).Bold(true)
	ctxStyle := lipgloss.NewStyle().Foreground(MutedColor)
	metaStyle := lipgloss.NewStyle().Foreground(WarningColor)

	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---"):
			sb.WriteString(hdrStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "@@"):
			sb.WriteString(metaStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "+"):
			sb.WriteString(addStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "-"):
			sb.WriteString(delStyle.Render(line) + "\n")
		default:
			sb.WriteString(ctxStyle.Render(line) + "\n")
		}
	}
	d.content = sb.String()
	d.viewport.GotoTop()
}

// CompareFiles generates a simple unified diff between two strings.
func CompareFiles(oldName, oldContent, newName, newContent string) string {
	oldLines := strings.Split(oldContent, "\n")
	newLines := strings.Split(newContent, "\n")

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("--- %s\n+++ %s\n", oldName, newName))

	// Simple line-by-line diff
	maxLen := len(oldLines)
	if len(newLines) > maxLen {
		maxLen = len(newLines)
	}

	diffStart := -1
	for i := 0; i < maxLen; i++ {
		oldLine := ""
		newLine := ""
		if i < len(oldLines) {
			oldLine = oldLines[i]
		}
		if i < len(newLines) {
			newLine = newLines[i]
		}

		if oldLine != newLine {
			if diffStart < 0 {
				diffStart = i
			}
		} else {
			if diffStart >= 0 {
				sb.WriteString(fmt.Sprintf("@@ -%d +%d @@\n", diffStart+1, diffStart+1))
				for j := diffStart; j < i; j++ {
					o := ""
					n := ""
					if j < len(oldLines) {
						o = oldLines[j]
					}
					if j < len(newLines) {
						n = newLines[j]
					}
					if o != "" && o == n {
						sb.WriteString("  " + o + "\n")
					} else {
						if o != "" {
							sb.WriteString("- " + o + "\n")
						}
						if n != "" {
							sb.WriteString("+ " + n + "\n")
						}
					}
				}
				diffStart = -1
			}
			// Context line
		}
	}

	if diffStart >= 0 {
		sb.WriteString(fmt.Sprintf("@@ -%d +%d @@\n", diffStart+1, diffStart+1))
		for j := diffStart; j < maxLen; j++ {
			o := ""
			n := ""
			if j < len(oldLines) {
				o = oldLines[j]
			}
			if j < len(newLines) {
				n = newLines[j]
			}
			if o != "" {
				sb.WriteString("- " + o + "\n")
			}
			if n != "" {
				sb.WriteString("+ " + n + "\n")
			}
		}
	}

	return sb.String()
}

package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// ============================================================================
// LogsPage — 日志页面
// ============================================================================

// LogEntry 日志条目
type LogEntry struct {
	Time    time.Time
	Level   string  // INFO / WARN / ERROR / TOOL
	Message string
}

// LogsPage 日志页面模型
type LogsPage struct {
	entries []LogEntry
	scroll  int
	width   int
	height  int
	focused bool
}

// NewLogsPage 创建日志页面
func NewLogsPage() LogsPage {
	return LogsPage{
		entries: make([]LogEntry, 0, 100),
	}
}

// Add 添加日志
func (l *LogsPage) Add(level, message string) {
	l.entries = append(l.entries, LogEntry{
		Time:    time.Now(),
		Level:   level,
		Message: message,
	})
	if len(l.entries) > 500 {
		l.entries = l.entries[len(l.entries)-500:]
	}
}

// View 渲染日志页面
func (l *LogsPage) View(width, height int) string {
	l.width = width
	l.height = height

	var sb strings.Builder

	// 标题
	title := HeaderStyle.Width(width).Render("📋 日志")
	sb.WriteString(title + "\n\n")

	// 日志条目
	visible := height - 4
	start := len(l.entries) - visible
	if start < 0 { start = 0 }
	if l.scroll > 0 {
		start -= l.scroll
		if start < 0 { start = 0 }
	}

	for i := start; i < len(l.entries) && i < start+visible; i++ {
		e := l.entries[i]
		timeStr := e.Time.Format("15:04:05")
		var levelStyle lipgloss.Style
		switch e.Level {
		case "ERROR":
			levelStyle = lipgloss.NewStyle().Foreground(ErrorColor).Bold(true)
		case "WARN":
			levelStyle = lipgloss.NewStyle().Foreground(WarningColor)
		case "TOOL":
			levelStyle = lipgloss.NewStyle().Foreground(SecondaryColor)
		default:
			levelStyle = lipgloss.NewStyle().Foreground(MutedColor)
		}

		prefix := fmt.Sprintf("%s [%s] ", timeStr, levelStyle.Render(e.Level))
		msg := e.Message
		if len(prefix)+len(msg) > width-2 {
			msg = msg[:width-2-len(prefix)] + "..."
		}
		sb.WriteString(prefix + msg + "\n")
	}

	// 底部提示
	hint := HelpTextStyle.Render("↑↓ 滚动  |  Ctrl+L 返回聊天  |  Ctrl+C 退出")
	sb.WriteString("\n" + hint)

	return sb.String()
}

package harness

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

// TaskTracker 内部任务追踪
// 参考: Claude Code 内部 TODO 系统
type TaskTracker struct {
	Tasks   []TrackedTask
	Enabled bool
}

// TrackedTask 追踪中的任务
type TrackedTask struct {
	ID     string
	Title  string
	Status string // pending / in_progress / completed / failed
}

// UpdateFromMessages 从最近的 assistant 消息中提取任务更新
func (tt *TaskTracker) UpdateFromMessages(msgs []types.Message) {
	if !tt.Enabled {
		return
	}
	// 扫描最近的消息，查找任务模式
	for i := len(msgs) - 1; i >= 0 && i >= len(msgs)-3; i-- {
		for _, part := range msgs[i].Parts {
			if text, ok := part.(types.TextContent); ok {
				tt.parseTaskLines(text.Text)
			}
		}
	}
}

func (tt *TaskTracker) parseTaskLines(text string) {
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 匹配 "- [x] 任务描述" (完成) 或 "- [ ] 任务描述" (待办)
		if strings.HasPrefix(line, "- [x]") || strings.HasPrefix(line, "- [X]") {
			title := strings.TrimSpace(line[5:])
			if title != "" {
				tt.upsert(title, "completed")
			}
		} else if strings.HasPrefix(line, "- [ ]") {
			title := strings.TrimSpace(line[5:])
			if title != "" {
				tt.upsert(title, "pending")
			}
		} else if strings.HasPrefix(line, "- [-]") {
			title := strings.TrimSpace(line[5:])
			if title != "" {
				tt.upsert(title, "in_progress")
			}
		}
	}
}

func (tt *TaskTracker) upsert(title, status string) {
	for i, t := range tt.Tasks {
		if t.Title == title {
			tt.Tasks[i].Status = status
			return
		}
	}
	tt.Tasks = append(tt.Tasks, TrackedTask{
		ID:     fmt.Sprintf("task-%d", len(tt.Tasks)+1),
		Title:  title,
		Status: status,
	})
}

// Summary 生成当前任务状态的文本摘要
func (tt *TaskTracker) Summary() string {
	if len(tt.Tasks) == 0 {
		return ""
	}
	var pending, inProgress, completed int
	for _, t := range tt.Tasks {
		switch t.Status {
		case "pending":
			pending++
		case "in_progress":
			inProgress++
		case "completed":
			completed++
		}
	}
	summary := fmt.Sprintf("任务追踪: %d 待办 / %d 进行中 / %d 已完成\n", pending, inProgress, completed)
	for _, t := range tt.Tasks {
		icon := "○"
		switch t.Status {
		case "completed":
			icon = "✓"
		case "in_progress":
			icon = "●"
		case "failed":
			icon = "✗"
		}
		summary += fmt.Sprintf("  %s %s\n", icon, t.Title)
	}
	return summary
}

package harness

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

// loadMemories 从 DB 和文件加载历史记忆。
// 优先级: DB 中的 SessionEventMemory > MEMORY.md 文件 > ALARIC.md 文件
func (h *Harness) loadMemories() {
	h.loadMemoriesFromDB()
	h.loadFileMemories()
}

// loadAGENTSMD walks from the working directory up, collecting AGENTS.md files.
// Files are accumulated root-first (most general → most specific).
func (h *Harness) loadAGENTSMD() {
	if h.state.WorkingDir == "" {
		return
	}
	var files []string
	dir := h.state.WorkingDir
	for {
		md := filepath.Join(dir, "AGENTS.md")
		if _, err := os.Stat(md); err == nil {
			files = append(files, md)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	// Inject root → leaf order
	for i := len(files) - 1; i >= 0; i-- {
		data, err := os.ReadFile(files[i])
		if err == nil && len(data) > 0 {
			h.state.SessionMemory = append(h.state.SessionMemory,
				fmt.Sprintf("[AGENTS.md:%s] %s", files[i], string(data)))
		}
	}
}

// loadFileMemories 读取 ALARIC.md（项目根目录）和 MEMORY.md（数据目录）作为记忆。
func (h *Harness) loadFileMemories() {
	if h.state.WorkingDir == "" {
		return
	}
	h.loadAGENTSMD()
	// 1. 读取项目根目录 ALARIC.md (类似 Claude Code CLAUDE.md)
	alaricMD := filepath.Join(h.state.WorkingDir, "ALARIC.md")
	if data, err := os.ReadFile(alaricMD); err == nil { // #nosec G304 -- alaricMD is fixed to ALARIC.md under the session working directory.
		h.state.SessionMemory = append(h.state.SessionMemory,
			"[ALARIC.md] "+string(data))
	}
	// 2. 读取 MEMORY.md (类似 Claude Code memory 文件)
	memoryDir := os.ExpandEnv("${HOME}/.alaric/projects")
	if memoryDir == "" || memoryDir == "/.alaric/projects" {
		memoryDir = filepath.Join(h.state.WorkingDir, ".alaric", "memory")
	}
	memoryMD := filepath.Join(memoryDir, "MEMORY.md")
	if data, err := os.ReadFile(memoryMD); err == nil { // #nosec G304 -- memoryMD is fixed to MEMORY.md under the configured memory directory.
		h.state.SessionMemory = append(h.state.SessionMemory,
			"[MEMORY.md] "+string(data))
	}
}

// loadMemoriesFromDB 从事件日志中加载历史会话记忆。
func (h *Harness) loadMemoriesFromDB() {
	if h.state.DB == nil || h.state.SessionID == "" {
		return
	}
	events, err := h.state.DB.ListSessionEvents(h.state.SessionID, types.SessionEventFilter{Limit: 100})
	if err != nil {
		return
	}
	for _, evt := range events {
		if evt.Type == types.SessionEventMemory {
			if data, ok := evt.Data.(map[string]any); ok {
				if mem, ok2 := data["memory"].(string); ok2 && mem != "" {
					h.state.SessionMemory = append(h.state.SessionMemory, mem)
				}
			}
		}
	}
}

// memoryKeywords for both Chinese and English extraction.
var memoryKeywords = []string{
	"总结", "建议", "完成", "修复", "发现", "关键", "结论", "重要", "记住", "注意", "关键点",
	"IMPORTANT", "REMEMBER", "KEY", "NOTE", "SUMMARY", "CONCLUSION",
	"PREFERENCE", "WORKFLOW", "PATTERN", "DECISION", "LESSON",
	"always", "never", "prefer", "avoid", "use instead",
	"best practice", "lesson learned", "key insight",
}

// extractSessionMemory extracts cross-session key learnings and persists them.
func (h *Harness) extractSessionMemory() {
	if len(h.state.Messages) < 2 {
		return
	}
	nl := string([]byte{10})
	count := 0
	for i := len(h.state.Messages) - 1; i >= 0 && i >= len(h.state.Messages)-5; i-- {
		if h.state.Messages[i].Role != types.RoleAssistant {
			continue
		}
		for _, part := range h.state.Messages[i].Parts {
			if text, ok := part.(types.TextContent); ok && len(text.Text) > 100 {
				for _, line := range strings.Split(text.Text, nl) {
					line = strings.TrimSpace(line)
					if len(line) < 10 || len(line) > 500 {
						continue
					}
					lower := strings.ToLower(line)
					for _, kw := range memoryKeywords {
						if strings.Contains(lower, strings.ToLower(kw)) {
							h.state.SessionMemory = append(h.state.SessionMemory, line)
							h.recordSessionEvent(types.SessionEventMemory, map[string]any{
								"memory": line,
							})
							// Append to MEMORY.md file
							h.appendToMemoryFile(line)
							count++
							break
						}
					}
				}
			}
		}
	}
}

// extractSkill 检测复杂任务完成，自动创建可复用 Skill。
func (h *Harness) extractSkill() {
	if h.state.TurnCount < 3 || h.state.WorkingDir == "" {
		return
	}
	// Count tool calls in the last turn
	toolCount := 0
	for i := len(h.state.Messages) - 1; i >= 0 && i >= len(h.state.Messages)-5; i-- {
		for _, p := range h.state.Messages[i].Parts {
			if _, ok := p.(types.ToolCall); ok {
				toolCount++
			}
		}
	}
	if toolCount < 3 {
		return // Not complex enough
	}

	// Generate skill name from first user message
	var taskDesc string
	for _, m := range h.state.Messages {
		if m.Role == types.RoleUser {
			for _, p := range m.Parts {
				if tc, ok := p.(types.TextContent); ok {
					taskDesc = tc.Text
					break
				}
			}
			break
		}
	}
	if taskDesc == "" {
		return
	}

	// Create skill file
	skillDir := filepath.Join(h.state.WorkingDir, ".alaric", "skills", "auto")
	if err := os.MkdirAll(skillDir, 0700); err != nil {
		slog.Warn("harness.auto_skill.mkdir_failed", "path", skillDir, "error", err)
		return
	}
	skillName := sanitizeSkillName(taskDesc)
	skillPath := filepath.Join(skillDir, skillName+".md")
	if _, err := os.Stat(skillPath); err == nil {
		return // Already exists
	}

	// Collect tool sequence
	var tools []string
	for _, m := range h.state.Messages {
		if m.Role == types.RoleAssistant {
			for _, p := range m.Parts {
				if tc, ok := p.(types.ToolCall); ok {
					tools = append(tools, tc.Name)
				}
			}
		}
	}

	content := fmt.Sprintf("# %s\n\n## Trigger\n%s\n\n## Tool Sequence\n", skillName, taskDesc)
	for i, t := range tools {
		content += fmt.Sprintf("%d. %s\n", i+1, t)
	}
	content += "\n## Auto-generated\nThis skill was auto-created by Alaric after a successful complex task.\n"
	if err := os.WriteFile(skillPath, []byte(content), 0600); err != nil {
		slog.Warn("harness.auto_skill.write_failed", "path", skillPath, "error", err)
	}
}

func sanitizeSkillName(desc string) string {
	name := strings.ToLower(desc)
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return '-'
	}, name)
	name = strings.Trim(name, "-")
	if len(name) > 40 {
		name = name[:40]
	}
	if name == "" {
		name = "auto-skill"
	}
	return name
}

// appendToMemoryFile 追加记忆到 MEMORY.md 文件。
func (h *Harness) appendToMemoryFile(line string) {
	memoryDir := os.ExpandEnv("${HOME}/.alaric/projects")
	if memoryDir == "" || memoryDir == "/.alaric/projects" {
		memoryDir = filepath.Join(h.state.WorkingDir, ".alaric", "memory")
	}
	if err := os.MkdirAll(memoryDir, 0700); err != nil {
		slog.Warn("harness.memory.mkdir_failed", "path", memoryDir, "error", err)
		return
	}
	memoryPath := filepath.Join(memoryDir, "MEMORY.md")
	f, err := os.OpenFile(memoryPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600) // #nosec G304 -- memoryPath is fixed to MEMORY.md under the configured memory directory.
	if err != nil {
		slog.Warn("harness.memory.open_failed", "path", memoryPath, "error", err)
		return
	}
	defer func() {
		if err := f.Close(); err != nil {
			slog.Warn("harness.memory.close_failed", "path", memoryPath, "error", err)
		}
	}()
	if _, err := fmt.Fprintf(f, "- %s\n", line); err != nil {
		slog.Warn("harness.memory.write_failed", "path", memoryPath, "error", err)
	}
}

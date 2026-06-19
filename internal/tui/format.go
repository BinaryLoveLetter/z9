package tui

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/harness"
)

func truncateStr(s string, maxLen int) string {
	if maxLen < 4 {
		maxLen = 4
	}
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// ============================================================================
// 演示响应生成
// ============================================================================

func generateDemoResponse(input string) string {
	lower := strings.ToLower(input)
	switch {
	case strings.Contains(lower, "hello") || strings.Contains(lower, "你好"):
		return "你好！我是 Alaric。\n\n我可以帮你：\n- 编写和修改代码\n- 搜索和浏览代码库\n- 执行 shell 命令\n- 进行代码审查\n\n当前项目集成了三个顶级 AI 编程工具的精华：\n- Claude Code 的框架层（工具调用+编排+权限）\n- Codex CLI 的引擎层（精确编辑+安全+Goal 驱动）\n- OpenCode 的适配层（多模型+LSP+持久化）\n\n有什么可以帮你的？"

	case strings.Contains(lower, "help") || strings.Contains(lower, "帮助"):
		return "可用命令：\n\n`/help` — 显示帮助信息\n`/exit` — 退出程序\n`/clear` — 清空对话历史\n\n可用工具：\n- `read` — 读取文件\n- `write` — 写入文件\n- `edit` — 精确编辑（Git风格）\n- `patch` — 精确编辑（Codex风格，内容锚定）\n- `bash` — 执行 shell 命令\n- `grep` — 正则搜索\n- `glob` — 文件匹配\n- `ls` — 列出目录"

	case strings.Contains(lower, "代码") || strings.Contains(lower, "code"):
		return "我可以帮你处理代码相关任务。\n\n请告诉我你需要什么：\n1. 读取某个文件\n2. 搜索特定代码模式\n3. 执行代码重构\n4. 进行代码审查\n5. 编写新功能\n\n直接描述你的需求即可。"

	default:
		return fmt.Sprintf("收到你的消息：「%s」\n\n我是 Alaric。当前处于 Demo 模式，消息由本地模板生成。\n\n配置 API Key 后即可连接真实的 LLM：\n  export OPENAI_API_KEY=<your-openai-api-key>\n  export ANTHROPIC_API_KEY=<your-anthropic-api-key>\n\n然后重新启动即可使用真实的 AI 能力。", input)
	}
}

func splitIntoChunks(s string, n int) []string {
	if n <= 1 {
		return []string{s}
	}
	chunkSize := len(s) / n
	if chunkSize == 0 {
		return []string{s}
	}
	var chunks []string
	pos := 0
	for i := 0; i < n-1 && pos < len(s); i++ {
		end := pos + chunkSize
		if end > len(s) {
			end = len(s)
		}
		chunks = append(chunks, s[pos:end])
		pos = end
	}
	if pos < len(s) {
		chunks = append(chunks, s[pos:])
	}
	return chunks
}

// ============================================================================
// 工具调用渲染（参考 opencode message.go renderToolMessage/renderToolResponse）
// ============================================================================

var toolActions = map[string]string{
	"read":  "读取文件",
	"write": "写入文件",
	"edit":  "准备编辑",
	"patch": "准备补丁",
	"bash":  "执行命令",
	"grep":  "搜索内容",
	"glob":  "查找文件",
	"ls":    "列出目录",
}

func formatToolCall(td harness.ToolCallData) string {
	action := toolActions[td.Name]
	if action == "" {
		action = "运行工具"
	}

	detail := ""
	switch td.Name {
	case "read", "view":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "write":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "edit", "patch":
		if v, ok := td.Input["file_path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "bash":
		if v, ok := td.Input["command"]; ok {
			s := fmt.Sprintf("%v", v)
			if len(s) > 60 {
				s = s[:57] + "..."
			}
			detail = fmt.Sprintf(": %s", s)
		}
	case "grep":
		if v, ok := td.Input["pattern"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "glob":
		if v, ok := td.Input["pattern"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	case "ls":
		if v, ok := td.Input["path"]; ok {
			detail = fmt.Sprintf(": %v", v)
		}
	}

	return fmt.Sprintf("🔧 %s%s...", action, detail)
}

func formatToolResult(tr harness.ToolResultData) string {
	if tr.IsError {
		return fmt.Sprintf("❌ 错误: %s", TruncateWithEllipsis(tr.Content, 120))
	}

	switch tr.Name {
	case "bash":
		content := TruncateWithEllipsis(tr.Content, 300)
		return fmt.Sprintf("✅ 命令输出:\n%s", content)

	case "read", "view":
		ext := "text"
		if tr.File != "" && strings.Contains(tr.File, ".") {
			ext = tr.File[strings.LastIndex(tr.File, ".")+1:]
		}
		content := TruncateWithEllipsis(tr.Content, 500)
		return fmt.Sprintf("✅ 文件内容:\n```%s\n%s\n```", ext, content)

	case "write":
		preview := TruncateWithEllipsis(tr.Content, 200)
		return fmt.Sprintf("✅ 已写入: %s\n%s", tr.File, preview)

	case "edit", "patch":
		preview := TruncateWithEllipsis(tr.Content, 300)
		return fmt.Sprintf("✅ 编辑完成: %s\n%s", tr.File, preview)

	case "grep":
		content := TruncateWithEllipsis(tr.Content, 400)
		return fmt.Sprintf("✅ 搜索结果:\n%s", content)

	case "glob":
		content := TruncateWithEllipsis(tr.Content, 200)
		return fmt.Sprintf("✅ 找到文件:\n%s", content)

	case "ls":
		content := TruncateWithEllipsis(tr.Content, 200)
		return fmt.Sprintf("✅ 目录列表:\n%s", content)

	default:
		content := TruncateWithEllipsis(tr.Content, 300)
		return fmt.Sprintf("✅ 完成\n%s", content)
	}
}

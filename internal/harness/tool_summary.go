package harness

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/executor"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func toolTarget(call types.ToolCall) string {
	input, _ := executor.ParseToolInput(call)
	switch call.Name {
	case "read", "write", "edit", "patch":
		if path, ok := input["file_path"]; ok {
			return fmt.Sprintf("file:%v", path)
		}
	case "bash":
		if cmd, ok := input["command"]; ok {
			cmdStr := fmt.Sprintf("%v", cmd)
			if strings.Contains(cmdStr, "go build") || strings.Contains(cmdStr, "cargo build") {
				return "cmd:build"
			}
			if strings.Contains(cmdStr, "go test") || strings.Contains(cmdStr, "cargo test") {
				return "cmd:test"
			}
			if strings.Contains(cmdStr, "go vet") || strings.Contains(cmdStr, "cargo clippy") {
				return "cmd:lint"
			}
			return "cmd:other"
		}
	case "grep", "glob", "ls":
		return "cmd:search"
	}
	return "other:" + call.ID
}

func groupToolCallsByDependency(calls []types.ToolCall, toolMap map[string]tools.Tool) [][]types.ToolCall {
	if len(calls) <= 1 {
		return [][]types.ToolCall{calls}
	}

	groupIdx := make([]int, len(calls))
	targetToGroup := make(map[string]int)
	nextGroup := 0

	for i, call := range calls {
		target := toolTarget(call)
		if g, ok := targetToGroup[target]; ok {
			groupIdx[i] = g
		} else {
			needsNewGroup := false
			if call.Name == "write" || call.Name == "edit" || call.Name == "patch" || call.Name == "bash" {
				for _, previous := range calls[:i] {
					if toolTarget(previous) == target {
						needsNewGroup = true
						break
					}
				}
			}

			if strings.HasPrefix(target, "cmd:test") {
				for t, g := range targetToGroup {
					if strings.HasPrefix(t, "cmd:build") {
						groupIdx[i] = g + 1
						targetToGroup[target] = g + 1
						if g+1 > nextGroup {
							nextGroup = g + 1
						}
						goto placed
					}
				}
			}

			if needsNewGroup {
				nextGroup++
			}
			groupIdx[i] = nextGroup
			targetToGroup[target] = nextGroup
		}
	placed:
	}

	maxGroup := nextGroup
	for _, g := range groupIdx {
		if g > maxGroup {
			maxGroup = g
		}
	}
	groups := make([][]types.ToolCall, maxGroup+1)
	for i, call := range calls {
		g := groupIdx[i]
		groups[g] = append(groups[g], call)
	}

	var result [][]types.ToolCall
	for _, g := range groups {
		if len(g) > 0 {
			result = append(result, g)
		}
	}
	return result
}

func truncateToolResult(content string) string {
	const maxLen = 2000
	if len(content) <= maxLen {
		return content
	}
	lines := strings.Split(content, "\n")
	var keyLines []string
	totalChars := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		isKey := strings.Contains(lower, "error") ||
			strings.Contains(lower, "fail") ||
			strings.Contains(lower, "warn") ||
			strings.Contains(lower, "panic") ||
			strings.Contains(lower, "--- pass") ||
			strings.Contains(lower, "--- fail") ||
			strings.Contains(lower, "ok ") ||
			strings.Contains(lower, "? ") ||
			strings.Contains(trimmed, ".go:") ||
			strings.Contains(trimmed, ".ts:")
		if isKey || totalChars < maxLen/2 {
			s := trimmed
			if len(s) > 200 {
				s = s[:200] + "..."
			}
			keyLines = append(keyLines, s)
			totalChars += len(s)
		}
		if totalChars > maxLen {
			break
		}
	}
	if len(keyLines) == 0 {
		return content[:maxLen] + fmt.Sprintf("\n... [截断 %d 字符]", len(content)-maxLen)
	}
	return strings.Join(keyLines, "\n") + fmt.Sprintf("\n... [从 %d 字符中提取关键行，省略 %d 字符]", len(content), len(content)-totalChars)
}

func summarizeToolCall(tc types.ToolCall) string {
	path := extractJSONField(string(tc.Input), "file_path")
	cmd := extractJSONField(string(tc.Input), "command")
	pattern := extractJSONField(string(tc.Input), "pattern")

	switch tc.Name {
	case "read":
		if path != "" {
			return fmt.Sprintf("read %s", path)
		}
	case "write":
		if path != "" {
			return fmt.Sprintf("write %s", path)
		}
	case "edit":
		if path != "" {
			return fmt.Sprintf("edit %s", path)
		}
	case "bash":
		if cmd != "" {
			if len(cmd) > 80 {
				cmd = cmd[:80] + "..."
			}
			return fmt.Sprintf("bash %s", cmd)
		}
	case "grep":
		if pattern != "" {
			return fmt.Sprintf("grep %s", pattern)
		}
	case "glob":
		if pattern != "" {
			return fmt.Sprintf("glob %s", pattern)
		}
	}
	if inputMap, err := parseSimpleJSON(string(tc.Input)); err == nil {
		for k, v := range inputMap {
			if k != "working_dir" && k != "session_id" {
				val := fmt.Sprintf("%v", v)
				if len(val) > 60 {
					val = val[:60] + "..."
				}
				return fmt.Sprintf("%s(%s=%s)", tc.Name, k, val)
			}
		}
	}
	return tc.Name
}

func extractJSONField(jsonStr, field string) string {
	if jsonStr == "" {
		return ""
	}
	m, err := parseSimpleJSON(jsonStr)
	if err != nil {
		return ""
	}
	if v, ok := m[field]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

func parseSimpleJSON(s string) (map[string]any, error) {
	result := make(map[string]any)
	s = strings.TrimSpace(s)
	if s == "" || s == "{}" {
		return result, nil
	}
	if err := json.Unmarshal([]byte(s), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func summarizeToolResult(tr types.ToolResult) string {
	content := tr.Content
	if tr.IsError && tr.Error != "" {
		content = tr.Error
	}
	if content == "" {
		return ""
	}

	lines := strings.Split(content, "\n")
	var keyLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		if strings.Contains(lower, "error") ||
			strings.Contains(lower, "fail") ||
			strings.Contains(lower, "warn") ||
			strings.Contains(lower, "panic") ||
			strings.Contains(lower, "undefined") ||
			strings.Contains(lower, "cannot") ||
			strings.Contains(lower, "not found") {
			keyLines = append(keyLines, trimmed)
		}
		if strings.Contains(lower, "--- pass") || strings.Contains(lower, "--- fail") ||
			strings.Contains(lower, "ok ") && strings.Contains(lower, ".go") {
			keyLines = append(keyLines, trimmed)
		}
		if strings.Contains(trimmed, ".go:") || strings.Contains(trimmed, ".ts:") ||
			strings.Contains(trimmed, ".tsx:") || strings.Contains(trimmed, ".js:") {
			keyLines = append(keyLines, trimmed)
		}
	}

	if len(keyLines) == 0 {
		for _, line := range lines {
			if t := strings.TrimSpace(line); t != "" {
				if len(t) > 200 {
					t = t[:200] + "..."
				}
				keyLines = append(keyLines, t)
				if len(keyLines) >= 3 {
					break
				}
			}
		}
	}

	result := strings.Join(keyLines, "\n  ")
	status := "✓"
	if tr.IsError {
		status = "✗"
	}
	if len(result) > 600 {
		result = result[:600] + "..."
	}
	if result == "" {
		return fmt.Sprintf("[工具结果 %s]", status)
	}
	return fmt.Sprintf("[工具结果 %s]\n  %s", status, result)
}

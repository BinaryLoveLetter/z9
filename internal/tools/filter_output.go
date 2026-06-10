package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 结果过滤工具
// ============================================================================

// FilterOutputTool 结果过滤工具
type FilterOutputTool struct {
	BaseTool
	workingDir string
}

func NewFilterOutputTool(workingDir string) *FilterOutputTool {
	return &FilterOutputTool{
		BaseTool: NewBaseTool("filter_output", GetToolDescription("filter_output"), true, true, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "要过滤的内容", Required: true},
			{Name: "filter_type", Type: schema.TypeString, Description: "过滤类型：error, warning, info, success", Required: true},
			{Name: "keyword", Type: schema.TypeString, Description: "关键词过滤"},
		}),
		workingDir: workingDir,
	}
}

func (t *FilterOutputTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	filterType := getString(input, "filter_type")
	keyword := getString(input, "keyword")

	if content == "" || filterType == "" {
		return types.ToolResult{Error: "content and filter_type are required", IsError: true}, nil
	}

	// 过滤内容
	result := filterContent(content, filterType, keyword)

	return types.ToolResult{
		Content: result,
	}, nil
}

// filterContent 过滤内容
func filterContent(content string, filterType string, keyword string) string {
	lines := strings.Split(content, "\n")
	var filtered []string

	for _, line := range lines {
		// 按类型过滤
		switch filterType {
		case "error":
			if strings.Contains(strings.ToLower(line), "error") || strings.Contains(strings.ToLower(line), "fail") {
				filtered = append(filtered, line)
			}
		case "warning":
			if strings.Contains(strings.ToLower(line), "warning") || strings.Contains(strings.ToLower(line), "warn") {
				filtered = append(filtered, line)
			}
		case "info":
			if strings.Contains(strings.ToLower(line), "info") {
				filtered = append(filtered, line)
			}
		case "success":
			if strings.Contains(strings.ToLower(line), "success") || strings.Contains(strings.ToLower(line), "ok") || strings.Contains(strings.ToLower(line), "pass") {
				filtered = append(filtered, line)
			}
		default:
			filtered = append(filtered, line)
		}

		// 按关键词过滤
		if keyword != "" && strings.Contains(strings.ToLower(line), strings.ToLower(keyword)) {
			if !containsLine(filtered, line) {
				filtered = append(filtered, line)
			}
		}
	}

	if len(filtered) == 0 {
		return "No matching lines found"
	}

	return strings.Join(filtered, "\n")
}

// containsLine 检查是否已包含该行
func containsLine(lines []string, line string) bool {
	for _, l := range lines {
		if l == line {
			return true
		}
	}
	return false
}

// FilterJSONTool JSON 过滤工具
type FilterJSONTool struct {
	BaseTool
	workingDir string
}

func NewFilterJSONTool(workingDir string) *FilterJSONTool {
	return &FilterJSONTool{
		BaseTool: NewBaseTool("filter_json", GetToolDescription("filter_json"), true, true, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "JSON 内容", Required: true},
			{Name: "path", Type: schema.TypeString, Description: "JSON 路径", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *FilterJSONTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	path := getString(input, "path")

	if content == "" || path == "" {
		return types.ToolResult{Error: "content and path are required", IsError: true}, nil
	}

	// 解析 JSON
	var data any
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return types.ToolResult{Error: fmt.Sprintf("invalid JSON: %v", err), IsError: true}, nil
	}

	// 过滤 JSON
	result := filterJSON(data, path)

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// filterJSON 过滤 JSON
func filterJSON(data any, path string) any {
	parts := strings.Split(path, ".")
	return filterJSONPath(data, parts)
}

func filterJSONPath(data any, parts []string) any {
	if len(parts) == 0 {
		return data
	}

	switch v := data.(type) {
	case map[string]any:
		val, ok := v[parts[0]]
		if !ok {
			return nil
		}
		return filterJSONPath(val, parts[1:])
	case []any:
		var results []any
		for _, item := range v {
			if filtered := filterJSONPath(item, parts); filtered != nil {
				results = append(results, filtered)
			}
		}
		return results
	default:
		return nil
	}
}

// FilterLinesTool 行过滤工具
type FilterLinesTool struct {
	BaseTool
	workingDir string
}

func NewFilterLinesTool(workingDir string) *FilterLinesTool {
	return &FilterLinesTool{
		BaseTool: NewBaseTool("filter_lines", GetToolDescription("filter_lines"), true, true, []schema.Field{
			{Name: "content", Type: schema.TypeString, Description: "要过滤的内容", Required: true},
			{Name: "pattern", Type: schema.TypeString, Description: "匹配模式", Required: true},
			{Name: "invert", Type: schema.TypeBoolean, Description: "反向过滤"},
		}),
		workingDir: workingDir,
	}
}

func (t *FilterLinesTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	content := getString(input, "content")
	pattern := getString(input, "pattern")
	invert := getBool(input, "invert")

	if content == "" || pattern == "" {
		return types.ToolResult{Error: "content and pattern are required", IsError: true}, nil
	}

	// 过滤行
	result := filterLines(content, pattern, invert)

	return types.ToolResult{
		Content: result,
	}, nil
}

// filterLines 过滤行
func filterLines(content string, pattern string, invert bool) string {
	lines := strings.Split(content, "\n")
	var filtered []string

	for _, line := range lines {
		matches := strings.Contains(strings.ToLower(line), strings.ToLower(pattern))
		if invert {
			matches = !matches
		}
		if matches {
			filtered = append(filtered, line)
		}
	}

	if len(filtered) == 0 {
		return "No matching lines found"
	}

	return strings.Join(filtered, "\n")
}

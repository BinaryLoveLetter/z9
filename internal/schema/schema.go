package schema

import (
	"fmt"
	"strconv"
	"strings"
)

// ============================================================================
// Schema 验证系统 — Go 实现的 ZOD 风格运行时参数校验
// 参考: Claude Code ZOD Schema + OpenCode ToolInfo.Parameters
// ============================================================================

// FieldType 字段类型
type FieldType string

const (
	TypeString  FieldType = "string"
	TypeNumber  FieldType = "number"
	TypeBoolean FieldType = "boolean"
	TypeArray   FieldType = "array"
	TypeObject  FieldType = "object"
)

// Field 字段定义（JSON Schema 风格）
type Field struct {
	Name        string    `json:"name"`
	Type        FieldType `json:"type"`
	Required    bool      `json:"required,omitempty"`
	Description string    `json:"description,omitempty"`
	Default     any       `json:"default,omitempty"`
	Enum        []string  `json:"enum,omitempty"`
	Minimum     *float64  `json:"minimum,omitempty"`
	Maximum     *float64  `json:"maximum,omitempty"`
}

// Validate 验证输入参数是否匹配 schema
// 返回 nil 表示通过，返回 error 包含所有错误的描述
func Validate(fields []Field, input map[string]any) error {
	var errs []string

	for _, field := range fields {
		val, exists := input[field.Name]

		// 必填检查
		if !exists {
			if field.Required && field.Default == nil {
				errs = append(errs, fmt.Sprintf("%s: required field missing", field.Name))
				continue
			}
			if field.Default != nil {
				val = field.Default
			} else {
				continue
			}
		}

		// 类型检查
		if err := validateType(field.Name, val, field); err != nil {
			errs = append(errs, err.Error())
			continue
		}

		// 枚举检查
		if len(field.Enum) > 0 {
			strVal := fmt.Sprintf("%v", val)
			found := false
			for _, e := range field.Enum {
				if e == strVal {
					found = true
					break
				}
			}
			if !found {
				errs = append(errs, fmt.Sprintf("%s: value '%v' not in enum %v", field.Name, val, field.Enum))
			}
		}

		// 范围检查
		if field.Type == TypeNumber {
			if num, ok := toFloat64(val); ok {
				if field.Minimum != nil && num < *field.Minimum {
					errs = append(errs, fmt.Sprintf("%s: value %.2f below minimum %.2f", field.Name, num, *field.Minimum))
				}
				if field.Maximum != nil && num > *field.Maximum {
					errs = append(errs, fmt.Sprintf("%s: value %.2f above maximum %.2f", field.Name, num, *field.Maximum))
				}
			}
		}

		// 字符串长度检查
		if field.Type == TypeString {
			if s, ok := val.(string); ok {
				if field.Minimum != nil && float64(len(s)) < *field.Minimum {
					errs = append(errs, fmt.Sprintf("%s: string length %d below minimum %.0f", field.Name, len(s), *field.Minimum))
				}
				if field.Maximum != nil && float64(len(s)) > *field.Maximum {
					errs = append(errs, fmt.Sprintf("%s: string length %d above maximum %.0f", field.Name, len(s), *field.Maximum))
				}
			}
		}
	}

	if len(errs) > 0 {
		return &ValidationError{Errors: errs}
	}
	return nil
}

// validateType 验证值的类型
func validateType(name string, val any, field Field) error {
	switch field.Type {
	case TypeString:
		if _, ok := val.(string); !ok {
			return fmt.Errorf("%s: expected string, got %T", name, val)
		}
	case TypeNumber:
		switch val.(type) {
		case float64, float32, int, int32, int64:
			return nil
		case string:
			// 语义化数字：允许 "30s" → 30 这样的字符串
			if _, err := parseSemanticNumber(val.(string)); err != nil {
				return fmt.Errorf("%s: expected number, got string '%v'", name, val)
			}
			return nil
		default:
			return fmt.Errorf("%s: expected number, got %T", name, val)
		}
	case TypeBoolean:
		switch v := val.(type) {
		case bool:
			return nil
		case string:
			// 语义化布尔："true"/"false" 字符串
			lower := strings.ToLower(v)
			if lower == "true" || lower == "false" {
				return nil
			}
		}
		return fmt.Errorf("%s: expected boolean, got %T", name, val)
	case TypeArray:
		if _, ok := val.([]any); !ok {
			return fmt.Errorf("%s: expected array, got %T", name, val)
		}
	case TypeObject:
		if _, ok := val.(map[string]any); !ok {
			return fmt.Errorf("%s: expected object, got %T", name, val)
		}
	}
	return nil
}

// parseSemanticNumber 解析语义化数字: "30s" → 30, "1m" → 60
func parseSemanticNumber(s string) (float64, error) {
	s = strings.TrimSpace(s)
	// 尝试直接解析
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, nil
	}
	// 尝试解析带单位的数字
	units := map[string]float64{
		"s":  1,
		"m":  60,
		"h":  3600,
		"ms": 0.001,
	}
	// 按长度降序检查，防止 "ms" 被 "s" 误匹配
	unitOrder := []string{"ms", "h", "m", "s"}
	for _, unit := range unitOrder {
		multiplier := units[unit]
		if strings.HasSuffix(s, unit) {
			numStr := strings.TrimSuffix(s, unit)
			num, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0, err
			}
			return num * multiplier, nil
		}
	}
	return 0, fmt.Errorf("cannot parse as number or semantic number: %s", s)
}

// toFloat64 安全转换为 float64
func toFloat64(val any) (float64, bool) {
	switch v := val.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		f, err := parseSemanticNumber(v)
		return f, err == nil
	}
	return 0, false
}

// ============================================================================
// ValidationError — 聚合多个验证错误
// 参考: ZodError 的 issues 数组
// ============================================================================

// ValidationError 验证错误
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return strings.Join(e.Errors, "; ")
}

// ============================================================================
// 内置 Schema — 常用工具的预定义参数 schema
// ============================================================================

// BashToolSchema Bash 工具的 schema
var BashToolSchema = []Field{
	{Name: "command", Type: TypeString, Required: true, Description: "待执行的 shell 命令"},
	{Name: "description", Type: TypeString, Required: true, Description: "命令用途的简要描述"},
	{Name: "timeout", Type: TypeNumber, Description: "超时时间（毫秒），最大 600000"},
}

// ReadToolSchema 文件读取工具的 schema
var ReadToolSchema = []Field{
	{Name: "file_path", Type: TypeString, Required: true, Description: "文件路径"},
	{Name: "offset", Type: TypeNumber, Description: "读取起始行（1-based）"},
	{Name: "limit", Type: TypeNumber, Description: "读取行数限制"},
}

// WriteToolSchema 文件写入工具的 schema
var WriteToolSchema = []Field{
	{Name: "file_path", Type: TypeString, Required: true, Description: "文件路径"},
	{Name: "content", Type: TypeString, Required: true, Description: "写入内容"},
}

// EditToolSchema 文件编辑工具的 schema（Git 风格 search/replace）
var EditToolSchema = []Field{
	{Name: "file_path", Type: TypeString, Required: true, Description: "文件路径"},
	{Name: "old_string", Type: TypeString, Required: true, Description: "要替换的原始文本"},
	{Name: "new_string", Type: TypeString, Required: true, Description: "替换后的新文本"},
	{Name: "replace_all", Type: TypeBoolean, Description: "是否替换所有匹配项"},
}

// PatchToolSchema 精确 patch 工具的 schema（Codex 风格 apply-patch）
var PatchToolSchema = []Field{
	{Name: "file_path", Type: TypeString, Required: true, Description: "文件路径"},
	{Name: "change_context", Type: TypeString, Required: true, Description: "内容锚定上下文（用于定位修改位置）"},
	{Name: "old_lines", Type: TypeArray, Required: true, Description: "要替换的原始行"},
	{Name: "new_lines", Type: TypeArray, Required: true, Description: "替换后的新行"},
}

// GrepToolSchema 内容搜索工具的 schema
var GrepToolSchema = []Field{
	{Name: "pattern", Type: TypeString, Required: true, Description: "搜索模式（正则表达式）"},
	{Name: "path", Type: TypeString, Description: "搜索目录（默认当前目录）"},
	{Name: "glob", Type: TypeString, Description: "文件过滤（如 *.go）"},
}

// GlobToolSchema 文件搜索工具的 schema
var GlobToolSchema = []Field{
	{Name: "pattern", Type: TypeString, Required: true, Description: "Glob 模式（如 src/**/*.go）"},
	{Name: "path", Type: TypeString, Description: "搜索根目录（默认当前目录）"},
}

// WebSearchSchema 网络搜索工具的 schema
var WebSearchSchema = []Field{
	{Name: "query", Type: TypeString, Required: true, Description: "搜索查询"},
}

// WebFetchSchema 网页抓取工具的 schema
var WebFetchSchema = []Field{
	{Name: "url", Type: TypeString, Required: true, Description: "网页 URL"},
}

// AstToolSchema AST 结构搜索工具的 schema
// BrowserToolSchema 浏览器自动化工具的 schema
var BrowserToolSchema = []Field{
	{Name: "action", Type: TypeString, Required: true, Description: "操作类型: navigate/screenshot/screenshot_analyze/click/type/scroll/read_page/find/key/hover/back/forward"},
	{Name: "url", Type: TypeString, Description: "URL (navigate), 或 back/forward"},
	{Name: "x", Type: TypeNumber, Description: "X 坐标 (click/hover)"},
	{Name: "y", Type: TypeNumber, Description: "Y 坐标 (click/hover)"},
	{Name: "text", Type: TypeString, Description: "文本内容 (type)"},
	{Name: "prompt", Type: TypeString, Description: "Vision analysis prompt (screenshot_analyze)"},
	{Name: "detail", Type: TypeString, Description: "Vision detail: low/high/auto (screenshot_analyze)"},
	{Name: "query", Type: TypeString, Description: "自然语言查询 (find)"},
	{Name: "keys", Type: TypeString, Description: "按键序列 (key)"},
	{Name: "direction", Type: TypeString, Description: "滚动方向: up/down/left/right"},
	{Name: "amount", Type: TypeNumber, Description: "滚动像素 (scroll)"},
	{Name: "selector", Type: TypeString, Description: "CSS 选择器 (type)"},
}

// DesktopToolSchema 桌面工具的 schema。
var DesktopToolSchema = []Field{
	{Name: "action", Type: TypeString, Required: true, Description: "操作类型: list_windows/active_window/screenshot/screenshot_analyze/focus_window/click/type_text/hotkey/scroll/wait"},
	{Name: "target", Type: TypeString, Description: "截图目标: active/screen/fullscreen/window"},
	{Name: "handle", Type: TypeString, Description: "窗口句柄；target=window 或 focus_window/click/type_text/hotkey/scroll 输入动作必填"},
	{Name: "x", Type: TypeNumber, Description: "点击 X 坐标"},
	{Name: "y", Type: TypeNumber, Description: "点击 Y 坐标"},
	{Name: "text", Type: TypeString, Description: "需要输入的文本"},
	{Name: "keys", Type: TypeString, Description: "快捷键组合"},
	{Name: "delta", Type: TypeNumber, Description: "滚动增量"},
	{Name: "duration_ms", Type: TypeNumber, Description: "等待时长（毫秒）"},
	{Name: "observe_after", Type: TypeBoolean, Description: "动作执行后是否自动截图观察"},
	{Name: "analyze_after", Type: TypeBoolean, Description: "动作执行后是否自动截图并进行视觉分析"},
	{Name: "observe_target", Type: TypeString, Description: "动作后观察目标: active/window/screen/fullscreen"},
	{Name: "observe_handle", Type: TypeString, Description: "动作后观察窗口句柄"},
	{Name: "observe_prompt", Type: TypeString, Description: "动作后视觉分析提示词"},
	{Name: "observe_detail", Type: TypeString, Description: "动作后 Vision detail: low/high/auto"},
	{Name: "prompt", Type: TypeString, Description: "截图分析提示词"},
	{Name: "detail", Type: TypeString, Description: "Vision detail: low/high/auto"},
}

var AstToolSchema = []Field{
	{Name: "kind", Type: TypeString, Required: true, Description: "搜索类型: func(函数定义), type(类型定义), call(函数调用), impl(接口实现), ref(引用查找), symbols(导出符号)"},
	{Name: "name", Type: TypeString, Description: "符号名称或部分匹配"},
	{Name: "path", Type: TypeString, Description: "搜索目录(默认从项目根目录开始)"},
}

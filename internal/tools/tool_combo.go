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
// 工具组合使用
// ============================================================================

// ToolComboTool 工具组合工具
type ToolComboTool struct {
	BaseTool
	workingDir string
}

func NewToolComboTool(workingDir string) *ToolComboTool {
	return &ToolComboTool{
		BaseTool: NewBaseTool("tool_combo", GetToolDescription("tool_combo"), false, false, []schema.Field{
			{Name: "task", Type: schema.TypeString, Description: "任务描述", Required: true},
			{Name: "files", Type: schema.TypeArray, Description: "文件列表（可选）"},
			{Name: "auto_execute", Type: schema.TypeBoolean, Description: "自动执行"},
		}),
		workingDir: workingDir,
	}
}

func (t *ToolComboTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	task := getString(input, "task")
	if task == "" {
		return types.ToolResult{Error: "task is required", IsError: true}, nil
	}

	files, _ := input["files"].([]any)
	autoExecute := getBool(input, "auto_execute")

	// 获取工具组合
	combo := getToolCombo(task, files)

	// 构建结果
	result := map[string]any{
		"task":         redactedRuntimeValueSummary(task),
		"combo":        combo,
		"auto_execute": autoExecute,
		"total_steps":  len(combo.Steps),
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// ToolCombo 工具组合
type ToolCombo struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Steps       []ComboStep `json:"steps"`
}

// ComboStep 组合步骤
type ComboStep struct {
	Tool        string         `json:"tool"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Params      map[string]any `json:"params,omitempty"`
	Required    bool           `json:"required"`
}

// getToolCombo 获取工具组合
func getToolCombo(task string, files []any) ToolCombo {
	task = strings.ToLower(task)

	// 代码审查组合
	if containsAny(task, "审查", "review", "检查", "check") {
		return ToolCombo{
			Name:        "代码审查",
			Description: "完整的代码审查流程",
			Steps: []ComboStep{
				{
					Tool:        "lint",
					Name:        "Lint 检查",
					Description: "运行代码 lint 检查",
					Required:    true,
				},
				{
					Tool:        "secret_scan",
					Name:        "密钥扫描",
					Description: "扫描硬编码密钥",
					Required:    true,
				},
				{
					Tool:        "sql_injection",
					Name:        "SQL 注入检测",
					Description: "检测 SQL 注入漏洞",
					Required:    true,
				},
				{
					Tool:        "xss_detection",
					Name:        "XSS 检测",
					Description: "检测 XSS 漏洞",
					Required:    true,
				},
				{
					Tool:        "test_coverage",
					Name:        "测试覆盖",
					Description: "分析测试覆盖率",
					Required:    false,
				},
				{
					Tool:        "security_report",
					Name:        "安全报告",
					Description: "生成安全扫描报告",
					Required:    true,
				},
			},
		}
	}

	// 测试生成组合
	if containsAny(task, "测试", "test", "单测", "unit") {
		return ToolCombo{
			Name:        "测试生成",
			Description: "完整的测试生成流程",
			Steps: []ComboStep{
				{
					Tool:        "ast",
					Name:        "代码分析",
					Description: "分析代码结构",
					Required:    true,
				},
				{
					Tool:        "test_smart_generate",
					Name:        "智能测试生成",
					Description: "生成测试用例",
					Required:    true,
				},
				{
					Tool:        "test_run",
					Name:        "运行测试",
					Description: "运行生成的测试",
					Required:    true,
				},
				{
					Tool:        "test_coverage",
					Name:        "测试覆盖",
					Description: "分析测试覆盖率",
					Required:    true,
				},
				{
					Tool:        "test_report",
					Name:        "测试报告",
					Description: "生成测试报告",
					Required:    false,
				},
			},
		}
	}

	// 提交代码组合
	if containsAny(task, "提交", "commit", "git") {
		return ToolCombo{
			Name:        "提交代码",
			Description: "完整的代码提交流程",
			Steps: []ComboStep{
				{
					Tool:        "git_status",
					Name:        "Git 状态",
					Description: "查看 Git 状态",
					Required:    true,
				},
				{
					Tool:        "git_analyze_change",
					Name:        "分析变更",
					Description: "分析代码变更",
					Required:    true,
				},
				{
					Tool:        "lint",
					Name:        "Lint 检查",
					Description: "运行代码 lint 检查",
					Required:    true,
				},
				{
					Tool:        "git_auto_commit",
					Name:        "自动提交",
					Description: "自动提交代码",
					Required:    true,
				},
				{
					Tool:        "git_smart_push",
					Name:        "智能推送",
					Description: "推送到远程仓库",
					Required:    false,
				},
			},
		}
	}

	// 代码生成组合
	if containsAny(task, "生成", "generate", "创建", "create") {
		return ToolCombo{
			Name:        "代码生成",
			Description: "完整的代码生成流程",
			Steps: []ComboStep{
				{
					Tool:        "code_generate",
					Name:        "代码生成",
					Description: "生成代码",
					Required:    true,
				},
				{
					Tool:        "format_code_v2",
					Name:        "代码格式化",
					Description: "格式化生成的代码",
					Required:    true,
				},
				{
					Tool:        "lint",
					Name:        "Lint 检查",
					Description: "运行代码 lint 检查",
					Required:    true,
				},
				{
					Tool:        "test_smart_generate",
					Name:        "测试生成",
					Description: "生成测试用例",
					Required:    false,
				},
			},
		}
	}

	// 重构代码组合
	if containsAny(task, "重构", "refactor", "优化", "optimize") {
		return ToolCombo{
			Name:        "重构代码",
			Description: "完整的代码重构流程",
			Steps: []ComboStep{
				{
					Tool:        "ast",
					Name:        "代码分析",
					Description: "分析代码结构",
					Required:    true,
				},
				{
					Tool:        "refactor",
					Name:        "重构建议",
					Description: "获取重构建议",
					Required:    true,
				},
				{
					Tool:        "test_coverage",
					Name:        "测试覆盖",
					Description: "分析测试覆盖率",
					Required:    true,
				},
				{
					Tool:        "lint",
					Name:        "Lint 检查",
					Description: "运行代码 lint 检查",
					Required:    true,
				},
				{
					Tool:        "test_run",
					Name:        "运行测试",
					Description: "运行测试确保重构正确",
					Required:    true,
				},
			},
		}
	}

	// 安全扫描组合
	if containsAny(task, "安全", "security", "漏洞", "vulnerability") {
		return ToolCombo{
			Name:        "安全扫描",
			Description: "完整的安全扫描流程",
			Steps: []ComboStep{
				{
					Tool:        "secret_scan",
					Name:        "密钥扫描",
					Description: "扫描硬编码密钥",
					Required:    true,
				},
				{
					Tool:        "sql_injection",
					Name:        "SQL 注入检测",
					Description: "检测 SQL 注入漏洞",
					Required:    true,
				},
				{
					Tool:        "xss_detection",
					Name:        "XSS 检测",
					Description: "检测 XSS 漏洞",
					Required:    true,
				},
				{
					Tool:        "path_traversal",
					Name:        "路径遍历检测",
					Description: "检测路径遍历漏洞",
					Required:    true,
				},
				{
					Tool:        "command_injection",
					Name:        "命令注入检测",
					Description: "检测命令注入漏洞",
					Required:    true,
				},
				{
					Tool:        "dependency_vuln",
					Name:        "依赖漏洞",
					Description: "检测依赖漏洞",
					Required:    true,
				},
				{
					Tool:        "security_report",
					Name:        "安全报告",
					Description: "生成安全报告",
					Required:    true,
				},
			},
		}
	}

	// 依赖管理组合
	if containsAny(task, "依赖", "dependency", "包", "package") {
		return ToolCombo{
			Name:        "依赖管理",
			Description: "完整的依赖管理流程",
			Steps: []ComboStep{
				{
					Tool:        "dependency_analyze",
					Name:        "依赖分析",
					Description: "分析项目依赖",
					Required:    true,
				},
				{
					Tool:        "dependency_vuln",
					Name:        "依赖漏洞",
					Description: "检测依赖漏洞",
					Required:    true,
				},
				{
					Tool:        "security_report",
					Name:        "安全报告",
					Description: "生成安全报告",
					Required:    false,
				},
			},
		}
	}

	// 文档生成组合
	if containsAny(task, "文档", "doc", "说明", "readme") {
		return ToolCombo{
			Name:        "文档生成",
			Description: "完整的文档生成流程",
			Steps: []ComboStep{
				{
					Tool:        "ast",
					Name:        "代码分析",
					Description: "分析代码结构",
					Required:    true,
				},
				{
					Tool:        "explain",
					Name:        "解释代码",
					Description: "解释代码功能",
					Required:    true,
				},
				{
					Tool:        "summarize",
					Name:        "生成摘要",
					Description: "生成代码摘要",
					Required:    true,
				},
				{
					Tool:        "export_to_markdown",
					Name:        "导出 Markdown",
					Description: "导出为 Markdown 文档",
					Required:    true,
				},
			},
		}
	}

	// 默认组合
	return ToolCombo{
		Name:        "通用任务",
		Description: "通用任务处理流程",
		Steps: []ComboStep{
			{
				Tool:        "tool_recommend",
				Name:        "工具推荐",
				Description: "获取工具推荐",
				Required:    true,
			},
		},
	}
}

// FormatCombo 格式化工具组合
func FormatCombo(combo ToolCombo) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("工具组合: %s\n", combo.Name))
	sb.WriteString(fmt.Sprintf("描述: %s\n", combo.Description))
	sb.WriteString(fmt.Sprintf("步骤数: %d\n\n", len(combo.Steps)))

	for i, step := range combo.Steps {
		sb.WriteString(fmt.Sprintf("%d. %s (%s)\n", i+1, step.Name, step.Tool))
		sb.WriteString(fmt.Sprintf("   %s\n", step.Description))
		if step.Required {
			sb.WriteString("   [必需]\n")
		} else {
			sb.WriteString("   [可选]\n")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// ComboToJSON 将工具组合转换为 JSON
func ComboToJSON(combo ToolCombo) string {
	data, _ := json.MarshalIndent(combo, "", "  ")
	return string(data)
}

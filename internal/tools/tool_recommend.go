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
// 智能工具推荐
// ============================================================================

// ToolRecommendTool 工具推荐工具
type ToolRecommendTool struct {
	BaseTool
	workingDir string
}

func NewToolRecommendTool(workingDir string) *ToolRecommendTool {
	return &ToolRecommendTool{
		BaseTool: NewBaseTool("tool_recommend", GetToolDescription("tool_recommend"), true, true, []schema.Field{
			{Name: "task", Type: schema.TypeString, Description: "任务描述", Required: true},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选）"},
		}),
		workingDir: workingDir,
	}
}

func (t *ToolRecommendTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	task := getString(input, "task")
	if task == "" {
		return types.ToolResult{Error: "task is required", IsError: true}, nil
	}

	language := getString(input, "language")

	// 推荐工具
	recommendations := recommendTools(task, language)

	result := map[string]any{
		"task":            redactedRuntimeValueSummary(task),
		"language":        language,
		"recommendations": recommendations,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// ToolRecommendation 工具推荐
type ToolRecommendation struct {
	Tool        string `json:"tool"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Reason      string `json:"reason"`
	Priority    int    `json:"priority"`
}

// recommendTools 推荐工具
func recommendTools(task string, language string) []ToolRecommendation {
	var recommendations []ToolRecommendation

	task = strings.ToLower(task)

	// 代码审查相关
	if containsAny(task, "审查", "review", "检查", "check") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "lint",
			Name:        "Lint 检查",
			Description: "运行代码 lint 检查",
			Reason:      "代码审查需要检查代码质量",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "secret_scan",
			Name:        "密钥扫描",
			Description: "扫描硬编码密钥",
			Reason:      "代码审查需要检查安全问题",
			Priority:    2,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "security_report",
			Name:        "安全报告",
			Description: "生成安全扫描报告",
			Reason:      "代码审查需要生成报告",
			Priority:    3,
		})
	}

	// 测试相关
	if containsAny(task, "测试", "test", "单测", "unit") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "test_smart_generate",
			Name:        "智能测试生成",
			Description: "自动生成测试用例",
			Reason:      "测试需要生成测试用例",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "test_run",
			Name:        "运行测试",
			Description: "运行测试用例",
			Reason:      "测试需要执行测试",
			Priority:    2,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "test_coverage",
			Name:        "测试覆盖",
			Description: "分析测试覆盖率",
			Reason:      "测试需要检查覆盖率",
			Priority:    3,
		})
	}

	// 安全相关
	if containsAny(task, "安全", "security", "漏洞", "vulnerability") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "secret_scan",
			Name:        "密钥扫描",
			Description: "扫描硬编码密钥",
			Reason:      "安全检查需要扫描密钥",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "sql_injection",
			Name:        "SQL 注入检测",
			Description: "检测 SQL 注入漏洞",
			Reason:      "安全检查需要检测 SQL 注入",
			Priority:    2,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "xss_detection",
			Name:        "XSS 检测",
			Description: "检测 XSS 漏洞",
			Reason:      "安全检查需要检测 XSS",
			Priority:    3,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "dependency_vuln",
			Name:        "依赖漏洞",
			Description: "检测依赖漏洞",
			Reason:      "安全检查需要检测依赖漏洞",
			Priority:    4,
		})
	}

	// Git 相关
	if containsAny(task, "git", "提交", "commit", "推送", "push") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "git_status",
			Name:        "Git 状态",
			Description: "查看 Git 状态",
			Reason:      "Git 操作需要查看状态",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "git_analyze_change",
			Name:        "分析变更",
			Description: "分析代码变更",
			Reason:      "Git 操作需要分析变更",
			Priority:    2,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "git_auto_commit",
			Name:        "自动提交",
			Description: "自动提交代码",
			Reason:      "Git 操作需要提交代码",
			Priority:    3,
		})
	}

	// 代码生成相关
	if containsAny(task, "生成", "generate", "创建", "create", "写", "write") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "code_generate",
			Name:        "代码生成",
			Description: "生成代码",
			Reason:      "代码生成需要使用生成工具",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "code_complete",
			Name:        "代码补全",
			Description: "智能代码补全",
			Reason:      "代码生成可以使用补全功能",
			Priority:    2,
		})
	}

	// 重构相关
	if containsAny(task, "重构", "refactor", "优化", "optimize") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "refactor",
			Name:        "重构建议",
			Description: "获取重构建议",
			Reason:      "重构需要分析代码结构",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "ast",
			Name:        "代码分析",
			Description: "分析代码结构",
			Reason:      "重构需要理解代码结构",
			Priority:    2,
		})
	}

	// 文档相关
	if containsAny(task, "文档", "doc", "说明", "readme") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "summarize",
			Name:        "生成摘要",
			Description: "生成代码摘要",
			Reason:      "文档需要生成摘要",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "explain",
			Name:        "解释代码",
			Description: "解释代码功能",
			Reason:      "文档需要解释代码",
			Priority:    2,
		})
	}

	// 依赖相关
	if containsAny(task, "依赖", "dependency", "包", "package") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "dependency_analyze",
			Name:        "依赖分析",
			Description: "分析项目依赖",
			Reason:      "依赖管理需要分析依赖",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "dependency_vuln",
			Name:        "依赖漏洞",
			Description: "检测依赖漏洞",
			Reason:      "依赖管理需要检查漏洞",
			Priority:    2,
		})
	}

	// 错误处理相关
	if containsAny(task, "错误", "error", "异常", "exception") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "error_handler",
			Name:        "错误处理",
			Description: "处理错误信息",
			Reason:      "错误处理需要使用错误工具",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "error_search",
			Name:        "错误搜索",
			Description: "搜索错误代码",
			Reason:      "错误处理需要搜索错误",
			Priority:    2,
		})
	}

	// 工作流相关
	if containsAny(task, "工作流", "workflow", "自动化", "automate") {
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "workflow_list",
			Name:        "工作流列表",
			Description: "列出可用工作流",
			Reason:      "工作流需要查看可用工作流",
			Priority:    1,
		})
		recommendations = append(recommendations, ToolRecommendation{
			Tool:        "workflow_run",
			Name:        "运行工作流",
			Description: "运行工作流模板",
			Reason:      "工作流需要执行工作流",
			Priority:    2,
		})
	}

	return recommendations
}

// containsAny 检查是否包含任意关键词
func containsAny(s string, keywords ...string) bool {
	for _, keyword := range keywords {
		if strings.Contains(s, keyword) {
			return true
		}
	}
	return false
}

// FormatRecommendations 格式化推荐结果
func FormatRecommendations(recommendations []ToolRecommendation) string {
	if len(recommendations) == 0 {
		return "未找到推荐的工具"
	}

	var sb strings.Builder
	sb.WriteString("推荐工具:\n\n")

	for i, rec := range recommendations {
		sb.WriteString(fmt.Sprintf("%d. %s (%s)\n", i+1, rec.Name, rec.Tool))
		sb.WriteString(fmt.Sprintf("   描述: %s\n", rec.Description))
		sb.WriteString(fmt.Sprintf("   原因: %s\n", rec.Reason))
		sb.WriteString("\n")
	}

	return sb.String()
}

// RecommendationsToJSON 将推荐结果转换为 JSON
func RecommendationsToJSON(recommendations []ToolRecommendation) string {
	data, _ := json.MarshalIndent(recommendations, "", "  ")
	return string(data)
}

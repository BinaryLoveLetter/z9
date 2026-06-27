package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 安全报告工具
// ============================================================================

// SecurityReportTool 安全报告生成工具
type SecurityReportTool struct {
	BaseTool
	workingDir string
}

func NewSecurityReportTool(workingDir string) *SecurityReportTool {
	return &SecurityReportTool{
		BaseTool: NewBaseTool("security_report", GetToolDescription("security_report"), true, true, []schema.Field{
			{Name: "scan_results", Type: schema.TypeObject, Description: "扫描结果（可选）"},
			{Name: "format", Type: schema.TypeString, Description: "报告格式：text, json, html"},
		}),
		workingDir: workingDir,
	}
}

func (t *SecurityReportTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	format := getString(input, "format")
	if format == "" {
		format = "text"
	}

	// 构建报告请求
	request := map[string]any{
		"format": format,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("安全报告生成请求: %s", string(requestJSON)),
	}, nil
}

// SecurityFixTool 安全修复建议工具
type SecurityFixTool struct {
	BaseTool
	workingDir string
}

func NewSecurityFixTool(workingDir string) *SecurityFixTool {
	return &SecurityFixTool{
		BaseTool: NewBaseTool("security_fix", GetToolDescription("security_fix"), true, true, []schema.Field{
			{Name: "vulnerability", Type: schema.TypeObject, Description: "漏洞信息", Required: true},
			{Name: "language", Type: schema.TypeString, Description: "编程语言"},
		}),
		workingDir: workingDir,
	}
}

func (t *SecurityFixTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	vulnerability, ok := input["vulnerability"].(map[string]any)
	if !ok {
		return types.ToolResult{Error: "vulnerability is required", IsError: true}, nil
	}

	language := getString(input, "language")

	// 构建修复请求
	request := map[string]any{
		"vulnerability": redactedRuntimeValueSummary(vulnerability),
		"language":      language,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("安全修复建议请求: %s", string(requestJSON)),
	}, nil
}

// SecurityReport 安全报告
type SecurityReport struct {
	ID              string          `json:"id"`
	Timestamp       time.Time       `json:"timestamp"`
	Summary         SecuritySummary `json:"summary"`
	Vulns           []SecurityVuln  `json:"vulnerabilities"`
	Fixes           []SecurityFix   `json:"fixes"`
	Recommendations []string        `json:"recommendations"`
}

// SecuritySummary 安全摘要
type SecuritySummary struct {
	TotalVulns    int `json:"total_vulns"`
	CriticalVulns int `json:"critical_vulns"`
	HighVulns     int `json:"high_vulns"`
	MediumVulns   int `json:"medium_vulns"`
	LowVulns      int `json:"low_vulns"`
	FixedVulns    int `json:"fixed_vulns"`
}

// SecurityVuln 安全漏洞
type SecurityVuln struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Severity    string   `json:"severity"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	File        string   `json:"file"`
	Line        int      `json:"line"`
	Code        string   `json:"code"`
	References  []string `json:"references"`
}

// SecurityFix 安全修复
type SecurityFix struct {
	VulnID      string `json:"vuln_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Code        string `json:"code"`
	Before      string `json:"before"`
	After       string `json:"after"`
}

// SecurityReportGenerator 安全报告生成器
type SecurityReportGenerator struct {
	workingDir string
}

// NewSecurityReportGenerator 创建安全报告生成器
func NewSecurityReportGenerator(workingDir string) *SecurityReportGenerator {
	return &SecurityReportGenerator{
		workingDir: workingDir,
	}
}

// GenerateReport 生成安全报告
func (g *SecurityReportGenerator) GenerateReport(vulns []SecurityVuln) *SecurityReport {
	report := &SecurityReport{
		ID:              fmt.Sprintf("security-%d", time.Now().UnixMilli()),
		Timestamp:       time.Now(),
		Vulns:           vulns,
		Fixes:           make([]SecurityFix, 0),
		Recommendations: make([]string, 0),
	}

	// 统计漏洞
	for _, vuln := range vulns {
		report.Summary.TotalVulns++
		switch vuln.Severity {
		case "critical":
			report.Summary.CriticalVulns++
		case "high":
			report.Summary.HighVulns++
		case "medium":
			report.Summary.MediumVulns++
		case "low":
			report.Summary.LowVulns++
		}
	}

	// 生成修复建议
	report.Fixes = g.generateFixes(vulns)

	// 生成推荐建议
	report.Recommendations = g.generateRecommendations(vulns)

	return report
}

// generateFixes 生成修复建议
func (g *SecurityReportGenerator) generateFixes(vulns []SecurityVuln) []SecurityFix {
	var fixes []SecurityFix

	for _, vuln := range vulns {
		fix := SecurityFix{
			VulnID: vuln.ID,
			Title:  fmt.Sprintf("修复 %s", vuln.Title),
		}

		switch vuln.Type {
		case "secret":
			fix.Description = "将硬编码的密钥替换为环境变量或密钥管理服务"
			fix.Before = vuln.Code
			fix.After = `os.Getenv("SECRET_KEY")`
		case "sql_injection":
			fix.Description = "使用参数化查询替代字符串拼接"
			fix.Before = vuln.Code
			fix.After = `db.Query("SELECT * FROM users WHERE id = ?", userID)`
		case "xss":
			fix.Description = "对输出进行转义或使用安全的 API"
			fix.Before = vuln.Code
			fix.After = `element.textContent = userInput`
		case "path_traversal":
			fix.Description = "验证和清理文件路径"
			fix.Before = vuln.Code
			fix.After = `filepath.Clean(userPath)`
		case "command_injection":
			fix.Description = "使用参数化的命令执行"
			fix.Before = vuln.Code
			fix.After = `exec.Command("ls", "-la")`
		}

		fixes = append(fixes, fix)
	}

	return fixes
}

// generateRecommendations 生成推荐建议
func (g *SecurityReportGenerator) generateRecommendations(vulns []SecurityVuln) []string {
	var recommendations []string

	hasSecrets := false
	hasInjection := false
	hasXSS := false

	for _, vuln := range vulns {
		switch vuln.Type {
		case "secret":
			hasSecrets = true
		case "sql_injection", "command_injection":
			hasInjection = true
		case "xss":
			hasXSS = true
		}
	}

	if hasSecrets {
		recommendations = append(recommendations, "使用密钥管理服务（如 HashiCorp Vault、AWS Secrets Manager）管理敏感信息")
		recommendations = append(recommendations, "定期轮换 API 密钥和令牌")
		recommendations = append(recommendations, "使用环境变量或配置文件存储敏感信息")
	}

	if hasInjection {
		recommendations = append(recommendations, "始终使用参数化查询")
		recommendations = append(recommendations, "验证和清理所有用户输入")
		recommendations = append(recommendations, "使用 ORM 框架")
	}

	if hasXSS {
		recommendations = append(recommendations, "对所有输出进行转义")
		recommendations = append(recommendations, "使用安全的 API（如 textContent）")
		recommendations = append(recommendations, "实施内容安全策略（CSP）")
	}

	recommendations = append(recommendations, "定期进行安全审计")
	recommendations = append(recommendations, "保持依赖库更新")
	recommendations = append(recommendations, "实施最小权限原则")

	return recommendations
}

// FormatReport 格式化报告
func (g *SecurityReportGenerator) FormatReport(report *SecurityReport, format string) string {
	switch format {
	case "json":
		return g.formatJSON(report)
	case "html":
		return g.formatHTML(report)
	default:
		return g.formatText(report)
	}
}

// formatText 格式化文本报告
func (g *SecurityReportGenerator) formatText(report *SecurityReport) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("安全扫描报告 #%s\n", report.ID))
	sb.WriteString(fmt.Sprintf("时间: %s\n\n", report.Timestamp.Format("2006-01-02 15:04:05")))

	sb.WriteString("摘要:\n")
	sb.WriteString(fmt.Sprintf("  漏洞总数: %d\n", report.Summary.TotalVulns))
	sb.WriteString(fmt.Sprintf("  严重: %d\n", report.Summary.CriticalVulns))
	sb.WriteString(fmt.Sprintf("  高危: %d\n", report.Summary.HighVulns))
	sb.WriteString(fmt.Sprintf("  中危: %d\n", report.Summary.MediumVulns))
	sb.WriteString(fmt.Sprintf("  低危: %d\n", report.Summary.LowVulns))
	sb.WriteString(fmt.Sprintf("  已修复: %d\n\n", report.Summary.FixedVulns))

	if len(report.Vulns) > 0 {
		sb.WriteString("漏洞详情:\n")
		for i, vuln := range report.Vulns {
			sb.WriteString(fmt.Sprintf("\n%d. [%s] %s\n", i+1, vuln.Severity, vuln.Title))
			sb.WriteString(fmt.Sprintf("   类型: %s\n", vuln.Type))
			sb.WriteString(fmt.Sprintf("   文件: %s:%d\n", vuln.File, vuln.Line))
			sb.WriteString(fmt.Sprintf("   描述: %s\n", vuln.Description))
			sb.WriteString(fmt.Sprintf("   代码: %s\n", vuln.Code))
		}
	}

	if len(report.Fixes) > 0 {
		sb.WriteString("\n修复建议:\n")
		for i, fix := range report.Fixes {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, fix.Title))
			sb.WriteString(fmt.Sprintf("   %s\n", fix.Description))
			sb.WriteString(fmt.Sprintf("   修复前: %s\n", fix.Before))
			sb.WriteString(fmt.Sprintf("   修复后: %s\n", fix.After))
		}
	}

	if len(report.Recommendations) > 0 {
		sb.WriteString("\n安全建议:\n")
		for i, rec := range report.Recommendations {
			sb.WriteString(fmt.Sprintf("  %d. %s\n", i+1, rec))
		}
	}

	return sb.String()
}

// formatJSON 格式化 JSON 报告
func (g *SecurityReportGenerator) formatJSON(report *SecurityReport) string {
	data, _ := json.MarshalIndent(report, "", "  ")
	return string(data)
}

// formatHTML 格式化 HTML 报告
func (g *SecurityReportGenerator) formatHTML(report *SecurityReport) string {
	var sb strings.Builder

	sb.WriteString("<!DOCTYPE html>\n<html>\n<head>\n")
	sb.WriteString("<title>安全扫描报告</title>\n")
	sb.WriteString("<style>\n")
	sb.WriteString("body { font-family: Arial, sans-serif; margin: 20px; }\n")
	sb.WriteString("h1 { color: #333; }\n")
	sb.WriteString("h2 { color: #666; }\n")
	sb.WriteString(".critical { color: #d32f2f; }\n")
	sb.WriteString(".high { color: #f57c00; }\n")
	sb.WriteString(".medium { color: #fbc02d; }\n")
	sb.WriteString(".low { color: #388e3c; }\n")
	sb.WriteString("table { border-collapse: collapse; width: 100%; }\n")
	sb.WriteString("th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }\n")
	sb.WriteString("th { background-color: #f2f2f2; }\n")
	sb.WriteString("</style>\n</head>\n<body>\n")

	sb.WriteString(fmt.Sprintf("<h1>安全扫描报告 #%s</h1>\n", report.ID))
	sb.WriteString(fmt.Sprintf("<p>时间: %s</p>\n", report.Timestamp.Format("2006-01-02 15:04:05")))

	sb.WriteString("<h2>摘要</h2>\n")
	sb.WriteString("<table>\n")
	sb.WriteString(fmt.Sprintf("<tr><td>漏洞总数</td><td>%d</td></tr>\n", report.Summary.TotalVulns))
	sb.WriteString(fmt.Sprintf("<tr><td>严重</td><td class=\"critical\">%d</td></tr>\n", report.Summary.CriticalVulns))
	sb.WriteString(fmt.Sprintf("<tr><td>高危</td><td class=\"high\">%d</td></tr>\n", report.Summary.HighVulns))
	sb.WriteString(fmt.Sprintf("<tr><td>中危</td><td class=\"medium\">%d</td></tr>\n", report.Summary.MediumVulns))
	sb.WriteString(fmt.Sprintf("<tr><td>低危</td><td class=\"low\">%d</td></tr>\n", report.Summary.LowVulns))
	sb.WriteString("</table>\n")

	if len(report.Vulns) > 0 {
		sb.WriteString("<h2>漏洞详情</h2>\n")
		sb.WriteString("<table>\n")
		sb.WriteString("<tr><th>严重程度</th><th>类型</th><th>标题</th><th>文件</th><th>描述</th></tr>\n")
		for _, vuln := range report.Vulns {
			sb.WriteString(fmt.Sprintf("<tr><td class=\"%s\">%s</td><td>%s</td><td>%s</td><td>%s:%d</td><td>%s</td></tr>\n",
				html.EscapeString(vuln.Severity), html.EscapeString(vuln.Severity), html.EscapeString(vuln.Type), html.EscapeString(vuln.Title), html.EscapeString(vuln.File), vuln.Line, html.EscapeString(vuln.Description)))
		}
		sb.WriteString("</table>\n")
	}

	if len(report.Recommendations) > 0 {
		sb.WriteString("<h2>安全建议</h2>\n")
		sb.WriteString("<ul>\n")
		for _, rec := range report.Recommendations {
			sb.WriteString(fmt.Sprintf("<li>%s</li>\n", html.EscapeString(rec)))
		}
		sb.WriteString("</ul>\n")
	}

	sb.WriteString("</body>\n</html>")

	return sb.String()
}

// ReportToJSON 将报告转换为 JSON
func ReportToJSON(report *SecurityReport) string {
	data, _ := json.MarshalIndent(report, "", "  ")
	return string(data)
}

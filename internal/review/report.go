package review

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ============================================================================
// 审查报告
// ============================================================================

// ReviewReport 审查报告
type ReviewReport struct {
	ID        string        `json:"id"`
	Timestamp time.Time     `json:"timestamp"`
	Files     []FileReview  `json:"files"`
	Summary   ReviewSummary `json:"summary"`
	Rules     []string      `json:"rules"`
}

// FileReview 文件审查结果
type FileReview struct {
	Path     string         `json:"path"`
	Issues   []ReviewIssue  `json:"issues"`
	LintResult []LintResult `json:"lint_result,omitempty"`
}

// ReviewIssue 审查问题
type ReviewIssue struct {
	ID          string `json:"id"`
	Rule        string `json:"rule"`
	Category    string `json:"category"` // style, security, performance, test
	Severity    string `json:"severity"` // error, warning, info
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	Message     string `json:"message"`
	Suggestion  string `json:"suggestion"`
	CodeSnippet string `json:"code_snippet,omitempty"`
}

// ReviewSummary 审查摘要
type ReviewSummary struct {
	TotalFiles  int `json:"total_files"`
	TotalIssues int `json:"total_issues"`
	Errors      int `json:"errors"`
	Warnings    int `json:"warnings"`
	Infos       int `json:"infos"`
}

// LintResult lint 结果
type LintResult struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Rule     string `json:"rule"`
}

// ReviewReportGenerator 审查报告生成器
type ReviewReportGenerator struct {
	templateManager *ReviewTemplateManager
}

// NewReviewReportGenerator 创建审查报告生成器
func NewReviewReportGenerator(templateManager *ReviewTemplateManager) *ReviewReportGenerator {
	return &ReviewReportGenerator{
		templateManager: templateManager,
	}
}

// GenerateReport 生成审查报告
func (g *ReviewReportGenerator) GenerateReport(files []string, templateName string) (*ReviewReport, error) {
	template, err := g.templateManager.GetTemplate(templateName)
	if err != nil {
		return nil, err
	}

	report := &ReviewReport{
		ID:        fmt.Sprintf("review-%d", time.Now().UnixMilli()),
		Timestamp: time.Now(),
		Rules:     make([]string, 0),
	}

	// 收集规则
	for _, rule := range template.Rules {
		if rule.Enabled {
			report.Rules = append(report.Rules, rule.ID)
		}
	}

	// 审查每个文件
	for _, file := range files {
		fileReview := g.reviewFile(file, template)
		report.Files = append(report.Files, fileReview)
	}

	// 生成摘要
	report.Summary = g.generateSummary(report.Files)

	return report, nil
}

// reviewFile 审查单个文件
func (g *ReviewReportGenerator) reviewFile(filePath string, template *ReviewTemplate) FileReview {
	fileReview := FileReview{
		Path:   filePath,
		Issues: make([]ReviewIssue, 0),
	}

	// 这里应该实际读取文件并检查
	// 简化版本：返回空结果
	return fileReview
}

// generateSummary 生成摘要
func (g *ReviewReportGenerator) generateSummary(files []FileReview) ReviewSummary {
	summary := ReviewSummary{
		TotalFiles: len(files),
	}

	for _, file := range files {
		summary.TotalIssues += len(file.Issues)
		for _, issue := range file.Issues {
			switch issue.Severity {
			case "error":
				summary.Errors++
			case "warning":
				summary.Warnings++
			case "info":
				summary.Infos++
			}
		}
	}

	return summary
}

// FormatReport 格式化报告
func (g *ReviewReportGenerator) FormatReport(report *ReviewReport) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("审查报告 #%s\n", report.ID))
	sb.WriteString(fmt.Sprintf("时间: %s\n\n", report.Timestamp.Format("2006-01-02 15:04:05")))

	sb.WriteString("摘要:\n")
	sb.WriteString(fmt.Sprintf("  文件数: %d\n", report.Summary.TotalFiles))
	sb.WriteString(fmt.Sprintf("  问题数: %d\n", report.Summary.TotalIssues))
	sb.WriteString(fmt.Sprintf("  错误: %d\n", report.Summary.Errors))
	sb.WriteString(fmt.Sprintf("  警告: %d\n", report.Summary.Warnings))
	sb.WriteString(fmt.Sprintf("  信息: %d\n\n", report.Summary.Infos))

	sb.WriteString("详细结果:\n")
	for _, file := range report.Files {
		sb.WriteString(fmt.Sprintf("\n%s:\n", file.Path))
		if len(file.Issues) == 0 {
			sb.WriteString("  无问题\n")
		}
		for _, issue := range file.Issues {
			sb.WriteString(fmt.Sprintf("  %d:%d: %s: %s", issue.Line, issue.Column, issue.Severity, issue.Message))
			if issue.Suggestion != "" {
				sb.WriteString(fmt.Sprintf("\n    建议: %s", issue.Suggestion))
			}
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// ReportToJSON 将报告转换为 JSON
func (g *ReviewReportGenerator) ReportToJSON(report *ReviewReport) string {
	data, _ := json.MarshalIndent(report, "", "  ")
	return string(data)
}

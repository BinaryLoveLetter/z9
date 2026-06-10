package review

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNewReviewReportGenerator(t *testing.T) {
	tm := NewReviewTemplateManager(t.TempDir())
	g := NewReviewReportGenerator(tm)
	if g == nil {
		t.Fatal("NewReviewReportGenerator 不应返回 nil")
	}
}

func TestGenerateReport_ValidTemplate(t *testing.T) {
	tm := NewReviewTemplateManager(t.TempDir())
	g := NewReviewReportGenerator(tm)

	report, err := g.GenerateReport([]string{"main.go", "util.go"}, "security")
	if err != nil {
		t.Fatalf("GenerateReport 出错: %v", err)
	}
	if report.ID == "" {
		t.Error("报告 ID 不应为空")
	}
	if len(report.Files) != 2 {
		t.Errorf("文件数 = %d, want 2", len(report.Files))
	}
	if report.Summary.TotalFiles != 2 {
		t.Errorf("TotalFiles = %d, want 2", report.Summary.TotalFiles)
	}
}

func TestGenerateReport_InvalidTemplate(t *testing.T) {
	tm := NewReviewTemplateManager(t.TempDir())
	g := NewReviewReportGenerator(tm)

	_, err := g.GenerateReport([]string{"main.go"}, "nonexistent")
	if err == nil {
		t.Error("不存在的模板应返回错误")
	}
}

func TestGenerateSummary(t *testing.T) {
	tm := NewReviewTemplateManager(t.TempDir())
	g := NewReviewReportGenerator(tm)

	files := []FileReview{
		{
			Path: "a.go",
			Issues: []ReviewIssue{
				{Severity: "error", Message: "err1"},
				{Severity: "warning", Message: "warn1"},
			},
		},
		{
			Path: "b.go",
			Issues: []ReviewIssue{
				{Severity: "info", Message: "info1"},
			},
		},
	}

	summary := g.generateSummary(files)
	if summary.TotalFiles != 2 {
		t.Errorf("TotalFiles = %d, want 2", summary.TotalFiles)
	}
	if summary.TotalIssues != 3 {
		t.Errorf("TotalIssues = %d, want 3", summary.TotalIssues)
	}
	if summary.Errors != 1 {
		t.Errorf("Errors = %d, want 1", summary.Errors)
	}
	if summary.Warnings != 1 {
		t.Errorf("Warnings = %d, want 1", summary.Warnings)
	}
	if summary.Infos != 1 {
		t.Errorf("Infos = %d, want 1", summary.Infos)
	}
}

func TestFormatReport_WithIssues(t *testing.T) {
	tm := NewReviewTemplateManager(t.TempDir())
	g := NewReviewReportGenerator(tm)

	report := &ReviewReport{
		ID:        "review-1",
		Timestamp: time.Now(),
		Files: []FileReview{
			{
				Path: "main.go",
				Issues: []ReviewIssue{
					{Line: 10, Column: 5, Severity: "error", Message: "SQL 注入风险", Suggestion: "使用参数化查询"},
				},
			},
		},
		Summary: ReviewSummary{TotalFiles: 1, TotalIssues: 1, Errors: 1},
	}

	output := g.FormatReport(report)
	if !strings.Contains(output, "SQL 注入风险") {
		t.Error("FormatReport 应包含问题消息")
	}
	if !strings.Contains(output, "建议:") {
		t.Error("FormatReport 应包含建议")
	}
}

func TestFormatReport_NoIssues(t *testing.T) {
	tm := NewReviewTemplateManager(t.TempDir())
	g := NewReviewReportGenerator(tm)

	report := &ReviewReport{
		ID:        "review-2",
		Timestamp: time.Now(),
		Files: []FileReview{
			{Path: "clean.go", Issues: []ReviewIssue{}},
		},
		Summary: ReviewSummary{TotalFiles: 1},
	}

	output := g.FormatReport(report)
	if !strings.Contains(output, "无问题") {
		t.Error("无问题时应显示 '无问题'")
	}
}

func TestReportToJSON(t *testing.T) {
	tm := NewReviewTemplateManager(t.TempDir())
	g := NewReviewReportGenerator(tm)

	report := &ReviewReport{
		ID:        "review-3",
		Timestamp: time.Now(),
		Summary:   ReviewSummary{TotalFiles: 1},
	}

	output := g.ReportToJSON(report)
	if !json.Valid([]byte(output)) {
		t.Errorf("输出不是合法 JSON: %q", output)
	}
}

package tools

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// SecurityReportGenerator.GenerateReport
// ---------------------------------------------------------------------------

func TestGenerateReport_Empty(t *testing.T) {
	g := NewSecurityReportGenerator("/tmp")
	report := g.GenerateReport(nil)
	if report == nil {
		t.Fatal("expected non-nil report")
	}
	if report.Summary.TotalVulns != 0 {
		t.Fatalf("expected 0 vulns, got %d", report.Summary.TotalVulns)
	}
}

func TestGenerateReport_WithVulns(t *testing.T) {
	g := NewSecurityReportGenerator("/tmp")
	vulns := []SecurityVuln{
		{ID: "V1", Type: "secret", Severity: "critical", Title: "Hardcoded Secret", File: "main.go", Line: 10, Code: "sk-xxx"},
		{ID: "V2", Type: "sql_injection", Severity: "high", Title: "SQL Injection", File: "db.go", Line: 20, Code: "SELECT *"},
		{ID: "V3", Type: "xss", Severity: "medium", Title: "XSS", File: "web.go", Line: 30, Code: "innerHTML"},
		{ID: "V4", Type: "path_traversal", Severity: "low", Title: "Path Traversal", File: "fs.go", Line: 40, Code: "../etc"},
		{ID: "V5", Type: "command_injection", Severity: "high", Title: "Cmd Injection", File: "exec.go", Line: 50, Code: "sh -c"},
	}
	report := g.GenerateReport(vulns)
	if report.Summary.TotalVulns != 5 {
		t.Fatalf("expected 5 vulns, got %d", report.Summary.TotalVulns)
	}
	if report.Summary.CriticalVulns != 1 {
		t.Fatalf("expected 1 critical, got %d", report.Summary.CriticalVulns)
	}
	if report.Summary.HighVulns != 2 {
		t.Fatalf("expected 2 high, got %d", report.Summary.HighVulns)
	}
	if report.Summary.MediumVulns != 1 {
		t.Fatalf("expected 1 medium, got %d", report.Summary.MediumVulns)
	}
	if report.Summary.LowVulns != 1 {
		t.Fatalf("expected 1 low, got %d", report.Summary.LowVulns)
	}
	if len(report.Fixes) != 5 {
		t.Fatalf("expected 5 fixes, got %d", len(report.Fixes))
	}
	if len(report.Recommendations) == 0 {
		t.Fatal("expected recommendations")
	}
}

// ---------------------------------------------------------------------------
// SecurityReportGenerator.FormatReport
// ---------------------------------------------------------------------------

func TestFormatReport_Text(t *testing.T) {
	g := NewSecurityReportGenerator("/tmp")
	report := &SecurityReport{
		ID:        "test-1",
		Timestamp: time.Now(),
		Summary:   SecuritySummary{TotalVulns: 2, CriticalVulns: 1},
		Vulns: []SecurityVuln{
			{Severity: "critical", Title: "Test Vuln", Type: "secret", File: "a.go", Line: 1, Description: "desc", Code: "code"},
		},
		Fixes: []SecurityFix{
			{Title: "Fix 1", Description: "fix desc", Before: "old", After: "new"},
		},
		Recommendations: []string{"Update deps"},
	}
	result := g.FormatReport(report, "text")
	if !strings.Contains(result, "安全扫描报告") {
		t.Fatalf("should contain report header, got: %q", result)
	}
	if !strings.Contains(result, "Test Vuln") {
		t.Fatalf("should contain vuln title, got: %q", result)
	}
}

func TestFormatReport_JSON(t *testing.T) {
	g := NewSecurityReportGenerator("/tmp")
	report := &SecurityReport{
		ID:        "test-2",
		Timestamp: time.Now(),
		Summary:   SecuritySummary{TotalVulns: 1},
	}
	result := g.FormatReport(report, "json")
	var parsed SecurityReport
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if parsed.ID != "test-2" {
		t.Fatalf("ID mismatch: %s", parsed.ID)
	}
}

func TestFormatReport_HTML(t *testing.T) {
	g := NewSecurityReportGenerator("/tmp")
	report := &SecurityReport{
		ID:        "test-3",
		Timestamp: time.Now(),
		Summary:   SecuritySummary{TotalVulns: 1},
		Vulns: []SecurityVuln{
			{Severity: "high", Title: "XSS", Type: "xss", File: "a.go", Line: 1, Description: "desc"},
		},
		Recommendations: []string{"Use CSP"},
	}
	result := g.FormatReport(report, "html")
	if !strings.Contains(result, "<!DOCTYPE html>") {
		t.Fatalf("should contain HTML doctype, got: %q", result[:50])
	}
	if !strings.Contains(result, "XSS") {
		t.Fatalf("should contain vuln title in HTML, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// ReportToJSON
// ---------------------------------------------------------------------------

func TestReportToJSON(t *testing.T) {
	report := &SecurityReport{
		ID:        "json-test",
		Timestamp: time.Now(),
		Summary:   SecuritySummary{TotalVulns: 3, HighVulns: 2},
	}
	jsonStr := ReportToJSON(report)
	var parsed SecurityReport
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if parsed.Summary.TotalVulns != 3 {
		t.Fatalf("TotalVulns mismatch: %d", parsed.Summary.TotalVulns)
	}
}

// ---------------------------------------------------------------------------
// 构造函数
// ---------------------------------------------------------------------------

func TestNewSecurityReportTool(t *testing.T) {
	tool := NewSecurityReportTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewSecurityFixTool(t *testing.T) {
	tool := NewSecurityFixTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewSecurityReportGenerator(t *testing.T) {
	g := NewSecurityReportGenerator("/tmp")
	if g == nil {
		t.Fatal("expected non-nil generator")
	}
	if g.workingDir != "/tmp" {
		t.Fatalf("workingDir = %q, want /tmp", g.workingDir)
	}
}

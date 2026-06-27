package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

// ---------------------------------------------------------------------------
// exportToMarkdown
// ---------------------------------------------------------------------------

func TestExportToMarkdown_Basic(t *testing.T) {
	result := exportToMarkdown("Title", "Content", nil)
	if !strings.Contains(result, "# Title") {
		t.Fatalf("should contain title heading, got: %q", result)
	}
	if !strings.Contains(result, "Content") {
		t.Fatalf("should contain content, got: %q", result)
	}
}

func TestExportToMarkdown_WithSections(t *testing.T) {
	sections := []any{
		map[string]any{"title": "Section1", "content": "Body1"},
		map[string]any{"title": "Section2", "content": "Body2"},
	}
	result := exportToMarkdown("Title", "Content", sections)
	if !strings.Contains(result, "## Section1") || !strings.Contains(result, "Body1") {
		t.Fatalf("should contain section, got: %q", result)
	}
}

func TestExportToMarkdown_EmptySection(t *testing.T) {
	sections := []any{
		map[string]any{"title": "", "content": ""},
	}
	result := exportToMarkdown("Title", "Content", sections)
	if strings.Contains(result, "## ") {
		t.Fatalf("should not contain empty section heading, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// exportToHTML
// ---------------------------------------------------------------------------

func TestExportToHTML_Basic(t *testing.T) {
	result := exportToHTML("Title", "Content", "")
	if !strings.Contains(result, "<!DOCTYPE html>") {
		t.Fatalf("should contain doctype, got: %q", result)
	}
	if !strings.Contains(result, "<h1>Title</h1>") {
		t.Fatalf("should contain h1 title, got: %q", result)
	}
	if !strings.Contains(result, "Content") {
		t.Fatalf("should contain content, got: %q", result)
	}
}

func TestExportToHTML_WithStyle(t *testing.T) {
	result := exportToHTML("Title", "Content", "body{color:red}")
	if !strings.Contains(result, "<style>body{color:red}</style>") {
		t.Fatalf("should contain style, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// 构造函数
// ---------------------------------------------------------------------------

func TestNewExportToFileTool(t *testing.T) {
	tool := NewExportToFileTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestExportToFileTool_ExecuteRedactsContent(t *testing.T) {
	tool := NewExportToFileTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path": "out.txt",
		"content":   "api_key=demo-value",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected success, got %#v", result)
	}
	if strings.Contains(result.Content, "demo-value") || strings.Contains(result.Content, "api_key") {
		t.Fatalf("export_to_file output leaked content: %q", result.Content)
	}
	if !strings.Contains(result.Content, "redacted") {
		t.Fatalf("export_to_file output should include redacted summary, got %q", result.Content)
	}
}

func TestNewExportToJSONTool(t *testing.T) {
	tool := NewExportToJSONTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewExportToMarkdownTool(t *testing.T) {
	tool := NewExportToMarkdownTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewExportToHTMLTool(t *testing.T) {
	tool := NewExportToHTMLTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

// ---------------------------------------------------------------------------
// workflow 工具
// ---------------------------------------------------------------------------

func TestGetWorkflow_Found(t *testing.T) {
	wf, ok := getWorkflow("code_review")
	if !ok {
		t.Fatal("expected to find code_review workflow")
	}
	if wf.Name != "代码审查" {
		t.Fatalf("name = %q, want 代码审查", wf.Name)
	}
}

func TestGetWorkflow_NotFound(t *testing.T) {
	_, ok := getWorkflow("nonexistent")
	if ok {
		t.Fatal("should not find nonexistent workflow")
	}
}

func TestGetAllWorkflows(t *testing.T) {
	workflows := getAllWorkflows()
	if len(workflows) == 0 {
		t.Fatal("should have at least one workflow")
	}
}

func TestSearchWorkflows_ByTag(t *testing.T) {
	results := searchWorkflows("review")
	if len(results) == 0 {
		t.Fatal("should find workflows with 'review' tag")
	}
}

func TestSearchWorkflows_NoMatch(t *testing.T) {
	results := searchWorkflows("zzzznonexistent")
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestFormatWorkflow(t *testing.T) {
	wf := Workflow{
		Name:        "Test",
		Description: "A test workflow",
		Tags:        []string{"test"},
		Steps: []WorkflowStep{
			{Name: "Step1", Description: "First step", Tool: "tool1"},
		},
	}
	result := FormatWorkflow(wf)
	if !strings.Contains(result, "Test") || !strings.Contains(result, "Step1") {
		t.Fatalf("should contain name and step, got: %q", result)
	}
}

func TestWorkflowToJSON(t *testing.T) {
	wf := Workflow{
		Name:        "JSON Test",
		Description: "desc",
		Tags:        []string{"json"},
	}
	jsonStr := WorkflowToJSON(wf)
	var parsed Workflow
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if parsed.Name != "JSON Test" {
		t.Fatalf("name = %q, want JSON Test", parsed.Name)
	}
}

func TestNewWorkflowRunTool(t *testing.T) {
	tool := NewWorkflowRunTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewWorkflowListTool(t *testing.T) {
	tool := NewWorkflowListTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewWorkflowSearchTool(t *testing.T) {
	tool := NewWorkflowSearchTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewWorkflowInfoTool(t *testing.T) {
	tool := NewWorkflowInfoTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

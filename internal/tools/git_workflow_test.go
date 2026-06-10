package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// FormatChangeAnalysis
// ---------------------------------------------------------------------------

func TestFormatChangeAnalysis_Basic(t *testing.T) {
	analysis := &GitChangeAnalysis{
		Files: []FileChange{
			{Path: "main.go", Status: "modified", Additions: 10, Deletions: 3},
			{Path: "util.go", Status: "added", Additions: 5, Deletions: 0},
		},
		Summary: ChangeSummary{TotalFiles: 2, Additions: 15, Deletions: 3},
		Suggestions: []string{"Consider splitting main.go"},
	}
	result := FormatChangeAnalysis(analysis)
	if !strings.Contains(result, "main.go") || !strings.Contains(result, "modified") {
		t.Fatalf("should contain file info, got: %q", result)
	}
	if !strings.Contains(result, "Consider splitting") {
		t.Fatalf("should contain suggestion, got: %q", result)
	}
}

func TestFormatChangeAnalysis_NoSuggestions(t *testing.T) {
	analysis := &GitChangeAnalysis{
		Files:   []FileChange{{Path: "a.go", Status: "added", Additions: 1, Deletions: 0}},
		Summary: ChangeSummary{TotalFiles: 1, Additions: 1, Deletions: 0},
	}
	result := FormatChangeAnalysis(analysis)
	if strings.Contains(result, "建议") {
		t.Fatalf("should not contain suggestions section when empty, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// ChangeAnalysisToJSON
// ---------------------------------------------------------------------------

func TestChangeAnalysisToJSON(t *testing.T) {
	analysis := &GitChangeAnalysis{
		Files:   []FileChange{{Path: "test.go", Status: "modified", Additions: 5, Deletions: 2}},
		Summary: ChangeSummary{TotalFiles: 1, Additions: 5, Deletions: 2},
	}
	jsonStr := ChangeAnalysisToJSON(analysis)
	var parsed GitChangeAnalysis
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(parsed.Files) != 1 || parsed.Files[0].Path != "test.go" {
		t.Fatalf("parsed mismatch: %+v", parsed)
	}
}

// ---------------------------------------------------------------------------
// 构造函数
// ---------------------------------------------------------------------------

func TestNewGitAutoCommitTool(t *testing.T) {
	tool := NewGitAutoCommitTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewGitAnalyzeChangeTool(t *testing.T) {
	tool := NewGitAnalyzeChangeTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewGitSmartPushTool(t *testing.T) {
	tool := NewGitSmartPushTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewGitSmartPullTool(t *testing.T) {
	tool := NewGitSmartPullTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewGitConflictResolverTool(t *testing.T) {
	tool := NewGitConflictResolverTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

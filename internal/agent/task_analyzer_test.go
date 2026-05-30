package agent

import (
	"testing"
)

func TestNewTaskAnalyzer(t *testing.T) {
	files := []string{"main.go", "handler.go", "test.go"}
	analyzer := NewTaskAnalyzer(files)
	if analyzer == nil {
		t.Fatal("expected non-nil analyzer")
	}
	if len(analyzer.projectFiles) != 3 {
		t.Errorf("expected 3 project files, got %d", len(analyzer.projectFiles))
	}
}

func TestAnalyzeTasks_Empty(t *testing.T) {
	analyzer := NewTaskAnalyzer(nil)
	_, err := analyzer.AnalyzeTasks([]string{})
	if err == nil {
		t.Error("expected error for empty tasks")
	}
}

func TestAnalyzeTasks_SingleTask(t *testing.T) {
	files := []string{"login.tsx", "auth.go", "user.go"}
	analyzer := NewTaskAnalyzer(files)

	analyses, err := analyzer.AnalyzeTasks([]string{"修复登录页面 bug"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(analyses) != 1 {
		t.Fatalf("expected 1 analysis, got %d", len(analyses))
	}

	analysis := analyses[0]
	if analysis.TaskID != "task-0" {
		t.Errorf("expected task-0, got %s", analysis.TaskID)
	}
	if analysis.Prompt != "修复登录页面 bug" {
		t.Errorf("unexpected prompt: %s", analysis.Prompt)
	}
	if len(analysis.Files) == 0 {
		t.Error("expected at least one file detected")
	}
}

func TestAnalyzeTasks_MultipleTasks(t *testing.T) {
	files := []string{"login.tsx", "user.tsx", "db.go"}
	analyzer := NewTaskAnalyzer(files)

	prompts := []string{
		"修复登录页面 bug",
		"添加用户头像上传",
		"优化数据库查询",
	}

	analyses, err := analyzer.AnalyzeTasks(prompts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(analyses) != 3 {
		t.Fatalf("expected 3 analyses, got %d", len(analyses))
	}
}

func TestDetectFilesFromPrompt(t *testing.T) {
	files := []string{"login.tsx", "auth.go", "user.go", "test.go", "readme.md"}
	analyzer := NewTaskAnalyzer(files)

	tests := []struct {
		prompt      string
		expectFiles int
	}{
		{"修复登录页面", 1},          // login.tsx (auth.go not matched by "登录")
		{"添加用户头像", 1},          // user.go
		{"编写测试用例", 0},          // no exact match
		{"更新文档", 1},              // readme.md
		{"做一些不相关的事情", 0},     // no files
	}

	for _, tt := range tests {
		result := analyzer.detectFilesFromPrompt(tt.prompt)
		if len(result) != tt.expectFiles {
			t.Errorf("prompt %q: expected %d files, got %d", tt.prompt, tt.expectFiles, len(result))
		}
	}
}

func TestEstimateComplexity(t *testing.T) {
	analyzer := NewTaskAnalyzer(nil)

	tests := []struct {
		prompt     string
		complexity string
	}{
		{"重构认证系统", "high"},
		{"添加登录按钮", "medium"},
		{"修复 typo", "low"},
		{"优化数据库性能", "high"},
		{"更新 README", "medium"},
	}

	for _, tt := range tests {
		result := analyzer.estimateComplexity(tt.prompt)
		if result != tt.complexity {
			t.Errorf("prompt %q: expected %s, got %s", tt.prompt, tt.complexity, result)
		}
	}
}

func TestDetectDependencies(t *testing.T) {
	analyzer := NewTaskAnalyzer(nil)

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Files: []string{"login.tsx", "auth.go"}},
		{TaskID: "task-1", Files: []string{"login.tsx", "user.go"}},
		{TaskID: "task-2", Files: []string{"db.go"}},
	}

	analyzer.detectDependencies(analyses)

	// task-1 should depend on task-0 (both modify login.tsx)
	if len(analyses[1].Dependencies) != 1 {
		t.Errorf("expected 1 dependency for task-1, got %d", len(analyses[1].Dependencies))
	}
	if analyses[1].Dependencies[0] != "task-0" {
		t.Errorf("expected task-1 to depend on task-0, got %s", analyses[1].Dependencies[0])
	}

	// task-2 should have no dependencies
	if len(analyses[2].Dependencies) != 0 {
		t.Errorf("expected 0 dependencies for task-2, got %d", len(analyses[2].Dependencies))
	}
}

func TestDeduplicateFiles(t *testing.T) {
	files := []string{"a.go", "b.go", "a.go", "c.go", "b.go"}
	result := deduplicateFiles(files)
	if len(result) != 3 {
		t.Errorf("expected 3 unique files, got %d", len(result))
	}
}

func TestTaskAnalysisToJSON(t *testing.T) {
	analyses := []TaskAnalysis{
		{TaskID: "task-0", Prompt: "test", Files: []string{"a.go"}},
	}

	jsonStr, err := TaskAnalysisToJSON(analyses)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if jsonStr == "" {
		t.Error("expected non-empty JSON")
	}
}

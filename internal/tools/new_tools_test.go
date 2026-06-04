package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Think Tool Tests
// ============================================================================

func TestThinkTool_Execute(t *testing.T) {
	tool := NewThinkTool()
	ctx := context.Background()

	// Test with valid input
	result, err := tool.Execute(ctx, map[string]any{"thought": "analyzing the problem"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}
	if result.Content != "analyzing the problem" {
		t.Errorf("expected 'analyzing the problem', got %s", result.Content)
	}

	// Test with empty input
	result, err = tool.Execute(ctx, map[string]any{}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for empty thought")
	}
}

// ============================================================================
// Todo Tool Tests
// ============================================================================

func TestTodoTool_Execute(t *testing.T) {
	tool := NewTodoTool()
	ctx := context.Background()

	// Test create action
	result, err := tool.Execute(ctx, map[string]any{
		"action": "create",
		"title":  "Test task",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	// Test list action
	result, err = tool.Execute(ctx, map[string]any{
		"action": "list",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	// Test unknown action
	result, err = tool.Execute(ctx, map[string]any{
		"action": "unknown",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for unknown action")
	}
}

// ============================================================================
// Search Replace Tool Tests
// ============================================================================

func TestSearchReplaceTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewSearchReplaceTool(tmpDir)
	ctx := context.Background()

	// Create test file
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("hello world"), 0644)

	// Test successful replace
	result, err := tool.Execute(ctx, map[string]any{
		"file_path": "test.txt",
		"old_text":  "hello",
		"new_text":  "hi",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	// Verify file was modified
	content, _ := os.ReadFile(testFile)
	if string(content) != "hi world" {
		t.Errorf("expected 'hi world', got %s", string(content))
	}

	// Test with non-existent text
	result, err = tool.Execute(ctx, map[string]any{
		"file_path": "test.txt",
		"old_text":  "nonexistent",
		"new_text":  "replacement",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for non-existent text")
	}
}

// ============================================================================
// Create Directory Tool Tests
// ============================================================================

func TestCreateDirectoryTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewCreateDirectoryTool(tmpDir)
	ctx := context.Background()

	// Test create directory
	result, err := tool.Execute(ctx, map[string]any{
		"path": "new-dir/subdir",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	// Verify directory exists
	if _, err := os.Stat(filepath.Join(tmpDir, "new-dir", "subdir")); os.IsNotExist(err) {
		t.Error("expected directory to exist")
	}
}

// ============================================================================
// Delete File Tool Tests
// ============================================================================

func TestDeleteFileTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewDeleteFileTool(tmpDir)
	ctx := context.Background()

	// Create test file
	testFile := filepath.Join(tmpDir, "to-delete.txt")
	os.WriteFile(testFile, []byte("delete me"), 0644)

	// Test delete file
	result, err := tool.Execute(ctx, map[string]any{
		"path": "to-delete.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	// Verify file was deleted
	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Error("expected file to be deleted")
	}

	// Test delete non-existent file
	result, err = tool.Execute(ctx, map[string]any{
		"path": "nonexistent.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for non-existent file")
	}
}

// ============================================================================
// Copy File Tool Tests
// ============================================================================

func TestCopyFileTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewCopyFileTool(tmpDir)
	ctx := context.Background()

	// Create source file
	srcFile := filepath.Join(tmpDir, "source.txt")
	os.WriteFile(srcFile, []byte("copy me"), 0644)

	// Test copy file
	result, err := tool.Execute(ctx, map[string]any{
		"source":      "source.txt",
		"destination": "dest.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	// Verify destination file exists with same content
	content, _ := os.ReadFile(filepath.Join(tmpDir, "dest.txt"))
	if string(content) != "copy me" {
		t.Errorf("expected 'copy me', got %s", string(content))
	}
}

// ============================================================================
// Move File Tool Tests
// ============================================================================

func TestMoveFileTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewMoveFileTool(tmpDir)
	ctx := context.Background()

	// Create source file
	srcFile := filepath.Join(tmpDir, "source.txt")
	os.WriteFile(srcFile, []byte("move me"), 0644)

	// Test move file
	result, err := tool.Execute(ctx, map[string]any{
		"source":      "source.txt",
		"destination": "dest.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	// Verify source file no longer exists
	if _, err := os.Stat(srcFile); !os.IsNotExist(err) {
		t.Error("expected source file to be moved")
	}

	// Verify destination file exists
	content, _ := os.ReadFile(filepath.Join(tmpDir, "dest.txt"))
	if string(content) != "move me" {
		t.Errorf("expected 'move me', got %s", string(content))
	}
}

// ============================================================================
// Explain Tool Tests
// ============================================================================

func TestExplainTool_Execute(t *testing.T) {
	tool := NewExplainTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"content": "func main() {}",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}
}

// ============================================================================
// Summarize Tool Tests
// ============================================================================

func TestSummarizeTool_Execute(t *testing.T) {
	tool := NewSummarizeTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"content": "This is a long text that needs to be summarized.",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}
}

// ============================================================================
// Test Generate Tool Tests
// ============================================================================

func TestTestGenerateTool_Execute(t *testing.T) {
	tool := NewTestGenerateTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path": "main.go",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}
}

// ============================================================================
// Diff Compare Tool Tests
// ============================================================================

func TestDiffCompareTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewDiffCompareTool(tmpDir)
	ctx := context.Background()

	// Create two test files
	file1 := filepath.Join(tmpDir, "file1.txt")
	file2 := filepath.Join(tmpDir, "file2.txt")
	os.WriteFile(file1, []byte("line1\nline2\nline3"), 0644)
	os.WriteFile(file2, []byte("line1\nmodified\nline3"), 0644)

	// Test compare
	result, err := tool.Execute(ctx, map[string]any{
		"file1": "file1.txt",
		"file2": "file2.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}
	if result.Content == "Files are identical" {
		t.Error("expected diff, got identical message")
	}

	// Test identical files
	os.WriteFile(file2, []byte("line1\nline2\nline3"), 0644)
	result, err = tool.Execute(ctx, map[string]any{
		"file1": "file1.txt",
		"file2": "file2.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Content != "Files are identical" {
		t.Errorf("expected 'Files are identical', got %s", result.Content)
	}
}

// ============================================================================
// Dependency Analyze Tool Tests
// ============================================================================

func TestDependencyAnalyzeTool_Execute(t *testing.T) {
	// This test requires Go to be installed
	tool := NewDependencyAnalyzeTool(".")
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"language": "go",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}
}

// ============================================================================
// Web Fetch Tool Tests (requires network, skip in CI)
// ============================================================================

func TestWebFetchTool_Execute(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping network test in CI")
	}

	tool := NewWebFetchTool()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Test with valid URL (skip if network unavailable)
	result, err := tool.Execute(ctx, map[string]any{
		"url": "https://httpbin.org/get",
	}, types.ToolContext{})
	if err != nil {
		t.Skipf("network unavailable, skipping: %v", err)
	}
	if result.IsError {
		t.Skipf("external service unavailable, skipping: %s", result.Error)
	}
}

// ============================================================================
// Web Search Tool Tests (placeholder)
// ============================================================================

func TestWebSearchTool_Execute(t *testing.T) {
	tool := NewWebSearchTool()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := tool.Execute(ctx, map[string]any{
		"query": "Go programming",
	}, types.ToolContext{})
	if err != nil {
		t.Skipf("network unavailable, skipping: %v", err)
	}
	if result.IsError {
		t.Skipf("external service unavailable, skipping: %s", result.Error)
	}
}

// ============================================================================
// FormatCode Tool Tests
// ============================================================================

func TestFormatCodeTool_MissingFilePath(t *testing.T) {
	tool := NewFormatCodeTool(t.TempDir())
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing file_path")
	}
}

func TestFormatCodeTool_UnsupportedLanguage(t *testing.T) {
	tool := NewFormatCodeTool(t.TempDir())
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path": "file.xyz",
		"language":  "rust",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for unsupported language")
	}
}

// ============================================================================
// LintCheck Tool Tests
// ============================================================================

func TestLintCheckTool_UnsupportedLanguage(t *testing.T) {
	tool := NewLintCheckTool(t.TempDir())
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path": "file.xyz",
		"language":  "rust",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for unsupported language")
	}
}

// ============================================================================
// detectLanguage Tests
// ============================================================================

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"main.go", "go"},
		{"app.ts", "typescript"},
		{"page.tsx", "typescript"},
		{"script.js", "javascript"},
		{"page.jsx", "javascript"},
		{"main.py", "python"},
		{"readme.md", "unknown"},
		{"Makefile", "unknown"},
		{"style.css", "unknown"},
	}
	for _, tt := range tests {
		got := detectLanguage(tt.path)
		if got != tt.want {
			t.Errorf("detectLanguage(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

// ============================================================================
// Todo updateTask Tests
// ============================================================================

func TestTodoTool_UpdateTask(t *testing.T) {
	tool := NewTodoTool()
	ctx := context.Background()

	// Test update action
	result, err := tool.Execute(ctx, map[string]any{
		"action": "update",
		"id":     "task-1",
		"status": "done",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Errorf("expected success, got error: %s", result.Error)
	}
	if result.Content != "Task task-1 updated to done" {
		t.Errorf("unexpected content: %s", result.Content)
	}
}

func TestTodoTool_UpdateTask_MissingFields(t *testing.T) {
	tool := NewTodoTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"action": "update",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing id/status")
	}
}

// ============================================================================
// detectProjectLanguage Tests
// ============================================================================

func TestDetectProjectLanguage_EmptyDir(t *testing.T) {
	lang := detectProjectLanguage("/nonexistent/dir")
	if lang != "unknown" {
		t.Errorf("expected 'unknown' for nonexistent dir, got %q", lang)
	}
}

func TestDetectProjectLanguage_WithGoMod(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test\n"), 0644)
	lang := detectProjectLanguage(dir)
	// May be "go" if go is in PATH, or "unknown" if not
	if lang != "go" && lang != "unknown" {
		t.Errorf("unexpected language: %q", lang)
	}
}

func TestDetectProjectLanguage_WithPackageJson(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0644)
	lang := detectProjectLanguage(dir)
	if lang != "node" && lang != "unknown" {
		t.Errorf("unexpected language: %q", lang)
	}
}

func TestDetectProjectLanguage_WithRequirements(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte("flask\n"), 0644)
	lang := detectProjectLanguage(dir)
	if lang != "python" && lang != "unknown" {
		t.Errorf("unexpected language: %q", lang)
	}
}

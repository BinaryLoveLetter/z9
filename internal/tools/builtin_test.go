package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestResolveSafePath_RejectsEscape(t *testing.T) {
	root := t.TempDir()
	if _, err := resolveSafePath(root, "../outside.txt"); err == nil {
		t.Fatal("应拒绝工作目录外路径")
	}
}

func TestResolveSafePath_AllowsInsideRoot(t *testing.T) {
	root := t.TempDir()
	full, err := resolveSafePath(root, "sub/file.txt")
	if err != nil {
		t.Fatalf("应允许工作目录内路径: %v", err)
	}
	if full == "" {
		t.Fatal("解析后的路径不能为空")
	}
}

func TestBashPermissions_AllowGoTest(t *testing.T) {
	tool := NewBashTool(t.TempDir())
	decision := tool.CheckPermissions(map[string]any{"command": "go test ./..."}, types.ToolContext{})
	if decision.Behavior != "allow" {
		t.Fatalf("go test 应允许，得到 %s", decision.Behavior)
	}
}

func TestWritePermissions_DenyEnvFiles(t *testing.T) {
	tool := NewWriteTool(t.TempDir())
	decision := tool.CheckPermissions(map[string]any{"file_path": ".env"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeDefault},
	})
	if decision.Behavior != "deny" {
		t.Fatalf(".env 应被拒绝，得到 %s", decision.Behavior)
	}
}

func TestPermissionModeAcceptEdits_AllowsEdits(t *testing.T) {
	engine := permission.NewEngine(types.ModeAcceptEdits)
	engine.AddRules(permission.DefaultDenyRules())
	decision := engine.Check("write", "src/main.go", types.ToolContext{})
	if decision.Behavior != "allow" {
		t.Fatalf("accept_edits 应允许写入工具，得到 %s", decision.Behavior)
	}
}

// ============================================================================
// ReadTool Execute Tests
// ============================================================================

func TestReadTool_Execute(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.txt"), []byte("hello world"), 0644)
	tool := NewReadTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{"file_path": "test.txt"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if result.Content != "hello world" {
		t.Errorf("expected 'hello world', got %q", result.Content)
	}
}

func TestReadTool_MissingPath(t *testing.T) {
	tool := NewReadTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing file_path")
	}
}

func TestReadTool_FileNotFound(t *testing.T) {
	tool := NewReadTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{"file_path": "nonexistent.txt"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing file")
	}
}

func TestReadTool_PathEscape(t *testing.T) {
	tool := NewReadTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{"file_path": "../outside.txt"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for path escape")
	}
}

func TestReadTool_WithOffsetLimit(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "lines.txt"), []byte("line1\nline2\nline3\nline4\nline5"), 0644)
	tool := NewReadTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{"file_path": "lines.txt", "offset": 2, "limit": 2}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if !strings.Contains(result.Content, "line2") || !strings.Contains(result.Content, "line3") {
		t.Errorf("expected lines 2-3, got %q", result.Content)
	}
}

// ============================================================================
// WriteTool Execute Tests
// ============================================================================

func TestWriteTool_Execute(t *testing.T) {
	dir := t.TempDir()
	tool := NewWriteTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path": "output.txt",
		"content":   "written content",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}

	// Verify file was written
	data, err := os.ReadFile(filepath.Join(dir, "output.txt"))
	if err != nil {
		t.Fatalf("file not written: %v", err)
	}
	if string(data) != "written content" {
		t.Errorf("unexpected content: %q", string(data))
	}
}

func TestWriteTool_MissingPath(t *testing.T) {
	tool := NewWriteTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{"content": "data"}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing file_path")
	}
}

func TestWriteTool_PathEscape(t *testing.T) {
	tool := NewWriteTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path": "../outside.txt",
		"content":   "data",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for path escape")
	}
}

// ============================================================================
// EditTool Execute Tests
// ============================================================================

func TestEditTool_Execute(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "edit.txt"), []byte("hello world"), 0644)
	tool := NewEditTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path":  "edit.txt",
		"old_string": "world",
		"new_string": "golang",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "edit.txt"))
	if string(data) != "hello golang" {
		t.Errorf("expected 'hello golang', got %q", string(data))
	}
}

func TestEditTool_ReplaceAll(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "edit.txt"), []byte("aaa bbb aaa"), 0644)
	tool := NewEditTool(dir)
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]any{
		"file_path":   "edit.txt",
		"old_string":  "aaa",
		"new_string":  "ccc",
		"replace_all": true,
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error: %s", result.Error)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "edit.txt"))
	if string(data) != "ccc bbb ccc" {
		t.Errorf("expected 'ccc bbb ccc', got %q", string(data))
	}
}

func TestEditTool_NotFound(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "edit.txt"), []byte("hello world"), 0644)
	tool := NewEditTool(dir)

	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path":  "edit.txt",
		"old_string": "notfound",
		"new_string": "replacement",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for not found string")
	}
}

func TestEditTool_MissingFields(t *testing.T) {
	tool := NewEditTool(t.TempDir())
	result, err := tool.Execute(context.Background(), map[string]any{
		"file_path": "edit.txt",
	}, types.ToolContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for missing old_string/new_string")
	}
}

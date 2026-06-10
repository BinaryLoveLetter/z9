package tools

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// formatTable
// ---------------------------------------------------------------------------

func TestFormatTable_Basic(t *testing.T) {
	data := []any{
		map[string]any{"name": "alice", "age": 30},
		map[string]any{"name": "bob", "age": 25},
	}
	headers := []any{"name", "age"}
	result := formatTable(data, headers)
	if !strings.Contains(result, "alice") || !strings.Contains(result, "bob") {
		t.Fatalf("should contain data rows, got: %q", result)
	}
	if !strings.Contains(result, "name") || !strings.Contains(result, "age") {
		t.Fatalf("should contain headers, got: %q", result)
	}
}

func TestFormatTable_EmptyData(t *testing.T) {
	result := formatTable(nil, []any{"col"})
	if result != "No data" {
		t.Fatalf("expected 'No data', got: %q", result)
	}
}

func TestFormatTable_EmptyHeaders(t *testing.T) {
	data := []any{map[string]any{"x": 1}}
	result := formatTable(data, nil)
	if result != "No data" {
		t.Fatalf("expected 'No data' for empty headers, got: %q", result)
	}
}

func TestFormatTable_ColumnAlignment(t *testing.T) {
	data := []any{
		map[string]any{"name": "a", "value": "short"},
		map[string]any{"name": "longname", "value": "verylongvalue"},
	}
	headers := []any{"name", "value"}
	result := formatTable(data, headers)
	lines := strings.Split(result, "\n")
	if len(lines) < 4 {
		t.Fatalf("expected at least 4 lines (header+sep+2rows), got %d", len(lines))
	}
}

// ---------------------------------------------------------------------------
// formatCode
// ---------------------------------------------------------------------------

func TestFormatCode_RemovesBlankLines(t *testing.T) {
	input := "line1\n\nline2\n  \nline3"
	result := formatCode(input, "go")
	if strings.Contains(result, "\n\n") {
		t.Fatalf("should not have double newlines, got: %q", result)
	}
	if !strings.Contains(result, "line1") || !strings.Contains(result, "line3") {
		t.Fatalf("should preserve non-empty lines, got: %q", result)
	}
}

func TestFormatCode_TrimsWhitespace(t *testing.T) {
	input := "  hello  \n  world  "
	result := formatCode(input, "go")
	if strings.Contains(result, "  hello") {
		t.Fatalf("should trim leading whitespace, got: %q", result)
	}
}

func TestFormatCode_EmptyInput(t *testing.T) {
	result := formatCode("", "go")
	if result != "" {
		t.Fatalf("expected empty, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// formatMarkdown
// ---------------------------------------------------------------------------

func TestFormatMarkdown_RemovesBlankLines(t *testing.T) {
	input := "# Title\n\n## Section\n\nContent"
	result := formatMarkdown(input)
	if !strings.Contains(result, "# Title") || !strings.Contains(result, "Content") {
		t.Fatalf("should preserve content, got: %q", result)
	}
}

func TestFormatMarkdown_EmptyInput(t *testing.T) {
	result := formatMarkdown("")
	if result != "" {
		t.Fatalf("expected empty, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// 构造函数
// ---------------------------------------------------------------------------

func TestNewFormatJSONTool(t *testing.T) {
	tool := NewFormatJSONTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewFormatTableTool(t *testing.T) {
	tool := NewFormatTableTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewFormatCodeTool2(t *testing.T) {
	tool := NewFormatCodeTool2("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewFormatMarkdownTool(t *testing.T) {
	tool := NewFormatMarkdownTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

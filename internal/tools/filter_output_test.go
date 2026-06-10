package tools

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// filterContent
// ---------------------------------------------------------------------------

func TestFilterContent_ErrorType(t *testing.T) {
	input := "line1 ok\nline2 error found\nline3 warning here\nline4 failed attempt"
	result := filterContent(input, "error", "")
	if !strings.Contains(result, "error found") {
		t.Fatalf("should contain error line, got: %q", result)
	}
	if !strings.Contains(result, "failed attempt") {
		t.Fatalf("should contain fail line, got: %q", result)
	}
	if strings.Contains(result, "ok") {
		t.Fatalf("should not contain ok line, got: %q", result)
	}
}

func TestFilterContent_WarningType(t *testing.T) {
	input := "line1 error\nline2 WARNING here\nline3 warn flag\nline4 ok"
	result := filterContent(input, "warning", "")
	if !strings.Contains(result, "WARNING here") {
		t.Fatalf("should contain warning line, got: %q", result)
	}
	if !strings.Contains(result, "warn flag") {
		t.Fatalf("should contain warn line, got: %q", result)
	}
}

func TestFilterContent_InfoType(t *testing.T) {
	input := "line1 info message\nline2 error\nline3 ok"
	result := filterContent(input, "info", "")
	if !strings.Contains(result, "info message") {
		t.Fatalf("should contain info line, got: %q", result)
	}
	if strings.Contains(result, "error") {
		t.Fatalf("should not contain error line, got: %q", result)
	}
}

func TestFilterContent_SuccessType(t *testing.T) {
	input := "line1 success done\nline2 OK result\nline3 passed test\nline4 error"
	result := filterContent(input, "success", "")
	if !strings.Contains(result, "success done") {
		t.Fatalf("should contain success line, got: %q", result)
	}
	if !strings.Contains(result, "OK result") {
		t.Fatalf("should contain ok line, got: %q", result)
	}
	if !strings.Contains(result, "passed test") {
		t.Fatalf("should contain pass line, got: %q", result)
	}
}

func TestFilterContent_DefaultType(t *testing.T) {
	input := "line1\nline2\nline3"
	result := filterContent(input, "unknown", "")
	// default 分支保留所有行
	if !strings.Contains(result, "line1") || !strings.Contains(result, "line2") {
		t.Fatalf("default type should keep all lines, got: %q", result)
	}
}

func TestFilterContent_WithKeyword(t *testing.T) {
	input := "line1 error foo\nline2 error bar\nline3 warning baz"
	result := filterContent(input, "error", "bar")
	if !strings.Contains(result, "error bar") {
		t.Fatalf("should contain keyword-matched line, got: %q", result)
	}
}

func TestFilterContent_NoMatch(t *testing.T) {
	input := "line1 ok\nline2 done"
	result := filterContent(input, "error", "")
	if result != "No matching lines found" {
		t.Fatalf("expected no match message, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// containsLine
// ---------------------------------------------------------------------------

func TestContainsLine_Found(t *testing.T) {
	lines := []string{"alpha", "beta", "gamma"}
	if !containsLine(lines, "beta") {
		t.Fatal("should find existing line")
	}
}

func TestContainsLine_NotFound(t *testing.T) {
	lines := []string{"alpha", "beta"}
	if containsLine(lines, "delta") {
		t.Fatal("should not find missing line")
	}
}

func TestContainsLine_Empty(t *testing.T) {
	if containsLine(nil, "anything") {
		t.Fatal("should not find in nil slice")
	}
}

// ---------------------------------------------------------------------------
// filterJSON
// ---------------------------------------------------------------------------

func TestFilterJSON_SimplePath(t *testing.T) {
	data := map[string]any{"name": "test", "value": 42}
	result := filterJSON(data, "name")
	if result != "test" {
		t.Fatalf("expected 'test', got %v", result)
	}
}

func TestFilterJSON_NestedPath(t *testing.T) {
	data := map[string]any{
		"user": map[string]any{"name": "alice"},
	}
	result := filterJSON(data, "user.name")
	if result != "alice" {
		t.Fatalf("expected 'alice', got %v", result)
	}
}

func TestFilterJSON_MissingKey(t *testing.T) {
	data := map[string]any{"name": "test"}
	result := filterJSON(data, "missing")
	if result != nil {
		t.Fatalf("expected nil for missing key, got %v", result)
	}
}

func TestFilterJSON_ArrayPath(t *testing.T) {
	data := map[string]any{
		"items": []any{
			map[string]any{"name": "a"},
			map[string]any{"name": "b"},
		},
	}
	result := filterJSON(data, "items.name")
	arr, ok := result.([]any)
	if !ok {
		t.Fatalf("expected array, got %T", result)
	}
	if len(arr) != 2 {
		t.Fatalf("expected 2-element array, got %d", len(arr))
	}
	if arr[0] != "a" || arr[1] != "b" {
		t.Fatalf("expected [a b], got %v", arr)
	}
}

func TestFilterJSON_NonMapValue(t *testing.T) {
	result := filterJSON(42, "anything")
	if result != nil {
		t.Fatalf("expected nil for non-map value, got %v", result)
	}
}

// ---------------------------------------------------------------------------
// filterLines
// ---------------------------------------------------------------------------

func TestFilterLines_Normal(t *testing.T) {
	input := "hello world\nfoo bar\nbaz qux"
	result := filterLines(input, "foo", false)
	if !strings.Contains(result, "foo bar") {
		t.Fatalf("should contain matching line, got: %q", result)
	}
	if strings.Contains(result, "hello") {
		t.Fatalf("should not contain non-matching line, got: %q", result)
	}
}

func TestFilterLines_Invert(t *testing.T) {
	input := "hello world\nfoo bar\nbaz qux"
	result := filterLines(input, "foo", true)
	if strings.Contains(result, "foo bar") {
		t.Fatalf("invert should exclude matching line, got: %q", result)
	}
	if !strings.Contains(result, "hello") {
		t.Fatalf("invert should include non-matching line, got: %q", result)
	}
}

func TestFilterLines_NoMatch(t *testing.T) {
	input := "hello\nworld"
	result := filterLines(input, "xyz", false)
	if result != "No matching lines found" {
		t.Fatalf("expected no match message, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// 构造函数
// ---------------------------------------------------------------------------

func TestNewFilterOutputTool(t *testing.T) {
	tool := NewFilterOutputTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
	if tool.workingDir != "/tmp" {
		t.Fatalf("workingDir = %q, want /tmp", tool.workingDir)
	}
}

func TestNewFilterJSONTool(t *testing.T) {
	tool := NewFilterJSONTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewFilterLinesTool(t *testing.T) {
	tool := NewFilterLinesTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

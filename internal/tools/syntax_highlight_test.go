package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// getKeywords
// ---------------------------------------------------------------------------

func TestGetKeywords_Go(t *testing.T) {
	kw := getKeywords("go")
	if len(kw) == 0 {
		t.Fatal("go keywords should not be empty")
	}
	found := false
	for _, k := range kw {
		if k == "func" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("go keywords should contain 'func'")
	}
}

func TestGetKeywords_JavaScript(t *testing.T) {
	kw := getKeywords("javascript")
	if len(kw) == 0 {
		t.Fatal("javascript keywords should not be empty")
	}
	kw2 := getKeywords("typescript")
	if len(kw2) != len(kw) {
		t.Fatal("typescript should have same keywords as javascript")
	}
}

func TestGetKeywords_Python(t *testing.T) {
	kw := getKeywords("python")
	if len(kw) == 0 {
		t.Fatal("python keywords should not be empty")
	}
}

func TestGetKeywords_Unknown(t *testing.T) {
	kw := getKeywords("brainfuck")
	if len(kw) != 0 {
		t.Fatalf("unknown language should return empty, got %d keywords", len(kw))
	}
}

// ---------------------------------------------------------------------------
// highlightLine
// ---------------------------------------------------------------------------

func TestHighlightLine_GoKeyword(t *testing.T) {
	result := highlightLine("func main()", "go")
	if !strings.Contains(result, "func") {
		t.Fatalf("should contain 'func', got: %q", result)
	}
	// 高亮后应包含 ANSI 转义码
	if !strings.Contains(result, "\033[") {
		t.Fatalf("should contain ANSI escape codes, got: %q", result)
	}
}

func TestHighlightLine_NoKeyword(t *testing.T) {
	result := highlightLine("x = 42", "python")
	if strings.Contains(result, "\033[") {
		t.Fatalf("should not highlight non-keyword line, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// highlightCode
// ---------------------------------------------------------------------------

func TestHighlightCode_MultiLine(t *testing.T) {
	input := "func foo() {\n  return 42\n}"
	result := highlightCode(input, "go", "dark")
	lines := strings.Split(result, "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
}

// ---------------------------------------------------------------------------
// FormatHighlightResult
// ---------------------------------------------------------------------------

func TestFormatHighlightResult(t *testing.T) {
	r := &SyntaxHighlightResult{
		Content:     "highlighted code",
		Language:    "go",
		Theme:       "dark",
		LineCount:   5,
		Highlighted: true,
	}
	result := FormatHighlightResult(r)
	if !strings.Contains(result, "go") || !strings.Contains(result, "5") {
		t.Fatalf("should contain language and line count, got: %q", result)
	}
	if !strings.Contains(result, "highlighted code") {
		t.Fatalf("should contain content, got: %q", result)
	}
}

// ---------------------------------------------------------------------------
// HighlightResultToJSON
// ---------------------------------------------------------------------------

func TestHighlightResultToJSON(t *testing.T) {
	r := &SyntaxHighlightResult{
		Content:     "code",
		Language:    "python",
		Theme:       "light",
		LineCount:   1,
		Highlighted: false,
	}
	jsonStr := HighlightResultToJSON(r)
	var parsed SyntaxHighlightResult
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if parsed.Language != "python" || parsed.LineCount != 1 {
		t.Fatalf("parsed mismatch: %+v", parsed)
	}
}

// ---------------------------------------------------------------------------
// 构造函数
// ---------------------------------------------------------------------------

func TestNewSyntaxHighlightTool(t *testing.T) {
	tool := NewSyntaxHighlightTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
	if tool.workingDir != "/tmp" {
		t.Fatalf("workingDir = %q, want /tmp", tool.workingDir)
	}
}

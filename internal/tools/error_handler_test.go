package tools

import (
	stderrors "errors"
	"testing"

	apperrors "github.com/alaric-ai/alaric/internal/errors"
)

// ---------------------------------------------------------------------------
// contains / findSubstring
// ---------------------------------------------------------------------------

func TestContains_Found(t *testing.T) {
	if !contains("hello world", "world") {
		t.Fatal("should find substring")
	}
}

func TestContains_NotFound(t *testing.T) {
	if contains("hello", "xyz") {
		t.Fatal("should not find missing substring")
	}
}

func TestContains_EmptySubstr(t *testing.T) {
	// contains 实现要求 len(substr) > 0，空子串返回 false
	if contains("hello", "") {
		t.Fatal("empty substring should return false per implementation")
	}
}

func TestContains_EmptySource(t *testing.T) {
	if contains("", "hello") {
		t.Fatal("empty source should not contain non-empty substring")
	}
}

func TestContains_Equal(t *testing.T) {
	if !contains("hello", "hello") {
		t.Fatal("equal strings should match")
	}
}

func TestFindSubstring_Found(t *testing.T) {
	if !findSubstring("abcdef", "cde") {
		t.Fatal("should find substring")
	}
}

func TestFindSubstring_NotFound(t *testing.T) {
	if findSubstring("abc", "xyz") {
		t.Fatal("should not find missing substring")
	}
}

func TestFindSubstring_Empty(t *testing.T) {
	if !findSubstring("abc", "") {
		t.Fatal("empty substring should match")
	}
}

// ---------------------------------------------------------------------------
// CreateFriendlyError
// ---------------------------------------------------------------------------

func TestCreateFriendlyError(t *testing.T) {
	result := CreateFriendlyError(apperrors.CodeFileNotFound, "reading config", stderrors.New("not found"))
	if !result.IsError {
		t.Fatal("expected IsError=true")
	}
	if result.Error == "" {
		t.Fatal("expected non-empty error message")
	}
}

// ---------------------------------------------------------------------------
// WrapToolError
// ---------------------------------------------------------------------------

func TestWrapToolError_WithErr(t *testing.T) {
	result := WrapToolError(stderrors.New("something failed"), "processing data")
	if !result.IsError {
		t.Fatal("expected IsError=true")
	}
	if result.Error == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestWrapToolError_NilErr(t *testing.T) {
	result := WrapToolError(nil, "context")
	if result.IsError {
		t.Fatal("nil error should not set IsError")
	}
	if result.Error != "" {
		t.Fatalf("nil error should produce empty Error, got: %q", result.Error)
	}
}

// ---------------------------------------------------------------------------
// 构造函数
// ---------------------------------------------------------------------------

func TestNewErrorHandlerTool(t *testing.T) {
	tool := NewErrorHandlerTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewErrorListTool(t *testing.T) {
	tool := NewErrorListTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

func TestNewErrorSearchTool(t *testing.T) {
	tool := NewErrorSearchTool("/tmp")
	if tool == nil {
		t.Fatal("expected non-nil tool")
	}
}

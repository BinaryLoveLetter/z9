package harness

import (
	"testing"
)

// ============================================================================
// Error Classification Tests
// ============================================================================

func TestClassifyError_HTTPStatusCodes(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   ErrorCode
	}{
		{429, ErrRateLimit},
		{408, ErrTimeout},
		{504, ErrTimeout},
		{401, ErrAuthError},
		{403, ErrAuthError},
		{502, ErrNetworkError},
		{503, ErrNetworkError},
		{200, ErrUnknown},
		{400, ErrUnknown},
		{500, ErrUnknown},
	}

	for _, tt := range tests {
		result := classifyError(tt.statusCode, "")
		if result != tt.expected {
			t.Errorf("classifyError(%d, \"\") = %s, want %s", tt.statusCode, result, tt.expected)
		}
	}
}

func TestClassifyError_ErrorMessageKeywords(t *testing.T) {
	tests := []struct {
		message  string
		expected ErrorCode
	}{
		{"prompt too long", ErrContextOverflow},
		{"context length exceeded", ErrContextOverflow},
		{"max_tokens exceeded", ErrTokenLimit},
		{"aborted by user", ErrCancellation},
		{"rate limit exceeded", ErrRateLimit},
		{"request timed out", ErrTimeout},
		{"connection refused", ErrNetworkError},
		{"unknown error", ErrUnknown},
	}

	for _, tt := range tests {
		result := classifyError(0, tt.message)
		if result != tt.expected {
			t.Errorf("classifyError(0, %q) = %s, want %s", tt.message, result, tt.expected)
		}
	}
}

func TestIsRateLimit(t *testing.T) {
	tests := []struct {
		message  string
		expected bool
	}{
		{"rate limit exceeded", true},
		{"too many requests", true},
		{"429 Too Many Requests", true},
		{"quota exceeded", true},
		{"normal message", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isRateLimit(tt.message)
		if result != tt.expected {
			t.Errorf("isRateLimit(%q) = %v, want %v", tt.message, result, tt.expected)
		}
	}
}

func TestIsTimeout(t *testing.T) {
	tests := []struct {
		message  string
		expected bool
	}{
		{"request timeout", true},
		{"timed out", true},
		{"deadline exceeded", true},
		{"normal message", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isTimeout(tt.message)
		if result != tt.expected {
			t.Errorf("isTimeout(%q) = %v, want %v", tt.message, result, tt.expected)
		}
	}
}

func TestIsNetworkError(t *testing.T) {
	tests := []struct {
		message  string
		expected bool
	}{
		{"connection refused", true},
		{"network error", true},
		{"dial tcp: connection refused", true},
		{"connection reset by peer", true},
		{"normal message", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isNetworkError(tt.message)
		if result != tt.expected {
			t.Errorf("isNetworkError(%q) = %v, want %v", tt.message, result, tt.expected)
		}
	}
}

// ============================================================================
// Error Message Tests
// ============================================================================

func TestGetErrorMessage(t *testing.T) {
	codes := []ErrorCode{
		ErrContextOverflow,
		ErrTokenLimit,
		ErrRateLimit,
		ErrTimeout,
		ErrCancellation,
		ErrNetworkError,
		ErrAuthError,
		ErrUnknown,
	}

	for _, code := range codes {
		msg := GetErrorMessage(code, true)
		if msg.Title == "" {
			t.Errorf("GetErrorMessage(%s) has empty title", code)
		}
		if msg.Description == "" {
			t.Errorf("GetErrorMessage(%s) has empty description", code)
		}
		if msg.Suggestion == "" {
			t.Errorf("GetErrorMessage(%s) has empty suggestion", code)
		}
	}
}

func TestGetFormattedErrorMessage(t *testing.T) {
	msg := GetFormattedErrorMessage(ErrContextOverflow)
	if msg == "" {
		t.Error("GetFormattedErrorMessage returned empty string")
	}
	if !contains(msg, "上下文过长") {
		t.Errorf("expected '上下文过长' in message, got %s", msg)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

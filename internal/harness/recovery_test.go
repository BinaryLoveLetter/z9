package harness

import (
	"testing"
)

// ============================================================================
// Recovery Tests
// ============================================================================

func TestGetFormattedErrorMessage_AllCodes(t *testing.T) {
	tests := []struct {
		code     ErrorCode
		contains string
	}{
		{ErrContextOverflow, "上下文过长"},
		{ErrTokenLimit, "输出超限"},
		{ErrRateLimit, "请求过于频繁"},
		{ErrTimeout, "请求超时"},
		{ErrCancellation, "操作已取消"},
		{ErrNetworkError, "网络错误"},
		{ErrAuthError, "认证失败"},
		{ErrUnknown, "未知错误"},
	}

	for _, tt := range tests {
		msg := GetFormattedErrorMessage(tt.code)
		if msg == "" {
			t.Errorf("GetFormattedErrorMessage(%s) returned empty", tt.code)
		}
		if !contains(msg, tt.contains) {
			t.Errorf("GetFormattedErrorMessage(%s) = %q, want containing %q", tt.code, msg, tt.contains)
		}
	}
}

func TestGetErrorMessage_IsRetryable(t *testing.T) {
	tests := []struct {
		code       ErrorCode
		retryable  bool
	}{
		{ErrContextOverflow, true},
		{ErrTokenLimit, true},
		{ErrRateLimit, true},
		{ErrTimeout, true},
		{ErrCancellation, false},
		{ErrNetworkError, true},
		{ErrAuthError, false},
		{ErrUnknown, true},
	}

	for _, tt := range tests {
		msg := GetErrorMessage(tt.code, true)
		if msg.IsRetryable != tt.retryable {
			t.Errorf("GetErrorMessage(%s).IsRetryable = %v, want %v", tt.code, msg.IsRetryable, tt.retryable)
		}
	}
}

package harness

import (
	"net/http"
	"strings"
)

// ErrorCode represents structured error types
// Reference: Codex uses structured error codes instead of string matching
type ErrorCode string

const (
	ErrContextOverflow  ErrorCode = "CONTEXT_OVERFLOW"
	ErrTokenLimit       ErrorCode = "TOKEN_LIMIT"
	ErrRateLimit        ErrorCode = "RATE_LIMIT"
	ErrTimeout          ErrorCode = "TIMEOUT"
	ErrCancellation     ErrorCode = "CANCELLATION"
	ErrNetworkError     ErrorCode = "NETWORK_ERROR"
	ErrAuthError        ErrorCode = "AUTH_ERROR"
	ErrUnknown          ErrorCode = "UNKNOWN"
)

// classifyError classifies an error into a structured error code
// Priority: HTTP status code > error type > string matching
func classifyError(statusCode int, errMsg string) ErrorCode {
	// 1. Check HTTP status codes first (most reliable)
	switch statusCode {
	case http.StatusTooManyRequests: // 429
		return ErrRateLimit
	case http.StatusRequestTimeout: // 408
	case http.StatusGatewayTimeout: // 504
		return ErrTimeout
	case http.StatusUnauthorized, http.StatusForbidden: // 401, 403
		return ErrAuthError
	case http.StatusBadGateway, http.StatusServiceUnavailable: // 502, 503
		return ErrNetworkError
	}

	// 2. Check error message keywords (fallback)
	errMsg = strings.ToLower(errMsg)

	if isContextOverflow(errMsg) {
		return ErrContextOverflow
	}
	if isOutputTokenLimit(errMsg) {
		return ErrTokenLimit
	}
	if isCancellation(errMsg) {
		return ErrCancellation
	}
	if isRateLimit(errMsg) {
		return ErrRateLimit
	}
	if isTimeout(errMsg) {
		return ErrTimeout
	}
	if isNetworkError(errMsg) {
		return ErrNetworkError
	}

	return ErrUnknown
}

func isContextOverflow(errMsg string) bool {
	keywords := []string{"prompt too long", "context length exceeded", "maximum context length", "token limit exceeded", "too many tokens"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isOutputTokenLimit(errMsg string) bool {
	keywords := []string{"max_tokens", "maximum output", "output length exceeded"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isCancellation(errMsg string) bool {
	keywords := []string{"aborted", "cancelled", "canceled", "context canceled"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isRateLimit(errMsg string) bool {
	keywords := []string{"rate limit", "too many requests", "429", "quota exceeded"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isTimeout(errMsg string) bool {
	keywords := []string{"timeout", "timed out", "deadline exceeded"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

func isNetworkError(errMsg string) bool {
	keywords := []string{"connection refused", "network error", "dial tcp", "connection reset"}
	for _, kw := range keywords {
		if strings.Contains(errMsg, kw) {
			return true
		}
	}
	return false
}

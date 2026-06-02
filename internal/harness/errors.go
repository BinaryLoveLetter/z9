package harness

import (
	"net/http"
	"regexp"
	"strconv"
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

// ErrorMessage provides user-friendly error messages with actionable suggestions
// Reference: Claude Code's detailed error messages with next steps
type ErrorMessage struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Suggestion  string `json:"suggestion"`
	IsRetryable bool   `json:"is_retryable"`
}

// GetErrorMessage returns a user-friendly error message for the given error code
// Reference: Claude Code's error message design
func GetErrorMessage(code ErrorCode, isInteractive bool) ErrorMessage {
	switch code {
	case ErrContextOverflow:
		return ErrorMessage{
			Title:       "上下文过长",
			Description: "对话历史超过了模型的最大上下文窗口限制。",
			Suggestion:  "系统将自动压缩历史消息。如果问题持续，请开始新会话。",
			IsRetryable: true,
		}
	case ErrTokenLimit:
		return ErrorMessage{
			Title:       "输出超限",
			Description: "模型的输出超过了最大 token 限制。",
			Suggestion:  "系统将自动提升限制并重试。如果问题持续，请简化您的请求。",
			IsRetryable: true,
		}
	case ErrRateLimit:
		return ErrorMessage{
			Title:       "请求过于频繁",
			Description: "API 请求频率超过了服务限制。",
			Suggestion:  "请稍等片刻后重试。如果问题持续，考虑升级 API 套餐。",
			IsRetryable: true,
		}
	case ErrTimeout:
		return ErrorMessage{
			Title:       "请求超时",
			Description: "API 请求等待时间过长。",
			Suggestion:  "请检查网络连接后重试。如果问题持续，可能是服务端繁忙。",
			IsRetryable: true,
		}
	case ErrCancellation:
		return ErrorMessage{
			Title:       "操作已取消",
			Description: "用户取消了当前操作。",
			Suggestion:  "无需操作，您可以重新开始。",
			IsRetryable: false,
		}
	case ErrNetworkError:
		return ErrorMessage{
			Title:       "网络错误",
			Description: "无法连接到 API 服务。",
			Suggestion:  "请检查网络连接和 API 配置。如果使用代理，请确认代理设置正确。",
			IsRetryable: true,
		}
	case ErrAuthError:
		return ErrorMessage{
			Title:       "认证失败",
			Description: "API 密钥无效或已过期。",
			Suggestion:  "请检查 API Key 配置。可以在设置中更新 API Key。",
			IsRetryable: false,
		}
	default:
		return ErrorMessage{
			Title:       "未知错误",
			Description: "发生了意外错误。",
			Suggestion:  "请重试。如果问题持续，请查看日志获取详细信息。",
			IsRetryable: true,
		}
	}
}

// classifyError classifies an error into a structured error code
// Priority: HTTP status code > error type > string matching
func classifyError(statusCode int, errMsg string) ErrorCode {
	// 1. Check HTTP status codes first (most reliable)
	switch statusCode {
	case http.StatusTooManyRequests: // 429
		return ErrRateLimit
	case http.StatusRequestTimeout, http.StatusGatewayTimeout: // 408, 504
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

var httpStatusInErrorRE = regexp.MustCompile(`(?:API\s*(?:错误|error))\s*\((\d{3})\)`)

func extractHTTPStatusFromError(errMsg string) int {
	m := httpStatusInErrorRE.FindStringSubmatch(errMsg)
	if len(m) >= 2 {
		if code, err := strconv.Atoi(m[1]); err == nil && code >= 100 && code < 600 {
			return code
		}
	}
	return 0
}

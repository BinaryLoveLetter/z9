package harness

import "strings"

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

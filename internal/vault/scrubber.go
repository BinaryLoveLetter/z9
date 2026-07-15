package vault

import (
	"regexp"
	"strings"
)

// ============================================================================
// Secret Scrubber — 统一脱敏引擎
// 替代 web.go / harness.go / safety.go 中分散的脱敏正则
// ============================================================================

var (
	credentialRE = regexp.MustCompile(`(?i)\b([a-z0-9_.-]*(?:api[_-]?key|secret|token|password)[a-z0-9_.-]*)\b\s*[:=]\s*("[^"]*"|'[^']*'|[^\s,;]+)`)
	bearerRE     = regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/-]+=*`)
	keyRE        = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{8,}\b`)
	tokenPlanRE  = regexp.MustCompile(`(?i)\btp-[a-z0-9_-]{8,}\b`)
	ghpRE        = regexp.MustCompile(`\bghp_[A-Za-z0-9]{36}\b`)
	awsRE        = regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)
	passwordRE   = regexp.MustCompile(`(?i)(password|passwd|pwd)\s*[:=]\s*['"]?[^\s'"]{6,}['"]?`)
	tokenRE      = regexp.MustCompile(`(?i)(token|auth[_-]?token)\s*[:=]\s*['"]?[\w.-]{20,}['"]?`)
)

// ScrubSecrets 对文本进行脱敏，替换所有匹配的凭证模式
func ScrubSecrets(text string) string {
	text = credentialRE.ReplaceAllString(text, "$1=<redacted>")
	text = bearerRE.ReplaceAllString(text, "bearer <redacted>")
	text = keyRE.ReplaceAllString(text, "sk-<redacted>")
	text = tokenPlanRE.ReplaceAllString(text, "tp-<redacted>")
	text = ghpRE.ReplaceAllString(text, "ghp_<redacted>")
	text = awsRE.ReplaceAllString(text, "AKIA<redacted>")
	return text
}

// HasSecrets 检查文本是否包含凭证模式（不替换）
func HasSecrets(text string) bool {
	return credentialRE.MatchString(text) ||
		bearerRE.MatchString(text) ||
		keyRE.MatchString(text) ||
		tokenPlanRE.MatchString(text) ||
		ghpRE.MatchString(text) ||
		awsRE.MatchString(text) ||
		passwordRE.MatchString(text) ||
		tokenRE.MatchString(text)
}

// ScrubEventData 递归脱敏事件数据
func ScrubEventData(data any) any {
	switch d := data.(type) {
	case string:
		return ScrubSecrets(d)
	case map[string]any:
		out := make(map[string]any, len(d))
		for k, v := range d {
			out[k] = ScrubEventData(v)
		}
		return out
	case []any:
		out := make([]any, len(d))
		for i, v := range d {
			out[i] = ScrubEventData(v)
		}
		return out
	case []string:
		out := make([]string, len(d))
		for i, v := range d {
			out[i] = ScrubSecrets(v)
		}
		return out
	default:
		return d
	}
}

// ScrubMapValues 脱敏 map 中所有字符串值
func ScrubMapValues(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		if strings.Contains(strings.ToLower(k), "key") ||
			strings.Contains(strings.ToLower(k), "secret") ||
			strings.Contains(strings.ToLower(k), "token") ||
			strings.Contains(strings.ToLower(k), "password") ||
			strings.Contains(strings.ToLower(k), "auth") {
			out[k] = "<redacted>"
		} else {
			out[k] = ScrubSecrets(v)
		}
	}
	return out
}

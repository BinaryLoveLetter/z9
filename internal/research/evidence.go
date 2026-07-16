package research

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

type observedEvidence struct {
	CallID      string
	Source      string
	Domain      string
	LocatorText string
}

type observedResearch struct {
	Evidence   map[string]observedEvidence
	Submission *Submission
	Blockers   []string
}

func observeResearch(messages []types.Message) observedResearch {
	observed := observedResearch{Evidence: map[string]observedEvidence{}}
	calls := map[string]types.ToolCall{}
	currentBrowserSource := ""
	for _, message := range messages {
		for _, part := range message.Parts {
			switch value := part.(type) {
			case types.ToolCall:
				calls[value.ID] = value
			case types.ToolResult:
				call, ok := calls[value.ToolCallID]
				if !ok {
					continue
				}
				input := decodeToolInput(call.Input)
				name := strings.ToLower(strings.TrimSpace(call.Name))
				if !toolResultFailed(value) && isBrowserNavigate(name, input) {
					if source := evidenceSource(name, input, ""); source != "" && !strings.HasSuffix(source, "://observed") {
						currentBrowserSource = source
					}
				}
				if name == "research_report_submit" && !toolResultFailed(value) {
					if submission, err := ParseSubmissionInput(input); err == nil {
						copy := submission
						observed.Submission = &copy
					}
					continue
				}
				if blocker := researchBlocker(name, input, value); blocker != "" {
					observed.Blockers = append(observed.Blockers, blocker)
					continue
				}
				if toolResultFailed(value) || !isEvidenceTool(name, input) || !substantialEvidence(value.Content) {
					continue
				}
				source := evidenceSource(name, input, currentBrowserSource)
				observed.Evidence[call.ID] = observedEvidence{
					CallID:      call.ID,
					Source:      source,
					Domain:      evidenceDomain(source, name),
					LocatorText: researchEvidenceLocatorText(source, input, value.Content),
				}
			}
		}
	}
	return observed
}

func isEvidenceTool(name string, input map[string]any) bool {
	switch name {
	case "web_fetch":
		return true
	case "browser":
		switch strings.ToLower(stringValue(input["action"])) {
		case "read_page", "find", "screenshot_analyze":
			return true
		default:
			return false
		}
	case "mcp_call_tool":
		toolName := strings.ToLower(stringValue(input["tool"]))
		if toolName == "" {
			toolName = strings.ToLower(stringValue(input["tool_name"]))
		}
		return containsBrowserReadName(toolName)
	default:
		return strings.HasPrefix(name, "mcp_") && containsBrowserReadName(name)
	}
}

func isBrowserNavigate(name string, input map[string]any) bool {
	switch name {
	case "browser":
		return strings.EqualFold(stringValue(input["action"]), "navigate")
	case "mcp_call_tool":
		toolName := strings.ToLower(stringValue(input["tool"]))
		if toolName == "" {
			toolName = strings.ToLower(stringValue(input["tool_name"]))
		}
		return containsBrowserReadName(toolName) && strings.Contains(toolName, "navigate")
	default:
		return strings.HasPrefix(name, "mcp_") && containsBrowserReadName(name) && strings.Contains(name, "navigate")
	}
}

func containsBrowserReadName(name string) bool {
	if !containsBrowserToolName(name) {
		return false
	}
	for _, action := range []string{"snapshot", "evaluate", "read", "navigate"} {
		if strings.Contains(name, action) {
			return true
		}
	}
	return false
}

func containsBrowserToolName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.Contains(name, "browser") || strings.Contains(name, "chrome") || strings.Contains(name, "playwright")
}

func substantialEvidence(content string) bool {
	lower := strings.ToLower(strings.TrimSpace(withoutBrowserRecoveryMarkers(content)))
	if utf8.RuneCountInString(lower) < 20 {
		return false
	}
	for _, marker := range []string{
		"not yet implemented",
		"please use web_fetch",
		"placeholder",
		"page url: about:blank",
		"chrome://newtab",
		"target page, context or browser has been closed",
		"page crashed",
		"403 forbidden",
		"404 not found",
		"500 internal server error",
	} {
		if strings.Contains(lower, marker) {
			return false
		}
	}
	return true
}

func withoutBrowserRecoveryMarkers(content string) string {
	lines := strings.Split(content, "\n")
	filtered := lines[:0]
	for _, line := range lines {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "[alaric browser recovery:") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

func researchEvidenceLocatorText(source string, input map[string]any, content string) string {
	combined := strings.Join([]string{source, researchEvidenceInputLocatorText(input), withoutBrowserRecoveryMarkers(content)}, "\n")
	return normalizeEvidenceSearchText(vault.ScrubSecrets(combined))
}

func researchEvidenceInputLocatorText(input map[string]any) string {
	values := make([]string, 0, 6)
	for _, key := range []string{"target", "ref", "selector", "locator", "url"} {
		if value := strings.TrimSpace(stringValue(input[key])); value != "" {
			values = append(values, value)
		}
	}
	if arguments, ok := input["arguments"].(map[string]any); ok {
		if value := researchEvidenceInputLocatorText(arguments); value != "" {
			values = append(values, value)
		}
	}
	return strings.Join(values, "\n")
}

func normalizeEvidenceSearchText(value string) string {
	return strings.ToLower(withoutSampleFormatCharacters(value))
}

func researchBlocker(name string, input map[string]any, result types.ToolResult) string {
	if !isBrowserTool(name, input) {
		return ""
	}
	text := strings.ToLower(strings.TrimSpace(result.Error + " " + result.Content))
	for _, marker := range []string{"slider", "captcha", "verification required", "login required", "access denied", "滑块", "验证码", "需要登录", "权限不足"} {
		if strings.Contains(text, marker) {
			return truncateSafe(vault.ScrubSecrets(strings.TrimSpace(result.Error+" "+result.Content)), 180)
		}
	}
	return ""
}

func isBrowserTool(name string, input map[string]any) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "browser" {
		return true
	}
	if name == "mcp_call_tool" {
		toolName := stringValue(input["tool"])
		if toolName == "" {
			toolName = stringValue(input["tool_name"])
		}
		return containsBrowserToolName(toolName)
	}
	return containsBrowserToolName(name)
}

func evidenceSource(name string, input map[string]any, currentBrowserSource string) string {
	if rawURL := stringValue(input["url"]); rawURL != "" {
		if source, _ := safeResearchURL(rawURL); source != "" {
			return source
		}
	}
	if arguments, ok := input["arguments"].(map[string]any); ok {
		if source, _ := safeResearchURL(stringValue(arguments["url"])); source != "" {
			return source
		}
	}
	if currentBrowserSource != "" {
		return currentBrowserSource
	}
	return name + "://observed"
}

func evidenceDomain(source, fallback string) string {
	parsed, err := url.Parse(source)
	if err == nil && parsed.Hostname() != "" {
		return strings.ToLower(parsed.Hostname())
	}
	return strings.ToLower(fallback)
}

func safeResearchURL(raw string) (string, string) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", ""
	}
	parsed.User = nil
	parsed.RawQuery = ""
	parsed.Fragment = ""
	parsed.RawFragment = ""
	return parsed.String(), strings.ToLower(parsed.Hostname())
}

func decodeToolInput(raw json.RawMessage) map[string]any {
	input := map[string]any{}
	_ = json.Unmarshal(raw, &input)
	return input
}

func toolResultFailed(result types.ToolResult) bool {
	return result.IsError || strings.TrimSpace(result.Error) != ""
}

func stringValue(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

func truncateSafe(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

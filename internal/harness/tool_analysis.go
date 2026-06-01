package harness

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/executor"
)

func hasBuildErrors(results map[string]*executor.ToolTaskResult) bool {
	for _, r := range orderedToolResults(results) {
		content := toolResultContent(r)
		if strings.Contains(content, "syntax error") ||
			strings.Contains(content, "cannot find package") ||
			strings.Contains(content, "imported and not used") ||
			strings.Contains(content, "declared and not used") ||
			(strings.Contains(content, ".go:") && strings.Contains(content, "error")) ||
			strings.Contains(content, "undefined:") {
			return true
		}
	}
	return false
}

func extractBuildErrors(results map[string]*executor.ToolTaskResult) string {
	for _, r := range orderedToolResults(results) {
		content := toolResultContent(r)
		var errors []string
		lines := strings.Split(content, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.Contains(line, ".go:") &&
				(strings.Contains(line, "error") || strings.Contains(line, "undefined") ||
					strings.Contains(line, "cannot") || strings.Contains(line, "not used")) {
				errors = append(errors, line)
				if len(errors) >= 10 {
					break
				}
			}
		}
		if len(errors) > 0 {
			return strings.Join(errors, "\n")
		}
	}
	return ""
}

func analyzeToolOutputs(results map[string]*executor.ToolTaskResult) string {
	var insights []string

	for _, r := range orderedToolResults(results) {
		content := toolResultContent(r)
		if content == "" {
			continue
		}

		if strings.Contains(content, "--- FAIL") || strings.Contains(content, "--- PASS") {
			analysis := parseGoTestOutput(content)
			if analysis != "" {
				insights = append(insights, analysis)
			}
		}

		if strings.Contains(content, "cannot find package") ||
			strings.Contains(content, "undefined:") ||
			strings.Contains(content, "syntax error") {
			lines := strings.Split(content, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.Contains(line, ".go:") &&
					(strings.Contains(line, "error") || strings.Contains(line, "undefined") || strings.Contains(line, "cannot")) {
					insights = append(insights, "Build error: "+line)
				}
			}
		}

		if strings.Contains(content, ".go:") &&
			(strings.Contains(content, "warning") || strings.Contains(content, "vet:")) {
			lines := strings.Split(content, "\n")
			count := 0
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.Contains(line, ".go:") && count < 5 {
					insights = append(insights, "Lint: "+line)
					count++
				}
			}
		}

		if strings.Contains(content, "panic:") {
			lines := strings.Split(content, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "panic:") {
					insights = append(insights, "Panic detected: "+line)
					break
				}
			}
		}
	}

	if len(insights) == 0 {
		return ""
	}

	result := "Key findings:\n"
	for i, insight := range insights {
		if i >= 8 {
			result += fmt.Sprintf("  ... and %d more issues\n", len(insights)-8)
			break
		}
		result += "  - " + insight + "\n"
	}
	return result
}

func orderedToolResults(results map[string]*executor.ToolTaskResult) []*executor.ToolTaskResult {
	ids := make([]string, 0, len(results))
	for id, r := range results {
		if r == nil {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)

	ordered := make([]*executor.ToolTaskResult, 0, len(ids))
	for _, id := range ids {
		ordered = append(ordered, results[id])
	}
	return ordered
}

func toolResultContent(r *executor.ToolTaskResult) string {
	if r == nil {
		return ""
	}
	if r.Result.Content != "" {
		return r.Result.Content
	}
	if r.Result.Error != "" {
		return r.Result.Error
	}
	if r.Error != nil {
		return r.Error.Error()
	}
	return ""
}

func parseGoTestOutput(content string) string {
	var failedTests []string
	var failedPkgs []string
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "--- FAIL:") {
			failedTests = append(failedTests, line)
		}
		if strings.HasPrefix(line, "FAIL\t") || strings.HasPrefix(line, "FAIL ") {
			failedPkgs = append(failedPkgs, line)
		}
	}

	if len(failedTests) == 0 && len(failedPkgs) == 0 {
		return ""
	}

	summary := "Go test results:\n"
	for _, ft := range failedTests {
		summary += fmt.Sprintf("  %s\n", ft)
	}
	for _, fp := range failedPkgs {
		if !strings.Contains(summary, fp) {
			summary += fmt.Sprintf("  %s\n", fp)
		}
	}
	if len(failedTests) > 0 {
		summary += fmt.Sprintf("  → %d tests failed, review the test output above for details\n", len(failedTests))
	}
	return summary
}

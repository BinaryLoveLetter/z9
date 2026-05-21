package harness

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/executor"
)

func buildToolSummaryBody(turnCount int, results map[string]*executor.ToolTaskResult) (string, string, string) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Turn %d tool results:\n", turnCount))

	var testCmd string
	var testOutput string
	for _, r := range results {
		content := r.Result.Content
		status := "ok"
		if r.Result.IsError {
			status = "failed: " + r.Result.Error
		}
		if len(content) > 500 {
			content = content[:500] + "..."
		}
		sb.WriteString(fmt.Sprintf("- [%s] %s\n  %s\n", r.CallID, status, content))
		if strings.Contains(content, "--- FAIL") || strings.Contains(content, "--- PASS") ||
			strings.Contains(content, "FAIL\t") {
			testOutput = r.Result.Content
			testCmd = "go test"
		}
	}

	analysis := analyzeToolOutputs(results)
	if analysis != "" {
		sb.WriteString("\n[Analysis]\n")
		sb.WriteString(analysis)
	}

	return sb.String(), testCmd, testOutput
}

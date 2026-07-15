package tools

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestResearchReportSubmitValidatesStructuredPayload(t *testing.T) {
	tool := NewResearchReportSubmitTool()
	valid := map[string]any{
		"coverage":        []any{map[string]any{"area": "market", "summary": "covered", "evidence_refs": []any{"fetch-1"}}},
		"facts":           []any{map[string]any{"statement": "fact", "evidence_refs": []any{"fetch-1"}}},
		"inferences":      []any{map[string]any{"statement": "inference", "evidence_refs": []any{"fetch-1"}}},
		"missing_data":    []any{"private-secret-missing"},
		"synthesis":       "private-secret-synthesis",
		"recommendations": []any{map[string]any{"type": "action", "action": "do this", "rationale": "because", "evidence_refs": []any{"fetch-1"}}},
	}
	result, err := tool.Execute(context.Background(), valid, types.ToolContext{CallID: "report-1"})
	if err != nil || result.IsError {
		t.Fatalf("valid report rejected: result=%#v err=%v", result, err)
	}
	if !strings.Contains(result.Content, `"accepted":true`) {
		t.Fatalf("acknowledgement missing: %q", result.Content)
	}
	if strings.Contains(result.Content, "private-secret") {
		t.Fatalf("tool echoed sensitive report content: %q", result.Content)
	}

	invalid := map[string]any{"coverage": []any{}, "synthesis": "only prose"}
	result, err = tool.Execute(context.Background(), invalid, types.ToolContext{CallID: "report-2"})
	if err != nil {
		t.Fatalf("invalid report returned execution error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("invalid report was accepted: %#v", result)
	}
}

func TestResearchReportSubmitDoesNotExposeRawRuntimePayload(t *testing.T) {
	input := map[string]any{
		"facts":     []any{map[string]any{"statement": "token=private-secret", "evidence_refs": []any{"fetch-1"}}},
		"synthesis": "private-secret",
	}
	safe := safeToolRuntimeInput("research_report_submit", input)
	if strings.Contains(strings.TrimSpace(strings.Join([]string{toString(safe["facts"]), toString(safe["synthesis"])}, " ")), "private-secret") {
		t.Fatalf("runtime payload was not redacted: %#v", safe)
	}
}

func TestBuiltinToolsIncludeResearchReportSubmitExactlyOnce(t *testing.T) {
	count := 0
	for _, tool := range BuiltinTools(t.TempDir()) {
		if tool.Info().Name == "research_report_submit" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("research_report_submit count = %d", count)
	}
}

func toString(value any) string {
	return fmt.Sprint(value)
}

package tools

import (
	"context"
	"encoding/json"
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
	var acknowledgement map[string]any
	if err := json.Unmarshal([]byte(result.Content), &acknowledgement); err != nil {
		t.Fatalf("acknowledgement is not valid JSON: %v", err)
	}
	if completionValidated, ok := acknowledgement["completion_validated"].(bool); !ok || completionValidated {
		t.Fatalf("acknowledgement must say shape acceptance is not completion validation: %#v", acknowledgement)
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

func TestResearchReportSubmitDescribesEntityCompletionContract(t *testing.T) {
	info := NewResearchReportSubmitTool().Info()
	for _, required := range []string{
		"profile",
		"content_samples",
		"performance_patterns",
		"audience",
		"next_content",
		"at least 5 distinct content samples",
		"higher number",
		"current task run, including its continuation attempts",
	} {
		if !strings.Contains(info.Description, required) {
			t.Fatalf("tool description missing %q: %s", required, info.Description)
		}
	}

	parameterDescriptions := map[string]string{}
	for _, parameter := range info.Parameters {
		parameterDescriptions[parameter.Name] = parameter.Description
	}
	coverageDescription := parameterDescriptions["coverage"]
	for _, required := range []string{"{area, summary, evidence_refs}", "profile", "content_samples", "performance_patterns", "audience", "next_content"} {
		if !strings.Contains(coverageDescription, required) {
			t.Fatalf("coverage description missing %q: %s", required, coverageDescription)
		}
	}
	samplesDescription := parameterDescriptions["samples"]
	for _, required := range []string{"{title, observation, stable_id, permalink, evidence_locator, evidence_refs}", "至少 5 个不同作品", "更高", "<evidence_ref>#<locator>"} {
		if !strings.Contains(samplesDescription, required) {
			t.Fatalf("samples description missing %q: %s", required, samplesDescription)
		}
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

func TestResearchReportSubmitRejectsUnknownAndMalformedNestedContent(t *testing.T) {
	tool := NewResearchReportSubmitTool()
	unknown := validResearchSubmissionInput()
	unknown["raw_page"] = "PRIVATE_PAGE_CONTENT"
	result, err := tool.Execute(context.Background(), unknown, types.ToolContext{CallID: "report-unknown"})
	if err != nil {
		t.Fatalf("unknown-field report returned execution error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("unknown top-level field was accepted: %#v", result)
	}

	malformed := validResearchSubmissionInput()
	malformed["coverage"] = []any{map[string]any{
		"area": "", "summary": "", "evidence_refs": []any{},
	}}
	result, err = tool.Execute(context.Background(), malformed, types.ToolContext{CallID: "report-malformed"})
	if err != nil {
		t.Fatalf("malformed report returned execution error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("malformed nested content was accepted: %#v", result)
	}
}

func validResearchSubmissionInput() map[string]any {
	return map[string]any{
		"coverage":        []any{map[string]any{"area": "market", "summary": "covered", "evidence_refs": []any{"fetch-1"}}},
		"facts":           []any{map[string]any{"statement": "fact", "evidence_refs": []any{"fetch-1"}}},
		"inferences":      []any{map[string]any{"statement": "inference", "evidence_refs": []any{"fetch-1"}}},
		"missing_data":    []any{"private data is unavailable"},
		"synthesis":       "cross-source synthesis",
		"recommendations": []any{map[string]any{"type": "action", "action": "do this", "rationale": "because", "evidence_refs": []any{"fetch-1"}}},
	}
}

func toString(value any) string {
	return fmt.Sprint(value)
}

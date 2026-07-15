package app

import (
	"testing"

	"github.com/alaric-ai/alaric/internal/release"
)

func TestWebEvidenceGatePassesWhenRequiredEvidencePresent(t *testing.T) {
	report := map[string]any{
		"summary": "done",
		"validation": map[string]any{
			"status": "passed",
		},
		"changed_files": []map[string]any{{"path": "main.go"}},
	}
	gate := webEvidenceGateForReport(map[string]any{
		"capability_plan": webCapabilityPlan{Evidence: []string{"final_report", "validation_summary", "git_diff", "changed_files"}},
	}, report)

	if gate.Status != "passed" || len(gate.Missing) != 0 {
		t.Fatalf("gate = %#v", gate)
	}
}

func TestWebEvidenceGateMarksMissingValidation(t *testing.T) {
	report := map[string]any{
		"summary":    "done",
		"validation": map[string]any{"status": "not_run"},
	}
	gate := webEvidenceGateForReport(map[string]any{
		"capability_plan": webCapabilityPlan{Evidence: []string{"final_report", "validation_summary"}},
	}, report)

	if gate.Status != "missing" || !containsString(gate.Missing, "validation_summary") {
		t.Fatalf("gate = %#v", gate)
	}
}

func TestWebEvidenceGateAcceptsCapabilityStatusForGitHubEvidence(t *testing.T) {
	report := map[string]any{
		"summary":           "done",
		"capability_status": map[string]any{"github": "available"},
	}
	gate := webEvidenceGateForReport(map[string]any{
		"capability_plan": map[string]any{"evidence": []any{"final_report", "github_status"}},
	}, report)

	if gate.Status != "passed" {
		t.Fatalf("gate = %#v", gate)
	}
}

func TestWebFinalReportAddsEvidenceGateRisks(t *testing.T) {
	pr := &pollRequest{
		sessionID: "session-1",
		requestID: "req-1",
		runID:     "run-1",
		metadata: map[string]any{
			"capability_plan": webCapabilityPlan{Evidence: []string{"final_report", "validation_summary"}},
		},
	}
	evt := webFinalReportEvent(pr, "done", release.Checklist{}, 0, "")
	data, _ := evt["data"].(map[string]any)
	gate, ok := data["evidence_gate"].(webEvidenceGateResult)
	if !ok {
		t.Fatalf("evidence gate missing: %#v", data)
	}
	if gate.Status != "missing" || !containsString(gate.Missing, "validation_summary") {
		t.Fatalf("gate = %#v", gate)
	}
	risks, _ := data["remaining_risks"].([]string)
	if !containsString(risks, "缺少任务证据：validation_summary") {
		t.Fatalf("remaining risks missing evidence warning: %#v", risks)
	}
}

func TestWebEvidenceGateEnforcesAllResearchCriteria(t *testing.T) {
	metadata := map[string]any{
		"research_contract": map[string]any{"profile": "entity_analysis"},
		"capability_plan":   webCapabilityPlan{Evidence: []string{"final_report"}},
	}
	report := map[string]any{
		"summary": "account analysis",
		"research_assessment": map[string]any{
			"criteria": map[string]any{
				"coverage":        map[string]any{"passed": true},
				"evidence":        map[string]any{"passed": true},
				"synthesis":       map[string]any{"passed": true},
				"recommendations": map[string]any{"passed": false, "gaps": []string{"缺少下一条内容建议"}},
			},
		},
	}

	gate := webEvidenceGateForReport(metadata, report)
	if gate.Status != "missing" || !containsString(gate.Missing, "research_recommendations") {
		t.Fatalf("research recommendation gap did not fail the evidence gate: %#v", gate)
	}
	for _, required := range []string{"research_coverage", "research_evidence", "research_synthesis", "research_recommendations"} {
		found := false
		for _, item := range gate.Items {
			if item.ID == required {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("research evidence gate missing %s: %#v", required, gate)
		}
	}

	recommendations := webAuditMap(webAuditMap(report["research_assessment"])["criteria"])["recommendations"].(map[string]any)
	recommendations["passed"] = true
	gate = webEvidenceGateForReport(metadata, report)
	if gate.Status != "passed" || len(gate.Missing) != 0 {
		t.Fatalf("all passed research criteria should pass the evidence gate: %#v", gate)
	}
}

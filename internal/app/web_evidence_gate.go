package app

import (
	"fmt"
	"strings"
)

type webEvidenceGateResult struct {
	Status  string                `json:"status"`
	Items   []webEvidenceGateItem `json:"items"`
	Missing []string              `json:"missing,omitempty"`
}

type webEvidenceGateItem struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

func webEvidenceGateForReport(metadata map[string]any, report map[string]any) webEvidenceGateResult {
	required := webEvidenceGateRequired(metadata)
	if len(required) == 0 {
		required = []string{"final_report"}
	}
	out := webEvidenceGateResult{Status: "passed", Items: make([]webEvidenceGateItem, 0, len(required))}
	for _, id := range required {
		item := webEvidenceGateCheck(id, report)
		out.Items = append(out.Items, item)
		if item.Status == "missing" {
			out.Missing = append(out.Missing, id)
		}
	}
	if len(out.Missing) > 0 {
		out.Status = "missing"
	}
	return out
}

func webEvidenceGateRequired(metadata map[string]any) []string {
	if len(metadata) == 0 {
		return nil
	}
	required := []string{}
	plan, ok := metadata["capability_plan"].(webCapabilityPlan)
	if ok {
		required = append(required, plan.Evidence...)
	} else if planMap, mapOK := metadata["capability_plan"].(map[string]any); mapOK {
		required = append(required, webEvidenceGateStringList(planMap["evidence"])...)
	}
	if contract := webAuditMap(metadata["research_contract"]); len(contract) > 0 {
		required = append(required,
			"research_coverage",
			"research_evidence",
			"research_synthesis",
			"research_recommendations",
		)
	}
	return uniqueStrings(required)
}

func webEvidenceGateStringList(raw any) []string {
	switch v := raw.(type) {
	case []string:
		return uniqueStrings(v)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, fmt.Sprint(item))
		}
		return uniqueStrings(out)
	default:
		return nil
	}
}

func webEvidenceGateCheck(id string, report map[string]any) webEvidenceGateItem {
	id = strings.TrimSpace(id)
	item := webEvidenceGateItem{ID: id, Status: "missing"}
	if strings.HasPrefix(id, "research_") {
		return webEvidenceGateResearchCriterion(id, report)
	}
	switch id {
	case "final_report":
		if strings.TrimSpace(fmt.Sprint(report["summary"])) != "" {
			item.Status = "present"
			item.Message = "final report summary is present"
		}
	case "validation_summary":
		status := webEvidenceGateValidationStatus(report["validation"])
		if status != "" && status != "not_run" && status != "unknown" {
			item.Status = "present"
			item.Message = "validation status: " + status
		} else {
			item.Message = "validation summary is missing or not run"
		}
	case "git_diff", "changed_files":
		if webEvidenceGateHasChangedFiles(report["changed_files"]) {
			item.Status = "present"
			item.Message = "changed files are present"
		} else {
			item.Message = "changed file evidence is missing"
		}
	case "github_status":
		if webEvidenceGateHasGitHubStatus(report) {
			item.Status = "present"
			item.Message = "GitHub status evidence is present"
		} else {
			item.Message = "GitHub status evidence is missing"
		}
	default:
		item.Status = "not_required"
		item.Message = "evidence type is not enforced yet"
	}
	return item
}

func webEvidenceGateResearchCriterion(id string, report map[string]any) webEvidenceGateItem {
	item := webEvidenceGateItem{ID: id, Status: "missing", Message: "research assessment is missing"}
	dimension := strings.TrimPrefix(id, "research_")
	assessment := webAuditMap(report["research_assessment"])
	criteria := webAuditMap(assessment["criteria"])
	criterion := webAuditMap(criteria[dimension])
	if len(criterion) == 0 {
		return item
	}
	if passed, _ := criterion["passed"].(bool); passed {
		item.Status = "present"
		item.Message = "research criterion passed: " + dimension
		return item
	}
	if gaps := webFinalReportStringSlice(criterion["gaps"]); len(gaps) > 0 {
		item.Message = truncateForWebEvent(webRuntimeLogMessage(gaps[0]), 180)
	} else if summary := webAuditSafeString(criterion["summary"], 180); summary != "" {
		item.Message = summary
	} else {
		item.Message = "research criterion did not pass: " + dimension
	}
	return item
}

func webEvidenceGateValidationStatus(raw any) string {
	data, _ := raw.(map[string]any)
	if len(data) == 0 {
		return ""
	}
	status := strings.TrimSpace(fmt.Sprint(data["status"]))
	if status == "<nil>" {
		return ""
	}
	return status
}

func webEvidenceGateHasChangedFiles(raw any) bool {
	switch v := raw.(type) {
	case []map[string]any:
		return len(v) > 0
	case []any:
		return len(v) > 0
	default:
		return false
	}
}

func webEvidenceGateHasGitHubStatus(report map[string]any) bool {
	if _, ok := report["github_status"]; ok {
		return true
	}
	gate, _ := report["capability_status"].(map[string]any)
	if strings.TrimSpace(fmt.Sprint(gate["github"])) != "" && fmt.Sprint(gate["github"]) != "<nil>" {
		return true
	}
	return false
}

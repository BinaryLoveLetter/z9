package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/research"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/google/uuid"
)

const webResearchMessageBoundaryMetadataKey = "research_message_boundary_id"

type webResearchContinuation func(
	ctx context.Context,
	messages []types.Message,
	attempt int,
	assessment research.Assessment,
) ([]types.Message, harness.RunStats, error)

func configureWebResearchObservationBudget(runner webHarnessRunner, metadata map[string]any) {
	if runner == nil {
		return
	}
	contract, enabled := webResearchContract(metadata)
	if !enabled || contract.MaxObservations <= 0 {
		return
	}
	runner.SetResearchObservationBudget(contract.MaxObservations)
}

func completeWebResearch(
	ctx context.Context,
	metadata map[string]any,
	messages []types.Message,
	stats harness.RunStats,
	continueRun webResearchContinuation,
) ([]types.Message, harness.RunStats, research.Assessment, int, bool, error) {
	contract, enabled := webResearchContract(metadata)
	if !enabled {
		return messages, stats, research.Assessment{}, 0, false, nil
	}

	currentRunMessages := webResearchCurrentRunMessages(metadata, messages)
	assessment := research.Evaluate(contract, currentRunMessages)
	retryCount := 0
	for attempts := 1; !assessment.Passed && assessment.Status != research.StatusBlocked && attempts < contract.MaxAttempts; attempts++ {
		if continueRun == nil {
			break
		}
		retryCount++
		retryMessages := append(append([]types.Message(nil), messages...), types.Message{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: research.ContinuationPrompt(contract, assessment, currentRunMessages)}},
		})
		nextMessages, nextStats, err := continueRun(ctx, retryMessages, retryCount, assessment)
		stats = combineWebHarnessRunStats(stats, nextStats)
		if len(nextMessages) > 0 {
			messages = nextMessages
		}
		if err != nil {
			attachWebResearchAssessment(metadata, contract, assessment)
			return messages, stats, assessment, retryCount, true, err
		}
		currentRunMessages = webResearchCurrentRunMessages(metadata, messages)
		assessment = research.Evaluate(contract, currentRunMessages)
	}

	attachWebResearchAssessment(metadata, contract, assessment)
	return messages, stats, assessment, retryCount, true, nil
}

func attachWebResearchMessageBoundary(plan *webStartPlan) {
	if plan == nil || len(plan.metadata) == 0 || len(webAuditMap(plan.metadata["research_contract"])) == 0 {
		return
	}
	boundaryID := uuid.NewString()
	for index := len(plan.messages) - 1; index >= 0; index-- {
		if plan.messages[index].Role != types.RoleUser {
			continue
		}
		plan.messages[index].ID = boundaryID
		plan.metadata[webResearchMessageBoundaryMetadataKey] = boundaryID
		return
	}
}

func webResearchCurrentRunMessages(metadata map[string]any, messages []types.Message) []types.Message {
	rawBoundaryID, declared := metadata[webResearchMessageBoundaryMetadataKey]
	if !declared {
		return messages
	}
	boundaryID, ok := rawBoundaryID.(string)
	boundaryID = strings.TrimSpace(boundaryID)
	if !ok || boundaryID == "" {
		return nil
	}
	for index := len(messages) - 1; index >= 0; index-- {
		if messages[index].ID == boundaryID {
			return messages[index:]
		}
	}
	return nil
}

func webResearchContract(metadata map[string]any) (research.Contract, bool) {
	if len(metadata) == 0 {
		return research.Contract{}, false
	}
	raw := webAuditMap(metadata["research_contract"])
	if len(raw) == 0 {
		return research.Contract{}, false
	}
	profile := research.Profile(strings.TrimSpace(fmt.Sprint(raw["profile"])))
	var contract research.Contract
	switch profile {
	case research.ProfileEntityAnalysis:
		contract = research.InferContract("账号分析")
	case research.ProfileGeneralResearch:
		contract = research.InferContract("通用调研")
	default:
		return research.Contract{}, false
	}
	contract.MinSources = webResearchContractInt(raw, "min_sources", contract.MinSources, 0, 20)
	contract.MinEvidence = webResearchContractInt(raw, "min_evidence", contract.MinEvidence, 0, 100)
	contract.MinCoverage = webResearchContractInt(raw, "min_coverage", contract.MinCoverage, 0, 20)
	contract.MinSamples = webResearchContractInt(raw, "min_samples", contract.MinSamples, 0, 100)
	contract.MinRecommendations = webResearchContractInt(raw, "min_recommendations", contract.MinRecommendations, 0, 20)
	contract.MaxObservations = webResearchContractInt(raw, "max_observations", contract.MaxObservations, 1, 240)
	contract.MaxAttempts = webResearchContractInt(raw, "max_attempts", contract.MaxAttempts, 1, 3)
	return contract, true
}

func webResearchContractInt(raw map[string]any, key string, fallback, minimum, maximum int) int {
	value, ok := webFinalReportInt(raw[key])
	if !ok || value < minimum || value > maximum {
		return fallback
	}
	return value
}

func attachWebResearchAssessment(metadata map[string]any, contract research.Contract, assessment research.Assessment) {
	if metadata == nil {
		return
	}
	metadata["research_assessment"] = webResearchAssessmentMetadata(contract, assessment)
	metadata["research_completion_failed"] = !assessment.Passed
}

func webResearchAssessmentMetadata(contract research.Contract, assessment research.Assessment) map[string]any {
	payload := assessment.Metadata()
	payload["target_sample_count"] = contract.MinSamples
	payload["observed_sample_count"] = assessment.SampleCount
	payload["unique_sample_count"] = assessment.UniqueSampleCount
	required := make([]string, 0, len(contract.RequiredDimensions))
	completed := make([]string, 0, len(contract.RequiredDimensions))
	missing := make([]string, 0, len(contract.RequiredDimensions))
	for _, dimension := range contract.RequiredDimensions {
		name := string(dimension)
		required = append(required, name)
		if assessment.Criteria[dimension].Passed {
			completed = append(completed, name)
		} else {
			missing = append(missing, name)
		}
	}
	payload["required_dimension_count"] = len(required)
	payload["completed_dimension_count"] = len(completed)
	payload["required_deliverables"] = required
	payload["completed_deliverables"] = completed
	payload["missing_deliverables"] = missing
	payload["missing_evidence"] = append([]string(nil), assessment.Criteria[research.DimensionEvidence].Gaps...)
	payload["next_action"] = webResearchNextAction(assessment)
	if len(assessment.Blockers) > 0 {
		payload["blockers"] = []string{"浏览器登录、验证码或访问权限阻断了研究读取"}
	}
	return payload
}

func webResearchNextAction(assessment research.Assessment) string {
	switch assessment.Status {
	case research.StatusPassed:
		return "研究完成契约已满足，可进入人工复核。"
	case research.StatusBlocked:
		return "请先在真实浏览器完成登录或验证，再从当前任务继续。"
	default:
		if len(assessment.Gaps) > 0 {
			return "继续补齐研究缺口：" + truncateForWebEvent(assessment.Gaps[0], 160)
		}
		return "继续取得有效页面证据并重新提交结构化研究报告。"
	}
}

func webResearchAssessmentEvent(metadata map[string]any) map[string]any {
	assessment := webAuditMap(metadata["research_assessment"])
	if len(assessment) == 0 {
		return nil
	}
	return map[string]any{"event": "research_assessment", "data": assessment}
}

func webResearchRetryEvent(attempt int, assessment research.Assessment) map[string]any {
	if attempt <= 0 {
		return nil
	}
	return map[string]any{
		"event": "research_retry",
		"data": map[string]any{
			"attempt": attempt,
			"reason":  "research_contract_incomplete",
			"gaps":    append([]string(nil), assessment.Gaps...),
		},
	}
}

func webResearchCompletionState(metadata map[string]any) (string, string, bool) {
	assessment := webAuditMap(metadata["research_assessment"])
	if len(assessment) == 0 || !boolMetadata(metadata, "research_completion_failed") {
		return "", "", false
	}
	status := strings.TrimSpace(fmt.Sprint(assessment["status"]))
	switch status {
	case string(research.StatusBlocked):
		return status, "浏览器登录或验证阻断了研究读取", true
	case string(research.StatusIncomplete):
		message := "研究完成契约仍有缺口"
		if gaps := webFinalReportStringSlice(assessment["gaps"]); len(gaps) > 0 {
			message += "：" + truncateForWebEvent(gaps[0], 160)
		}
		return status, message, true
	default:
		return string(research.StatusIncomplete), "研究完成契约仍未满足", true
	}
}

func webResearchBlocked(metadata map[string]any) bool {
	status, _, failed := webResearchCompletionState(metadata)
	return failed && status == string(research.StatusBlocked)
}

func webFinalReportResearchAssessment(metadata map[string]any) map[string]any {
	raw := webAuditMap(metadata["research_assessment"])
	if len(raw) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"profile", "status", "next_action"} {
		if value := webAuditSafeString(raw[key], 220); value != "" {
			out[key] = value
		}
	}
	for _, key := range []string{"passed", "submission_found"} {
		if value, ok := raw[key].(bool); ok {
			out[key] = value
		}
	}
	for _, key := range []string{
		"source_count", "evidence_count", "sample_count", "target_sample_count", "observed_sample_count",
		"unique_sample_count", "required_dimension_count", "completed_dimension_count",
	} {
		if value, ok := webFinalReportInt(raw[key]); ok && value >= 0 {
			out[key] = value
		}
	}
	for _, key := range []string{
		"required_deliverables", "completed_deliverables", "missing_deliverables", "missing_evidence", "gaps", "blockers",
	} {
		if values := webSafeResearchStringSlice(raw[key], 12); len(values) > 0 {
			out[key] = values
		}
	}
	criteria := map[string]any{}
	rawCriteria := webAuditMap(raw["criteria"])
	for _, dimension := range []research.Dimension{
		research.DimensionCoverage,
		research.DimensionEvidence,
		research.DimensionSynthesis,
		research.DimensionRecommendations,
	} {
		criterion := webAuditMap(rawCriteria[string(dimension)])
		if len(criterion) == 0 {
			continue
		}
		item := map[string]any{}
		if passed, ok := criterion["passed"].(bool); ok {
			item["passed"] = passed
		}
		if summary := webAuditSafeString(criterion["summary"], 180); summary != "" {
			item["summary"] = summary
		}
		if gaps := webSafeResearchStringSlice(criterion["gaps"], 6); len(gaps) > 0 {
			item["gaps"] = gaps
		}
		criteria[string(dimension)] = item
	}
	if len(criteria) > 0 {
		out["criteria"] = criteria
	}
	return out
}

func webSafeResearchStringSlice(raw any, limit int) []string {
	values := webFinalReportStringSlice(raw)
	out := make([]string, 0, min(len(values), limit))
	for _, value := range values {
		if len(out) >= limit {
			break
		}
		if safe := webAuditSafeString(value, 220); safe != "" {
			out = append(out, safe)
		}
	}
	return out
}

func webFinalReportRisksWithResearch(raw any, assessment map[string]any) []string {
	risks := webFinalReportStringSlice(raw)
	for _, gap := range webFinalReportStringSlice(assessment["gaps"]) {
		if len(risks) >= webFinalReportRiskLimit {
			break
		}
		risks = append(risks, "研究缺口："+gap)
	}
	return uniqueStrings(risks)
}

func webFinalReportNextStepsWithResearch(raw any, assessment map[string]any) []string {
	steps := webFinalReportStringSlice(raw)
	if nextAction := webAuditSafeString(assessment["next_action"], 220); nextAction != "" {
		steps = append([]string{nextAction}, steps...)
	}
	return uniqueStrings(steps)
}

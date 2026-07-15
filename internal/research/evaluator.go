package research

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/alaric-ai/alaric/internal/types"
)

func Evaluate(contract Contract, messages []types.Message) Assessment {
	observed := observeResearch(messages)
	assessment := Assessment{
		Profile:         contract.Profile,
		Status:          StatusIncomplete,
		SubmissionFound: observed.Submission != nil,
		EvidenceCount:   len(observed.Evidence),
		Criteria:        make(map[Dimension]CriterionAssessment, len(contract.RequiredDimensions)),
		Blockers:        uniqueStrings(observed.Blockers),
	}
	domains := map[string]struct{}{}
	sources := map[string]struct{}{}
	for _, evidence := range observed.Evidence {
		if evidence.Domain != "" {
			domains[evidence.Domain] = struct{}{}
		}
		if evidence.Source != "" {
			sources[evidence.Source] = struct{}{}
		}
	}
	assessment.SourceCount = len(domains)
	for source := range sources {
		assessment.Sources = append(assessment.Sources, source)
	}
	sort.Strings(assessment.Sources)

	if observed.Submission == nil {
		for _, dimension := range contract.RequiredDimensions {
			assessment.Criteria[dimension] = CriterionAssessment{Summary: "未提交结构化研究报告", Gaps: []string{"调用 research_report_submit"}}
		}
		assessment.Gaps = []string{"缺少 research_report_submit 结构化提交"}
		if assessment.EvidenceCount == 0 && len(assessment.Blockers) > 0 {
			assessment.Status = StatusBlocked
		}
		return assessment
	}

	submission := *observed.Submission
	assessment.SampleCount = len(submission.Samples)
	assessment.Criteria[DimensionCoverage] = evaluateCoverage(contract, submission, observed.Evidence)
	assessment.Criteria[DimensionEvidence] = evaluateEvidence(contract, submission, observed.Evidence, assessment.SourceCount)
	assessment.Criteria[DimensionSynthesis] = evaluateSynthesis(submission, observed.Evidence)
	assessment.Criteria[DimensionRecommendations] = evaluateRecommendations(contract, submission, observed.Evidence)
	assessment.Passed = true
	for _, dimension := range contract.RequiredDimensions {
		criterion := assessment.Criteria[dimension]
		if criterion.Passed {
			continue
		}
		assessment.Passed = false
		for _, gap := range criterion.Gaps {
			assessment.Gaps = append(assessment.Gaps, string(dimension)+": "+gap)
		}
	}
	if assessment.Passed {
		assessment.Status = StatusPassed
		return assessment
	}
	assessment.Gaps = uniqueStrings(assessment.Gaps)
	if assessment.EvidenceCount == 0 && len(assessment.Blockers) > 0 {
		assessment.Status = StatusBlocked
	}
	return assessment
}

func evaluateCoverage(contract Contract, submission Submission, evidence map[string]observedEvidence) CriterionAssessment {
	result := CriterionAssessment{Summary: fmt.Sprintf("覆盖 %d 项", len(submission.Coverage))}
	if len(submission.Coverage) < contract.MinCoverage {
		result.Gaps = append(result.Gaps, fmt.Sprintf("至少需要 %d 项覆盖，当前 %d 项", contract.MinCoverage, len(submission.Coverage)))
	}
	areas := map[string]struct{}{}
	for _, item := range submission.Coverage {
		area := strings.ToLower(strings.TrimSpace(item.Area))
		if area != "" {
			areas[area] = struct{}{}
		}
		if strings.TrimSpace(item.Summary) == "" || !validEvidenceRefs(item.EvidenceRefs, evidence) {
			result.Gaps = append(result.Gaps, "覆盖项缺少摘要或有效证据引用")
		}
	}
	if contract.Profile == ProfileEntityAnalysis {
		for _, required := range []string{"profile", "content_samples", "performance_patterns", "audience", "next_content"} {
			if _, ok := areas[required]; !ok {
				result.Gaps = append(result.Gaps, "缺少覆盖领域 "+required)
			}
		}
	}
	result.Gaps = uniqueStrings(result.Gaps)
	result.Passed = len(result.Gaps) == 0
	return result
}

func evaluateEvidence(contract Contract, submission Submission, evidence map[string]observedEvidence, sourceCount int) CriterionAssessment {
	result := CriterionAssessment{Summary: fmt.Sprintf("%d 次有效观察，%d 个来源", len(evidence), sourceCount)}
	if len(evidence) < contract.MinEvidence {
		result.Gaps = append(result.Gaps, fmt.Sprintf("至少需要 %d 次有效页面观察", contract.MinEvidence))
	}
	if sourceCount < contract.MinSources {
		result.Gaps = append(result.Gaps, fmt.Sprintf("至少需要 %d 个有效来源", contract.MinSources))
	}
	if len(submission.Facts) < 2 {
		result.Gaps = append(result.Gaps, "至少需要 2 条可观察事实")
	}
	for _, fact := range submission.Facts {
		if strings.TrimSpace(fact.Statement) == "" || !validEvidenceRefs(fact.EvidenceRefs, evidence) {
			result.Gaps = append(result.Gaps, "事实缺少有效 evidence_refs")
		}
	}
	if contract.MinSamples > 0 && len(submission.Samples) < contract.MinSamples {
		result.Gaps = append(result.Gaps, fmt.Sprintf("至少需要 %d 个作品样本，当前 %d 个", contract.MinSamples, len(submission.Samples)))
	}
	for _, sample := range submission.Samples {
		if strings.TrimSpace(sample.Title) == "" || strings.TrimSpace(sample.Observation) == "" || !validEvidenceRefs(sample.EvidenceRefs, evidence) {
			result.Gaps = append(result.Gaps, "作品样本缺少观察或有效 evidence_refs")
		}
	}
	for _, refs := range allSubmissionRefs(submission) {
		if !validEvidenceRefs(refs, evidence) {
			result.Gaps = append(result.Gaps, "存在未知、失败或被阻断的 evidence_refs")
			break
		}
	}
	result.Gaps = uniqueStrings(result.Gaps)
	result.Passed = len(result.Gaps) == 0
	return result
}

func evaluateSynthesis(submission Submission, evidence map[string]observedEvidence) CriterionAssessment {
	result := CriterionAssessment{Summary: "已检查事实、推断、限制和综合"}
	if utf8.RuneCountInString(strings.TrimSpace(submission.Synthesis)) < 40 {
		result.Gaps = append(result.Gaps, "综合内容过短，未形成规律、交叉印证和限制")
	}
	if len(submission.Inferences) == 0 {
		result.Gaps = append(result.Gaps, "缺少与事实分离的推断")
	}
	for _, inference := range submission.Inferences {
		if strings.TrimSpace(inference.Statement) == "" || !validEvidenceRefs(inference.EvidenceRefs, evidence) {
			result.Gaps = append(result.Gaps, "推断缺少有效证据引用")
		}
	}
	if len(submission.MissingData) == 0 {
		result.Gaps = append(result.Gaps, "未说明缺失数据或研究限制")
	}
	result.Gaps = uniqueStrings(result.Gaps)
	result.Passed = len(result.Gaps) == 0
	return result
}

func evaluateRecommendations(contract Contract, submission Submission, evidence map[string]observedEvidence) CriterionAssessment {
	result := CriterionAssessment{Summary: fmt.Sprintf("%d 条可执行建议", len(submission.Recommendations))}
	if len(submission.Recommendations) < contract.MinRecommendations {
		result.Gaps = append(result.Gaps, fmt.Sprintf("至少需要 %d 条建议", contract.MinRecommendations))
	}
	hasNextContent := false
	for _, recommendation := range submission.Recommendations {
		if strings.EqualFold(strings.TrimSpace(recommendation.Type), "next_content") {
			hasNextContent = true
		}
		if strings.TrimSpace(recommendation.Action) == "" || strings.TrimSpace(recommendation.Rationale) == "" || !validEvidenceRefs(recommendation.EvidenceRefs, evidence) {
			result.Gaps = append(result.Gaps, "建议缺少动作、理由或有效 evidence_refs")
		}
	}
	if contract.Profile == ProfileEntityAnalysis && !hasNextContent {
		result.Gaps = append(result.Gaps, "账号分析必须包含 type=next_content 的下一条内容建议")
	}
	result.Gaps = uniqueStrings(result.Gaps)
	result.Passed = len(result.Gaps) == 0
	return result
}

func validEvidenceRefs(refs []string, evidence map[string]observedEvidence) bool {
	if len(refs) == 0 {
		return false
	}
	for _, ref := range refs {
		if _, ok := evidence[strings.TrimSpace(ref)]; !ok {
			return false
		}
	}
	return true
}

func allSubmissionRefs(submission Submission) [][]string {
	refs := make([][]string, 0, len(submission.Coverage)+len(submission.Facts)+len(submission.Inferences)+len(submission.Samples)+len(submission.Recommendations))
	for _, item := range submission.Coverage {
		refs = append(refs, item.EvidenceRefs)
	}
	for _, item := range submission.Facts {
		refs = append(refs, item.EvidenceRefs)
	}
	for _, item := range submission.Inferences {
		refs = append(refs, item.EvidenceRefs)
	}
	for _, item := range submission.Samples {
		refs = append(refs, item.EvidenceRefs)
	}
	for _, item := range submission.Recommendations {
		refs = append(refs, item.EvidenceRefs)
	}
	return refs
}

func uniqueStrings(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func ContinuationPrompt(assessment Assessment) string {
	if assessment.Passed {
		return ""
	}
	var builder strings.Builder
	builder.WriteString("[Alaric research continuation]\n上一轮研究尚未达到完成契约。只补齐以下真实缺口，不要重做已完成的观察：\n")
	for _, gap := range assessment.Gaps {
		builder.WriteString("- " + gap + "\n")
	}
	for _, blocker := range assessment.Blockers {
		builder.WriteString("- 阻断：" + blocker + "\n")
	}
	builder.WriteString("完成后重新调用 research_report_submit，并引用本轮真实成功的工具调用 ID。")
	return builder.String()
}

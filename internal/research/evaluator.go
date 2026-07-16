package research

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"unicode"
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
	assessment.UniqueSampleCount, assessment.VerifiedSampleCount = sampleIdentityCounts(submission.Samples, observed.Evidence)
	assessment.Criteria[DimensionCoverage] = evaluateCoverage(contract, submission, observed.Evidence)
	assessment.Criteria[DimensionEvidence] = evaluateEvidence(contract, submission, observed.Evidence, assessment.SourceCount, assessment.UniqueSampleCount, assessment.VerifiedSampleCount)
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
		for _, required := range entityCoverageAreas {
			if _, ok := areas[required]; !ok {
				result.Gaps = append(result.Gaps, "缺少覆盖领域 "+required)
			}
		}
	}
	result.Gaps = uniqueStrings(result.Gaps)
	result.Passed = len(result.Gaps) == 0
	return result
}

func evaluateEvidence(contract Contract, submission Submission, evidence map[string]observedEvidence, sourceCount, uniqueSamples, verifiedSamples int) CriterionAssessment {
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
	if contract.MinSamples > 0 && uniqueSamples < contract.MinSamples {
		result.Gaps = append(result.Gaps, fmt.Sprintf("至少需要 %d 个不同作品样本，当前 %d 个", contract.MinSamples, uniqueSamples))
	}
	if contract.MinSamples > 0 && verifiedSamples < contract.MinSamples {
		result.Gaps = append(result.Gaps, fmt.Sprintf("至少需要 %d 个带 stable_id、permalink 或 evidence_locator 且绑定成功 evidence_refs 的可验证作品样本，当前 %d 个", contract.MinSamples, verifiedSamples))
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

func sampleIdentityCounts(samples []Sample, evidence map[string]observedEvidence) (int, int) {
	verifiedIdentities := make(map[string]struct{}, len(samples))
	verifiedTitles := make(map[string]struct{}, len(samples))
	legacyTitles := make(map[string]struct{}, len(samples))
	for _, sample := range samples {
		title := normalizeLegacySampleTitle(sample.Title)
		if identity, ok := verifiedSampleIdentity(sample, evidence); ok {
			verifiedIdentities[identity] = struct{}{}
			if title != "" {
				verifiedTitles[title] = struct{}{}
			}
			continue
		}
		if title != "" {
			legacyTitles[title] = struct{}{}
		}
	}
	uniqueCount := len(verifiedIdentities)
	for title := range legacyTitles {
		if _, alreadyVerified := verifiedTitles[title]; !alreadyVerified {
			uniqueCount++
		}
	}
	return uniqueCount, len(verifiedIdentities)
}

func verifiedSampleIdentity(sample Sample, evidence map[string]observedEvidence) (string, bool) {
	if !validEvidenceRefs(sample.EvidenceRefs, evidence) {
		return "", false
	}
	if stableID := normalizeSampleStableID(sample.StableID); stableID != "" {
		if evidenceRefsContainToken(sample.EvidenceRefs, evidence, stableID) {
			return "stable:" + sampleEvidenceScope(sample.EvidenceRefs, evidence) + ":" + stableID, true
		}
		return "", false
	}
	if permalink, ok := normalizeSamplePermalink(sample.Permalink); ok {
		if evidenceRefsContainPermalink(sample.EvidenceRefs, evidence, permalink) {
			return "permalink:" + permalink, true
		}
		return "", false
	}
	if ref, locator, ok := normalizeSampleEvidenceLocator(sample.EvidenceLocator, sample.EvidenceRefs); ok {
		if item, success := evidence[ref]; success && evidenceSearchContainsToken(item.LocatorText, locator) {
			return "evidence:" + ref + "#" + locator, true
		}
	}
	return "", false
}

func sampleEvidenceScope(refs []string, evidence map[string]observedEvidence) string {
	scopes := make(map[string]struct{}, len(refs))
	for _, ref := range refs {
		item, ok := evidence[strings.TrimSpace(ref)]
		if !ok {
			continue
		}
		scope := strings.TrimSpace(item.Domain)
		if scope == "" {
			scope = strings.TrimSpace(item.Source)
		}
		if scope != "" {
			scopes[scope] = struct{}{}
		}
	}
	ordered := make([]string, 0, len(scopes))
	for scope := range scopes {
		ordered = append(ordered, scope)
	}
	sort.Strings(ordered)
	return strings.Join(ordered, ",")
}

func evidenceRefsContainToken(refs []string, evidence map[string]observedEvidence, token string) bool {
	for _, ref := range refs {
		if item, ok := evidence[strings.TrimSpace(ref)]; ok && evidenceSearchContainsToken(item.LocatorText, token) {
			return true
		}
	}
	return false
}

func evidenceRefsContainPermalink(refs []string, evidence map[string]observedEvidence, permalink string) bool {
	parsed, err := url.Parse(permalink)
	if err != nil || parsed.Hostname() == "" || parsed.EscapedPath() == "" || parsed.EscapedPath() == "/" {
		return false
	}
	fullNeedle := normalizeEvidenceSearchText(permalink)
	hostPathNeedle := normalizeEvidenceSearchText(parsed.Host + parsed.EscapedPath())
	for _, ref := range refs {
		item, ok := evidence[strings.TrimSpace(ref)]
		if !ok {
			continue
		}
		if evidenceSearchContainsToken(item.LocatorText, fullNeedle) || evidenceSearchContainsToken(item.LocatorText, hostPathNeedle) {
			return true
		}
	}
	return false
}

func evidenceSearchContainsToken(text, value string) bool {
	token := strings.TrimSpace(normalizeEvidenceSearchText(value))
	if token == "" {
		return false
	}
	for searchFrom := 0; searchFrom <= len(text)-len(token); {
		relative := strings.Index(text[searchFrom:], token)
		if relative < 0 {
			return false
		}
		start := searchFrom + relative
		end := start + len(token)
		beforeOK := start == 0
		if !beforeOK {
			before, _ := utf8.DecodeLastRuneInString(text[:start])
			beforeOK = !isEvidenceIdentifierRune(before)
		}
		afterOK := end == len(text)
		if !afterOK {
			after, _ := utf8.DecodeRuneInString(text[end:])
			afterOK = !isEvidenceIdentifierRune(after)
		}
		if beforeOK && afterOK {
			return true
		}
		searchFrom = start + 1
	}
	return false
}

func isEvidenceIdentifierRune(value rune) bool {
	return unicode.IsLetter(value) || unicode.IsNumber(value) || value == '_'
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

func ContinuationPrompt(contract Contract, assessment Assessment, messages []types.Message) string {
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
	if contract.Profile == ProfileEntityAnalysis {
		builder.WriteString("\n下一份完整报告的 coverage.area 必须逐字包含以下 canonical 值：\n")
		for _, area := range entityCoverageAreas {
			builder.WriteString("- " + area + "\n")
		}
	}
	if contract.MinSamples > 0 {
		remaining := contract.MinSamples - assessment.VerifiedSampleCount
		if remaining < 0 {
			remaining = 0
		}
		fmt.Fprintf(&builder, "\n作品样本：提交 %d 个，规范化标题唯一 %d 个，已绑定成功证据的可验证唯一 %d 个，目标 %d 个，至少还需 %d 个可验证样本。每个可验证样本必须提供 stable_id、permalink 或 <evidence_ref>#<locator> 格式的 evidence_locator。\n", assessment.SampleCount, assessment.UniqueSampleCount, assessment.VerifiedSampleCount, contract.MinSamples, remaining)
	}
	observed := observeResearch(messages)
	evidenceIDs := make([]string, 0, len(observed.Evidence))
	for callID := range observed.Evidence {
		evidenceIDs = append(evidenceIDs, callID)
	}
	sort.Strings(evidenceIDs)
	if len(evidenceIDs) > 0 {
		builder.WriteString("\n可直接复用的既有成功页面观察 evidence_refs（无需重读，也可与本轮新增成功 ID 合并使用）：\n")
		for _, callID := range evidenceIDs {
			builder.WriteString("- " + callID + "\n")
		}
	}
	builder.WriteString("\n下一次 research_report_submit 必须是完整替代提交，不会与上一份自动合并；必须保留已有有效内容并补齐缺口。\n")
	builder.WriteString("最后一步必须实际调用 research_report_submit，只输出自然语言不算完成。evidence_refs 只能使用上述已有成功 ID 或本轮新增的真实成功读取 ID。")
	return builder.String()
}

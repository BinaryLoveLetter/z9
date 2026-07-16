package research_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/research"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestResearchEvaluationRejectsFluentAnswerWithoutObservedEvidence(t *testing.T) {
	assessment := research.Evaluate(research.InferContract("调研智能体产品"), []types.Message{{
		Role:  types.RoleAssistant,
		Parts: []types.ContentPart{types.TextContent{Text: "这是一份写得很流畅、看似完整但没有任何来源的研究报告。"}},
	}})
	if assessment.Passed || assessment.Status != research.StatusIncomplete {
		t.Fatalf("ungrounded prose passed: %#v", assessment)
	}
	if assessment.Criteria[research.DimensionEvidence].Passed {
		t.Fatalf("evidence criterion passed without observations: %#v", assessment)
	}
}

func TestResearchEvaluationRejectsPlaceholderSearchAndFailedBrowserReads(t *testing.T) {
	messages := append(toolExchange("search-1", "web_search", map[string]any{"query": "creator"}, types.ToolResult{
		Content: "Web search is not yet implemented. Please use web_fetch.",
	}), toolExchange("browser-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{
		Error: "slider verification required", IsError: true,
	})...)
	assessment := research.Evaluate(research.InferContract("分析这个账号"), messages)
	if assessment.Passed || assessment.EvidenceCount != 0 {
		t.Fatalf("placeholder or failed reads counted as evidence: %#v", assessment)
	}
	if assessment.Status != research.StatusBlocked || len(assessment.Blockers) == 0 {
		t.Fatalf("browser verification blocker was not reported honestly: %#v", assessment)
	}
}

func TestResearchDoesNotTreatPermissionDenialsAsAccessChallenges(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		toolName string
		input    map[string]any
		error    string
	}{
		{name: "read access denied", toolName: "read", input: map[string]any{}, error: "access denied by local file policy"},
		{name: "bash permission denied", toolName: "bash", input: map[string]any{}, error: "permission denied by command policy"},
		{name: "localized bash denial", toolName: "bash", input: map[string]any{}, error: "权限不足，命令未执行"},
		{name: "browser find broker denial", toolName: "mcp_playwright_browser_find", input: map[string]any{}, error: "permission denied by local broker"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			messages := toolExchange("local-denied", testCase.toolName, testCase.input, types.ToolResult{
				Error: testCase.error, IsError: true,
			})
			assessment := research.Evaluate(research.InferContract("调研本地项目"), messages)
			if assessment.Status == research.StatusBlocked || len(assessment.Blockers) != 0 {
				t.Fatalf("permission denial became a remote access challenge: %#v", assessment)
			}
		})
	}
}

func TestResearchClassifiesBrowserAccessChallengesAsBlockers(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		toolName string
		input    map[string]any
		error    string
	}{
		{
			name: "direct playwright tool", toolName: "mcp_playwright_browser_snapshot",
			input: map[string]any{}, error: "access denied by browser page",
		},
		{
			name: "generic mcp browser tool", toolName: "mcp_call_tool",
			input: map[string]any{"tool": "browser_snapshot"}, error: "access denied by browser",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			messages := toolExchange("browser-denied", testCase.toolName, testCase.input, types.ToolResult{
				Error: testCase.error, IsError: true,
			})
			assessment := research.Evaluate(research.InferContract("分析这个账号"), messages)
			if assessment.Status != research.StatusBlocked || len(assessment.Blockers) == 0 {
				t.Fatalf("browser permission denial was not retained as a research blocker: %#v", assessment)
			}
		})
	}
}

func TestResearchEvaluationRejectsUnknownEvidenceReferences(t *testing.T) {
	contract := research.InferContract("调研 AI agent 市场")
	messages := toolExchange("fetch-1", "web_fetch", map[string]any{"url": "https://source-a.example/report?token=secret"}, types.ToolResult{Content: strings.Repeat("source evidence ", 8)})
	submission := groundedGeneralSubmission()
	submission.Facts[0].EvidenceRefs = []string{"missing-call"}
	messages = append(messages, submissionExchange("report-1", submission)...)
	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.Criteria[research.DimensionEvidence].Passed {
		t.Fatalf("unknown evidence reference passed: %#v", assessment)
	}
	for _, source := range assessment.Sources {
		if strings.Contains(source, "token=") || strings.Contains(source, "secret") {
			t.Fatalf("source URL was not redacted: %#v", assessment.Sources)
		}
	}
}

func TestEntityAnalysisRequiresSampleDepthWithoutRequiringMultipleDomains(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众，建议下一条视频")
	messages := append(
		toolExchange("nav-1", "browser", map[string]any{"action": "navigate", "url": "https://www.douyin.com/user/creator?cookie=secret"}, types.ToolResult{Content: "Navigated to creator"}),
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...,
	)
	messages = append(messages, toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...)
	submission := groundedEntitySubmission(4)
	messages = append(messages, submissionExchange("report-entity-1", submission)...)
	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.Criteria[research.DimensionEvidence].Passed {
		t.Fatalf("entity analysis passed with too few samples: %#v", assessment)
	}

	messages = messages[:len(messages)-2]
	submission = groundedEntitySubmission(5)
	messages = append(messages, submissionExchange("report-entity-2", submission)...)
	assessment = research.Evaluate(contract, messages)
	if !assessment.Passed {
		t.Fatalf("grounded same-platform entity analysis should pass: %#v", assessment)
	}
	if assessment.SourceCount != 1 || assessment.SampleCount != 5 {
		t.Fatalf("entity evidence facts are inaccurate: %#v", assessment)
	}
}

func TestEntityAnalysisNormalizesUnambiguousLocalizedCoverageAreas(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众，建议下一条视频")
	messages := append(
		toolExchange("nav-1", "browser", map[string]any{"action": "navigate", "url": "https://www.douyin.com/user/creator"}, types.ToolResult{Content: "Navigated to creator"}),
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...,
	)
	messages = append(messages, toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...)
	submission := groundedEntitySubmission(5)
	localizedAreas := []string{"账号基本信息", "作品样本采集", "表现规律", "受众画像", "下一条视频"}
	for index := range submission.Coverage {
		submission.Coverage[index].Area = localizedAreas[index]
	}
	messages = append(messages, submissionExchange("report-localized", submission)...)

	assessment := research.Evaluate(contract, messages)
	if !assessment.Passed || !assessment.Criteria[research.DimensionCoverage].Passed {
		t.Fatalf("unambiguous localized coverage areas should pass after normalization: %#v", assessment)
	}
}

func TestEntityAnalysisDoesNotNormalizeAmbiguousCoverageArea(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众，建议下一条视频")
	messages := append(
		toolExchange("nav-1", "browser", map[string]any{"action": "navigate", "url": "https://www.douyin.com/user/creator"}, types.ToolResult{Content: "Navigated to creator"}),
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...,
	)
	messages = append(messages, toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...)
	submission := groundedEntitySubmission(5)
	submission.Coverage[4].Area = "下一条视频与内容策略"
	messages = append(messages, submissionExchange("report-ambiguous", submission)...)

	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.Criteria[research.DimensionCoverage].Passed {
		t.Fatalf("ambiguous combined coverage area must not be normalized: %#v", assessment)
	}
}

func TestResearchObservationReusesStrictSubmissionParser(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众，建议下一条视频")
	messages := append(
		toolExchange("nav-1", "browser", map[string]any{"action": "navigate", "url": "https://www.douyin.com/user/creator"}, types.ToolResult{Content: "Navigated to creator"}),
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...,
	)
	messages = append(messages, toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...)
	raw, _ := json.Marshal(groundedEntitySubmission(5))
	var input map[string]any
	if err := json.Unmarshal(raw, &input); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	input["raw_page"] = "observer must reject unknown fields"
	raw, _ = json.Marshal(input)
	messages = append(messages,
		types.Message{Role: types.RoleAssistant, Parts: []types.ContentPart{types.ToolCall{ID: "report-strict", Name: "research_report_submit", Input: raw, Status: "completed"}}},
		types.Message{Role: types.RoleTool, Parts: []types.ContentPart{types.ToolResult{ToolCallID: "report-strict", Content: `{"accepted":true}`}}},
	)

	assessment := research.Evaluate(contract, messages)
	if assessment.SubmissionFound {
		t.Fatalf("observer accepted a submission rejected by ParseSubmissionInput: %#v", assessment)
	}
}

func TestEntityAnalysisNormalizesLegacyTitlePunctuationAndZeroWidthVariants(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众")
	messages := append(
		toolExchange("nav-1", "browser", map[string]any{"action": "navigate", "url": "https://www.douyin.com/user/creator"}, types.ToolResult{Content: "Navigated to creator"}),
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...,
	)
	messages = append(messages, toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...)
	submission := groundedEntitySubmission(5)
	clearSampleLocators(submission.Samples)
	for index, title := range []string{"作品 A！", "作\u200b品-a", "作品 B", "作品 C", "作品 D"} {
		submission.Samples[index].Title = title
	}
	messages = append(messages, submissionExchange("report-entity-duplicates", submission)...)

	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.Criteria[research.DimensionEvidence].Passed {
		t.Fatalf("normalized duplicate titles must not satisfy sample depth: %#v", assessment)
	}
	if assessment.SampleCount != 5 || assessment.UniqueSampleCount != 4 || assessment.VerifiedSampleCount != 0 {
		t.Fatalf("sample counts = raw %d unique %d verified %d, want 5/4/0", assessment.SampleCount, assessment.UniqueSampleCount, assessment.VerifiedSampleCount)
	}
}

func TestEntityAnalysisDoesNotLetLegacyTitleOnlySamplesPassDepthGate(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众")
	messages := groundedEntityEvidenceMessages()
	submission := groundedEntitySubmission(5)
	clearSampleLocators(submission.Samples)
	messages = append(messages, submissionExchange("report-legacy-samples", submission)...)

	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.Criteria[research.DimensionEvidence].Passed {
		t.Fatalf("legacy title-only samples must not satisfy the verified sample gate: %#v", assessment)
	}
	if assessment.SampleCount != 5 || assessment.UniqueSampleCount != 5 || assessment.VerifiedSampleCount != 0 {
		t.Fatalf("legacy sample counts = raw %d unique %d verified %d, want 5/5/0", assessment.SampleCount, assessment.UniqueSampleCount, assessment.VerifiedSampleCount)
	}
}

func TestEntityAnalysisPrefersStableIdentityOverSelfReportedTitle(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众")
	messages := groundedEntityEvidenceMessages()
	submission := groundedEntitySubmission(5)
	for index, stableID := range []string{"work-1", "work-1", "work-2", "work-3", "work-4"} {
		submission.Samples[index].StableID = stableID
		submission.Samples[index].Permalink = ""
		submission.Samples[index].EvidenceLocator = ""
	}
	messages = append(messages, submissionExchange("report-stable-duplicates", submission)...)

	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.VerifiedSampleCount != 4 || assessment.UniqueSampleCount != 4 {
		t.Fatalf("duplicate stable identity must override distinct self-reported titles: %#v", assessment)
	}
}

func TestEntityAnalysisAcceptsSupportedVerifiableSampleLocators(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众")
	contract.MinSamples = 3
	messages := groundedEntityEvidenceMessages()
	submission := groundedEntitySubmission(3)
	clearSampleLocators(submission.Samples)
	submission.Samples[0].StableID = "work-1"
	submission.Samples[1].Permalink = "https://www.douyin.com/video/work-2?share=one#comments"
	submission.Samples[2].EvidenceLocator = "read-1#work-card-3"
	messages = append(messages, submissionExchange("report-supported-locators", submission)...)

	assessment := research.Evaluate(contract, messages)
	if !assessment.Passed || assessment.UniqueSampleCount != 3 || assessment.VerifiedSampleCount != 3 {
		t.Fatalf("supported stable sample locators should satisfy the verified gate: %#v", assessment)
	}
}

func TestEntityAnalysisRejectsFabricatedStableIDsMissingFromEvidence(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众，至少 8 个作品")
	messages := groundedEntityEvidenceMessages()
	submission := groundedEntitySubmission(8)
	for index := range submission.Samples {
		submission.Samples[index].StableID = fmt.Sprintf("fabricated-work-%d", index+1)
		submission.Samples[index].Permalink = ""
		submission.Samples[index].EvidenceLocator = ""
	}
	messages = append(messages, submissionExchange("report-fabricated-identities", submission)...)

	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.VerifiedSampleCount != 0 {
		t.Fatalf("fabricated stable IDs absent from successful evidence must not verify: %#v", assessment)
	}
}

func TestEntityAnalysisMatchesSampleIdentityInEvidenceContentInputOrSource(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众")
	contract.MinSamples = 3
	messages := append(
		toolExchange("nav-1", "browser", map[string]any{"action": "navigate", "url": "https://www.douyin.com/user/creator"}, types.ToolResult{Content: "Navigated to creator"}),
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: strings.Repeat("作品卡片 stable-work-1 和互动数据 ", 8)})...,
	)
	messages = append(messages, toolExchange(
		"read-2", "mcp_playwright_browser_snapshot", map[string]any{"target": "f1e116"},
		types.ToolResult{Content: strings.Repeat("Playwright snapshot content ", 8)},
	)...)
	messages = append(messages, toolExchange(
		"read-3", "web_fetch", map[string]any{"url": "https://www.douyin.com/video/source-work-3?share=one#comments"},
		types.ToolResult{Content: strings.Repeat("Fetched public work page ", 8)},
	)...)
	submission := groundedEntitySubmission(3)
	clearSampleLocators(submission.Samples)
	submission.Samples[0].StableID = "stable-work-1"
	submission.Samples[0].EvidenceRefs = []string{"read-1"}
	submission.Samples[1].EvidenceLocator = "read-2#f1e116"
	submission.Samples[1].EvidenceRefs = []string{"read-2"}
	submission.Samples[2].Permalink = "https://www.douyin.com/video/source-work-3"
	submission.Samples[2].EvidenceRefs = []string{"read-3"}
	messages = append(messages, submissionExchange("report-evidence-bound-identities", submission)...)

	assessment := research.Evaluate(contract, messages)
	if !assessment.Passed || assessment.VerifiedSampleCount != 3 {
		t.Fatalf("content, input and source-bound identities should verify: %#v", assessment)
	}
}

func TestEntityAnalysisDoesNotVerifyStableIDFromArbitrarySearchQuery(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众")
	contract.MinSamples = 1
	messages := toolExchange(
		"read-1", "browser", map[string]any{"action": "find", "query": "fabricated-query-work"},
		types.ToolResult{Content: strings.Repeat("generic browser search result ", 8)},
	)
	messages = append(messages, toolExchange(
		"read-2", "browser", map[string]any{"action": "read_page"},
		types.ToolResult{Content: strings.Repeat("generic account page evidence ", 8)},
	)...)
	submission := groundedEntitySubmission(1)
	submission.Samples[0].StableID = "fabricated-query-work"
	submission.Samples[0].EvidenceRefs = []string{"read-1"}
	messages = append(messages, submissionExchange("report-query-fabrication", submission)...)

	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.VerifiedSampleCount != 0 {
		t.Fatalf("arbitrary model-authored search query must not verify a stable ID: %#v", assessment)
	}
}

func TestEntityAnalysisDoesNotPrefixMatchPermalinkEvidence(t *testing.T) {
	contract := research.InferContract("分析这个抖音博主的作品和受众")
	contract.MinSamples = 1
	messages := toolExchange(
		"read-1", "web_fetch", map[string]any{"url": "https://www.douyin.com/video/work-30"},
		types.ToolResult{Content: strings.Repeat("fetched public work page ", 8)},
	)
	messages = append(messages, toolExchange(
		"read-2", "browser", map[string]any{"action": "read_page"},
		types.ToolResult{Content: strings.Repeat("generic account page evidence ", 8)},
	)...)
	submission := groundedEntitySubmission(1)
	clearSampleLocators(submission.Samples)
	submission.Samples[0].Permalink = "https://www.douyin.com/video/work-3"
	submission.Samples[0].EvidenceRefs = []string{"read-1"}
	messages = append(messages, submissionExchange("report-permalink-prefix", submission)...)

	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.VerifiedSampleCount != 0 {
		t.Fatalf("permalink prefix collision must not verify a different work: %#v", assessment)
	}
}

func TestResearchContinuationPromptCarriesExactEntityCompletionDelta(t *testing.T) {
	contract := research.InferContract("分析这个抖音账号，至少 8 条视频，并建议下一条内容")
	messages := append(
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()}),
		toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...,
	)
	messages = append(messages, toolExchange("read-failed", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Error: "page closed", IsError: true})...)
	messages = append(messages, submissionExchange("report-partial", groundedEntitySubmission(3))...)
	assessment := research.Evaluate(contract, messages)
	if assessment.Passed || assessment.UniqueSampleCount != 3 {
		t.Fatalf("partial submission should remain incomplete with 3 unique samples: %#v", assessment)
	}

	prompt := research.ContinuationPrompt(contract, assessment, messages)
	for _, required := range []string{
		"profile", "content_samples", "performance_patterns", "audience", "next_content",
		"提交 3 个", "规范化标题唯一 3 个", "可验证唯一 3 个", "目标 8 个", "至少还需 5 个",
		"stable_id", "permalink", "<evidence_ref>#<locator>",
		"read-1", "read-2",
		"完整替代提交", "不会与上一份自动合并",
		"必须实际调用 research_report_submit", "只输出自然语言不算完成",
	} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("continuation prompt missing %q: %s", required, prompt)
		}
	}
	for _, rejected := range []string{"read-failed", "report-partial"} {
		if strings.Contains(prompt, rejected) {
			t.Fatalf("continuation prompt advertised non-evidence call id %q: %s", rejected, prompt)
		}
	}
}

func TestGroundedResearchSubmissionPassesAllCriteria(t *testing.T) {
	contract := research.InferContract("调研两个 AI agent 产品的定位和差异")
	messages := toolExchange("fetch-a", "web_fetch", map[string]any{"url": "https://a.example/product?key=private"}, types.ToolResult{Content: strings.Repeat("product A evidence ", 8)})
	messages = append(messages, toolExchange("fetch-b", "web_fetch", map[string]any{"url": "https://b.example/product#pricing"}, types.ToolResult{Content: strings.Repeat("product B evidence ", 8)})...)
	messages = append(messages, submissionExchange("report-general", groundedGeneralSubmission())...)
	assessment := research.Evaluate(contract, messages)
	if !assessment.Passed || assessment.Status != research.StatusPassed {
		t.Fatalf("grounded research did not pass: %#v", assessment)
	}
	for _, dimension := range contract.RequiredDimensions {
		if !assessment.Criteria[dimension].Passed {
			t.Fatalf("criterion %s failed: %#v", dimension, assessment)
		}
	}
}

func TestRemoteBrowserNavigateBindsSanitizedSourceToLaterSnapshots(t *testing.T) {
	messages := toolExchange(
		"remote-nav",
		"mcp_playwright_browser_navigate",
		map[string]any{"url": "https://www.douyin.com/user/creator?token=private#works"},
		types.ToolResult{Content: strings.Repeat("remote page navigation completed ", 4)},
	)
	messages = append(messages, toolExchange(
		"remote-snapshot",
		"mcp_playwright_browser_snapshot",
		map[string]any{},
		types.ToolResult{Content: strings.Repeat("creator work cards and engagement observations ", 4)},
	)...)

	assessment := research.Evaluate(research.InferContract("分析这个抖音账号"), messages)
	if assessment.SourceCount != 1 {
		t.Fatalf("same remote browser page was counted as %d sources: %#v", assessment.SourceCount, assessment.Sources)
	}
	if len(assessment.Sources) != 1 || assessment.Sources[0] != "https://www.douyin.com/user/creator" {
		t.Fatalf("remote snapshot lost its sanitized page source: %#v", assessment.Sources)
	}
}

func TestResearchRejectsAboutBlankSnapshotAsEvidence(t *testing.T) {
	messages := toolExchange(
		"blank-snapshot",
		"mcp_playwright_browser_snapshot",
		map[string]any{},
		types.ToolResult{Content: strings.Repeat("- Page URL: about:blank\n- Page Title:\n- empty tab\n", 3)},
	)
	assessment := research.Evaluate(research.InferContract("分析这个账号"), messages)
	if assessment.EvidenceCount != 0 || assessment.SourceCount != 0 {
		t.Fatalf("about:blank snapshot was counted as research evidence: %#v", assessment)
	}
}

func TestResearchRejectsBrowserRecoveryMarkerWithoutPageContent(t *testing.T) {
	messages := toolExchange(
		"recovered-empty-snapshot",
		"mcp_playwright_browser_snapshot",
		map[string]any{},
		types.ToolResult{Content: "[alaric browser recovery: stale_snapshot_ref; attempts=2; target_removed=true]"},
	)
	assessment := research.Evaluate(research.InferContract("分析这个账号"), messages)
	if assessment.EvidenceCount != 0 || assessment.SourceCount != 0 {
		t.Fatalf("browser recovery marker was counted as research evidence: %#v", assessment)
	}
}

func groundedGeneralSubmission() research.Submission {
	return research.Submission{
		Coverage: []research.CoverageItem{
			{Area: "market", Summary: "市场定位", EvidenceRefs: []string{"fetch-a", "fetch-b"}},
			{Area: "product", Summary: "产品能力", EvidenceRefs: []string{"fetch-a", "fetch-b"}},
			{Area: "limits", Summary: "差异和限制", EvidenceRefs: []string{"fetch-a", "fetch-b"}},
		},
		Facts: []research.Claim{
			{Statement: "产品 A 强调本地执行", EvidenceRefs: []string{"fetch-a"}},
			{Statement: "产品 B 强调云端协作", EvidenceRefs: []string{"fetch-b"}},
		},
		Inferences:  []research.Claim{{Statement: "两者适合不同团队边界", EvidenceRefs: []string{"fetch-a", "fetch-b"}}},
		MissingData: []string{"缺少长期留存数据"},
		Synthesis:   strings.Repeat("交叉比较显示定位、执行边界和使用成本存在稳定差异，公开材料仍不足以证明长期效果。", 3),
		Recommendations: []research.Recommendation{
			{Type: "action", Action: "先做小范围试用", Rationale: "验证真实工作流匹配度", EvidenceRefs: []string{"fetch-a", "fetch-b"}},
			{Type: "action", Action: "记录两周任务数据", Rationale: "补齐长期效果缺口", EvidenceRefs: []string{"fetch-a", "fetch-b"}},
		},
	}
}

func groundedEntitySubmission(sampleCount int) research.Submission {
	samples := make([]research.Sample, 0, sampleCount)
	for index := 0; index < sampleCount; index++ {
		ref := "read-1"
		if index%2 == 1 {
			ref = "read-2"
		}
		samples = append(samples, research.Sample{
			Title: fmt.Sprintf("作品 %d", index+1), Observation: "主题、开头和互动表现观察", StableID: fmt.Sprintf("work-%d", index+1), EvidenceRefs: []string{ref},
		})
	}
	return research.Submission{
		Coverage: []research.CoverageItem{
			{Area: "profile", Summary: "账号定位", EvidenceRefs: []string{"read-1"}},
			{Area: "content_samples", Summary: "作品样本", EvidenceRefs: []string{"read-1", "read-2"}},
			{Area: "performance_patterns", Summary: "表现规律", EvidenceRefs: []string{"read-1", "read-2"}},
			{Area: "audience", Summary: "受众推断", EvidenceRefs: []string{"read-2"}},
			{Area: "next_content", Summary: "下一条内容", EvidenceRefs: []string{"read-1", "read-2"}},
		},
		Facts: []research.Claim{
			{Statement: "作品集中在同一主题", EvidenceRefs: []string{"read-1"}},
			{Statement: "高互动作品使用明确开头", EvidenceRefs: []string{"read-2"}},
		},
		Inferences:  []research.Claim{{Statement: "受众偏好可执行经验", EvidenceRefs: []string{"read-1", "read-2"}}},
		MissingData: []string{"页面未提供完整播放完成率"},
		Samples:     samples,
		Synthesis:   strings.Repeat("样本显示选题、开头结构和互动之间存在规律，但受限于公开页面数据，受众结论属于有证据的推断。", 3),
		Recommendations: []research.Recommendation{
			{Type: "next_content", Action: "下一条分享一次失败复盘", Rationale: "延续高互动的经验型内容", EvidenceRefs: []string{"read-1", "read-2"}},
			{Type: "action", Action: "前三秒直接给结论", Rationale: "复用高互动作品的开头结构", EvidenceRefs: []string{"read-2"}},
		},
	}
}

func groundedEntityEvidenceMessages() []types.Message {
	messages := append(
		toolExchange("nav-1", "browser", map[string]any{"action": "navigate", "url": "https://www.douyin.com/user/creator"}, types.ToolResult{Content: "Navigated to creator"}),
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...,
	)
	return append(messages, toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: groundedSampleEvidenceText()})...)
}

func groundedSampleEvidenceText() string {
	var builder strings.Builder
	builder.WriteString(strings.Repeat("作品卡片、主题和互动数据 ", 12))
	for index := 1; index <= 100; index++ {
		fmt.Fprintf(&builder, " work-%d", index)
	}
	builder.WriteString(" work-card-3 https://www.douyin.com/video/work-2")
	return builder.String()
}

func clearSampleLocators(samples []research.Sample) {
	for index := range samples {
		samples[index].StableID = ""
		samples[index].Permalink = ""
		samples[index].EvidenceLocator = ""
	}
}

func toolExchange(id, name string, input map[string]any, result types.ToolResult) []types.Message {
	raw, _ := json.Marshal(input)
	result.ToolCallID = id
	return []types.Message{
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.ToolCall{ID: id, Name: name, Input: raw, Status: "completed"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{result}},
	}
}

func submissionExchange(id string, submission research.Submission) []types.Message {
	raw, _ := json.Marshal(submission)
	return []types.Message{
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.ToolCall{ID: id, Name: "research_report_submit", Input: raw, Status: "completed"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{types.ToolResult{ToolCallID: id, Content: `{"accepted":true}`}}},
	}
}

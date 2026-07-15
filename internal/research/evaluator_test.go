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
		toolExchange("read-1", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: strings.Repeat("作品卡片和互动数据 ", 12)})...,
	)
	messages = append(messages, toolExchange("read-2", "browser", map[string]any{"action": "read_page"}, types.ToolResult{Content: strings.Repeat("更多作品卡片和评论观察 ", 12)})...)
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
			Title: fmt.Sprintf("作品 %d", index+1), Observation: "主题、开头和互动表现观察", EvidenceRefs: []string{ref},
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

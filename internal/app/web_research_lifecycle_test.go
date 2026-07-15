package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/research"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestWebResearchLifecycleRetriesIncompleteRunAndFinishesWithGroundedSubmission(t *testing.T) {
	state := &scriptedResearchHarnessFactory{scripts: [][]types.Message{
		{{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "我先给出一段没有实际读取页面的概括。"}}}},
		groundedEntityResearchMessages(),
	}}
	srv, database, session := newResearchLifecycleTestServer(t, state)
	defer database.Close()

	started := startLifecycleTask(t, srv, session.ID, "分析这个抖音账号的整体作品、受众群体，并建议下一条视频")
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 5*time.Second)
	if !done {
		t.Fatalf("research run did not finish: %#v", eventNames(events))
	}

	harnesses := state.snapshot()
	if len(harnesses) != 2 {
		t.Fatalf("incomplete research should run once more, harness count = %d", len(harnesses))
	}
	if !messagesContainText(harnesses[1].input, "Alaric research continuation") ||
		!messagesContainText(harnesses[1].input, "research_report_submit") {
		t.Fatalf("second attempt did not receive a gap-focused continuation prompt: %#v", harnesses[1].input)
	}

	statuses := taskRunStatuses(events)
	if indexOf(statuses, "retrying") < 0 || indexOf(statuses, "done") < 0 {
		t.Fatalf("research retry status chain is incomplete: %#v", statuses)
	}
	report := finalReportData(events)
	if report["status"] != "done" {
		t.Fatalf("grounded second attempt final status = %#v, want done: %#v", report["status"], report)
	}
	assessment := researchAssessmentFromReport(t, report)
	if assessment["status"] != string(research.StatusPassed) || assessment["passed"] != true {
		t.Fatalf("final report lost the passed research assessment: %#v", assessment)
	}
	if count, ok := webFinalReportInt(assessment["sample_count"]); !ok || count != 5 {
		t.Fatalf("research assessment sample_count = %#v, want 5", assessment["sample_count"])
	}
}

func TestWebResearchLifecycleUsesSameContractWithLocalRunner(t *testing.T) {
	state := &scriptedResearchHarnessFactory{scripts: [][]types.Message{
		{{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "本地执行首轮仍缺页面证据。"}}}},
		groundedEntityResearchMessages(),
	}}
	srv, database, session := newResearchLifecycleTestServer(t, state)
	defer database.Close()
	srv.settings.LocalRunnerEnabled = true

	started := startLifecycleTask(t, srv, session.ID, "分析这个抖音账号的整体作品、受众群体，并建议下一条视频")
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 5*time.Second)
	if !done {
		t.Fatalf("local research run did not finish: %#v", eventNames(events))
	}
	if got := len(state.snapshot()); got != 2 {
		t.Fatalf("local research should share the two-attempt completion contract, got %d attempts", got)
	}
	report := finalReportData(events)
	if report["status"] != "done" {
		t.Fatalf("grounded local research final status = %#v, want done: %#v", report["status"], report)
	}
	assessment := researchAssessmentFromReport(t, report)
	if assessment["passed"] != true || assessment["status"] != string(research.StatusPassed) {
		t.Fatalf("local runner lost the passed research assessment: %#v", assessment)
	}
	runnerPlan, _ := report["runner_plan"].(map[string]any)
	if runnerPlan["execution_mode"] != webRunnerPlanModeLocalRunner {
		t.Fatalf("research did not execute through local runner: %#v", runnerPlan)
	}
}

func TestWebResearchLifecycleStopsIncompleteAtAttemptLimit(t *testing.T) {
	state := &scriptedResearchHarnessFactory{scripts: [][]types.Message{
		{{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "第一次没有取得可核验来源。"}}}},
		{{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "第二次仍然没有取得可核验来源。"}}}},
	}}
	srv, database, session := newResearchLifecycleTestServer(t, state)
	defer database.Close()

	started := startLifecycleTask(t, srv, session.ID, "调研两个 AI agent 产品的定位和差异")
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 5*time.Second)
	if !done {
		t.Fatalf("research run did not finish: %#v", eventNames(events))
	}
	if got := len(state.snapshot()); got != 2 {
		t.Fatalf("research attempt count = %d, want contract limit 2", got)
	}

	statuses := taskRunStatuses(events)
	if indexOf(statuses, "incomplete") < 0 || indexOf(statuses, "done") >= 0 {
		t.Fatalf("unmet research contract must not be presented as done: %#v", statuses)
	}
	report := finalReportData(events)
	if report["status"] != "incomplete" {
		t.Fatalf("attempt-limited research status = %#v, want incomplete: %#v", report["status"], report)
	}
	if retries, ok := webFinalReportInt(report["retry_count"]); !ok || retries != 1 {
		t.Fatalf("research retry_count = %#v, want 1", report["retry_count"])
	}
	assessment := researchAssessmentFromReport(t, report)
	if assessment["status"] != string(research.StatusIncomplete) || assessment["passed"] != false {
		t.Fatalf("final report lost the incomplete research assessment: %#v", assessment)
	}
}

func TestWebResearchLifecycleReportsBrowserVerificationAsBlocked(t *testing.T) {
	blocked := researchToolExchange("browser-read-blocked", "browser", map[string]any{"action": "read_page"}, types.ToolResult{
		Error:   "slider verification required",
		IsError: true,
	})
	state := &scriptedResearchHarnessFactory{scripts: [][]types.Message{blocked, blocked}}
	srv, database, session := newResearchLifecycleTestServer(t, state)
	defer database.Close()

	started := startLifecycleTask(t, srv, session.ID, "分析这个抖音账号的整体作品和受众群体")
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 5*time.Second)
	if !done {
		t.Fatalf("blocked research run did not finish: %#v", eventNames(events))
	}
	if got := len(state.snapshot()); got < 1 || got > 2 {
		t.Fatalf("blocked research used an unexpected number of attempts: %d", got)
	}

	statuses := taskRunStatuses(events)
	if indexOf(statuses, "blocked") < 0 || indexOf(statuses, "done") >= 0 {
		t.Fatalf("verification blocker must be visible and must not be done: %#v", statuses)
	}
	report := finalReportData(events)
	if report["status"] != "blocked" {
		t.Fatalf("browser verification final status = %#v, want blocked: %#v", report["status"], report)
	}
	assessment := researchAssessmentFromReport(t, report)
	if assessment["status"] != string(research.StatusBlocked) {
		t.Fatalf("final report lost blocked research status: %#v", assessment)
	}
	blockers, _ := assessment["blockers"].([]string)
	if len(blockers) == 0 {
		if generic, _ := assessment["blockers"].([]any); len(generic) == 0 {
			t.Fatalf("blocked assessment did not explain the blocker: %#v", assessment)
		}
	}
}

func TestWebResearchLifecycleMarksBoundGoalValidationFailed(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "research goal lifecycle", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	application := testCommandAppWithDB(t, database)
	application.GoalScheduler = goal.NewScheduler(application.GoalManager, time.Hour)
	g := application.GoalManager.Create("analyze creator account", 1000, 0)
	step, err := g.AddStep("deliver account analysis")
	if err != nil {
		t.Fatalf("add goal step: %v", err)
	}
	if err := g.CompleteStep(step.ID); err != nil {
		t.Fatalf("complete goal step: %v", err)
	}
	if err := g.SetOutcome("grounded account analysis", []goal.RubricItem{{
		Criterion: "steps_complete", Weight: 1, PassThreshold: 1,
	}}, 2); err != nil {
		t.Fatalf("set goal outcome: %v", err)
	}
	if err := application.saveGoal(g, session.ID); err != nil {
		t.Fatalf("save goal: %v", err)
	}

	state := &scriptedResearchHarnessFactory{scripts: [][]types.Message{
		{{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "没有页面证据。"}}}},
		{{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "重试后仍没有页面证据。"}}}},
	}}
	srv := newResearchLifecycleServer(t, application, session, state)
	started, err := srv.startWebRun(context.Background(), webStartRequest{
		SessionID: session.ID,
		Message:   "分析这个抖音账号的整体作品、受众群体，并建议下一条视频",
		startMetadata: map[string]any{
			"goal_id":     g.ID,
			"description": g.Description,
		},
	})
	if err != nil {
		t.Fatalf("start research goal: %v", err)
	}
	events, done := pollRunEventsForTest(t, srv, started.RequestID, 5*time.Second)
	if !done {
		t.Fatalf("research goal run did not finish: %#v", eventNames(events))
	}

	record, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("get goal: %v", err)
	}
	if record.Status == string(goal.StatusComplete) {
		t.Fatalf("research completion failure must not complete the goal: %#v", record)
	}
	if record.IterationCount != 1 || record.LastRunID != started.RunID {
		t.Fatalf("research validation failure was not recorded as an authoritative goal run: %#v", record)
	}
	report := finalReportData(events)
	assessment := researchAssessmentFromReport(t, report)
	if assessment["passed"] != false || assessment["status"] != string(research.StatusIncomplete) {
		t.Fatalf("goal report lost the failed research validation: %#v", assessment)
	}
	resolution, _ := report["goal_resolution"].(map[string]any)
	if resolution["status"] == string(goal.StatusComplete) {
		t.Fatalf("final report incorrectly completed the bound goal: %#v", resolution)
	}
}

type scriptedResearchHarnessFactory struct {
	mu        sync.Mutex
	scripts   [][]types.Message
	harnesses []*scriptedResearchHarness
}

func (state *scriptedResearchHarnessFactory) next(threadID string) (*scriptedResearchHarness, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	index := len(state.harnesses)
	if index >= len(state.scripts) {
		return nil, fmt.Errorf("unexpected research harness attempt %d", index+1)
	}
	h := &scriptedResearchHarness{
		events:   make(chan harness.Event, 4),
		response: append([]types.Message(nil), state.scripts[index]...),
		threadID: threadID,
	}
	state.harnesses = append(state.harnesses, h)
	return h, nil
}

func (state *scriptedResearchHarnessFactory) snapshot() []*scriptedResearchHarness {
	state.mu.Lock()
	defer state.mu.Unlock()
	return append([]*scriptedResearchHarness(nil), state.harnesses...)
}

type scriptedResearchHarness struct {
	events   chan harness.Event
	response []types.Message
	threadID string
	input    []types.Message
}

func (h *scriptedResearchHarness) Run(_ context.Context, messages []types.Message) ([]types.Message, error) {
	h.input = append([]types.Message(nil), messages...)
	h.events <- harness.Event{Type: harness.EventTurnComplete}
	out := append([]types.Message(nil), messages...)
	return append(out, h.response...), nil
}

func (h *scriptedResearchHarness) Events() <-chan harness.Event { return h.events }

func (h *scriptedResearchHarness) CloseEvents() { close(h.events) }

func (h *scriptedResearchHarness) SetPermissionRequester(types.PermissionRequester) {}

func (h *scriptedResearchHarness) RunStats() harness.RunStats {
	return harness.RunStats{
		Transition:    harness.TransitionComplete,
		TurnCount:     1,
		ToolCallCount: uint32(researchToolCallCount(h.response)),
		InputTokens:   12,
		OutputTokens:  4,
		Elapsed:       time.Millisecond,
	}
}

func newResearchLifecycleTestServer(t *testing.T, state *scriptedResearchHarnessFactory) (*webServer, *db.DB, *types.Session) {
	t.Helper()
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	session, err := database.CreateSession(nil, "research lifecycle", "")
	if err != nil {
		database.Close()
		t.Fatalf("create session: %v", err)
	}
	return newResearchLifecycleServer(t, testCommandAppWithDB(t, database), session, state), database, session
}

func newResearchLifecycleServer(t *testing.T, application *App, session *types.Session, state *scriptedResearchHarnessFactory) *webServer {
	t.Helper()
	settings := defaultSettings()
	settings.LocalRunnerEnabled = false
	settings.AutoRunHeavyValidation = true
	return &webServer{
		app:      application,
		settings: settings,
		newHarness: func(sessionID *string, _ int, threadID string) (webHarnessRunner, *types.Session, error) {
			if sessionID == nil || *sessionID != session.ID {
				t.Fatalf("unexpected harness session id: %v", sessionID)
			}
			h, err := state.next(threadID)
			return h, session, err
		},
		runValidation: func(string, time.Duration) webValidationRunner {
			return fakeValidationRunner{status: release.StatusPassed}
		},
	}
}

func groundedEntityResearchMessages() []types.Message {
	messages := researchToolExchange("navigate-account", "browser", map[string]any{
		"action": "navigate",
		"url":    "https://www.douyin.com/user/test-account?token=private",
	}, types.ToolResult{Content: "Navigated to creator account"})
	messages = append(messages, researchToolExchange("read-account-1", "browser", map[string]any{
		"action": "read_page",
	}, types.ToolResult{Content: strings.Repeat("作品卡片、主题、点赞和评论观察。", 8)})...)
	messages = append(messages, researchToolExchange("read-account-2", "browser", map[string]any{
		"action": "read_page",
	}, types.ToolResult{Content: strings.Repeat("更多作品卡片、开头结构和互动表现观察。", 8)})...)

	samples := make([]research.Sample, 0, 5)
	for index := 0; index < 5; index++ {
		ref := "read-account-1"
		if index%2 == 1 {
			ref = "read-account-2"
		}
		samples = append(samples, research.Sample{
			Title: fmt.Sprintf("作品 %d", index+1), Observation: "记录主题、开头和互动表现", EvidenceRefs: []string{ref},
		})
	}
	submission := research.Submission{
		Coverage: []research.CoverageItem{
			{Area: "profile", Summary: "账号定位", EvidenceRefs: []string{"read-account-1"}},
			{Area: "content_samples", Summary: "作品样本", EvidenceRefs: []string{"read-account-1", "read-account-2"}},
			{Area: "performance_patterns", Summary: "表现规律", EvidenceRefs: []string{"read-account-1", "read-account-2"}},
			{Area: "audience", Summary: "受众推断", EvidenceRefs: []string{"read-account-2"}},
			{Area: "next_content", Summary: "下一条内容", EvidenceRefs: []string{"read-account-1", "read-account-2"}},
		},
		Facts: []research.Claim{
			{Statement: "作品集中在同一主题", EvidenceRefs: []string{"read-account-1"}},
			{Statement: "高互动作品使用明确开头", EvidenceRefs: []string{"read-account-2"}},
		},
		Inferences:  []research.Claim{{Statement: "受众偏好可执行经验", EvidenceRefs: []string{"read-account-1", "read-account-2"}}},
		MissingData: []string{"公开页面没有完整播放完成率"},
		Samples:     samples,
		Synthesis:   strings.Repeat("样本显示选题、开头结构和互动之间存在规律，但公开页面数据有限，受众结论属于有证据的推断。", 3),
		Recommendations: []research.Recommendation{
			{Type: "next_content", Action: "下一条分享一次失败复盘", Rationale: "延续高互动的经验型内容", EvidenceRefs: []string{"read-account-1", "read-account-2"}},
			{Type: "action", Action: "前三秒直接给结论", Rationale: "复用高互动作品的开头结构", EvidenceRefs: []string{"read-account-2"}},
		},
	}
	raw, _ := json.Marshal(submission)
	return append(messages,
		types.Message{Role: types.RoleAssistant, Parts: []types.ContentPart{types.ToolCall{
			ID: "research-report", Name: "research_report_submit", Input: raw, Status: "completed",
		}}},
		types.Message{Role: types.RoleTool, Parts: []types.ContentPart{types.ToolResult{
			ToolCallID: "research-report", Content: `{"accepted":true}`,
		}}},
	)
}

func researchToolExchange(id, name string, input map[string]any, result types.ToolResult) []types.Message {
	raw, _ := json.Marshal(input)
	result.ToolCallID = id
	return []types.Message{
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.ToolCall{ID: id, Name: name, Input: raw, Status: "completed"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{result}},
	}
}

func researchToolCallCount(messages []types.Message) int {
	count := 0
	for _, message := range messages {
		for _, part := range message.Parts {
			if _, ok := part.(types.ToolCall); ok {
				count++
			}
		}
	}
	return count
}

func messagesContainText(messages []types.Message, needle string) bool {
	for _, message := range messages {
		for _, part := range message.Parts {
			if text, ok := part.(types.TextContent); ok && strings.Contains(text.Text, needle) {
				return true
			}
		}
	}
	return false
}

func researchAssessmentFromReport(t *testing.T, report map[string]any) map[string]any {
	t.Helper()
	assessment, _ := report["research_assessment"].(map[string]any)
	if len(assessment) == 0 {
		t.Fatalf("final report missing research_assessment: %#v", report)
	}
	return assessment
}

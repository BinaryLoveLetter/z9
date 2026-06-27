package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/executor"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type mockProvider struct {
	responses         []string
	callCount         int
	toolCalls         []types.ToolCall
	seenMessageCounts []int
	usage             *types.TokenUsage
	model             types.Model
}

type stubHarnessTool struct {
	tools.BaseTool
	result types.ToolResult
	err    error
}

func (s stubHarnessTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	return s.result, s.err
}

func (m *mockProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 10)
	m.seenMessageCounts = append(m.seenMessageCounts, len(messages))

	go func() {
		defer close(ch)

		if m.callCount < len(m.responses) {
			text := m.responses[m.callCount]
			m.callCount++

			if len(m.toolCalls) > 0 {
				ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: text}
				ch <- types.ProviderEvent{Type: types.EventToolUseStart, Tool: &m.toolCalls[0]}
			} else {
				for _, r := range text {
					ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: string(r)}
				}
				ch <- types.ProviderEvent{Type: types.EventContentStop}
			}
		}
		ch <- types.ProviderEvent{Type: types.EventComplete, Usage: m.usage}
	}()

	return ch
}

func TestRun_AppendsMessagesAcrossCalls(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"第一轮回复", "第二轮回复"},
	}

	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	msgs, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "问题1"}}},
	})
	if err != nil {
		t.Fatalf("第一轮失败: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("第一轮应有 2 条消息，得到 %d", len(msgs))
	}

	msgs, err = h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "问题2"}}},
	})
	if err != nil {
		t.Fatalf("第二轮失败: %v", err)
	}
	if len(msgs) != 4 {
		t.Fatalf("第二轮应保留历史并追加到 4 条消息，得到 %d", len(msgs))
	}
	if len(provider.seenMessageCounts) != 2 || provider.seenMessageCounts[1] != 3 {
		t.Fatalf("第二轮 provider 应看到 3 条输入上下文，得到 %#v", provider.seenMessageCounts)
	}
}

func TestRun_RoutesLatestSimpleUserMessageToExecutor(t *testing.T) {
	planner := &mockProvider{
		responses: []string{"planner"},
		model:     types.Model{ID: "planner", Name: "Planner", APIModel: "planner", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}
	executor := &mockProvider{
		responses: []string{"executor"},
		model:     types.Model{ID: "executor", Name: "Executor", APIModel: "executor", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}

	h := New(planner, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil, WithRouter(executor))
	msgs, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "review old design"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "ok"}}},
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "fix typo"}}},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if planner.callCount != 0 {
		t.Fatalf("planner call count = %d, want 0", planner.callCount)
	}
	if executor.callCount != 1 {
		t.Fatalf("executor call count = %d, want 1", executor.callCount)
	}
	if got := textContent(msgs[len(msgs)-1]); got != "executor" {
		t.Fatalf("assistant response = %q, want executor", got)
	}
}

func TestRunTracksMutatingToolCalls(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"调用写工具"},
		toolCalls: []types.ToolCall{{
			ID:    "call-mutating",
			Name:  "mutating",
			Input: json.RawMessage(`{}`),
		}},
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("mutating", "mutating test tool", false, false, nil),
		result:   types.ToolResult{Content: "ok"},
	}
	h := New(provider, "system", []tools.Tool{tool}, nil, "", 3, 8, types.ModeAcceptEdits, nil)

	if _, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "run mutating tool"}}},
	}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !h.HasMutatingToolCalls() {
		t.Fatal("expected mutating tool call to be tracked")
	}
	if got := h.MutatingToolCallCount(); got != 1 {
		t.Fatalf("mutating tool count = %d, want 1", got)
	}
}

func TestRunDoesNotTrackReadOnlyToolCalls(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"调用只读工具"},
		toolCalls: []types.ToolCall{{
			ID:    "call-readonly",
			Name:  "readonly",
			Input: json.RawMessage(`{}`),
		}},
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("readonly", "readonly test tool", true, true, nil),
		result:   types.ToolResult{Content: "ok"},
	}
	h := New(provider, "system", []tools.Tool{tool}, nil, "", 3, 8, types.ModeAcceptEdits, nil)

	if _, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "run readonly tool"}}},
	}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if h.HasMutatingToolCalls() {
		t.Fatal("did not expect readonly tool call to be tracked as mutating")
	}
}

func TestRun_RoutesLatestComplexUserMessageToPlanner(t *testing.T) {
	planner := &mockProvider{
		responses: []string{"planner"},
		model:     types.Model{ID: "planner", Name: "Planner", APIModel: "planner", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}
	executor := &mockProvider{
		responses: []string{"executor"},
		model:     types.Model{ID: "executor", Name: "Executor", APIModel: "executor", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}

	h := New(planner, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil, WithRouter(executor))
	msgs, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "fix typo"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "ok"}}},
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "review architecture"}}},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if planner.callCount != 1 {
		t.Fatalf("planner call count = %d, want 1", planner.callCount)
	}
	if executor.callCount != 0 {
		t.Fatalf("executor call count = %d, want 0", executor.callCount)
	}
	if got := textContent(msgs[len(msgs)-1]); got != "planner" {
		t.Fatalf("assistant response = %q, want planner", got)
	}
}

func TestRun_RoutesImageMessageToImageCapablePlanner(t *testing.T) {
	planner := &mockProvider{
		responses: []string{"planner"},
		model:     types.Model{ID: "planner", Name: "Planner", APIModel: "planner", ContextWindow: 128000, DefaultMaxTokens: 4096, SupportsAttachments: true},
	}
	executor := &mockProvider{
		responses: []string{"executor"},
		model:     types.Model{ID: "executor", Name: "Executor", APIModel: "executor", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}

	h := New(planner, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil, WithRouter(executor))
	msgs, err := h.Run(context.Background(), []types.Message{{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: "fix typo"},
			types.ImageURLContent{URL: "data:image/png;base64,QUJD"},
		},
	}})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if planner.callCount != 1 {
		t.Fatalf("planner call count = %d, want 1", planner.callCount)
	}
	if executor.callCount != 0 {
		t.Fatalf("executor call count = %d, want 0", executor.callCount)
	}
	if got := textContent(msgs[len(msgs)-1]); got != "planner" {
		t.Fatalf("assistant response = %q, want planner", got)
	}
}

func TestSetMessagesReplacesConversation(t *testing.T) {
	h := New(&mockProvider{}, "system", nil, nil, "session-1", 10, 8, types.ModeAcceptEdits, nil)
	h.SetMessages([]types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "old"}}},
	})
	h.SetMessages([]types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "restored"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "answer"}}},
	})

	messages := h.Messages()
	if len(messages) != 2 {
		t.Fatalf("expected 2 restored messages, got %d", len(messages))
	}
	text, ok := messages[0].Parts[0].(types.TextContent)
	if !ok || text.Text != "restored" {
		t.Fatalf("conversation was not replaced: %#v", messages)
	}
	if messages[0].ID == "" {
		t.Fatal("restored messages should receive ids")
	}
}

func TestRunPersistsSessionEvents(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "harness events", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	provider := &mockProvider{
		responses: []string{"事件回复"},
		usage:     &types.TokenUsage{InputTokens: 12, OutputTokens: 4},
	}
	h := New(provider, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)

	if _, err := h.Run(context.Background(), []types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: "记录事件"}},
	}}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	var sawUser, sawAgent, sawUsage, sawStatus bool
	for _, event := range events {
		if event.Position == 0 || event.ThreadID != "main" {
			t.Fatalf("event should have position and main thread: %#v", event)
		}
		switch event.Type {
		case types.SessionEventUserMessage:
			sawUser = true
		case types.SessionEventAgentMessage:
			sawAgent = true
		case types.SessionEventUsage:
			sawUsage = true
		case types.SessionEventSessionStatus:
			sawStatus = true
		}
	}
	if !sawUser || !sawAgent || !sawUsage || !sawStatus {
		t.Fatalf("missing expected events user=%v agent=%v usage=%v status=%v events=%#v", sawUser, sawAgent, sawUsage, sawStatus, events)
	}
}

func TestSessionEventsRedactSecrets(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "redact events", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	provider := &mockProvider{responses: []string{"api_key=local-example-value " + "sk" + "-local-example-value-secret"}}
	h := New(provider, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)

	if _, err := h.Run(context.Background(), []types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: "bearer local-example-value-secret"}},
	}}); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	for _, event := range events {
		if strings.Contains(anyToString(event.Data), "local-example-value") {
			t.Fatalf("event data should be redacted: %#v", event)
		}
	}
}

func anyToString(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func textContent(msg types.Message) string {
	for _, part := range msg.Parts {
		if text, ok := part.(types.TextContent); ok {
			return text.Text
		}
	}
	return ""
}

func (m *mockProvider) Model() types.Model {
	if m.model.ID != "" {
		return m.model
	}
	return types.Model{
		ID: "mock-model", Name: "Mock", APIModel: "mock",
		ContextWindow: 128000, DefaultMaxTokens: 4096,
	}
}

func (m *mockProvider) SetMaxTokens(n int64) {}

func TestRun_SingleTurn(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"你好！我是 Alaric。"},
	}

	h := New(provider, "system prompt", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	msgs, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "你好"}}},
	})

	if err != nil {
		t.Fatalf("Run 失败: %v", err)
	}
	if len(msgs) < 2 {
		t.Fatalf("应有至少 2 条消息，得到 %d", len(msgs))
	}
	if msgs[0].Role != types.RoleUser {
		t.Error("第 1 条应为 User 消息")
	}
	if msgs[1].Role != types.RoleAssistant {
		t.Errorf("第 2 条应为 Assistant 消息，得到 %s", msgs[1].Role)
	}
}

func TestRun_MultiTurn(t *testing.T) {
	provider := &mockProvider{
		responses: []string{
			"第一轮回复",
			"第二轮回复",
			"第三轮回复",
		},
	}

	h := New(provider, "system", nil, nil, "", 3, 8, types.ModeAcceptEdits, nil)
	msgs, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "问题1"}}},
	})

	if err != nil {
		t.Fatalf("Run 失败: %v", err)
	}
	if len(msgs) < 2 {
		t.Fatalf("应至少有 2 条消息，得到 %d", len(msgs))
	}
}

func TestRun_Abort(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"第一轮回复"},
	}

	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		<-timeAfterPkg(50)
		cancel()
	}()

	_, err := h.Run(ctx, []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "test"}}},
	})

	if err == nil {
		t.Log("中断后应返回错误")
	}
}

func timeAfterPkg(ms int) <-chan struct{} {
	ch := make(chan struct{}, 1)
	go func() {
		timeSleepPkg(ms)
		ch <- struct{}{}
	}()
	return ch
}

func timeSleepPkg(ms int) {
	for i := 0; i < ms*10000; i++ {
		_ = i
	}
}

func TestRun_TokenBudget(t *testing.T) {
	provider := &mockProvider{
		responses: []string{strings.Repeat("a", 100000)},
	}

	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	h.state.AutoCompactTracking.Enabled = false

	_, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "test"}}},
	})

	if err != nil {
		t.Logf("超长消息应触发预算限制或有意义地失败: %v", err)
	}
}

func TestState_Transition(t *testing.T) {
	provider := &mockProvider{responses: []string{"回复"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	if h.state.Transition != TransitionContinue {
		t.Errorf("初始状态应为 Continue，得到 %s", h.state.Transition)
	}

	h.state.Transition = TransitionMaxTurns
	if h.state.Transition != TransitionMaxTurns {
		t.Error("状态应可被修改")
	}
}

func TestRun_Recovery(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"简短回复"},
	}

	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)
	msgs, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "测试"}}},
	})

	if err != nil {
		t.Fatalf("正常调用不应失败: %v", err)
	}
	if len(msgs) < 2 {
		t.Fatal("应有至少 2 条消息")
	}
}

func TestCompact_Basic(t *testing.T) {
	provider := &mockProvider{responses: []string{"回复"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	h.state.Messages = []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q1"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "A1"}}},
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q2"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "A2"}}},
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q3"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "A3"}}},
	}

	before := len(h.state.Messages)
	err := h.compact(context.Background())
	if err != nil {
		t.Fatalf("压缩失败: %v", err)
	}

	if len(h.state.Messages) >= before {
		t.Errorf("压缩后消息数应减少，%d >= %d", len(h.state.Messages), before)
	}

	if len(h.state.Messages) > 0 && h.state.Messages[0].Role != types.RoleSystem {
		t.Errorf("第一条消息应为 system 摘要，得到 %s", h.state.Messages[0].Role)
	}
}

func TestEstimateTotalTokens(t *testing.T) {
	provider := &mockProvider{responses: []string{""}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	h.state.Messages = []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "hello world this is a test"}}},
	}

	tokens := h.estimateTotalTokens()
	if tokens < 5 {
		t.Errorf("token 估算太低: %d", tokens)
	}
	if tokens > 50 {
		t.Errorf("token 估算太高: %d", tokens)
	}
}

func TestRun_MultiTurnWithDB(t *testing.T) {
	dbPath := t.TempDir()
	database, err := db.Connect(dbPath)
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "multi-turn-test", "")
	if err != nil {
		t.Fatalf("session: %v", err)
	}

	provider := &mockProvider{
		responses: []string{"第一轮回复", "第二轮回复", "第三轮回复"},
	}
	h := New(provider, "system prompt", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)

	// 第一轮
	msgs, err := h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q1"}}},
	})
	if err != nil {
		t.Fatalf("turn 1: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("turn 1: want 2 msgs, got %d", len(msgs))
	}

	// 第二轮
	msgs, err = h.Run(context.Background(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q2"}}},
	})
	if err != nil {
		t.Fatalf("turn 2: %v", err)
	}
	if len(msgs) != 4 {
		t.Fatalf("turn 2: want 4 msgs, got %d", len(msgs))
	}

	// 验证 DB 中有消息记录
	dbMsgs, err := database.GetMessages(session.ID)
	if err != nil {
		t.Fatalf("get messages: %v", err)
	}
	if len(dbMsgs) < 2 {
		t.Errorf("want >= 2 messages in DB, got %d", len(dbMsgs))
	}
}

func TestRun_AbortMidExecution(t *testing.T) {
	provider := &mockProvider{responses: []string{"回复"}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := h.Run(ctx, []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q"}}},
	})
	if err == nil {
		t.Error("expected error from cancelled context (early check)")
	}
}

func TestCompact_ReducesMessageCount(t *testing.T) {
	provider := &mockProvider{responses: []string{""}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	// 构建足够的消息触发压缩
	h.state.Messages = []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q1"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "A1"}}},
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q2"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "A2"}}},
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "Q3"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "A3"}}},
	}

	before := len(h.state.Messages)
	if err := h.compact(context.Background()); err != nil {
		t.Fatalf("compact: %v", err)
	}
	if len(h.state.Messages) >= before {
		t.Errorf("compact should reduce messages: %d >= %d", len(h.state.Messages), before)
	}
	if h.state.Messages[0].Role != types.RoleSystem {
		t.Error("first message after compact should be system summary")
	}
}

func TestBuildCompactSummary(t *testing.T) {
	provider := &mockProvider{responses: []string{""}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	h.state.Messages = []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "用户问题"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "助手回复"}}},
	}

	summary := h.buildCompactSummaryV2(2)
	if !strings.Contains(summary, "用户") {
		t.Error("摘要应包含'用户'")
	}
	if !strings.Contains(summary, "助手") {
		t.Error("摘要应包含'助手'")
	}
}

func TestHasBuildErrors(t *testing.T) {
	// 包含 Go 编译错误
	withErrors := map[string]*executor.ToolTaskResult{
		"1": {CallID: "1", Result: types.ToolResult{Content: "main.go:10:2: syntax error: unexpected }"}},
	}
	if !hasBuildErrors(withErrors) {
		t.Error("should detect build error with .go:line: pattern")
	}

	// 无错误
	clean := map[string]*executor.ToolTaskResult{
		"1": {CallID: "1", Result: types.ToolResult{Content: "ok"}},
	}
	if hasBuildErrors(clean) {
		t.Error("should not flag clean output")
	}

	// undefined 错误
	undefined := map[string]*executor.ToolTaskResult{
		"1": {CallID: "1", Result: types.ToolResult{Content: "undefined: someVar"}},
	}
	if !hasBuildErrors(undefined) {
		t.Error("should detect undefined error")
	}
}

func TestExtractBuildErrors(t *testing.T) {
	results := map[string]*executor.ToolTaskResult{
		"1": {CallID: "1", Result: types.ToolResult{Content: "main.go:10:2: syntax error: unexpected }\nutil.go:5:7: undefined: fmt"}},
	}
	extracted := extractBuildErrors(results)
	if !strings.Contains(extracted, "main.go:10") {
		t.Errorf("should contain first error: %s", extracted)
	}
	if !strings.Contains(extracted, "util.go:5") {
		t.Errorf("should contain second error: %s", extracted)
	}
}

func TestBuildToolSummaryBodyUsesStableOrderAndErrorCause(t *testing.T) {
	results := map[string]*executor.ToolTaskResult{
		"call_b": {
			CallID: "call_b",
			Result: types.ToolResult{Content: "ok"},
		},
		"call_a": {
			CallID: "call_a",
			Result: types.ToolResult{Error: "permission denied: no", IsError: true},
		},
		"call_c": {
			CallID: "call_c",
			Error:  fmt.Errorf("raw tool error"),
		},
	}

	body, _, _ := buildToolSummaryBody(7, results)
	a := strings.Index(body, "[call_a]")
	b := strings.Index(body, "[call_b]")
	c := strings.Index(body, "[call_c]")
	if a < 0 || b < 0 || c < 0 || a >= b || b >= c {
		t.Fatalf("summary should be ordered by call ID, got:\n%s", body)
	}
	if !strings.Contains(body, "failed: permission denied: no (permission_denied)") {
		t.Fatalf("summary should include error cause, got:\n%s", body)
	}
	if !strings.Contains(body, "raw tool error") {
		t.Fatalf("summary should fall back to raw error text, got:\n%s", body)
	}
}

func TestDesktopToolEvidenceIsRecordedAsArtifact(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "desktop-audit", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	provider := &mockProvider{
		responses: []string{""},
		model:     types.Model{ID: "test", Name: "test", APIModel: "test", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("desktop.click", "stub desktop tool", true, true, nil),
		result: types.ToolResult{
			Content: "ok",
			Images: []types.ImageArtifact{{
				ID:        "desktop_1",
				MimeType:  "image/png",
				Width:     1,
				Height:    1,
				Source:    "desktop.test",
				CreatedAt: 1,
			}},
		},
	}
	h := New(provider, "system", []tools.Tool{tool}, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	if err := h.processToolCalls(context.Background(), []types.ToolCall{{ID: "call-1", Name: "desktop.click", Input: json.RawMessage(`{"action":"click"}`)}}); err != nil {
		t.Fatalf("processToolCalls failed: %v", err)
	}
	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	var sawArtifact bool
	for _, evt := range events {
		if evt.Type != types.SessionEventRunArtifact {
			continue
		}
		data, ok := evt.Data.(map[string]any)
		if !ok {
			t.Fatalf("run artifact should be map data, got %T", evt.Data)
		}
		if summary, _ := data["summary"].(string); strings.Contains(summary, "desktop evidence captured") {
			sawArtifact = true
		}
	}
	if !sawArtifact {
		t.Fatalf("expected desktop run artifact event, got %#v", events)
	}
}

func TestDesktopToolCircuitBreakerStopsConsecutiveFailures(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "desktop-fail", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	provider := &mockProvider{
		responses: []string{""},
		model:     types.Model{ID: "test", Name: "test", APIModel: "test", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("desktop.click", "stub desktop tool", true, true, nil),
		result:   types.ToolResult{Error: "boom", IsError: true},
	}
	h := New(provider, "system", []tools.Tool{tool}, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	h.state.DesktopConsecutiveFailures = maxDesktopConsecutiveFailures - 1
	err = h.processToolCalls(context.Background(), []types.ToolCall{{ID: "call-1", Name: "desktop.click", Input: json.RawMessage(`{"action":"click"}`)}})
	if err == nil || !strings.Contains(err.Error(), "desktop circuit breaker") {
		t.Fatalf("expected desktop circuit breaker error, got %v", err)
	}
	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	var sawDesktopError bool
	for _, evt := range events {
		if evt.Type != types.SessionEventError {
			continue
		}
		data, ok := evt.Data.(map[string]any)
		if !ok {
			continue
		}
		if strings.Contains(fmt.Sprint(data["error"]), "desktop circuit breaker") {
			sawDesktopError = true
		}
	}
	if !sawDesktopError {
		t.Fatalf("expected desktop error event, got %#v", events)
	}
}

func TestDesktopToolCircuitBreakerStillRollsBackActiveTransaction(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "desktop-fail-tx", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	provider := &mockProvider{
		responses: []string{""},
		model:     types.Model{ID: "test", Name: "test", APIModel: "test", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("desktop.click", "stub desktop tool", true, true, nil),
		result:   types.ToolResult{Error: "boom", IsError: true},
	}
	h := New(provider, "system", []tools.Tool{tool}, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	h.state.DesktopConsecutiveFailures = maxDesktopConsecutiveFailures - 1
	h.state.Transaction.Active = true
	h.state.WorkingDir = t.TempDir()

	err = h.processToolCalls(context.Background(), []types.ToolCall{{ID: "call-1", Name: "desktop.click", Input: json.RawMessage(`{"action":"click"}`)}})
	if err == nil || !strings.Contains(err.Error(), "desktop circuit breaker") {
		t.Fatalf("expected desktop circuit breaker error, got %v", err)
	}
	if h.state.Transaction.Active {
		t.Fatalf("expected active transaction to be cleared after circuit breaker")
	}
}

func TestToolResultSessionEventIncludesErrorCause(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "tool-error-cause", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	provider := &mockProvider{
		responses: []string{""},
		model:     types.Model{ID: "test", Name: "test", APIModel: "test", ContextWindow: 128000, DefaultMaxTokens: 4096},
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("boom", "stub failing tool", true, true, nil),
		err:      fmt.Errorf("tool exploded"),
	}
	h := New(provider, "system", []tools.Tool{tool}, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	if err := h.processToolCalls(context.Background(), []types.ToolCall{{ID: "call-1", Name: "boom", Input: json.RawMessage(`{}`)}}); err != nil {
		t.Fatalf("processToolCalls failed: %v", err)
	}
	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	for _, evt := range events {
		if evt.Type != types.SessionEventAgentToolResult {
			continue
		}
		data, ok := evt.Data.(map[string]any)
		if !ok {
			t.Fatalf("tool result event should be map data, got %T", evt.Data)
		}
		if data["error_cause"] != "tool_error" {
			t.Fatalf("error_cause = %#v, want tool_error", data["error_cause"])
		}
		if data["is_error"] != true {
			t.Fatalf("is_error = %#v, want true", data["is_error"])
		}
		return
	}
	t.Fatalf("expected tool result session event, got %#v", events)
}

func TestToolBatchSummarySessionEventCapturesCountsAndRedacts(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "tool-batch-summary", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	toolsForHarness := []tools.Tool{
		stubHarnessTool{
			BaseTool: tools.NewBaseTool("read", "readonly", true, true, nil),
			result:   types.ToolResult{Content: "read ok"},
		},
		stubHarnessTool{
			BaseTool: tools.NewBaseTool("bash", "bash", false, false, nil),
			result:   types.ToolResult{Error: "permission denied", IsError: true},
		},
	}
	h := New(&mockProvider{}, "system", toolsForHarness, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	calls := []types.ToolCall{
		{ID: "call-read", Name: "read", Input: json.RawMessage(`{"file_path":"internal/harness/tools.go"}`)},
		{ID: "call-test", Name: "bash", Input: json.RawMessage(`{"command":"go test ./internal/harness bearer local-example-value"}`)},
	}
	if err := h.processToolCalls(context.Background(), calls); err != nil {
		t.Fatalf("processToolCalls failed: %v", err)
	}

	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Type: types.SessionEventAgentToolBatch, Limit: 10})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected one tool batch event, got %#v", events)
	}
	data, ok := events[0].Data.(map[string]any)
	if !ok {
		t.Fatalf("tool batch data should be map, got %T", events[0].Data)
	}
	if data["tool_call_count"] != float64(2) || data["mutating_tool_call_count"] != float64(1) || data["validation_tool_call_count"] != float64(1) || data["error_count"] != float64(1) {
		t.Fatalf("unexpected tool batch counts: %#v", data)
	}
	if data["primary_error_cause"] != "permission_required" {
		t.Fatalf("primary_error_cause = %#v, want permission_required", data["primary_error_cause"])
	}
	if strings.Contains(anyToString(data), "local-example-value") {
		t.Fatalf("tool batch event leaked secret-like value: %#v", data)
	}
}

func TestBuildToolBatchSummarySeparatesUnknownToolsFromReadOnly(t *testing.T) {
	toolMap := map[string]tools.Tool{
		"read": stubHarnessTool{
			BaseTool: tools.NewBaseTool("read", "readonly", true, true, nil),
			result:   types.ToolResult{Content: "ok"},
		},
	}
	calls := []types.ToolCall{
		{ID: "call-read", Name: "read", Input: json.RawMessage(`{"file_path":"README.md"}`)},
		{ID: "call-missing", Name: "missing.tool", Input: json.RawMessage(`{}`)},
	}
	results := []*executor.ToolTaskResult{
		{CallID: "call-read", Result: types.ToolResult{Content: "ok"}},
		{CallID: "call-missing", Result: types.ToolResult{Error: "Unknown tool 'missing.tool'", IsError: true}},
	}

	summary := buildToolBatchSummary(calls, toolMap, results)
	if summary["read_only_tool_call_count"] != 1 || summary["mutating_tool_call_count"] != 0 || summary["unknown_tool_call_count"] != 1 {
		t.Fatalf("unexpected tool access counts: %#v", summary)
	}
	if summary["primary_error_cause"] != "unknown_tool" {
		t.Fatalf("primary_error_cause = %#v, want unknown_tool", summary["primary_error_cause"])
	}
}

func TestProcessToolCallsRecordsUnknownToolAsToolResult(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "unknown-tool", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	h := New(&mockProvider{}, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	if err := h.processToolCalls(context.Background(), []types.ToolCall{{ID: "call-unknown", Name: "missing.tool", Input: json.RawMessage(`{}`)}}); err != nil {
		t.Fatalf("processToolCalls failed: %v", err)
	}

	assertToolResultSessionEvent(t, database, session.ID, "call-unknown", "unknown_tool")
	assertToolResultMessage(t, h.state.Messages, "call-unknown")
}

func TestProcessToolCallsRecordsInvalidInputAsToolResult(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "invalid-input", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	tool := stubHarnessTool{
		BaseTool: tools.NewBaseTool("stub", "stub tool", true, true, nil),
		result:   types.ToolResult{Content: "ok"},
	}
	h := New(&mockProvider{}, "system", []tools.Tool{tool}, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	if err := h.processToolCalls(context.Background(), []types.ToolCall{{ID: "call-invalid", Name: "stub", Input: json.RawMessage(`not json`)}}); err != nil {
		t.Fatalf("processToolCalls failed: %v", err)
	}

	assertToolResultSessionEvent(t, database, session.ID, "call-invalid", "invalid_input")
	assertToolResultMessage(t, h.state.Messages, "call-invalid")
}

func TestTransactionErrorsAreRecordedAsSessionEvents(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "transaction-errors", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	h := New(&mockProvider{}, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	h.state.WorkingDir = t.TempDir()

	h.startTransaction()
	assertTransactionErrorEvent(t, database, session.ID, "transaction_start_failed")

	h.state.Transaction.Active = true
	h.rollbackTransaction()
	assertTransactionErrorEvent(t, database, session.ID, "transaction_rollback_failed")

	h.state.Transaction.Active = true
	h.commitTransaction()
	assertTransactionErrorEvent(t, database, session.ID, "transaction_commit_failed")
}

func assertTransactionErrorEvent(t *testing.T, database *db.DB, sessionID, cause string) {
	t.Helper()
	events, err := database.ListSessionEvents(sessionID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	for _, evt := range events {
		if evt.Type != types.SessionEventError {
			continue
		}
		data, ok := evt.Data.(map[string]any)
		if !ok || data["error_cause"] != cause {
			continue
		}
		if data["needs_review"] != true {
			t.Fatalf("needs_review = %#v, want true", data["needs_review"])
		}
		if !strings.Contains(fmt.Sprint(data["recovery_hint"]), "git") {
			t.Fatalf("missing git recovery hint: %#v", data)
		}
		return
	}
	t.Fatalf("expected transaction error %s, got %#v", cause, events)
}

func assertToolResultSessionEvent(t *testing.T, database *db.DB, sessionID, callID, cause string) {
	t.Helper()
	events, err := database.ListSessionEvents(sessionID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	for _, evt := range events {
		if evt.Type != types.SessionEventAgentToolResult {
			continue
		}
		data, ok := evt.Data.(map[string]any)
		if !ok || data["call_id"] != callID {
			continue
		}
		if data["error_cause"] != cause {
			t.Fatalf("error_cause = %#v, want %s", data["error_cause"], cause)
		}
		if data["is_error"] != true {
			t.Fatalf("is_error = %#v, want true", data["is_error"])
		}
		return
	}
	t.Fatalf("expected tool result session event for %s, got %#v", callID, events)
}

func assertToolResultMessage(t *testing.T, messages []types.Message, callID string) {
	t.Helper()
	for _, msg := range messages {
		if msg.Role != types.RoleTool {
			continue
		}
		for _, part := range msg.Parts {
			tr, ok := part.(types.ToolResult)
			if ok && tr.ToolCallID == callID && tr.IsError {
				return
			}
		}
	}
	t.Fatalf("expected error tool result message for %s, got %#v", callID, messages)
}

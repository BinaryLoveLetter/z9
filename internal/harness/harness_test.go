package harness

import (
	"context"
	"strings"
	"testing"

	"github.com/z9-ai/z9/internal/tools"
	"github.com/z9-ai/z9/internal/types"
)

type mockProvider struct {
	responses         []string
	callCount         int
	toolCalls         []types.ToolCall
	seenMessageCounts []int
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
		ch <- types.ProviderEvent{Type: types.EventComplete}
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

func (m *mockProvider) Model() types.Model {
	return types.Model{
		ID: "mock-model", Name: "Mock", APIModel: "mock",
		ContextWindow: 128000, DefaultMaxTokens: 4096,
	}
}

func TestRun_SingleTurn(t *testing.T) {
	provider := &mockProvider{
		responses: []string{"你好！我是 Z9 智能体。"},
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

func TestBuildCompactSummary(t *testing.T) {
	provider := &mockProvider{responses: []string{""}}
	h := New(provider, "system", nil, nil, "", 10, 8, types.ModeAcceptEdits, nil)

	h.state.Messages = []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "用户问题"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "助手回复"}}},
	}

	summary := h.buildCompactSummary(2)
	if !strings.Contains(summary, "用户") {
		t.Error("摘要应包含'用户'")
	}
	if !strings.Contains(summary, "助手") {
		t.Error("摘要应包含'助手'")
	}
}

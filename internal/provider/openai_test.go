package provider

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestProcessStream_MultiToolCalls(t *testing.T) {
	p := &openAIProvider{}
	ch := make(chan types.ProviderEvent, 10)

	stream := strings.NewReader(strings.Join([]string{
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"read","arguments":"{\"file_path\":\"main.go\"}"}},{"index":1,"id":"call_2","function":{"name":"ls","arguments":"{\"path\":\".\"}"}}]}}]}`,
		`data: {"choices":[{"finish_reason":"tool_calls","delta":{}}]}`,
		`data: [DONE]`,
		"",
	}, "\n"))

	go func() {
		defer close(ch)
		p.processStream(stream, ch)
	}()

	var toolCalls []types.ToolCall
	for ev := range ch {
		if ev.Type == types.EventToolUseStart && ev.Tool != nil {
			toolCalls = append(toolCalls, *ev.Tool)
		}
	}

	if len(toolCalls) != 2 {
		t.Fatalf("应聚合出 2 个工具调用，得到 %d", len(toolCalls))
	}
	if toolCalls[0].Name != "read" || !strings.Contains(string(toolCalls[0].Input), "main.go") {
		t.Fatalf("第一个工具调用未正确聚合: %#v", toolCalls[0])
	}
	if toolCalls[1].Name != "ls" {
		t.Fatalf("第二个工具调用未正确聚合: %#v", toolCalls[1])
	}
}

func TestBuildRequestBody_UsesReasoningTokens(t *testing.T) {
	p := &openAIProvider{
		cfg: ProviderConfig{
			Provider: types.ProviderOpenAI,
			Model: types.Model{
				APIModel:            "o3",
				DefaultMaxTokens:    100,
				CanReason:           true,
				ContextWindow:       200000,
				SupportsAttachments: true,
			},
		},
	}

	body, err := p.buildRequestBody(nil, "", nil, true)
	if err != nil {
		t.Fatalf("buildRequestBody 失败: %v", err)
	}
	if !strings.Contains(string(body), "max_completion_tokens") {
		t.Fatal("推理模型请求体应使用 max_completion_tokens")
	}
}

func TestBuildRequestBody_UsesReasoningEffortWhenSupported(t *testing.T) {
	p := &openAIProvider{
		cfg: ProviderConfig{
			Provider:        types.ProviderOpenAI,
			ReasoningEffort: ReasoningEffortHigh,
			Model: types.Model{
				APIModel:         "o3",
				DefaultMaxTokens: 100,
				CanReason:        true,
			},
		},
	}

	body, err := p.buildRequestBody(nil, "", nil, true)
	if err != nil {
		t.Fatalf("buildRequestBody failed: %v", err)
	}
	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("decode request: %v", err)
	}
	if req["reasoning_effort"] != "high" {
		t.Fatalf("reasoning_effort = %#v, want high; body=%s", req["reasoning_effort"], body)
	}
}

func TestBuildRequestBody_IgnoresReasoningEffortWhenUnsupported(t *testing.T) {
	p := &openAIProvider{
		cfg: ProviderConfig{
			Provider:        types.ProviderOpenAI,
			ReasoningEffort: ReasoningEffortHigh,
			Model: types.Model{
				APIModel:         "gpt-4.1",
				DefaultMaxTokens: 100,
				CanReason:        false,
			},
		},
	}

	body, err := p.buildRequestBody(nil, "", nil, true)
	if err != nil {
		t.Fatalf("buildRequestBody failed: %v", err)
	}
	if strings.Contains(string(body), "reasoning_effort") {
		t.Fatalf("unsupported model should not include reasoning_effort: %s", body)
	}
}

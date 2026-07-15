package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestParseResponse_SplitsThinkTags(t *testing.T) {
	p := &openAIProvider{}
	resp := p.parseResponse(&openAIChatResponse{
		Choices: []openAIChoice{{
			Message: openAIChatMessage{
				Content: "<think>hidden reasoning</think>\n\nfinal answer",
			},
		}},
		Usage: &openAIUsage{PromptTokens: 3, CompletionTokens: 4},
	})

	if len(resp.Content) != 2 {
		t.Fatalf("content parts = %d, want 2: %#v", len(resp.Content), resp.Content)
	}
	reasoning, ok := resp.Content[0].(types.ReasoningContent)
	if !ok || reasoning.Content != "hidden reasoning" {
		t.Fatalf("first part = %#v, want reasoning", resp.Content[0])
	}
	text, ok := resp.Content[1].(types.TextContent)
	if !ok || strings.Contains(text.Text, "<think>") || strings.TrimSpace(text.Text) != "final answer" {
		t.Fatalf("second part = %#v, want clean text", resp.Content[1])
	}
	if resp.Usage.InputTokens != 3 || resp.Usage.OutputTokens != 4 {
		t.Fatalf("usage = %#v", resp.Usage)
	}
}

func TestParseResponse_MapsCachedPromptTokens(t *testing.T) {
	p := &openAIProvider{}
	resp := p.parseResponse(&openAIChatResponse{
		Choices: []openAIChoice{{
			Message: openAIChatMessage{Content: "final answer"},
		}},
		Usage: &openAIUsage{
			PromptTokens:     100,
			CompletionTokens: 20,
			PromptTokensDetails: openAIPromptTokensDetails{
				CachedTokens: 40,
			},
		},
	})

	if resp.Usage.InputTokens != 100 || resp.Usage.OutputTokens != 20 || resp.Usage.CacheReadTokens != 40 {
		t.Fatalf("usage = %#v", resp.Usage)
	}
}

func TestProcessStream_EmitsOpenAIUsageChunk(t *testing.T) {
	p := &openAIProvider{}
	ch := make(chan types.ProviderEvent, 10)
	stream := strings.NewReader(strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"final"}}]}`,
		`data: {"choices":[{"finish_reason":"stop","delta":{}}]}`,
		`data: {"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":20,"prompt_tokens_details":{"cached_tokens":40}}}`,
		`data: [DONE]`,
		"",
	}, "\n"))

	go func() {
		defer close(ch)
		p.processStream(stream, ch)
	}()

	var usage *types.TokenUsage
	for ev := range ch {
		if ev.Type == types.EventComplete && ev.Usage != nil {
			usage = ev.Usage
		}
	}
	if usage == nil {
		t.Fatal("expected usage event")
	}
	if usage.InputTokens != 100 || usage.OutputTokens != 20 || usage.CacheReadTokens != 40 {
		t.Fatalf("usage = %#v", usage)
	}
}

func TestBuildRequestBody_IncludesStreamUsageOptions(t *testing.T) {
	p := &openAIProvider{cfg: ProviderConfig{Model: types.Model{APIModel: "gpt-test", DefaultMaxTokens: 100}}}
	body, err := p.buildRequestBody(nil, "", nil, true)
	if err != nil {
		t.Fatalf("buildRequestBody failed: %v", err)
	}
	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("decode request: %v", err)
	}
	opts, ok := req["stream_options"].(map[string]any)
	if !ok || opts["include_usage"] != true {
		t.Fatalf("stream_options = %#v; body=%s", req["stream_options"], body)
	}
}

func TestProcessStream_SplitsThinkTagsAcrossChunks(t *testing.T) {
	p := &openAIProvider{}
	ch := make(chan types.ProviderEvent, 10)
	stream := strings.NewReader(strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"<thi"}}]}`,
		`data: {"choices":[{"delta":{"content":"nk>hidden"}}]}`,
		`data: {"choices":[{"delta":{"content":" reasoning</think> final"}}]}`,
		`data: {"choices":[{"finish_reason":"stop","delta":{}}]}`,
		"",
	}, "\n"))

	go func() {
		defer close(ch)
		p.processStream(stream, ch)
	}()

	var thinking, text string
	for ev := range ch {
		switch ev.Type {
		case types.EventThinkingDelta:
			thinking += ev.Delta
		case types.EventContentDelta:
			text += ev.Delta
		}
	}
	if thinking != "hidden reasoning" {
		t.Fatalf("thinking = %q", thinking)
	}
	if strings.TrimSpace(text) != "final" || strings.Contains(text, "<think>") {
		t.Fatalf("text = %q", text)
	}
}

func TestNewOpenAIProvider_DefaultsMiniMaxBaseURL(t *testing.T) {
	p, err := newOpenAIProvider(types.ProviderMiniMax, ProviderConfig{})
	if err != nil {
		t.Fatalf("newOpenAIProvider failed: %v", err)
	}
	if p.cfg.BaseURL != "https://api.minimaxi.com/v1" {
		t.Fatalf("BaseURL = %q", p.cfg.BaseURL)
	}
}

func TestNewOpenAIProvider_DefaultsMiMoBaseURL(t *testing.T) {
	p, err := newOpenAIProvider(types.ProviderMiMo, ProviderConfig{})
	if err != nil {
		t.Fatalf("newOpenAIProvider failed: %v", err)
	}
	if p.cfg.BaseURL != "https://token-plan-cn.xiaomimimo.com/v1" {
		t.Fatalf("BaseURL = %q", p.cfg.BaseURL)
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

func TestBuildRequestBody_UsesStableMiMoShape(t *testing.T) {
	p := &openAIProvider{
		cfg: ProviderConfig{
			Provider: types.ProviderMiMo,
			Model: types.Model{
				Provider:         types.ProviderMiMo,
				APIModel:         "mimo-v2.5-pro",
				DefaultMaxTokens: 128,
				CanReason:        true,
			},
		},
	}

	body, err := p.buildRequestBody(nil, "", nil, false)
	if err != nil {
		t.Fatalf("buildRequestBody failed: %v", err)
	}
	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("decode request: %v", err)
	}
	if req["model"] != "mimo-v2.5-pro" {
		t.Fatalf("model = %#v", req["model"])
	}
	if req["max_completion_tokens"] != float64(128) {
		t.Fatalf("max_completion_tokens = %#v; body=%s", req["max_completion_tokens"], body)
	}
	if _, ok := req["max_tokens"]; ok {
		t.Fatalf("MiMo request must not include max_tokens: %s", body)
	}
	thinking, ok := req["thinking"].(map[string]any)
	if !ok || thinking["type"] != "disabled" {
		t.Fatalf("thinking = %#v; body=%s", req["thinking"], body)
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

func TestOpenAIConvertMessagesUsesStringForTextOnlyContent(t *testing.T) {
	p := &openAIProvider{}

	messages, err := p.convertMessages([]types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: "hello"}},
	}}, "system prompt")
	if err != nil {
		t.Fatalf("convertMessages failed: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %#v", messages)
	}
	if messages[0].Content != "system prompt" {
		t.Fatalf("system content = %#v", messages[0].Content)
	}
	if messages[1].Content != "hello" {
		t.Fatalf("user content = %#v", messages[1].Content)
	}
}

func TestOpenAIConvertMessagesIncludesNativeImageURL(t *testing.T) {
	p := &openAIProvider{
		cfg: ProviderConfig{
			Model: types.Model{
				ID:                  "gpt-4o-mini",
				APIModel:            "gpt-4o-mini",
				SupportsAttachments: true,
			},
		},
	}

	messages, err := p.convertMessages([]types.Message{{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: "inspect"},
			types.ImageURLContent{URL: "data:image/png;base64,QUJD", Detail: "high"},
		},
	}}, "")
	if err != nil {
		t.Fatalf("convertMessages failed: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("messages = %#v", messages)
	}
	blocks, ok := messages[0].Content.([]openAIContentBlock)
	if !ok || len(blocks) != 2 {
		t.Fatalf("content blocks = %#v", messages[0].Content)
	}
	if blocks[1].Type != "image_url" || blocks[1].ImageURL == nil {
		t.Fatalf("image block = %#v", blocks[1])
	}
	if blocks[1].ImageURL.URL != "data:image/png;base64,QUJD" || blocks[1].ImageURL.Detail != "high" {
		t.Fatalf("image_url = %#v", blocks[1].ImageURL)
	}
}

func TestOpenAIConvertMessagesRejectsImageForTextOnlyModel(t *testing.T) {
	p := &openAIProvider{
		cfg: ProviderConfig{
			Model: types.Model{ID: "text-only", APIModel: "text-only"},
		},
	}

	_, err := p.convertMessages([]types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.ImageURLContent{URL: "data:image/png;base64,QUJD"}},
	}}, "")
	if err == nil || !strings.Contains(err.Error(), "does not support image attachments") {
		t.Fatalf("err = %v", err)
	}
}

func TestAnthropicConvertMessagesIncludesNativeImageSource(t *testing.T) {
	p := &anthropicProvider{
		cfg: ProviderConfig{
			Model: types.Model{
				ID:                  "claude-sonnet-4",
				APIModel:            "claude-sonnet-4-20250514",
				SupportsAttachments: true,
			},
		},
	}

	messages, err := p.convertMessages([]types.Message{{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: "inspect"},
			types.ImageURLContent{URL: "data:image/jpeg;base64,QUJD"},
		},
	}})
	if err != nil {
		t.Fatalf("convertMessages failed: %v", err)
	}
	if len(messages) != 1 || len(messages[0].Content) != 2 {
		t.Fatalf("messages = %#v", messages)
	}
	image := messages[0].Content[1]
	if image.Type != "image" || image.Source == nil {
		t.Fatalf("image block = %#v", image)
	}
	if image.Source.Type != "base64" || image.Source.MediaType != "image/jpeg" || image.Source.Data != "QUJD" {
		t.Fatalf("image source = %#v", image.Source)
	}
}

func TestAnthropicConvertMessagesRejectsRemoteImageURL(t *testing.T) {
	p := &anthropicProvider{
		cfg: ProviderConfig{
			Model: types.Model{
				ID:                  "claude-sonnet-4",
				APIModel:            "claude-sonnet-4-20250514",
				SupportsAttachments: true,
			},
		},
	}

	_, err := p.convertMessages([]types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.ImageURLContent{URL: "https://example.test/image.png"}},
	}})
	if err == nil || !strings.Contains(err.Error(), "base64 data URL") {
		t.Fatalf("err = %v", err)
	}
}

func TestGeminiConvertMessagesIncludesNativeInlineImage(t *testing.T) {
	p := &geminiProvider{
		cfg: ProviderConfig{
			Model: types.Model{
				ID:                  "gemini-2.5-flash",
				APIModel:            "gemini-2.5-flash",
				SupportsAttachments: true,
			},
		},
	}

	messages, err := p.convertMessages([]types.Message{{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.TextContent{Text: "inspect"},
			types.ImageURLContent{URL: "data:image/png;base64,QUJD"},
		},
	}})
	if err != nil {
		t.Fatalf("convertMessages failed: %v", err)
	}
	if len(messages) != 1 || len(messages[0].Parts) != 2 {
		t.Fatalf("messages = %#v", messages)
	}
	image := messages[0].Parts[1].InlineData
	if image == nil || image.MIMEType != "image/png" || string(image.Data) != "ABC" {
		t.Fatalf("inline image = %#v", image)
	}
}

func TestOpenAIVisionServiceAnalyzeSendsImageInput(t *testing.T) {
	var gotAuth string
	var gotPath string
	var gotReq map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"output":[{"content":[{"type":"output_text","text":"layout looks stable"}]}]}`))
	}))
	defer server.Close()

	service := NewOpenAIVisionService(OpenAIVisionConfig{
		APIKey:     "test",
		BaseURL:    server.URL,
		Model:      "gpt-4o-mini",
		Provider:   types.ProviderOpenAI,
		Detail:     "high",
		HTTPClient: server.Client(),
	})
	obs, err := service.Analyze(context.Background(), types.ImageArtifact{
		ID:       "img_1",
		MimeType: "image/png",
		DataURL:  "data:image/png;base64,AAAA",
	}, "inspect ui", types.VisionOptions{})
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if obs.Mode != "adapter" || obs.Summary != "layout looks stable" {
		t.Fatalf("unexpected observation: %#v", obs)
	}
	if gotAuth != "Bearer test" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if gotPath != "/responses" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotReq["model"] != "gpt-4o-mini" {
		t.Fatalf("model = %#v", gotReq["model"])
	}
	rawInput, ok := gotReq["input"].([]any)
	if !ok || len(rawInput) != 1 {
		t.Fatalf("input = %#v", gotReq["input"])
	}
	msg := rawInput[0].(map[string]any)
	content := msg["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("content = %#v", content)
	}
	image := content[1].(map[string]any)
	if image["type"] != "input_image" || image["image_url"] != "data:image/png;base64,AAAA" || image["detail"] != "high" {
		t.Fatalf("image content = %#v", image)
	}
}

func TestOpenAIVisionServiceCapabilitiesMissingKey(t *testing.T) {
	service := NewOpenAIVisionService(OpenAIVisionConfig{Model: "gpt-4o-mini"})
	caps := service.Capabilities()
	if caps.Enabled || !caps.SupportsImages || caps.Status == "" {
		t.Fatalf("unexpected capabilities: %#v", caps)
	}
}

func TestGeminiVisionServiceAnalyzeSendsInlineImage(t *testing.T) {
	var gotPath string
	var gotReq map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"gemini sees layout"}]}}]}`))
	}))
	defer server.Close()

	service, err := NewGeminiVisionService(context.Background(), GeminiVisionConfig{
		APIKey:     "test",
		BaseURL:    server.URL,
		Model:      "gemini-2.5-flash",
		Provider:   types.ProviderGemini,
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatalf("NewGeminiVisionService failed: %v", err)
	}
	obs, err := service.Analyze(context.Background(), types.ImageArtifact{
		ID:       "img_1",
		MimeType: "image/png",
		DataURL:  "data:image/png;base64,QUJD",
	}, "inspect ui", types.VisionOptions{})
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if obs.Mode != "adapter" || obs.Summary != "gemini sees layout" {
		t.Fatalf("unexpected observation: %#v", obs)
	}
	if gotPath != "/v1beta/models/gemini-2.5-flash:generateContent" {
		t.Fatalf("path = %q", gotPath)
	}
	contents, ok := gotReq["contents"].([]any)
	if !ok || len(contents) != 1 {
		t.Fatalf("contents = %#v", gotReq["contents"])
	}
	parts := contents[0].(map[string]any)["parts"].([]any)
	if len(parts) != 2 {
		t.Fatalf("parts = %#v", parts)
	}
	inline := parts[1].(map[string]any)["inlineData"].(map[string]any)
	if inline["mimeType"] != "image/png" || inline["data"] != "QUJD" {
		t.Fatalf("inline image = %#v", inline)
	}
}

func TestGeminiVisionServiceCapabilitiesMissingKey(t *testing.T) {
	service, err := NewGeminiVisionService(context.Background(), GeminiVisionConfig{Model: "gemini-2.5-flash"})
	if err != nil {
		t.Fatalf("NewGeminiVisionService failed: %v", err)
	}
	caps := service.Capabilities()
	if caps.Enabled || !caps.SupportsImages || caps.Provider != string(types.ProviderGemini) {
		t.Fatalf("unexpected capabilities: %#v", caps)
	}
}

func TestAnthropicVisionServiceAnalyzeSendsImageInput(t *testing.T) {
	var gotPath string
	var gotReq map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"content":[{"type":"text","text":"anthropic sees layout"}],"usage":{"input_tokens":1,"output_tokens":2}}`))
	}))
	defer server.Close()

	service := NewAnthropicVisionService(AnthropicVisionConfig{
		APIKey:     "test",
		BaseURL:    server.URL,
		Model:      "claude-sonnet-4-20250514",
		Provider:   types.ProviderAnthropic,
		HTTPClient: server.Client(),
	})
	obs, err := service.Analyze(context.Background(), types.ImageArtifact{
		ID:       "img_1",
		MimeType: "image/png",
		DataURL:  "data:image/png;base64,AAAA",
	}, "inspect ui", types.VisionOptions{})
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if obs.Mode != "adapter" || obs.Summary != "anthropic sees layout" {
		t.Fatalf("unexpected observation: %#v", obs)
	}
	if gotPath != "/messages" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotReq["model"] != "claude-sonnet-4-20250514" {
		t.Fatalf("model = %#v", gotReq["model"])
	}
	messages, ok := gotReq["messages"].([]any)
	if !ok || len(messages) != 1 {
		t.Fatalf("messages = %#v", gotReq["messages"])
	}
	content := messages[0].(map[string]any)["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("content = %#v", content)
	}
	image := content[1].(map[string]any)
	if image["type"] != "image" {
		t.Fatalf("image block = %#v", image)
	}
	source := image["source"].(map[string]any)
	if source["type"] != "base64" || source["media_type"] != "image/png" {
		t.Fatalf("image source = %#v", source)
	}
}

func TestAnthropicVisionServiceCapabilitiesMissingKey(t *testing.T) {
	service := NewAnthropicVisionService(AnthropicVisionConfig{Model: "claude-sonnet-4-20250514"})
	caps := service.Capabilities()
	if caps.Enabled || !caps.SupportsImages || caps.Provider != string(types.ProviderAnthropic) {
		t.Fatalf("unexpected capabilities: %#v", caps)
	}
}

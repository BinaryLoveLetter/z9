package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// OpenAI Provider — OpenAI API compatible (covers OpenAI/Groq/OpenRouter/XAI/Azure/Ollama)
// ============================================================================

const openAIDefaultBaseURL = "https://api.openai.com/v1"

type openAIProvider struct {
	cfg    ProviderConfig
	client *http.Client
}

func newOpenAIProvider(providerType types.ModelProvider, cfg ProviderConfig) (*openAIProvider, error) {
	cfg.Provider = providerType
	if cfg.BaseURL == "" {
		switch providerType {
		case types.ProviderOpenAI:
			cfg.BaseURL = openAIDefaultBaseURL
		case types.ProviderGroq:
			cfg.BaseURL = "https://api.groq.com/openai/v1"
		case types.ProviderOllama:
			cfg.BaseURL = "http://localhost:11434/v1"
		case types.ProviderMiniMax:
			cfg.BaseURL = "https://api.minimaxi.com/v1"
		case types.ProviderMiMo:
			cfg.BaseURL = "https://token-plan-cn.xiaomimimo.com/v1"
		}
	}
	return &openAIProvider{
		cfg: cfg,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}, nil
}

func (p *openAIProvider) SetMaxTokens(n int64) { p.cfg.MaxTokens = n }

func (p *openAIProvider) Model() types.Model {
	return p.cfg.Model
}

// ============================================================================
// ============================================================================
// SendMessages �?non-streaming call
// ============================================================================

func (p *openAIProvider) SendMessages(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) (*types.ProviderResponse, error) {
	body, err := p.buildRequestBody(messages, systemPrompt, tools, false)
	if err != nil {
		return nil, err
	}

	attempts := 0
	for {
		attempts++
		req, err := p.newRequest(ctx, "chat/completions", body)
		if err != nil {
			return nil, err
		}

		resp, err := p.client.Do(req)
		if err != nil {
			retry, after, retryErr := shouldRetry(attempts, err)
			if retryErr != nil {
				return nil, retryErr
			}
			if retry {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(time.Duration(after) * time.Millisecond):
					continue
				}
			}
			if retryErr != nil {
				return nil, retryErr
			}
			return nil, fmt.Errorf("API request failed: %w", err)
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			_ = resp.Body.Close()
			if retry, after, _ := shouldRetry(attempts, fmt.Errorf("status %d", resp.StatusCode)); retry {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(time.Duration(after) * time.Millisecond):
					continue
				}
			}
			return nil, p.handleError(resp)
		}

		if resp.StatusCode != http.StatusOK {
			defer func() { _ = resp.Body.Close() }()
			return nil, p.handleError(resp)
		}
		defer func() { _ = resp.Body.Close() }()

		var result openAIChatResponse
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, fmt.Errorf("decode response failed: %w", err)
		}

		return p.parseResponse(&result), nil
	}
}

// ============================================================================
// StreamResponse �?streaming call (SSE)
// ============================================================================

func (p *openAIProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 100)

	go func() {
		defer close(ch)
		defer safego.RecoverFunc("provider.openai_stream", func(err error) {
			ch <- types.ProviderEvent{Type: types.EventError, Error: err}
		})

		body, err := p.buildRequestBody(messages, systemPrompt, tools, true)
		if err != nil {
			ch <- types.ProviderEvent{Type: types.EventError, Error: err}
			return
		}

		attempts := 0
		for {
			attempts++
			req, err := p.newRequest(ctx, "chat/completions", body)
			if err != nil {
				ch <- types.ProviderEvent{Type: types.EventError, Error: err}
				return
			}

			resp, err := p.client.Do(req)
			if err != nil {
				retry, after, retryErr := shouldRetry(attempts, err)
				if retry {
					select {
					case <-ctx.Done():
						return
					case <-time.After(time.Duration(after) * time.Millisecond):
						continue
					}
				}
				if retryErr != nil {
					ch <- types.ProviderEvent{Type: types.EventError, Error: retryErr}
				} else {
					ch <- types.ProviderEvent{Type: types.EventError, Error: err}
				}
				return
			}

			if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
				_ = resp.Body.Close()
				if retry, after, _ := shouldRetry(attempts, fmt.Errorf("status %d", resp.StatusCode)); retry {
					select {
					case <-ctx.Done():
						return
					case <-time.After(time.Duration(after) * time.Millisecond):
						continue
					}
				}
				ch <- types.ProviderEvent{Type: types.EventError, Error: p.handleError(resp)}
				return
			}

			if resp.StatusCode != http.StatusOK {
				defer func() { _ = resp.Body.Close() }()
				ch <- types.ProviderEvent{Type: types.EventError, Error: p.handleError(resp)}
				return
			}
			defer func() { _ = resp.Body.Close() }()

			p.processStream(resp.Body, ch)
			return
		}
	}()

	return ch
}

// ============================================================================
// 请求构建
// ============================================================================

func (p *openAIProvider) buildRequestBody(messages []types.Message, systemPrompt string, tools []tools.ToolDef, stream bool) ([]byte, error) {
	convertedMessages, err := p.convertMessages(messages, systemPrompt)
	if err != nil {
		return nil, err
	}
	req := openAIChatRequest{
		Model:    p.cfg.Model.APIModel,
		Messages: convertedMessages,
		Stream:   stream,
	}
	if stream {
		req.StreamOptions = &openAIStreamOptions{IncludeUsage: true}
	}

	if p.cfg.MaxTokens > 0 {
		req.MaxTokens = p.cfg.MaxTokens
	} else {
		req.MaxTokens = p.cfg.Model.DefaultMaxTokens
	}

	if len(tools) > 0 {
		req.Tools = p.convertTools(tools)
	}

	// 推理模型使用 max_completion_tokens
	providerType := p.cfg.Provider
	if providerType == "" {
		providerType = p.cfg.Model.Provider
	}
	if ModelCapabilities(providerType, p.cfg.Model).UsesMaxCompletionTokens {
		req.MaxCompletionTokens = req.MaxTokens
		req.MaxTokens = 0
	}
	if effort := effectiveReasoningEffort(providerType, p.cfg.Model, p.cfg.ReasoningEffort); effort != "" {
		req.ReasoningEffort = string(effort)
	}
	if providerType == types.ProviderMiMo {
		// MiMo 的工具调用在关闭 thinking 时更稳定，也无需跨轮回传 reasoning_content。
		req.Thinking = &openAIThinkingConfig{Type: "disabled"}
	}

	return json.Marshal(req)
}

func (p *openAIProvider) convertMessages(messages []types.Message, systemPrompt string) ([]openAIMessage, error) {
	result := make([]openAIMessage, 0)

	if systemPrompt != "" {
		result = append(result, openAIMessage{
			Role:    string(types.RoleSystem),
			Content: systemPrompt,
		})
	}

	for _, msg := range messages {
		if msg.Role == types.RoleTool {
			for _, part := range msg.Parts {
				if tr, ok := part.(types.ToolResult); ok {
					result = append(result, openAIMessage{
						Role:       string(types.RoleTool),
						ToolCallID: tr.ToolCallID,
						Content:    tr.Content,
					})
				}
			}
			continue
		}

		blocks, toolCalls, err := p.convertContentParts(msg.Parts)
		if err != nil {
			return nil, err
		}
		m := openAIMessage{
			Role:    string(msg.Role),
			Content: blocks,
		}
		if len(toolCalls) > 0 {
			m.Content = ""
			m.ToolCalls = toolCalls
		} else if text, ok := textOnlyOpenAIContent(blocks); ok {
			m.Content = text
		}
		if len(blocks) == 0 && len(toolCalls) == 0 {
			continue
		}
		result = append(result, m)
	}

	return result, nil
}

func textOnlyOpenAIContent(blocks []openAIContentBlock) (string, bool) {
	if len(blocks) == 0 {
		return "", false
	}
	var out strings.Builder
	for _, block := range blocks {
		if block.Type != "text" || block.ImageURL != nil || block.ToolCallID != "" {
			return "", false
		}
		out.WriteString(block.Text)
	}
	return out.String(), true
}

func (p *openAIProvider) convertContentParts(parts []types.ContentPart) ([]openAIContentBlock, []openAIToolCall, error) {
	var blocks []openAIContentBlock
	var toolCalls []openAIToolCall

	for _, part := range parts {
		switch v := part.(type) {
		case types.TextContent:
			blocks = append(blocks, openAIContentBlock{Type: "text", Text: v.Text})
		case types.ImageURLContent:
			if !p.cfg.Model.SupportsAttachments {
				return nil, nil, fmt.Errorf("model %s does not support image attachments", p.cfg.Model.ID)
			}
			imageURL := strings.TrimSpace(v.URL)
			if imageURL == "" {
				return nil, nil, fmt.Errorf("image URL is required")
			}
			blocks = append(blocks, openAIContentBlock{
				Type: "image_url",
				ImageURL: &openAIImageURL{
					URL:    imageURL,
					Detail: normalizeVisionDetail(v.Detail),
				},
			})
		case types.ToolCall:
			toolCalls = append(toolCalls, openAIToolCall{
				ID:   v.ID,
				Type: "function",
				Function: openAIFunctionCall{
					Name:      v.Name,
					Arguments: string(v.Input),
				},
			})
		}
	}

	return blocks, toolCalls, nil
}

func (p *openAIProvider) convertTools(tools []tools.ToolDef) []openAIToolDef {
	result := make([]openAIToolDef, len(tools))
	for i, td := range tools {
		props := make(map[string]any)
		required := make([]string, 0)

		for _, param := range td.Parameters {
			propDef := map[string]any{
				"type":        string(param.Type),
				"description": param.Description,
			}
			if param.Enum != nil {
				propDef["enum"] = param.Enum
			}
			props[param.Name] = propDef
			if param.Required {
				required = append(required, param.Name)
			}
		}

		result[i] = openAIToolDef{
			Type: "function",
			Function: openAIFunctionDef{
				Name:        td.Name,
				Description: td.Description,
				Parameters: map[string]any{
					"type":       "object",
					"properties": props,
					"required":   required,
				},
			},
		}
	}
	return result
}

// ============================================================================
// 响应解析
// ============================================================================

func (p *openAIProvider) parseResponse(resp *openAIChatResponse) *types.ProviderResponse {
	result := &types.ProviderResponse{}

	if len(resp.Choices) == 0 {
		return result
	}

	choice := resp.Choices[0]
	msg := choice.Message

	// 文本内容
	if msg.Content != "" {
		result.Content = append(result.Content, splitThinkContent(msg.Content)...)
	}

	// 工具调用
	for _, tc := range msg.ToolCalls {
		result.Content = append(result.Content, types.ToolCall{
			ID:    tc.ID,
			Name:  tc.Function.Name,
			Input: json.RawMessage(tc.Function.Arguments),
		})
	}

	// Token 用量
	if resp.Usage != nil {
		result.Usage = *openAITokenUsage(resp.Usage)
	}

	return result
}

func (p *openAIProvider) processStream(body io.Reader, ch chan<- types.ProviderEvent) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var (
		textBuf        strings.Builder
		tools          = make(map[int]*streamToolState)
		order          []int
		think          thinkSplitter
		contentStopped bool
		toolsEmitted   bool
	)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			finalizeOpenAIStream(ch, &think, &textBuf, tools, order, &contentStopped, &toolsEmitted)
			ch <- types.ProviderEvent{Type: types.EventComplete}
			return
		}

		var chunk openAIStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}

		if len(chunk.Choices) == 0 {
			if chunk.Usage != nil {
				finalizeOpenAIStream(ch, &think, &textBuf, tools, order, &contentStopped, &toolsEmitted)
				ch <- types.ProviderEvent{Type: types.EventComplete, Usage: openAITokenUsage(chunk.Usage)}
				return
			}
			continue
		}

		delta := chunk.Choices[0].Delta

		// 推理/思考过程增量（DeepSeek reasoner 等推理模型）
		if delta.ReasoningContent != "" {
			ch <- types.ProviderEvent{
				Type:  types.EventThinkingDelta,
				Delta: delta.ReasoningContent,
			}
		}

		// 文本增量
		if delta.Content != "" {
			emitThinkStreamParts(ch, think.push(delta.Content), &textBuf)
		}

		// 工具调用增量
		if len(delta.ToolCalls) > 0 {
			for _, tc := range delta.ToolCalls {
				index := tc.Index
				state, ok := tools[index]
				if !ok {
					state = &streamToolState{}
					tools[index] = state
					order = append(order, index)
				}
				if tc.ID != "" {
					state.id = tc.ID
				}
				if tc.Function.Name != "" {
					state.name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					state.arguments.WriteString(tc.Function.Arguments)
				}
			}
		}

		// finish_reason
		finish := chunk.Choices[0].FinishReason
		if finish != "" {
			finalizeOpenAIStream(ch, &think, &textBuf, tools, order, &contentStopped, &toolsEmitted)
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		ch <- types.ProviderEvent{Type: types.EventError, Error: fmt.Errorf("SSE stream error: %w", err)}
		return
	}

	finalizeOpenAIStream(ch, &think, &textBuf, tools, order, &contentStopped, &toolsEmitted)
	ch <- types.ProviderEvent{Type: types.EventComplete}
}

func finalizeOpenAIStream(ch chan<- types.ProviderEvent, think *thinkSplitter, textBuf *strings.Builder, tools map[int]*streamToolState, order []int, contentStopped, toolsEmitted *bool) {
	emitThinkStreamParts(ch, think.flush(), textBuf)
	if !*toolsEmitted {
		emitStreamToolCalls(ch, tools, order)
		*toolsEmitted = true
	}
	if textBuf.Len() > 0 && !*contentStopped {
		ch <- types.ProviderEvent{Type: types.EventContentStop}
		*contentStopped = true
	}
}

type thinkPart struct {
	thinking bool
	text     string
}

type thinkSplitter struct {
	inThinking bool
	pending    string
}

func splitThinkContent(text string) []types.ContentPart {
	var splitter thinkSplitter
	parts := splitter.push(text)
	parts = append(parts, splitter.flush()...)
	out := make([]types.ContentPart, 0, len(parts))
	for _, part := range parts {
		if part.text == "" {
			continue
		}
		if part.thinking {
			out = append(out, types.ReasoningContent{Content: part.text})
		} else {
			out = append(out, types.TextContent{Text: part.text})
		}
	}
	return out
}

func emitThinkStreamParts(ch chan<- types.ProviderEvent, parts []thinkPart, textBuf *strings.Builder) {
	for _, part := range parts {
		if part.text == "" {
			continue
		}
		if part.thinking {
			ch <- types.ProviderEvent{Type: types.EventThinkingDelta, Delta: part.text}
			continue
		}
		ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: part.text}
		if textBuf != nil {
			textBuf.WriteString(part.text)
		}
	}
}

func (s *thinkSplitter) push(text string) []thinkPart {
	if text == "" {
		return nil
	}
	s.pending += text
	var out []thinkPart
	for {
		if s.inThinking {
			idx := strings.Index(s.pending, "</think>")
			if idx < 0 {
				keep := keepThinkSuffixLen(s.pending, "</think>")
				emitLen := len(s.pending) - keep
				if emitLen > 0 {
					out = append(out, thinkPart{thinking: true, text: s.pending[:emitLen]})
					s.pending = s.pending[emitLen:]
				}
				return out
			}
			out = append(out, thinkPart{thinking: true, text: s.pending[:idx]})
			s.pending = s.pending[idx+len("</think>"):]
			s.inThinking = false
			continue
		}

		idx := strings.Index(s.pending, "<think>")
		if idx < 0 {
			keep := keepThinkSuffixLen(s.pending, "<think>")
			emitLen := len(s.pending) - keep
			if emitLen > 0 {
				out = append(out, thinkPart{text: s.pending[:emitLen]})
				s.pending = s.pending[emitLen:]
			}
			return out
		}
		out = append(out, thinkPart{text: s.pending[:idx]})
		s.pending = s.pending[idx+len("<think>"):]
		s.inThinking = true
	}
}

func (s *thinkSplitter) flush() []thinkPart {
	if s.pending == "" {
		return nil
	}
	part := thinkPart{thinking: s.inThinking, text: s.pending}
	s.pending = ""
	return []thinkPart{part}
}

func keepThinkSuffixLen(text, marker string) int {
	max := len(marker) - 1
	if len(text) < max {
		max = len(text)
	}
	for n := max; n > 0; n-- {
		if strings.HasPrefix(marker, text[len(text)-n:]) {
			return n
		}
	}
	return 0
}

type streamToolState struct {
	id        string
	name      string
	arguments strings.Builder
}

func emitStreamToolCalls(ch chan<- types.ProviderEvent, tools map[int]*streamToolState, order []int) {
	for _, index := range order {
		state := tools[index]
		if state == nil || state.id == "" || state.name == "" {
			continue
		}
		ch <- types.ProviderEvent{
			Type: types.EventToolUseStart,
			Tool: &types.ToolCall{
				ID:    state.id,
				Name:  state.name,
				Input: json.RawMessage(state.arguments.String()),
			},
		}
	}
}

// ============================================================================
// 请求辅助
// ============================================================================

func (p *openAIProvider) newRequest(ctx context.Context, path string, body []byte) (*http.Request, error) {
	url := strings.TrimRight(p.cfg.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if p.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	}
	for k, v := range p.cfg.ExtraHeaders {
		req.Header.Set(k, v)
	}

	return req, nil
}

func (p *openAIProvider) handleError(resp *http.Response) error {
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("API error (%d): read error response: %w", resp.StatusCode, err)
	}
	var errResp struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("API 错误 (%d): parse error response: %w", resp.StatusCode, err)
	}
	if errResp.Error.Message != "" {
		return fmt.Errorf("API 错误 (%d): %s", resp.StatusCode, errResp.Error.Message)
	}
	return fmt.Errorf("API 错误 (%d): %s", resp.StatusCode, string(body))
}

// ============================================================================
// OpenAI API 类型
// ============================================================================

type openAIChatRequest struct {
	Model               string                `json:"model"`
	Messages            []openAIMessage       `json:"messages"`
	MaxTokens           int64                 `json:"max_tokens,omitempty"`
	MaxCompletionTokens int64                 `json:"max_completion_tokens,omitempty"`
	ReasoningEffort     string                `json:"reasoning_effort,omitempty"`
	Temperature         float64               `json:"temperature,omitempty"`
	Tools               []openAIToolDef       `json:"tools,omitempty"`
	Stream              bool                  `json:"stream"`
	StreamOptions       *openAIStreamOptions  `json:"stream_options,omitempty"`
	Thinking            *openAIThinkingConfig `json:"thinking,omitempty"`
}

type openAIThinkingConfig struct {
	Type string `json:"type"`
}

type openAIStreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type openAIMessage struct {
	Role       string           `json:"role"`
	Content    any              `json:"content"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type openAIContentBlock struct {
	Type       string          `json:"type"`
	Text       string          `json:"text,omitempty"`
	ImageURL   *openAIImageURL `json:"image_url,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

type openAIImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

type openAIToolCall struct {
	Index    int                `json:"index,omitempty"`
	ID       string             `json:"id"`
	Type     string             `json:"type"`
	Function openAIFunctionCall `json:"function"`
}

type openAIFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type openAIToolDef struct {
	Type     string            `json:"type"`
	Function openAIFunctionDef `json:"function"`
}

type openAIFunctionDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type openAIChatResponse struct {
	ID      string         `json:"id"`
	Choices []openAIChoice `json:"choices"`
	Usage   *openAIUsage   `json:"usage,omitempty"`
}

type openAIChoice struct {
	Index        int               `json:"index"`
	Message      openAIChatMessage `json:"message"`
	FinishReason string            `json:"finish_reason"`
	Delta        openAIStreamDelta `json:"delta"`
}

type openAIChatMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAIStreamChunk struct {
	Choices []openAIStreamChoice `json:"choices"`
	Usage   *openAIUsage         `json:"usage,omitempty"`
}

type openAIStreamChoice struct {
	Index        int               `json:"index"`
	Delta        openAIStreamDelta `json:"delta"`
	FinishReason string            `json:"finish_reason"`
}

type openAIStreamDelta struct {
	Content          string           `json:"content,omitempty"`
	ReasoningContent string           `json:"reasoning_content,omitempty"`
	ToolCalls        []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAIUsage struct {
	PromptTokens        int                       `json:"prompt_tokens"`
	CompletionTokens    int                       `json:"completion_tokens"`
	TotalTokens         int                       `json:"total_tokens"`
	PromptTokensDetails openAIPromptTokensDetails `json:"prompt_tokens_details,omitempty"`
}

type openAIPromptTokensDetails struct {
	CachedTokens int `json:"cached_tokens,omitempty"`
}

func openAITokenUsage(usage *openAIUsage) *types.TokenUsage {
	if usage == nil {
		return nil
	}
	return &types.TokenUsage{
		InputTokens:     int64(usage.PromptTokens),
		OutputTokens:    int64(usage.CompletionTokens),
		CacheReadTokens: int64(usage.PromptTokensDetails.CachedTokens),
	}
}

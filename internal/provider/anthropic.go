package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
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

const anthropicDefaultBaseURL = "https://api.anthropic.com/v1"
const anthropicVersion = "2023-06-01"

type anthropicProvider struct {
	cfg    ProviderConfig
	client *http.Client
}

func newAnthropicProvider(providerType types.ModelProvider, cfg ProviderConfig) (*anthropicProvider, error) {
	cfg.Provider = providerType
	if cfg.BaseURL == "" {
		cfg.BaseURL = anthropicDefaultBaseURL
	}
	return &anthropicProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: 120 * time.Second},
	}, nil
}

func (p *anthropicProvider) Model() types.Model { return p.cfg.Model }

func (p *anthropicProvider) SetMaxTokens(n int64) { p.cfg.MaxTokens = n }

func (p *anthropicProvider) SendMessages(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) (*types.ProviderResponse, error) {
	body, err := p.buildRequestBody(messages, systemPrompt, tools, false)
	if err != nil {
		return nil, err
	}

	attempts := 0
	for {
		attempts++
		req, err := p.newRequest(ctx, "messages", body)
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
			return nil, fmt.Errorf("anthropic API request failed: %w", err)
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

		var result anthropicResponse
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, fmt.Errorf("decode response failed: %w", err)
		}

		return p.parseResponse(&result), nil
	}
}

func (p *anthropicProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 100)

	go func() {
		defer close(ch)
		defer safego.RecoverFunc("provider.anthropic_stream", func(err error) {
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
			req, err := p.newRequest(ctx, "messages", body)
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

func (p *anthropicProvider) buildRequestBody(messages []types.Message, systemPrompt string, tools []tools.ToolDef, stream bool) ([]byte, error) {
	// Wrap system prompt with cache_control for prompt caching
	var system any = systemPrompt
	if systemPrompt != "" {
		system = []anthropicContentBlock{
			{Type: "text", Text: systemPrompt, CacheControl: &anthropicCacheCtrl{Type: "ephemeral"}},
		}
	}
	req := anthropicRequest{
		Model:     p.cfg.Model.APIModel,
		MaxTokens: p.cfg.Model.DefaultMaxTokens,
		Stream:    stream,
		System:    system,
	}
	convertedMessages, err := p.convertMessages(messages)
	if err != nil {
		return nil, err
	}
	req.Messages = convertedMessages

	if len(tools) > 0 {
		req.Tools = p.convertTools(tools)
	}

	if p.cfg.MaxTokens > 0 {
		req.MaxTokens = p.cfg.MaxTokens
	}

	return json.Marshal(req)
}

func (p *anthropicProvider) convertMessages(messages []types.Message) ([]anthropicMessage, error) {
	result := make([]anthropicMessage, 0)

	// Mark first 3 messages for prompt caching (system context + initial turns)
	cacheEphemeral := &anthropicCacheCtrl{Type: "ephemeral"}
	cacheCount := 3
	if cacheCount > len(messages)-1 {
		cacheCount = len(messages) - 1
	}
	if cacheCount < 0 {
		cacheCount = 0
	}

	for msgIdx, msg := range messages {
		role := string(msg.Role)
		if msg.Role == types.RoleTool {
			role = "user"
		}
		am := anthropicMessage{Role: role}

		var content []anthropicContentBlock
		var toolCalls []types.ToolCall

		for _, part := range msg.Parts {
			switch v := part.(type) {
			case types.TextContent:
				content = append(content, anthropicContentBlock{
					Type: "text", Text: v.Text,
				})
			case types.ImageURLContent:
				if !p.cfg.Model.SupportsAttachments {
					return nil, fmt.Errorf("model %s does not support image attachments", p.cfg.Model.ID)
				}
				data, mimeType, err := decodeVisionDataURL(v.URL)
				if err != nil {
					return nil, err
				}
				content = append(content, anthropicContentBlock{
					Type: "image",
					Source: &anthropicImageSource{
						Type:      "base64",
						MediaType: mimeType,
						Data:      base64.StdEncoding.EncodeToString(data),
					},
				})
			case types.ToolCall:
				toolCalls = append(toolCalls, v)
			case types.ToolResult:
				content = append(content, anthropicContentBlock{
					Type:      "tool_result",
					ToolUseID: v.ToolCallID,
					Content:   v.Content,
					IsError:   v.IsError,
				})
			case types.ReasoningContent:
				content = append(content, anthropicContentBlock{
					Type:     "thinking",
					Thinking: v.Content,
				})
			}
		}

		if len(toolCalls) > 0 {
			for _, tc := range toolCalls {
				content = append(content, anthropicContentBlock{
					Type:  "tool_use",
					ID:    tc.ID,
					Name:  tc.Name,
					Input: mustParseJSON(string(tc.Input)),
				})
			}
		}

		// Mark the last content block of cached messages for prompt caching
		if msgIdx < cacheCount && len(content) > 0 {
			content[len(content)-1].CacheControl = cacheEphemeral
		}

		if len(content) == 0 {
			continue
		}

		am.Content = content
		result = append(result, am)
	}

	return result, nil
}

func (p *anthropicProvider) convertTools(tools []tools.ToolDef) []anthropicTool {
	result := make([]anthropicTool, len(tools))
	for i, td := range tools {
		props := make(map[string]any)
		required := make([]string, 0)

		for _, param := range td.Parameters {
			props[param.Name] = map[string]any{
				"type":        string(param.Type),
				"description": param.Description,
			}
			if param.Required {
				required = append(required, param.Name)
			}
		}

		result[i] = anthropicTool{
			Name:        td.Name,
			Description: td.Description,
			InputSchema: anthropicInputSchema{
				Type:       "object",
				Properties: props,
				Required:   required,
			},
		}
	}
	return result
}

func (p *anthropicProvider) parseResponse(resp *anthropicResponse) *types.ProviderResponse {
	result := &types.ProviderResponse{}

	for _, block := range resp.Content {
		switch block.Type {
		case "text":
			result.Content = append(result.Content, types.TextContent{Text: block.Text})
		case "tool_use":
			inputJSON, _ := json.Marshal(block.Input)
			result.Content = append(result.Content, types.ToolCall{
				ID:    block.ID,
				Name:  block.Name,
				Input: json.RawMessage(inputJSON),
			})
		}
	}

	result.Usage = types.TokenUsage{
		InputTokens:         int64(resp.Usage.InputTokens + resp.Usage.CacheCreationInputTokens + resp.Usage.CacheReadInputTokens),
		OutputTokens:        int64(resp.Usage.OutputTokens),
		CacheCreationTokens: int64(resp.Usage.CacheCreationInputTokens),
		CacheReadTokens:     int64(resp.Usage.CacheReadInputTokens),
	}

	return result
}

func (p *anthropicProvider) processStream(body io.Reader, ch chan<- types.ProviderEvent) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var (
		currentToolID    string
		currentToolName  string
		currentToolInput strings.Builder
		totalUsage       types.TokenUsage
	)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")

		var event anthropicStreamEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		switch event.Type {
		case "message_start":
			if event.Message != nil && event.Message.Usage != nil {
				totalUsage = anthropicTokenUsage(event.Message.Usage)
			}

		case "content_block_start":
			if event.ContentBlock != nil {
				switch event.ContentBlock.Type {
				case "text":
					// text block start
				case "tool_use":
					currentToolID = event.ContentBlock.ID
					currentToolName = event.ContentBlock.Name
					currentToolInput.Reset()
				}
			}

		case "content_block_delta":
			if event.Delta != nil {
				switch event.Delta.Type {
				case "text_delta":
					ch <- types.ProviderEvent{
						Type:  types.EventContentDelta,
						Delta: event.Delta.Text,
					}
				case "input_json_delta":
					currentToolInput.WriteString(event.Delta.PartialJSON)
				}
			}

		case "content_block_stop":
			if currentToolID != "" {
				ch <- types.ProviderEvent{
					Type: types.EventToolUseStart,
					Tool: &types.ToolCall{
						ID:    currentToolID,
						Name:  currentToolName,
						Input: json.RawMessage(currentToolInput.String()),
					},
				}
				currentToolID = ""
			}

		case "message_delta":
			if event.Usage != nil {
				if event.Usage.InputTokens != 0 ||
					event.Usage.CacheCreationInputTokens != 0 ||
					event.Usage.CacheReadInputTokens != 0 {
					totalUsage.InputTokens = int64(event.Usage.InputTokens + event.Usage.CacheCreationInputTokens + event.Usage.CacheReadInputTokens)
					totalUsage.CacheCreationTokens = int64(event.Usage.CacheCreationInputTokens)
					totalUsage.CacheReadTokens = int64(event.Usage.CacheReadInputTokens)
				}
				if event.Usage.OutputTokens != 0 {
					totalUsage.OutputTokens = int64(event.Usage.OutputTokens)
				}
				ch <- types.ProviderEvent{
					Type:  types.EventComplete,
					Usage: &totalUsage,
				}
			}

		case "message_stop":
			ch <- types.ProviderEvent{Type: types.EventContentStop}
			return

		case "error":
			ch <- types.ProviderEvent{
				Type:  types.EventError,
				Error: fmt.Errorf("anthropic 流式错误: %+v", event.Error),
			}
			return
		}
	}
}

func (p *anthropicProvider) newRequest(ctx context.Context, path string, body []byte) (*http.Request, error) {
	url := strings.TrimRight(p.cfg.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.cfg.APIKey)
	req.Header.Set("anthropic-version", anthropicVersion)
	for k, v := range p.cfg.ExtraHeaders {
		req.Header.Set(k, v)
	}

	return req, nil
}

func (p *anthropicProvider) handleError(resp *http.Response) error {
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("anthropic API error (%d): read error response: %w", resp.StatusCode, err)
	}
	var errResp struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("anthropic API error (%d): parse error response: %w", resp.StatusCode, err)
	}
	if errResp.Error.Message != "" {
		return fmt.Errorf("anthropic API error (%d): %s �?%s", resp.StatusCode, errResp.Error.Type, errResp.Error.Message)
	}
	return fmt.Errorf("anthropic API error (%d): %s", resp.StatusCode, string(body))
}

// ============================================================================
// Anthropic API 类型
// ============================================================================

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int64              `json:"max_tokens"`
	Stream    bool               `json:"stream"`
	System    any                `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
	Tools     []anthropicTool    `json:"tools,omitempty"`
}

type anthropicMessage struct {
	Role    string                  `json:"role"`
	Content []anthropicContentBlock `json:"content"`
}

type anthropicContentBlock struct {
	Type         string                `json:"type"`
	Text         string                `json:"text,omitempty"`
	Source       *anthropicImageSource `json:"source,omitempty"`
	Thinking     string                `json:"thinking,omitempty"`
	ID           string                `json:"id,omitempty"`
	Name         string                `json:"name,omitempty"`
	Input        any                   `json:"input,omitempty"`
	ToolUseID    string                `json:"tool_use_id,omitempty"`
	Content      string                `json:"content,omitempty"`
	IsError      bool                  `json:"is_error,omitempty"`
	CacheControl *anthropicCacheCtrl   `json:"cache_control,omitempty"`
}

type anthropicImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type anthropicCacheCtrl struct {
	Type string `json:"type"`
}

type anthropicTool struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	InputSchema anthropicInputSchema `json:"input_schema"`
}

type anthropicInputSchema struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Required   []string       `json:"required"`
}

type anthropicResponse struct {
	ID      string                  `json:"id"`
	Type    string                  `json:"type"`
	Role    string                  `json:"role"`
	Content []anthropicContentBlock `json:"content"`
	Usage   struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
	} `json:"usage"`
}

type anthropicStreamEvent struct {
	Type         string                  `json:"type"`
	ContentBlock *anthropicContentBlock  `json:"content_block,omitempty"`
	Delta        *anthropicStreamDelta   `json:"delta,omitempty"`
	Message      *anthropicStreamMessage `json:"message,omitempty"`
	Usage        *anthropicUsageInfo     `json:"usage,omitempty"`
	Error        any                     `json:"error,omitempty"`
	Index        int                     `json:"index"`
}

type anthropicStreamDelta struct {
	Type        string `json:"type"`
	Text        string `json:"text,omitempty"`
	PartialJSON string `json:"partial_json,omitempty"`
}

type anthropicStreamMessage struct {
	Usage *anthropicUsageInfo `json:"usage,omitempty"`
}

type anthropicUsageInfo struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
}

func anthropicTokenUsage(usage *anthropicUsageInfo) types.TokenUsage {
	if usage == nil {
		return types.TokenUsage{}
	}
	return types.TokenUsage{
		InputTokens:         int64(usage.InputTokens + usage.CacheCreationInputTokens + usage.CacheReadInputTokens),
		OutputTokens:        int64(usage.OutputTokens),
		CacheCreationTokens: int64(usage.CacheCreationInputTokens),
		CacheReadTokens:     int64(usage.CacheReadInputTokens),
	}
}

func mustParseJSON(s string) any {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return map[string]any{}
	}
	if v == nil {
		v = map[string]any{}
	}
	return v
}

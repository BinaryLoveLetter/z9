package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/google/uuid"
	"google.golang.org/genai"
)

const maxRetries = 8

func int32Saturating(n int64) int32 {
	if n <= 0 {
		return 0
	}
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(n)
}

// ============================================================================
// Gemini Provider — using Google genai SDK
// Ref: OpenCode provider/gemini.go
// ============================================================================

type geminiProvider struct {
	cfg    ProviderConfig
	client *genai.Client
}

func newGeminiProvider(providerType types.ModelProvider, cfg ProviderConfig) (*geminiProvider, error) {
	cfg.Provider = providerType
	apiKey := cfg.APIKey
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY not set")
	}

	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{APIKey: apiKey})
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	return &geminiProvider{cfg: cfg, client: client}, nil
}

func (p *geminiProvider) Model() types.Model { return p.cfg.Model }

func (p *geminiProvider) SetMaxTokens(n int64) { p.cfg.MaxTokens = n }

func (p *geminiProvider) SendMessages(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) (*types.ProviderResponse, error) {
	geminiMsgs, err := p.convertMessages(messages)
	if err != nil {
		return nil, err
	}
	if len(geminiMsgs) == 0 {
		return nil, fmt.Errorf("没有可发送的消息")
	}
	history := geminiMsgs[:len(geminiMsgs)-1]
	lastMsg := geminiMsgs[len(geminiMsgs)-1]

	cfg := &genai.GenerateContentConfig{
		MaxOutputTokens: int32Saturating(p.cfg.MaxTokens),
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: systemPrompt}},
		},
	}
	if len(tools) > 0 {
		cfg.Tools = p.convertTools(tools)
	}

	chat, err := p.client.Chats.Create(ctx, p.cfg.Model.APIModel, cfg, history)
	if err != nil {
		return nil, fmt.Errorf("gemini Chat 创建失败: %w", err)
	}

	attempts := 0
	for {
		attempts++
		parts := derefParts(lastMsg.Parts)
		resp, err := chat.SendMessage(ctx, parts...)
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
			return nil, fmt.Errorf("gemini API 错误: %w", err)
		}

		return p.parseResponse(resp), nil
	}
}

func (p *geminiProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 100)

	go func() {
		defer close(ch)
		defer safego.RecoverFunc("provider.gemini_stream", func(err error) {
			ch <- types.ProviderEvent{Type: types.EventError, Error: err}
		})

		geminiMsgs, err := p.convertMessages(messages)
		if err != nil {
			ch <- types.ProviderEvent{Type: types.EventError, Error: err}
			return
		}
		if len(geminiMsgs) == 0 {
			ch <- types.ProviderEvent{Type: types.EventError, Error: fmt.Errorf("没有可发送的消息")}
			return
		}
		history := geminiMsgs[:len(geminiMsgs)-1]
		lastMsg := geminiMsgs[len(geminiMsgs)-1]

		cfg := &genai.GenerateContentConfig{
			MaxOutputTokens: int32Saturating(p.cfg.MaxTokens),
			SystemInstruction: &genai.Content{
				Parts: []*genai.Part{{Text: systemPrompt}},
			},
		}
		if len(tools) > 0 {
			cfg.Tools = p.convertTools(tools)
		}

		chat, err := p.client.Chats.Create(ctx, p.cfg.Model.APIModel, cfg, history)
		if err != nil {
			ch <- types.ProviderEvent{Type: types.EventError, Error: fmt.Errorf("gemini Chat 创建失败: %w", err)}
			return
		}

		attempts := 0

		for {
			attempts++
			currentContent := ""
			var toolCalls []types.ToolCall

			ch <- types.ProviderEvent{Type: types.EventContentStart}

			streamParts := derefParts(lastMsg.Parts)
			streamErr := false
			for resp, err := range chat.SendMessageStream(ctx, streamParts...) {
				if err != nil {
					retry, after, retryErr := shouldRetry(attempts, err)
					if retryErr != nil {
						ch <- types.ProviderEvent{Type: types.EventError, Error: retryErr}
						return
					}
					if retry {
						select {
						case <-ctx.Done():
							return
						case <-time.After(time.Duration(after) * time.Millisecond):
						}
						streamErr = true
						break
					}
					ch <- types.ProviderEvent{Type: types.EventError, Error: err}
					return
				}

				if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
					for _, part := range resp.Candidates[0].Content.Parts {
						if part.Text != "" {
							delta := part.Text
							ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: delta}
							currentContent += delta
						}
						if part.FunctionCall != nil {
							args, _ := json.Marshal(part.FunctionCall.Args)
							id := "call_" + uuid.New().String()
							newCall := types.ToolCall{
								ID: id, Name: part.FunctionCall.Name,
								Input: json.RawMessage(args), Status: "completed",
							}
							toolCalls = append(toolCalls, newCall)
						}
					}
				}
			}

			if streamErr {
				chat, err = p.client.Chats.Create(ctx, p.cfg.Model.APIModel, cfg, history)
				if err != nil {
					ch <- types.ProviderEvent{Type: types.EventError, Error: fmt.Errorf("gemini Chat 重建失败: %w", err)}
					return
				}
				continue
			}

			ch <- types.ProviderEvent{Type: types.EventContentStop}
			ch <- types.ProviderEvent{Type: types.EventComplete}
			return
		}
	}()

	return ch
}

// ============================================================================
// 消息转换
// ============================================================================

func (p *geminiProvider) convertMessages(messages []types.Message) ([]*genai.Content, error) {
	var history []*genai.Content
	for _, msg := range messages {
		switch msg.Role {
		case types.RoleUser:
			var parts []*genai.Part
			for _, part := range msg.Parts {
				switch v := part.(type) {
				case types.TextContent:
					parts = append(parts, &genai.Part{Text: v.Text})
				case types.ImageURLContent:
					imagePart, err := p.convertImagePart(v)
					if err != nil {
						return nil, err
					}
					parts = append(parts, imagePart)
				}
			}
			if len(parts) > 0 {
				history = append(history, &genai.Content{Parts: parts, Role: "user"})
			}

		case types.RoleAssistant:
			var parts []*genai.Part
			for _, part := range msg.Parts {
				switch v := part.(type) {
				case types.TextContent:
					parts = append(parts, &genai.Part{Text: v.Text})
				case types.ImageURLContent:
					imagePart, err := p.convertImagePart(v)
					if err != nil {
						return nil, err
					}
					parts = append(parts, imagePart)
				case types.ToolCall:
					argsMap, _ := parseJSONToMap(string(v.Input))
					parts = append(parts, &genai.Part{
						FunctionCall: &genai.FunctionCall{Name: v.Name, Args: argsMap},
					})
				}
			}
			if len(parts) > 0 {
				history = append(history, &genai.Content{Role: "model", Parts: parts})
			}

		case types.RoleTool:
			for _, part := range msg.Parts {
				if result, ok := part.(types.ToolResult); ok {
					toolName := findToolName(messages, result.ToolCallID)
					response, _ := parseJSONToMap(result.Content)
					history = append(history, &genai.Content{
						Parts: []*genai.Part{
							{FunctionResponse: &genai.FunctionResponse{Name: toolName, Response: response}},
						},
						Role: "function",
					})
				}
			}
		}
	}
	return history, nil
}

func (p *geminiProvider) convertImagePart(image types.ImageURLContent) (*genai.Part, error) {
	if !p.cfg.Model.SupportsAttachments {
		return nil, fmt.Errorf("model %s does not support image attachments", p.cfg.Model.ID)
	}
	data, mimeType, err := decodeVisionDataURL(image.URL)
	if err != nil {
		return nil, err
	}
	return genai.NewPartFromBytes(data, mimeType), nil
}

func (p *geminiProvider) convertTools(tools []tools.ToolDef) []*genai.Tool {
	declarations := make([]*genai.FunctionDeclaration, 0, len(tools))
	for _, td := range tools {
		props := make(map[string]*genai.Schema)
		required := make([]string, 0)

		for _, param := range td.Parameters {
			schemaType := genai.TypeString
			switch param.Type {
			case "number":
				schemaType = genai.TypeNumber
			case "boolean":
				schemaType = genai.TypeBoolean
			case "array":
				schemaType = genai.TypeArray
			case "object":
				schemaType = genai.TypeObject
			}
			props[param.Name] = &genai.Schema{
				Type:        schemaType,
				Description: param.Description,
			}
			if param.Required {
				required = append(required, param.Name)
			}
		}

		declarations = append(declarations, &genai.FunctionDeclaration{
			Name:        td.Name,
			Description: td.Description,
			Parameters: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: props,
				Required:   required,
			},
		})
	}
	return []*genai.Tool{{FunctionDeclarations: declarations}}
}

func (p *geminiProvider) parseResponse(resp *genai.GenerateContentResponse) *types.ProviderResponse {
	result := &types.ProviderResponse{}
	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
		for _, part := range resp.Candidates[0].Content.Parts {
			if part.Text != "" {
				result.Content = append(result.Content, types.TextContent{Text: part.Text})
			}
			if part.FunctionCall != nil {
				args, _ := json.Marshal(part.FunctionCall.Args)
				result.Content = append(result.Content, types.ToolCall{
					ID:   "call_" + uuid.New().String(),
					Name: part.FunctionCall.Name, Input: json.RawMessage(args),
				})
			}
		}
	}
	return result
}

// ============================================================================
// Retry logic — shared by all Providers
// ============================================================================

func shouldRetry(attempts int, err error) (bool, int64, error) {
	if attempts > maxRetries {
		return false, 0, fmt.Errorf("max retries reached (%d): %w", maxRetries, err)
	}
	if err == io.EOF || err == context.Canceled {
		return false, 0, err
	}

	errMsg := strings.ToLower(err.Error())
	retryIndicators := []string{
		"rate limit", "quota exceeded", "too many requests",
		"429", "529", "500 internal", "503",
		"resource exhausted", "server error",
		"request timed out", "connection reset",
	}

	isRetryable := false
	for _, indicator := range retryIndicators {
		if strings.Contains(errMsg, indicator) {
			isRetryable = true
			break
		}
	}

	if !isRetryable {
		return false, 0, err
	}

	backoffMs := int64(1000 * (1 << (attempts - 1))) // 1s, 2s, 4s, 8s...
	jitterMs := int64(float64(backoffMs) * 0.3)
	retryMs := backoffMs + jitterMs
	if retryMs > 60000 {
		retryMs = 60000
	} // 60s limit
	return true, retryMs, nil
}

// ============================================================================
// 辅助函数
// ============================================================================

func parseJSONToMap(s string) (map[string]any, error) {
	var result map[string]any
	if err := json.Unmarshal([]byte(s), &result); err != nil {
		return map[string]any{"result": s}, nil
	}
	return result, nil
}

func findToolName(messages []types.Message, toolCallID string) string {
	for _, msg := range messages {
		if msg.Role != types.RoleAssistant {
			continue
		}
		for _, part := range msg.Parts {
			if tc, ok := part.(types.ToolCall); ok && tc.ID == toolCallID {
				return tc.Name
			}
		}
	}
	return "unknown"
}

func derefParts(parts []*genai.Part) []genai.Part {
	result := make([]genai.Part, len(parts))
	for i, p := range parts {
		if p != nil {
			result[i] = *p
		}
	}
	return result
}

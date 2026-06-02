package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"

	"time"
)

type ollamaProvider struct {
	cfg ProviderConfig
}

func newOllamaProvider(cfg ProviderConfig) Provider {
	cfg.Provider = types.ProviderOllama
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:11434/v1"
	}
	return &ollamaProvider{cfg: cfg}
}

func (p *ollamaProvider) Model() types.Model { return p.cfg.Model }

func (p *ollamaProvider) SetMaxTokens(n int64) { p.cfg.MaxTokens = n }

var ollamaClient = &http.Client{Timeout: 120 * time.Second}

func (p *ollamaProvider) SendMessages(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) (*types.ProviderResponse, error) {
	// Ollama has OpenAI-compatible API, reuse
	proxy, _ := newOpenAIProvider(types.ProviderOllama, p.cfg)
	return proxy.SendMessages(ctx, messages, systemPrompt, tls)
}

func (p *ollamaProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent {
	proxy, _ := newOpenAIProvider(types.ProviderOllama, p.cfg)
	return proxy.StreamResponse(ctx, messages, systemPrompt, tls)
}

// ListOllamaModels returns installed models from a local Ollama instance.
func ListOllamaModels(baseURL string) ([]types.Model, error) {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	resp, err := http.Get(strings.TrimSuffix(baseURL, "/v1") + "/api/tags")
	if err != nil {
		return nil, fmt.Errorf("ollama list: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("ollama read models: %w", err)
	}
	var result struct {
		Models []struct {
			Name       string `json:"name"`
			ModifiedAt string `json:"modified_at"`
			Size       int64  `json:"size"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("ollama parse: %w", err)
	}
	models := make([]types.Model, 0, len(result.Models))
	for _, m := range result.Models {
		models = append(models, types.Model{
			ID:               types.ModelID("ollama:" + m.Name),
			Name:             fmt.Sprintf("%s (Ollama)", m.Name),
			Provider:         types.ProviderOllama,
			APIModel:         m.Name,
			ContextWindow:    131072,
			DefaultMaxTokens: 32768,
		})
	}
	return models, nil
}

// registerOllamaPresets adds recommended Ollama models.
func RegisterOllamaPresets(registry map[types.ModelID]types.Model) {
	presets := []types.Model{
		{
			ID: "qwen3-coder:30b", Name: "Qwen 3 Coder 30B (Ollama)",
			Provider: types.ProviderOllama, APIModel: "qwen3-coder:30b",
			ContextWindow: 131072, DefaultMaxTokens: 32768, SupportsAttachments: false,
		},
		{
			ID: "deepseek-coder-v3", Name: "DeepSeek Coder V3 (Ollama)",
			Provider: types.ProviderOllama, APIModel: "deepseek-coder-v3",
			ContextWindow: 131072, DefaultMaxTokens: 16384, CanReason: true, SupportsAttachments: false,
		},
		{
			ID: "llama4:latest", Name: "Llama 4 (Ollama)",
			Provider: types.ProviderOllama, APIModel: "llama4:latest",
			ContextWindow: 131072, DefaultMaxTokens: 32768, SupportsAttachments: false,
		},
		{
			ID: "codestral:22b", Name: "Codestral 22B (Ollama)",
			Provider: types.ProviderOllama, APIModel: "codestral:22b",
			ContextWindow: 32768, DefaultMaxTokens: 8192, SupportsAttachments: false,
		},
	}
	for _, m := range presets {
		registry[m.ID] = m
	}
}

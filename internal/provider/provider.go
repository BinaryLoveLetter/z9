package provider

import (
	"context"
	"fmt"
	"sync"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Provider 接口 — 多模型 LLM 提供商抽象层
// 参考: OpenCode provider.Provider + provider.ProviderClient
// ============================================================================

// Provider LLM 提供商接口
type Provider interface {
	SendMessages(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) (*types.ProviderResponse, error)
	StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent
	Model() types.Model
	SetMaxTokens(n int64)
}

// ProviderConfig Provider 配置
type ProviderConfig struct {
	APIKey          string
	BaseURL         string
	Provider        types.ModelProvider
	Model           types.Model
	MaxTokens       int64
	ReasoningEffort ReasoningEffort
	ContextWindow   int64 // 0=使用模型默认值, >0=覆盖 ContextWindow
	SystemPrompt    string
	ExtraHeaders    map[string]string
}

// NewProvider 工厂函数 — 根据 Provider 类型创建对应的实现
func NewProvider(provider types.ModelProvider, cfg ProviderConfig) (Provider, error) {
	switch provider {
	case types.ProviderOpenAI, types.ProviderGroq, types.ProviderOpenRouter,
		types.ProviderXAI, types.ProviderAzure, types.ProviderLocal,
		types.ProviderDeepSeek, types.ProviderMiniMax, types.ProviderMiMo:
		return newOpenAIProvider(provider, cfg)

	case types.ProviderAnthropic:
		return newAnthropicProvider(provider, cfg)

	case types.ProviderCopilot:
		return newCopilotProvider(provider, cfg)

	case types.ProviderGemini, types.ProviderVertexAI:
		return newGeminiProvider(provider, cfg)

	case types.ProviderOllama:
		return newOllamaProvider(cfg), nil

	case types.ProviderBedrock:
		return nil, fmt.Errorf("AWS Bedrock 暂未支持 (需要 SigV4 签名 + 独立 endpoint)，请使用标准 Anthropic API")

	default:
		return nil, fmt.Errorf("不支持的 Provider: %s", provider)
	}
}

// ============================================================================
// TokenCounter — Token 计数辅助
// ============================================================================

// 简单 token 估算: 英文约 4 char/token, 中文约 1.5 char/token
func estimateTokens(text string) int {
	chars := len([]rune(text))
	if chars == 0 {
		return 0
	}
	return chars / 4
}

// ============================================================================
// 全局支持的 Provider 列表 — 用于自动发现
// ============================================================================

// ProviderDetection 自动检测信息
type ProviderDetection struct {
	Provider    types.ModelProvider
	EnvAPIKey   string
	Description string
	BaseURL     string
}

// DetectableProviders 可自动检测的 Provider 列表（按优先级排列）
var DetectableProviders = []ProviderDetection{
	{Provider: types.ProviderAnthropic, EnvAPIKey: "ANTHROPIC_API_KEY", Description: "Anthropic Claude"},                                      // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderOpenAI, EnvAPIKey: "OPENAI_API_KEY", Description: "OpenAI GPT"},                                                  // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderGemini, EnvAPIKey: "GEMINI_API_KEY", Description: "Google Gemini"},                                               // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderGroq, EnvAPIKey: "GROQ_API_KEY", Description: "Groq"},                                                            // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderOpenRouter, EnvAPIKey: "OPENROUTER_API_KEY", Description: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1"}, // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderXAI, EnvAPIKey: "XAI_API_KEY", Description: "xAI Grok", BaseURL: "https://api.x.ai/v1"},                          // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderBedrock, EnvAPIKey: "", Description: "AWS Bedrock"},
	{Provider: types.ProviderAzure, EnvAPIKey: "AZURE_OPENAI_API_KEY", Description: "Azure OpenAI"}, // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderVertexAI, EnvAPIKey: "", Description: "Google Vertex AI"},
	{Provider: types.ProviderOllama, EnvAPIKey: "", Description: "Ollama (本地)", BaseURL: "http://localhost:11434/v1"},
	{Provider: types.ProviderDeepSeek, EnvAPIKey: "DEEPSEEK_API_KEY", Description: "DeepSeek", BaseURL: "https://api.deepseek.com"},           // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderMiniMax, EnvAPIKey: "MINIMAX_API_KEY", Description: "MiniMax", BaseURL: "https://api.minimaxi.com/v1"},           // #nosec G101 -- environment variable name, not a credential value.
	{Provider: types.ProviderMiMo, EnvAPIKey: "MIMO_API_KEY", Description: "Xiaomi MiMo", BaseURL: "https://token-plan-cn.xiaomimimo.com/v1"}, // #nosec G101 -- environment variable name, not a credential value.
}

// ============================================================================
// MultiProvider — 多 Provider 管理器
// ============================================================================

// MultiProvider 管理多个 Provider
type MultiProvider struct {
	providers       map[types.ModelProvider]Provider
	defaultProvider types.ModelProvider
	mu              sync.RWMutex
}

// NewMultiProvider 创建多 Provider 管理器
func NewMultiProvider() *MultiProvider {
	return &MultiProvider{
		providers: make(map[types.ModelProvider]Provider),
	}
}

// Register 注册 Provider
func (mp *MultiProvider) Register(provider Provider) {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	model := provider.Model()
	mp.providers[model.Provider] = provider
}

// SetDefault 设置默认 Provider
func (mp *MultiProvider) SetDefault(provider types.ModelProvider) {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	mp.defaultProvider = provider
}

// Get 获取指定 Provider
func (mp *MultiProvider) Get(provider types.ModelProvider) (Provider, bool) {
	mp.mu.RLock()
	defer mp.mu.RUnlock()
	p, ok := mp.providers[provider]
	return p, ok
}

// Default 获取默认 Provider
func (mp *MultiProvider) Default() (Provider, error) {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	if mp.defaultProvider != "" {
		if p, ok := mp.providers[mp.defaultProvider]; ok {
			return p, nil
		}
	}
	// 回退: 返回第一个可用的
	for _, d := range DetectableProviders {
		if p, ok := mp.providers[d.Provider]; ok {
			return p, nil
		}
	}
	return nil, fmt.Errorf("没有可用的 Provider")
}

// List 列出所有已注册的 Provider
func (mp *MultiProvider) List() []types.ModelProvider {
	mp.mu.RLock()
	defer mp.mu.RUnlock()
	result := make([]types.ModelProvider, 0, len(mp.providers))
	for p := range mp.providers {
		result = append(result, p)
	}
	return result
}

func (mp *MultiProvider) Count() int {
	mp.mu.RLock()
	defer mp.mu.RUnlock()
	return len(mp.providers)
}

package models

import (
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 模型注册 — 所有支持的 LLM 模型
// 参考: OpenCode models/ 下各文件
// ============================================================================

// SupportedModels 全局模型注册表
var SupportedModels = make(map[types.ModelID]types.Model)

// ProviderPopularity 自动发现的 Provider 优先级
var ProviderPopularity = map[types.ModelProvider]int{
	types.ProviderAnthropic:  1,
	types.ProviderCopilot:    2,
	types.ProviderOpenAI:     3,
	types.ProviderGemini:     4,
	types.ProviderGroq:       5,
	types.ProviderOpenRouter: 6,
	types.ProviderBedrock:    7,
	types.ProviderAzure:      8,
	types.ProviderVertexAI:   9,
	types.ProviderXAI:        10,
	types.ProviderDeepSeek:   11,
	types.ProviderMiniMax:    12,
	types.ProviderMiMo:       13,
	types.ProviderOllama:     14,
}

func init() {
	registerAnthropicModels()
	registerOpenAIModels()
	registerGeminiModels()
	registerGroqModels()
	registerXAIModels()
	registerOpenRouterModels()
	registerDeepSeekModels()
	registerMiniMaxModels()
	registerMiMoModels()
}

// ============================================================================
// Anthropic 模型
// ============================================================================

func registerAnthropicModels() {
	models := []types.Model{
		{
			ID: "claude-sonnet-4-20250514", Name: "Claude Sonnet 4",
			Provider: types.ProviderAnthropic, APIModel: "claude-sonnet-4-20250514",
			CostPer1MInput: 3.00, CostPer1MInputCached: 3.75,
			CostPer1MOutput: 15.00, CostPer1MOutputCached: 0.30,
			ContextWindow: 1048576, DefaultMaxTokens: 64000,
			CanReason: true, SupportsAttachments: true,
		},
		{
			ID: "claude-opus-4-20250514", Name: "Claude Opus 4",
			Provider: types.ProviderAnthropic, APIModel: "claude-opus-4-20250514",
			CostPer1MInput: 15.00, CostPer1MInputCached: 18.75,
			CostPer1MOutput: 75.00, CostPer1MOutputCached: 1.50,
			ContextWindow: 1048576, DefaultMaxTokens: 32000,
			CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "claude-3.5-sonnet", Name: "Claude 3.5 Sonnet",
			Provider: types.ProviderAnthropic, APIModel: "claude-3-5-sonnet-latest",
			CostPer1MInput: 3.00, CostPer1MInputCached: 3.75,
			CostPer1MOutput: 15.00, CostPer1MOutputCached: 0.30,
			ContextWindow: 200000, DefaultMaxTokens: 8192,
			CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "claude-3.5-haiku", Name: "Claude 3.5 Haiku",
			Provider: types.ProviderAnthropic, APIModel: "claude-3-5-haiku-latest",
			CostPer1MInput: 0.80, CostPer1MInputCached: 1.00,
			CostPer1MOutput: 4.00, CostPer1MOutputCached: 0.08,
			ContextWindow: 200000, DefaultMaxTokens: 8192,
			CanReason: false, SupportsAttachments: true,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// OpenAI 模型
// ============================================================================

func registerOpenAIModels() {
	models := []types.Model{
		{
			ID: "gpt-4.1", Name: "GPT-4.1",
			Provider: types.ProviderOpenAI, APIModel: "gpt-4.1",
			CostPer1MInput: 2.00, CostPer1MInputCached: 0.50,
			CostPer1MOutput: 8.00, ContextWindow: 1047576,
			DefaultMaxTokens: 32000, CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "gpt-4.1-mini", Name: "GPT-4.1 Mini",
			Provider: types.ProviderOpenAI, APIModel: "gpt-4.1-mini",
			CostPer1MInput: 0.40, CostPer1MInputCached: 0.10,
			CostPer1MOutput: 1.60, ContextWindow: 1047576,
			DefaultMaxTokens: 32000, CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "gpt-4.1-nano", Name: "GPT-4.1 Nano",
			Provider: types.ProviderOpenAI, APIModel: "gpt-4.1-nano",
			CostPer1MInput: 0.10, CostPer1MInputCached: 0.025,
			CostPer1MOutput: 0.40, ContextWindow: 1047576,
			DefaultMaxTokens: 32000, CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "gpt-4o", Name: "GPT-4o",
			Provider: types.ProviderOpenAI, APIModel: "gpt-4o",
			CostPer1MInput: 2.50, CostPer1MInputCached: 1.25,
			CostPer1MOutput: 10.00, ContextWindow: 128000,
			DefaultMaxTokens: 16384, CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "gpt-4o-mini", Name: "GPT-4o Mini",
			Provider: types.ProviderOpenAI, APIModel: "gpt-4o-mini",
			CostPer1MInput: 0.15, CostPer1MInputCached: 0.075,
			CostPer1MOutput: 0.60, ContextWindow: 128000,
			DefaultMaxTokens: 16384, CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "o3", Name: "o3",
			Provider: types.ProviderOpenAI, APIModel: "o3",
			CostPer1MInput: 10.00, CostPer1MInputCached: 2.50,
			CostPer1MOutput: 40.00, ContextWindow: 200000,
			DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true,
		},
		{
			ID: "o3-mini", Name: "o3 Mini",
			Provider: types.ProviderOpenAI, APIModel: "o3-mini",
			CostPer1MInput: 1.10, CostPer1MInputCached: 0.55,
			CostPer1MOutput: 4.40, ContextWindow: 200000,
			DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: false,
		},
		{
			ID: "o4-mini", Name: "o4 Mini",
			Provider: types.ProviderOpenAI, APIModel: "o4-mini",
			CostPer1MInput: 1.10, CostPer1MInputCached: 0.275,
			CostPer1MOutput: 4.40, ContextWindow: 200000,
			DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// Gemini 模型
// ============================================================================

func registerGeminiModels() {
	models := []types.Model{
		{
			ID: "gemini-2.5-pro", Name: "Gemini 2.5 Pro",
			Provider: types.ProviderGemini, APIModel: "gemini-2.5-pro-exp-03-25",
			CostPer1MInput: 1.25, CostPer1MInputCached: 0.3125,
			CostPer1MOutput: 10.00, CostPer1MOutputCached: 2.50,
			ContextWindow: 1048576, DefaultMaxTokens: 65536,
			CanReason: true, SupportsAttachments: true,
		},
		{
			ID: "gemini-2.5-flash", Name: "Gemini 2.5 Flash",
			Provider: types.ProviderGemini, APIModel: "gemini-2.5-flash",
			CostPer1MInput: 0.15, CostPer1MInputCached: 0.0375,
			CostPer1MOutput: 0.60, ContextWindow: 1048576,
			DefaultMaxTokens: 65536, CanReason: false, SupportsAttachments: true,
		},
		{
			ID: "gemini-2.0-flash", Name: "Gemini 2.0 Flash",
			Provider: types.ProviderGemini, APIModel: "gemini-2.0-flash",
			CostPer1MInput: 0.10, CostPer1MOutput: 0.40,
			ContextWindow: 1048576, DefaultMaxTokens: 8192,
			CanReason: false, SupportsAttachments: true,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// Groq 模型
// ============================================================================

func registerGroqModels() {
	models := []types.Model{
		{
			ID: "llama-4-maverick", Name: "Llama 4 Maverick (Groq)",
			Provider: types.ProviderGroq, APIModel: "meta-llama/llama-4-maverick-17b-128e-instruct",
			CostPer1MInput: 0.20, CostPer1MOutput: 0.60,
			ContextWindow: 131072, DefaultMaxTokens: 32768,
			CanReason: false, SupportsAttachments: false,
		},
		{
			ID: "llama-4-scout", Name: "Llama 4 Scout (Groq)",
			Provider: types.ProviderGroq, APIModel: "meta-llama/llama-4-scout-17b-16e-instruct",
			CostPer1MInput: 0.15, CostPer1MOutput: 0.50,
			ContextWindow: 131072, DefaultMaxTokens: 32768,
			CanReason: false, SupportsAttachments: false,
		},
		{
			ID: "qwen-qwq", Name: "Qwen QWQ 32B (Groq)",
			Provider: types.ProviderGroq, APIModel: "qwen-qwq-32b",
			CostPer1MInput: 0.40, CostPer1MOutput: 0.40,
			ContextWindow: 131072, DefaultMaxTokens: 32768,
			CanReason: true, SupportsAttachments: false,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// xAI 模型
// ============================================================================

func registerXAIModels() {
	models := []types.Model{
		{
			ID: "grok-4", Name: "Grok 4 (xAI)",
			Provider: types.ProviderXAI, APIModel: "grok-4",
			CostPer1MInput: 5.00, CostPer1MOutput: 15.00,
			ContextWindow: 131072, DefaultMaxTokens: 32768,
			CanReason: false, SupportsAttachments: false,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// OpenRouter 模型
// ============================================================================

func registerOpenRouterModels() {
	models := []types.Model{
		{
			ID: "openrouter-claude-sonnet-4", Name: "Claude Sonnet 4 (OpenRouter)",
			Provider: types.ProviderOpenRouter, APIModel: "anthropic/claude-sonnet-4-20250514",
			CostPer1MInput: 3.00, CostPer1MOutput: 15.00,
			ContextWindow: 1048576, DefaultMaxTokens: 64000,
			CanReason: true, SupportsAttachments: true,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// DeepSeek 模型
// ============================================================================

func registerDeepSeekModels() {
	models := []types.Model{
		{
			ID: "deepseek-chat", Name: "DeepSeek V3 (Chat)", Provider: types.ProviderDeepSeek,
			APIModel: "deepseek-chat", ContextWindow: 65536, DefaultMaxTokens: 8192,
			CostPer1MInput: 0.27, CostPer1MOutput: 1.10,
		},
		{
			ID: "deepseek-reasoner", Name: "DeepSeek R1 (Reasoner)", Provider: types.ProviderDeepSeek,
			APIModel: "deepseek-reasoner", ContextWindow: 65536, DefaultMaxTokens: 8192,
			CostPer1MInput: 0.55, CostPer1MOutput: 2.19,
			CanReason: true,
		},
		{
			ID: "deepseek-v4-pro", Name: "DeepSeek V4 Pro", Provider: types.ProviderDeepSeek,
			APIModel: "deepseek-v4-pro", ContextWindow: 131072, DefaultMaxTokens: 16384,
			CostPer1MInput: 1.10, CostPer1MOutput: 4.40,
		},
		{
			ID: "deepseek-v4-flash", Name: "DeepSeek V4 Flash", Provider: types.ProviderDeepSeek,
			APIModel: "deepseek-v4-flash", ContextWindow: 131072, DefaultMaxTokens: 16384,
			CostPer1MInput: 0.27, CostPer1MOutput: 1.10,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// MiniMax models
// ============================================================================

func registerMiniMaxModels() {
	models := []types.Model{
		{
			ID: "minimax-m2.7", Name: "MiniMax M2.7", Provider: types.ProviderMiniMax,
			APIModel: "MiniMax-M2.7", ContextWindow: 131072, DefaultMaxTokens: 8192,
			CanReason: true,
		},
	}
	for _, m := range models {
		SupportedModels[m.ID] = m
	}
}

// ============================================================================
// Xiaomi MiMo 模型
// ============================================================================

func registerMiMoModels() {
	model := types.Model{
		ID: "mimo-v2.5-pro", Name: "MiMo V2.5 Pro", Provider: types.ProviderMiMo,
		APIModel: "mimo-v2.5-pro", ContextWindow: 1048576, DefaultMaxTokens: 8192,
		CanReason: true, SupportsAttachments: false,
	}
	SupportedModels[model.ID] = model
}

// ============================================================================
// GetModel / ListModels
// ============================================================================

// GetModel 按 ID 获取模型
func GetModel(id types.ModelID) (types.Model, bool) {
	m, ok := SupportedModels[id]
	return m, ok
}

// ListModels 列出所有模型
func ListModels() []types.Model {
	result := make([]types.Model, 0, len(SupportedModels))
	for _, m := range SupportedModels {
		result = append(result, m)
	}
	return result
}

// ListModelsByProvider 按 Provider 列出模型
func ListModelsByProvider(provider types.ModelProvider) []types.Model {
	var result []types.Model
	for _, m := range SupportedModels {
		if m.Provider == provider {
			result = append(result, m)
		}
	}
	return result
}

// DefaultModel 返回推荐的默认模型
func DefaultModel(provider types.ModelProvider) (types.Model, bool) {
	defaults := map[types.ModelProvider]types.ModelID{
		types.ProviderAnthropic:  "claude-sonnet-4-20250514",
		types.ProviderOpenAI:     "gpt-4.1",
		types.ProviderGemini:     "gemini-2.5-flash",
		types.ProviderGroq:       "llama-4-maverick",
		types.ProviderOpenRouter: "openrouter-claude-sonnet-4",
		types.ProviderXAI:        "grok-4",
		types.ProviderDeepSeek:   "deepseek-v4-pro",
		types.ProviderMiniMax:    "minimax-m2.7",
		types.ProviderMiMo:       "mimo-v2.5-pro",
	}
	if modelID, ok := defaults[provider]; ok {
		return GetModel(modelID)
	}
	return types.Model{}, false
}

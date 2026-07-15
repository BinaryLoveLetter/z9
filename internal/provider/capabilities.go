package provider

import "github.com/alaric-ai/alaric/internal/types"

// ReasoningEffort is an OpenAI-compatible reasoning effort level.
type ReasoningEffort string

const (
	ReasoningEffortLow    ReasoningEffort = "low"
	ReasoningEffortMedium ReasoningEffort = "medium"
	ReasoningEffortHigh   ReasoningEffort = "high"
)

// Capabilities describes request-shaping features supported by a provider/model pair.
type Capabilities struct {
	UsesMaxCompletionTokens bool `json:"uses_max_completion_tokens"`
	SupportsReasoningEffort bool `json:"supports_reasoning_effort"`
	SupportsThinkingBudget  bool `json:"supports_thinking_budget"`
}

// ModelCapabilities returns conservative request capability metadata.
func ModelCapabilities(provider types.ModelProvider, model types.Model) Capabilities {
	caps := Capabilities{}
	if !model.CanReason {
		return caps
	}

	switch provider {
	case types.ProviderOpenAI, types.ProviderAzure:
		caps.UsesMaxCompletionTokens = true
		if isOpenAIReasoningModel(model) {
			caps.SupportsReasoningEffort = true
		}
	case types.ProviderDeepSeek, types.ProviderMiMo:
		caps.UsesMaxCompletionTokens = true
	case types.ProviderGroq, types.ProviderOpenRouter, types.ProviderXAI, types.ProviderMiniMax,
		types.ProviderLocal, types.ProviderOllama:
		caps.UsesMaxCompletionTokens = true
	case types.ProviderAnthropic, types.ProviderCopilot:
		caps.SupportsThinkingBudget = true
	case types.ProviderGemini, types.ProviderVertexAI:
		caps.SupportsThinkingBudget = true
	}

	return caps
}

// NormalizeReasoningEffort accepts only effort values that can be safely sent.
func NormalizeReasoningEffort(value string) (ReasoningEffort, bool) {
	switch ReasoningEffort(value) {
	case ReasoningEffortLow, ReasoningEffortMedium, ReasoningEffortHigh:
		return ReasoningEffort(value), true
	default:
		return "", false
	}
}

func effectiveReasoningEffort(provider types.ModelProvider, model types.Model, effort ReasoningEffort) ReasoningEffort {
	if effort == "" {
		return ""
	}
	if !ModelCapabilities(provider, model).SupportsReasoningEffort {
		return ""
	}
	if normalized, ok := NormalizeReasoningEffort(string(effort)); ok {
		return normalized
	}
	return ""
}

func isOpenAIReasoningModel(model types.Model) bool {
	switch model.APIModel {
	case "o3", "o3-mini", "o4-mini":
		return true
	default:
		return false
	}
}

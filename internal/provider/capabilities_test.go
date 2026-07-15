package provider

import (
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestModelCapabilitiesOpenAIReasoningModel(t *testing.T) {
	caps := ModelCapabilities(types.ProviderOpenAI, types.Model{
		APIModel:  "o3",
		CanReason: true,
	})
	if !caps.UsesMaxCompletionTokens {
		t.Fatalf("UsesMaxCompletionTokens = false")
	}
	if !caps.SupportsReasoningEffort {
		t.Fatalf("SupportsReasoningEffort = false")
	}
	if caps.SupportsThinkingBudget {
		t.Fatalf("SupportsThinkingBudget = true")
	}
}

func TestModelCapabilitiesOpenAINonReasoningModel(t *testing.T) {
	caps := ModelCapabilities(types.ProviderOpenAI, types.Model{
		APIModel:  "gpt-4.1",
		CanReason: false,
	})
	if caps != (Capabilities{}) {
		t.Fatalf("caps = %#v, want zero capabilities", caps)
	}
}

func TestModelCapabilitiesDeepSeekReasoner(t *testing.T) {
	caps := ModelCapabilities(types.ProviderDeepSeek, types.Model{
		APIModel:  "deepseek-reasoner",
		CanReason: true,
	})
	if !caps.UsesMaxCompletionTokens {
		t.Fatalf("UsesMaxCompletionTokens = false")
	}
	if caps.SupportsReasoningEffort {
		t.Fatalf("SupportsReasoningEffort = true")
	}
}

func TestModelCapabilitiesMiMoReasoningModel(t *testing.T) {
	caps := ModelCapabilities(types.ProviderMiMo, types.Model{
		APIModel:  "mimo-v2.5-pro",
		CanReason: true,
	})
	if !caps.UsesMaxCompletionTokens || caps.SupportsReasoningEffort || caps.SupportsThinkingBudget {
		t.Fatalf("caps = %#v", caps)
	}
}

func TestModelCapabilitiesAnthropicThinkingBudget(t *testing.T) {
	caps := ModelCapabilities(types.ProviderAnthropic, types.Model{
		APIModel:  "claude-sonnet-4-20250514",
		CanReason: true,
	})
	if !caps.SupportsThinkingBudget {
		t.Fatalf("SupportsThinkingBudget = false")
	}
	if caps.UsesMaxCompletionTokens || caps.SupportsReasoningEffort {
		t.Fatalf("caps = %#v", caps)
	}
}

func TestNormalizeReasoningEffort(t *testing.T) {
	tests := []struct {
		value string
		want  ReasoningEffort
		ok    bool
	}{
		{value: "low", want: ReasoningEffortLow, ok: true},
		{value: "medium", want: ReasoningEffortMedium, ok: true},
		{value: "high", want: ReasoningEffortHigh, ok: true},
		{value: "xhigh", ok: false},
		{value: "", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			got, ok := NormalizeReasoningEffort(tt.value)
			if ok != tt.ok || got != tt.want {
				t.Fatalf("NormalizeReasoningEffort(%q) = %q, %v", tt.value, got, ok)
			}
		})
	}
}

func TestEffectiveReasoningEffortRequiresCapability(t *testing.T) {
	got := effectiveReasoningEffort(types.ProviderOpenAI, types.Model{
		APIModel:  "o3",
		CanReason: true,
	}, ReasoningEffortHigh)
	if got != ReasoningEffortHigh {
		t.Fatalf("effectiveReasoningEffort = %q, want high", got)
	}

	got = effectiveReasoningEffort(types.ProviderOpenAI, types.Model{
		APIModel:  "gpt-4.1",
		CanReason: false,
	}, ReasoningEffortHigh)
	if got != "" {
		t.Fatalf("effectiveReasoningEffort for unsupported model = %q, want empty", got)
	}

	got = effectiveReasoningEffort(types.ProviderDeepSeek, types.Model{
		APIModel:  "deepseek-reasoner",
		CanReason: true,
	}, ReasoningEffortHigh)
	if got != "" {
		t.Fatalf("effectiveReasoningEffort for DeepSeek = %q, want empty", got)
	}
}

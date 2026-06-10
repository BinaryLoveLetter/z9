package models

import (
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestGetModel_KnownID(t *testing.T) {
	m, ok := GetModel("claude-sonnet-4-20250514")
	if !ok {
		t.Fatal("GetModel 应找到 claude-sonnet-4-20250514")
	}
	if m.APIModel != "claude-sonnet-4-20250514" {
		t.Errorf("APIModel = %q, want %q", m.APIModel, "claude-sonnet-4-20250514")
	}
}

func TestGetModel_UnknownID(t *testing.T) {
	m, ok := GetModel("nonexistent-model")
	if ok {
		t.Error("GetModel 对不存在的模型应返回 false")
	}
	if m.ID != "" {
		t.Errorf("不存在的模型应返回零值，实际 ID = %q", m.ID)
	}
}

func TestListModels(t *testing.T) {
	models := ListModels()
	if len(models) == 0 {
		t.Fatal("ListModels 不应返回空列表")
	}
	if len(models) != len(SupportedModels) {
		t.Errorf("ListModels 返回 %d 个，SupportedModels 有 %d 个", len(models), len(SupportedModels))
	}
}

func TestListModelsByProvider_Anthropic(t *testing.T) {
	models := ListModelsByProvider(types.ProviderAnthropic)
	if len(models) == 0 {
		t.Fatal("Anthropic 应有注册模型")
	}
	for _, m := range models {
		if m.Provider != types.ProviderAnthropic {
			t.Errorf("发现非 Anthropic 模型: %s (provider=%s)", m.ID, m.Provider)
		}
	}
}

func TestListModelsByProvider_NoMatch(t *testing.T) {
	models := ListModelsByProvider(types.ProviderOllama)
	if len(models) != 0 {
		t.Errorf("Ollama 不应有注册模型，实际返回 %d 个", len(models))
	}
}

func TestDefaultModel_Anthropic(t *testing.T) {
	m, ok := DefaultModel(types.ProviderAnthropic)
	if !ok {
		t.Fatal("Anthropic 应有默认模型")
	}
	if m.ID != "claude-sonnet-4-20250514" {
		t.Errorf("默认模型 ID = %q, want %q", m.ID, "claude-sonnet-4-20250514")
	}
}

func TestDefaultModel_NoDefault(t *testing.T) {
	_, ok := DefaultModel(types.ProviderOllama)
	if ok {
		t.Error("Ollama 不应有默认模型")
	}
}

func TestProviderPopularity_Completeness(t *testing.T) {
	// 这些 Provider 在 Popularity 中有优先级但暂无注册模型（预留）
	noModelProviders := map[types.ModelProvider]bool{
		types.ProviderCopilot:   true,
		types.ProviderBedrock:   true,
		types.ProviderAzure:     true,
		types.ProviderVertexAI:  true,
		types.ProviderOllama:    true,
	}
	for provider := range ProviderPopularity {
		if noModelProviders[provider] {
			continue
		}
		models := ListModelsByProvider(provider)
		if len(models) == 0 {
			t.Errorf("ProviderPopularity 中有 %s 但无注册模型", provider)
		}
	}
}

func TestSupportedModels_DataIntegrity(t *testing.T) {
	for id, m := range SupportedModels {
		if m.ID != id {
			t.Errorf("模型 ID 不一致: key=%q, field=%q", id, m.ID)
		}
		if m.APIModel == "" {
			t.Errorf("模型 %q 的 APIModel 为空", id)
		}
		if m.ContextWindow <= 0 {
			t.Errorf("模型 %q 的 ContextWindow = %d，应大于 0", id, m.ContextWindow)
		}
		if m.DefaultMaxTokens <= 0 {
			t.Errorf("模型 %q 的 DefaultMaxTokens = %d，应大于 0", id, m.DefaultMaxTokens)
		}
	}
}

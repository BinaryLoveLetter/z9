package app

import (
	"context"

	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func (a *App) injectVisionService(tls []tools.Tool) {
	if a == nil || a.Config == nil || !a.Config.Vision.Enabled {
		return
	}
	service := a.newVisionService()
	if service == nil {
		return
	}
	for _, tool := range tls {
		if browser, ok := tool.(*tools.BrowserTool); ok {
			browser.SetVisionService(service)
		}
	}
}

func (a *App) newVisionService() types.VisionService {
	if a == nil || a.Config == nil || !a.Config.Vision.Enabled {
		return nil
	}
	vcfg := a.Config.Vision
	switch vcfg.Provider {
	case types.ProviderAnthropic:
		return provider.NewAnthropicVisionService(provider.AnthropicVisionConfig{
			APIKey:        vcfg.APIKey,
			BaseURL:       vcfg.BaseURL,
			Model:         string(vcfg.Model),
			Provider:      vcfg.Provider,
			MaxImageBytes: vcfg.MaxImageBytes,
		})
	case "", types.ProviderOpenAI, types.ProviderOpenRouter, types.ProviderXAI:
		return provider.NewOpenAIVisionService(provider.OpenAIVisionConfig{
			APIKey:        vcfg.APIKey,
			BaseURL:       vcfg.BaseURL,
			Model:         string(vcfg.Model),
			Provider:      vcfg.Provider,
			Detail:        vcfg.Detail,
			MaxImageBytes: vcfg.MaxImageBytes,
		})
	case types.ProviderGemini:
		service, err := provider.NewGeminiVisionService(context.Background(), provider.GeminiVisionConfig{
			APIKey:        vcfg.APIKey,
			BaseURL:       vcfg.BaseURL,
			Model:         string(vcfg.Model),
			Provider:      vcfg.Provider,
			MaxImageBytes: vcfg.MaxImageBytes,
		})
		if err != nil {
			return nil
		}
		return service
	default:
		return nil
	}
}

package app

import (
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func webVisionCapabilities(cfg *config.Config) types.VisionCapabilities {
	if cfg == nil || !cfg.Vision.Enabled {
		return tools.NewFallbackVisionService().Capabilities()
	}
	switch cfg.Vision.Provider {
	case "", types.ProviderOpenAI, types.ProviderOpenRouter, types.ProviderXAI:
		return provider.NewOpenAIVisionService(provider.OpenAIVisionConfig{
			APIKey:        cfg.Vision.APIKey,
			BaseURL:       cfg.Vision.BaseURL,
			Model:         string(cfg.Vision.Model),
			Provider:      cfg.Vision.Provider,
			Detail:        cfg.Vision.Detail,
			MaxImageBytes: cfg.Vision.MaxImageBytes,
		}).Capabilities()
	default:
		caps := tools.NewFallbackVisionService().Capabilities()
		caps.Enabled = false
		caps.Mode = "unsupported"
		caps.Provider = string(cfg.Vision.Provider)
		caps.Model = string(cfg.Vision.Model)
		caps.Status = "vision provider is not supported yet"
		return caps
	}
}

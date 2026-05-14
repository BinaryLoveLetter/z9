package provider

import (
	"github.com/alaric-ai/alaric/internal/types"
)

// copilotProvider wraps Anthropic provider with Copilot-specific configuration.
// GitHub Copilot uses the Anthropic Messages API but with different auth (GitHub token)
// and a dedicated endpoint.
func newCopilotProvider(providerType types.ModelProvider, cfg ProviderConfig) (Provider, error) {
	// Use Copilot-specific base URL if not explicitly set
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.githubcopilot.com"
	}
	return newAnthropicProvider(providerType, cfg)
}

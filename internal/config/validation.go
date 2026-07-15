package config

import (
	"os"
	"sort"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

func normalizeModelEffort(in ModelEffort) ModelEffort {
	return ModelEffort{
		Default: normalizeEffortValue(in.Default),
		Review:  normalizeEffortValue(in.Review),
		Edit:    normalizeEffortValue(in.Edit),
		Summary: normalizeEffortValue(in.Summary),
	}
}

func normalizeVisionConfig(in VisionConfig) VisionConfig {
	defaults := DefaultVisionConfig()
	if in.Provider == "" {
		in.Provider = defaults.Provider
	}
	if in.Model == "" {
		in.Model = defaults.Model
	}
	if strings.TrimSpace(in.Detail) == "" {
		in.Detail = defaults.Detail
	}
	if in.MaxImageBytes <= 0 {
		in.MaxImageBytes = defaults.MaxImageBytes
	}
	if strings.TrimSpace(in.APIKey) == "" {
		switch in.Provider {
		case types.ProviderAnthropic:
			in.APIKey = os.Getenv("ANTHROPIC_API_KEY")
		case types.ProviderOpenAI:
			in.APIKey = os.Getenv("OPENAI_API_KEY")
		case types.ProviderGemini:
			in.APIKey = os.Getenv("GEMINI_API_KEY")
		case types.ProviderOpenRouter:
			in.APIKey = os.Getenv("OPENROUTER_API_KEY")
		case types.ProviderXAI:
			in.APIKey = os.Getenv("XAI_API_KEY")
		case types.ProviderMiniMax:
			in.APIKey = os.Getenv("MINIMAX_API_KEY")
		case types.ProviderDeepSeek:
			in.APIKey = os.Getenv("DEEPSEEK_API_KEY")
		}
	}
	if strings.TrimSpace(in.BaseURL) == "" {
		for _, d := range provider.DetectableProviders {
			if d.Provider == in.Provider && strings.TrimSpace(d.BaseURL) != "" {
				in.BaseURL = d.BaseURL
				break
			}
		}
		if in.BaseURL == "" && in.Provider == types.ProviderOpenAI {
			in.BaseURL = "https://api.openai.com/v1"
		}
	}
	return in
}

func normalizeEffortValue(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(provider.ReasoningEffortLow):
		return string(provider.ReasoningEffortLow)
	case string(provider.ReasoningEffortMedium):
		return string(provider.ReasoningEffortMedium)
	case string(provider.ReasoningEffortHigh):
		return string(provider.ReasoningEffortHigh)
	default:
		return ""
	}
}

func ModelEffortForRoute(effort ModelEffort, route ModelRoute) string {
	normalized := normalizeModelEffort(effort)
	defaultEffort := normalized.Default
	switch normalizeModelRoute(route) {
	case ModelRoutePlanner:
		return firstNonEmpty(normalized.Review, defaultEffort)
	case ModelRouteExecutor:
		return firstNonEmpty(normalized.Edit, defaultEffort)
	default:
		return defaultEffort
	}
}

func ModelEffortForSummary(effort ModelEffort) string {
	normalized := normalizeModelEffort(effort)
	return firstNonEmpty(normalized.Summary, normalized.Default)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func applyModelEffortToProviders(providers map[types.ModelProvider]provider.ProviderConfig, effort ModelEffort) {
	defaultEffort := provider.ReasoningEffort(effort.Default)
	for name, cfg := range providers {
		cfg.ReasoningEffort = defaultEffort
		providers[name] = cfg
	}
}

func normalizeMCPServers(servers map[string]MCPServerConfig) map[string]MCPServerConfig {
	if len(servers) == 0 {
		return nil
	}
	out := make(map[string]MCPServerConfig, len(servers))
	seen := make(map[string]struct{}, len(servers))
	for name, server := range servers {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		server.Command = strings.TrimSpace(server.Command)
		if server.Command == "" {
			continue
		}
		server.StdioFraming = normalizeMCPStdioFraming(server.StdioFraming)
		server.StartupTimeout = ParseMCPServerStartupTimeout(server.StartupTimeout).String()
		if server.InheritEnv == nil {
			inheritEnv := false
			server.InheritEnv = &inheritEnv
		}
		server.Args = normalizeStringList(server.Args)
		if len(server.Env) > 0 {
			env := make(map[string]string, len(server.Env))
			for envKey, envValue := range server.Env {
				envKey = strings.TrimSpace(envKey)
				if envKey == "" {
					continue
				}
				env[envKey] = envValue
			}
			if len(env) > 0 {
				server.Env = env
			} else {
				server.Env = nil
			}
		}
		out[name] = server
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeMCPStdioFraming(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case MCPStdioFramingContentLength:
		return MCPStdioFramingContentLength
	case MCPStdioFramingJSONL, "newline":
		return MCPStdioFramingJSONL
	default:
		return MCPStdioFramingJSONL
	}
}

// ParseMCPServerStartupTimeout returns a bounded startup timeout. Invalid,
// non-positive, and overly large values fall back to the safe default.
func ParseMCPServerStartupTimeout(value string) time.Duration {
	timeout, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || timeout <= 0 || timeout > MaxMCPServerStartupTimeout {
		return DefaultMCPServerStartupTimeout
	}
	return timeout
}

func normalizeLSPServers(servers map[string]LSPServerConfig) map[string]LSPServerConfig {
	if len(servers) == 0 {
		return nil
	}
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make(map[string]LSPServerConfig, len(servers))
	seen := make(map[string]struct{}, len(servers))
	for _, rawName := range names {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		server := servers[rawName]
		server.Command = strings.TrimSpace(server.Command)
		server.LanguageID = strings.TrimSpace(server.LanguageID)
		if server.LanguageID == "" {
			server.LanguageID = name
		}
		server.Args = normalizeStringList(server.Args)
		server.Extensions = normalizeStringList(server.Extensions)
		server.FilePatterns = normalizeStringList(server.FilePatterns)
		if server.Enabled != nil && !*server.Enabled {
			out[name] = server
			continue
		}
		if server.Command == "" {
			continue
		}
		out[name] = server
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

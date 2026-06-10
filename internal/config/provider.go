package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

// ProviderEntry 配置文件中的 Provider 条目
type ProviderEntry struct {
	Name          types.ModelProvider `json:"name"`
	APIKey        string              `json:"-"`
	BaseURL       string              `json:"base_url"`
	Model         types.ModelID       `json:"model"`
	ContextWindow int64               `json:"context_window,omitempty"`
}

// ============================================================================
// AutoDetect — 自动检测可用的 Provider
// ============================================================================

// AutoDetectResult 自动检测结果
type AutoDetectResult struct {
	Provider            types.ModelProvider `json:"provider"`
	Model               types.ModelID       `json:"model"`
	APIKey              string              `json:"-"`
	BaseURL             string              `json:"base_url"`
	MaxTurns            int                 `json:"-"`
	MaxToolCallsPerTurn int                 `json:"-"`
}

// AutoDetect 自动检测可用的 Provider
// 按优先级依次检查: 1) 配置文件 .alaric.toml  2) 环境变量
func AutoDetect() ([]ProviderEntry, *AutoDetectResult, error) {
	// 1. 尝试读取配置文件
	if entries, defaultProv, maxTurns, maxToolCalls := detectFromConfigFile(); len(entries) > 0 {
		// 找到默认 provider
		for _, e := range entries {
			if string(e.Name) == defaultProv {
				return entries, &AutoDetectResult{
					Provider:            e.Name,
					Model:               e.Model,
					APIKey:              e.APIKey,
					BaseURL:             e.BaseURL,
					MaxTurns:            maxTurns,
					MaxToolCallsPerTurn: maxToolCalls,
				}, nil
			}
		}
		// 没有匹配的默认，用第一个
		first := entries[0]
		return entries, &AutoDetectResult{
			Provider:            first.Name,
			Model:               first.Model,
			APIKey:              first.APIKey,
			BaseURL:             first.BaseURL,
			MaxTurns:            maxTurns,
			MaxToolCallsPerTurn: maxToolCalls,
		}, nil
	}

	// 2. 回退到环境变量
	result, err := detectFromEnv()
	if err != nil {
		return nil, nil, err
	}
	return nil, result, nil
}

func detectFromEnv() (*AutoDetectResult, error) {
	for _, d := range provider.DetectableProviders {
		apiKey := os.Getenv(d.EnvAPIKey)
		if apiKey == "" && d.EnvAPIKey == "" {
			apiKey = "auto"
		}
		if apiKey == "" {
			continue
		}

		model, ok := models.DefaultModel(d.Provider)
		if !ok {
			continue
		}

		return &AutoDetectResult{
			Provider: d.Provider,
			Model:    model.ID,
			APIKey:   apiKey,
			BaseURL:  d.BaseURL,
		}, nil
	}

	return nil, fmt.Errorf("未检测到任何可用的 AI Provider。请设置 API Key 环境变量或创建 .alaric.toml 配置文件")
}

// detectFromConfigFile 从 .alaric.toml 读取多 Provider 配置
func detectFromConfigFile() ([]ProviderEntry, string, int, int) {
	dirs := []string{"."}
	homeDir, err := os.UserHomeDir()
	if err == nil {
		dirs = append(dirs, homeDir)
	}

	for _, dir := range dirs {
		path := dir + "/.alaric.toml"
		data, err := os.ReadFile(path) // #nosec G304 -- path is fixed to .alaric.toml under known config directories.
		if err != nil {
			continue
		}

		entries, defaultProv, maxTurns, maxToolCalls := parseTOMLConfig(string(data))
		if len(entries) > 0 {
			return entries, defaultProv, maxTurns, maxToolCalls
		}
	}

	return nil, "", 0, 0
}

type z9TOMLProvider struct {
	APIKey        string `toml:"api_key"`
	BaseURL       string `toml:"base_url"`
	Model         string `toml:"model"`
	ContextWindow string `toml:"context_window"` // "1M", "200K", "1048576"
}

// parseTOMLConfig 使用 BurntSushi/toml 解析 .alaric.toml 配置
func parseTOMLConfig(content string) ([]ProviderEntry, string, int, int) {
	var cfg z9TOMLConfig
	if _, err := toml.Decode(content, &cfg); err != nil {
		return nil, "", 0, 0
	}

	var entries []ProviderEntry
	for name, p := range cfg.Provider {
		if p.APIKey == "" && p.BaseURL == "" {
			continue
		}
		entries = append(entries, makeEntry(name, p.APIKey, p.BaseURL, p.Model, p.ContextWindow))
	}

	return entries, cfg.DefaultProvider, cfg.MaxTurns, cfg.MaxToolCalls
}

// parseContextWindow converts "1M"->1048576, "200K"->204800, "1048576"->1048576
func parseContextWindow(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	multiplier := int64(1)
	if strings.HasSuffix(s, "M") || strings.HasSuffix(s, "m") {
		multiplier = 1048576
		s = strings.TrimSuffix(strings.TrimSuffix(s, "M"), "m")
	} else if strings.HasSuffix(s, "K") || strings.HasSuffix(s, "k") {
		multiplier = 1024
		s = strings.TrimSuffix(strings.TrimSuffix(s, "K"), "k")
	}
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return v * multiplier
}

func makeEntry(provName, apiKey, baseURL, modelID, contextWindow string) ProviderEntry {
	p := types.ModelProvider(provName)
	m, _ := models.DefaultModel(p)
	if modelID != "" {
		if mm, ok := models.GetModel(types.ModelID(modelID)); ok {
			m = mm
		}
	}
	if baseURL == "" {
		for _, d := range provider.DetectableProviders {
			if d.Provider == p {
				baseURL = d.BaseURL
				break
			}
		}
	}
	if apiKey == "" {
		for _, d := range provider.DetectableProviders {
			if d.Provider == p && d.EnvAPIKey != "" {
				apiKey = os.Getenv(d.EnvAPIKey)
				break
			}
		}
	}
	cw := parseContextWindow(contextWindow)
	return ProviderEntry{Name: p, APIKey: apiKey, BaseURL: baseURL, Model: m.ID, ContextWindow: cw}
}

package config

import (
	"path/filepath"
	"strings"
)

// HookConfig 是 .alaric.toml 中的 Hook 配置条目。
type HookConfig struct {
	ID             string            `json:"id,omitempty" toml:"id"`
	Name           string            `json:"name,omitempty" toml:"name"`
	EventName      string            `json:"event_name" toml:"event_name"`
	Command        string            `json:"command" toml:"command"`
	Matcher        string            `json:"matcher,omitempty" toml:"matcher"`
	Timeout        string            `json:"timeout,omitempty" toml:"timeout"`
	TimeoutMS      int64             `json:"timeout_ms,omitempty" toml:"timeout_ms"`
	TimeoutSeconds float64           `json:"timeout_seconds,omitempty" toml:"timeout_seconds"`
	Env            map[string]string `json:"env,omitempty" toml:"env"`
	SourcePath     string            `json:"source_path,omitempty" toml:"source_path"`
	Profile        string            `json:"profile,omitempty" toml:"profile"`
	Profiles       []string          `json:"profiles,omitempty" toml:"profiles"`
	Disabled       bool              `json:"disabled,omitempty" toml:"disabled"`
	Enabled        *bool             `json:"enabled,omitempty" toml:"enabled"`
}

// HookSettingsConfig 是 .alaric.toml 中的 Hook 加载控制配置。
type HookSettingsConfig struct {
	Profiles []string `json:"profiles,omitempty" toml:"profiles"`
	Include  []string `json:"include,omitempty" toml:"include"`
	Includes []string `json:"includes,omitempty" toml:"includes"`
}

// HookDisabledRule 是 .alaric.toml 中的 Hook 禁用规则。
type HookDisabledRule struct {
	ID         string   `json:"id,omitempty" toml:"id"`
	Name       string   `json:"name,omitempty" toml:"name"`
	EventName  string   `json:"event_name,omitempty" toml:"event_name"`
	Profile    string   `json:"profile,omitempty" toml:"profile"`
	Profiles   []string `json:"profiles,omitempty" toml:"profiles"`
	SourcePath string   `json:"source_path,omitempty" toml:"source_path"`
	Command    string   `json:"command,omitempty" toml:"command"`
}

// LoadProjectHooks 从项目 .alaric.toml 读取 Hook 配置。
func LoadProjectHooks(workingDir string) ([]HookConfig, error) {
	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		return nil, err
	}
	return cfg.Hooks, nil
}

// LoadProjectHookConfig 从项目 .alaric.toml 读取 Hook 配置和加载规则。
func LoadProjectHookConfig(workingDir string) ([]HookConfig, HookSettingsConfig, []HookDisabledRule, error) {
	cfg, err := LoadProjectConfig(workingDir)
	if err != nil {
		return nil, HookSettingsConfig{}, nil, err
	}
	return cfg.Hooks, cfg.HookSettings, cfg.HookDisabled, nil
}

func normalizeHookSettings(workingDir string, settings HookSettingsConfig) HookSettingsConfig {
	settings.Profiles = normalizeStringList(settings.Profiles)
	settings.Include = normalizeHookIncludes(workingDir, settings.Include)
	settings.Includes = normalizeHookIncludes(workingDir, settings.Includes)
	return settings
}

func normalizeHookDisabledRules(workingDir string, rules []HookDisabledRule) []HookDisabledRule {
	out := make([]HookDisabledRule, 0, len(rules))
	for _, rule := range rules {
		rule.ID = strings.TrimSpace(rule.ID)
		rule.Name = strings.TrimSpace(rule.Name)
		rule.EventName = strings.TrimSpace(rule.EventName)
		rule.Profile = strings.TrimSpace(rule.Profile)
		rule.Profiles = normalizeStringList(rule.Profiles)
		rule.Command = strings.TrimSpace(rule.Command)
		rule.SourcePath = strings.TrimSpace(rule.SourcePath)
		if rule.SourcePath != "" && !filepath.IsAbs(rule.SourcePath) {
			rule.SourcePath = filepath.Join(workingDir, rule.SourcePath)
		}
		if rule.SourcePath != "" {
			rule.SourcePath = filepath.Clean(rule.SourcePath)
		}
		out = append(out, rule)
	}
	return out
}

func normalizeHookIncludes(workingDir string, includes []string) []string {
	includes = normalizeStringList(includes)
	out := make([]string, 0, len(includes))
	for _, include := range includes {
		if !filepath.IsAbs(include) {
			include = filepath.Join(workingDir, include)
		}
		out = append(out, filepath.Clean(include))
	}
	return out
}

func normalizeStringList(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
	}
	return out
}

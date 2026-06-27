package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/hooks"
)

func (a *App) loadHookConfig() error {
	if a == nil || a.Config == nil || a.HookEngine == nil {
		return nil
	}
	workingDir := strings.TrimSpace(a.Config.WorkingDir)
	defaultSourcePath := ""
	if workingDir != "" {
		defaultSourcePath = filepath.Join(workingDir, ".alaric.toml")
	}
	if len(a.Config.Hooks) > 0 {
		handlers, err := hookHandlersFromConfig(a.Config.Hooks, defaultSourcePath, a.Config.HookProfiles, a.Config.HookDisabled)
		if err != nil {
			return fmt.Errorf("加载 .alaric.toml Hook 配置失败: %w", err)
		}
		a.HookEngine.RegisterAll(handlers)
	}
	for _, include := range a.Config.HookIncludes {
		if err := a.HookEngine.LoadFromFileWithOptions(include, hookLoadOptions(a.Config.HookProfiles, a.Config.HookDisabled)); err != nil {
			return fmt.Errorf("加载 Hook include 配置失败: %w", err)
		}
	}

	if workingDir == "" {
		return nil
	}
	path := filepath.Join(workingDir, ".alaric", "hooks.json")
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("读取 Hook 配置失败: %w", err)
	}
	if err := a.HookEngine.LoadFromFileWithOptions(path, hookLoadOptions(a.Config.HookProfiles, a.Config.HookDisabled)); err != nil {
		return fmt.Errorf("加载 Hook 配置失败: %w", err)
	}
	return nil
}

func hookHandlersFromConfig(entries []config.HookConfig, defaultSourcePath string, profiles []string, disabled []config.HookDisabledRule) ([]hooks.Handler, error) {
	handlers := make([]hooks.Handler, 0, len(entries))
	for i, entry := range entries {
		payload := map[string]any{
			"id":         entry.ID,
			"name":       entry.Name,
			"event_name": entry.EventName,
			"command":    entry.Command,
			"matcher":    entry.Matcher,
			"env":        entry.Env,
			"profile":    entry.Profile,
			"profiles":   entry.Profiles,
			"disabled":   entry.Disabled,
		}
		if entry.Enabled != nil {
			payload["enabled"] = *entry.Enabled
		}
		if entry.Timeout != "" {
			payload["timeout"] = entry.Timeout
		}
		if entry.TimeoutMS > 0 {
			payload["timeout_ms"] = entry.TimeoutMS
		}
		if entry.TimeoutSeconds > 0 {
			payload["timeout_seconds"] = entry.TimeoutSeconds
		}
		sourcePath := entry.SourcePath
		if sourcePath == "" {
			sourcePath = defaultSourcePath
		}
		if sourcePath != "" {
			payload["source_path"] = sourcePath
		}

		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("第 %d 个 Hook 配置编码失败: %w", i+1, err)
		}
		var handler hooks.Handler
		if err := json.Unmarshal(data, &handler); err != nil {
			return nil, fmt.Errorf("第 %d 个 Hook 配置无效: %w", i+1, err)
		}
		handlers = append(handlers, handler)
	}
	cfg := hooks.ConfigFile{Hooks: handlers}
	cfg.Profiles = profiles
	cfg.Disabled = hookDisabledRules(disabled)
	return hooks.FilterHandlersForConfig(cfg), nil
}

func hookLoadOptions(profiles []string, disabled []config.HookDisabledRule) hooks.LoadOptions {
	return hooks.LoadOptions{
		Profiles: profiles,
		Disabled: hookDisabledRules(disabled),
	}
}

func hookDisabledRules(rules []config.HookDisabledRule) []hooks.DisabledRule {
	out := make([]hooks.DisabledRule, 0, len(rules))
	for _, rule := range rules {
		out = append(out, hooks.DisabledRule{
			ID:         rule.ID,
			Name:       rule.Name,
			EventName:  rule.EventName,
			Profile:    rule.Profile,
			Profiles:   append([]string(nil), rule.Profiles...),
			SourcePath: rule.SourcePath,
			Command:    rule.Command,
		})
	}
	return out
}

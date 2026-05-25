package app

import (
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/lsp"
)

func lspConfigsFromProject(servers map[string]config.LSPServerConfig) []lsp.ServerConfig {
	if len(servers) == 0 {
		return nil
	}
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]lsp.ServerConfig, 0, len(names))
	for _, name := range names {
		server := servers[name]
		enabled := true
		if server.Enabled != nil {
			enabled = *server.Enabled
		}
		patterns := append([]string(nil), server.FilePatterns...)
		for _, ext := range server.Extensions {
			if pattern := lspExtensionPattern(ext); pattern != "" {
				patterns = append(patterns, pattern)
			}
		}
		out = append(out, lsp.ServerConfig{
			Name:         name,
			LanguageID:   server.LanguageID,
			Command:      server.Command,
			Args:         append([]string(nil), server.Args...),
			FilePatterns: uniqueLSPPatterns(patterns),
			Enabled:      enabled,
			Source:       "project",
		})
	}
	return out
}

func lspExtensionPattern(ext string) string {
	ext = strings.TrimSpace(ext)
	if ext == "" {
		return ""
	}
	if strings.ContainsAny(ext, "*?[") {
		return ext
	}
	ext = strings.TrimPrefix(ext, ".")
	if ext == "" {
		return ""
	}
	return "*." + ext
}

func uniqueLSPPatterns(patterns []string) []string {
	seen := make(map[string]struct{}, len(patterns))
	out := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		key := strings.ToLower(pattern)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, pattern)
	}
	return out
}

func (a *App) diagnosticPrompt() string {
	if a == nil || a.Diagnostics == nil {
		return ""
	}
	summary := a.Diagnostics.BuildDiagnosticsSummary()
	if summary == nil {
		return ""
	}
	return strings.TrimSpace(summary.ToPromptInjection())
}

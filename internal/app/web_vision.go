package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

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
	case types.ProviderAnthropic:
		return provider.NewAnthropicVisionService(provider.AnthropicVisionConfig{
			APIKey:        cfg.Vision.APIKey,
			BaseURL:       cfg.Vision.BaseURL,
			Model:         string(cfg.Vision.Model),
			Provider:      cfg.Vision.Provider,
			MaxImageBytes: cfg.Vision.MaxImageBytes,
		}).Capabilities()
	case "", types.ProviderOpenAI, types.ProviderOpenRouter, types.ProviderXAI:
		return provider.NewOpenAIVisionService(provider.OpenAIVisionConfig{
			APIKey:        cfg.Vision.APIKey,
			BaseURL:       cfg.Vision.BaseURL,
			Model:         string(cfg.Vision.Model),
			Provider:      cfg.Vision.Provider,
			Detail:        cfg.Vision.Detail,
			MaxImageBytes: cfg.Vision.MaxImageBytes,
		}).Capabilities()
	case types.ProviderGemini:
		service, err := provider.NewGeminiVisionService(context.Background(), provider.GeminiVisionConfig{
			APIKey:        cfg.Vision.APIKey,
			BaseURL:       cfg.Vision.BaseURL,
			Model:         string(cfg.Vision.Model),
			Provider:      cfg.Vision.Provider,
			MaxImageBytes: cfg.Vision.MaxImageBytes,
		})
		if err != nil {
			caps := tools.NewFallbackVisionService().Capabilities()
			caps.Enabled = false
			caps.Mode = "error"
			caps.Provider = string(cfg.Vision.Provider)
			caps.Model = string(cfg.Vision.Model)
			caps.Status = "vision provider initialization failed"
			return caps
		}
		return service.Capabilities()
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

func (s *webServer) handleVisionAnalyze(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		URL    string `json:"url"`
		Prompt string `json:"prompt"`
		Detail string `json:"detail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid request"})
		return
	}
	url := strings.TrimSpace(req.URL)
	if url == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "url required"})
		return
	}

	browser := tools.NewBrowserTool()
	defer browser.Close()
	if s != nil && s.app != nil {
		if service := s.app.newVisionService(); service != nil {
			browser.SetVisionService(service)
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	if result, err := browser.Execute(ctx, map[string]any{"action": "navigate", "url": url}, types.ToolContext{}); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	} else if result.IsError {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyErrorString(result.Error)})
		return
	}
	result, err := browser.Execute(ctx, map[string]any{
		"action": "screenshot_analyze",
		"prompt": req.Prompt,
		"detail": req.Detail,
	}, types.ToolContext{})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	if result.IsError {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]any{
			"ok":     false,
			"error":  webFriendlyErrorString(result.Error),
			"images": result.Images,
		})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{
		"ok":           true,
		"content":      result.Content,
		"vision":       result.Vision,
		"images":       result.Images,
		"capabilities": webVisionCapabilities(s.cfg),
	})
}

func webFriendlyErrorString(msg string) string {
	if strings.TrimSpace(msg) == "" {
		return "request failed"
	}
	return webFriendlyError(errors.New(msg))
}

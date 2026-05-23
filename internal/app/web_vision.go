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
	nativeCaps := nativeVisionCapabilities(cfg)
	if cfg == nil || !cfg.Vision.Enabled {
		caps := tools.NewFallbackVisionService().Capabilities()
		mergeNativeVisionCapabilities(&caps, nativeCaps)
		return caps
	}
	switch cfg.Vision.Provider {
	case types.ProviderAnthropic:
		caps := provider.NewAnthropicVisionService(provider.AnthropicVisionConfig{
			APIKey:        cfg.Vision.APIKey,
			BaseURL:       cfg.Vision.BaseURL,
			Model:         string(cfg.Vision.Model),
			Provider:      cfg.Vision.Provider,
			MaxImageBytes: cfg.Vision.MaxImageBytes,
		}).Capabilities()
		mergeNativeVisionCapabilities(&caps, nativeCaps)
		return caps
	case "", types.ProviderOpenAI, types.ProviderOpenRouter, types.ProviderXAI:
		caps := provider.NewOpenAIVisionService(provider.OpenAIVisionConfig{
			APIKey:        cfg.Vision.APIKey,
			BaseURL:       cfg.Vision.BaseURL,
			Model:         string(cfg.Vision.Model),
			Provider:      cfg.Vision.Provider,
			Detail:        cfg.Vision.Detail,
			MaxImageBytes: cfg.Vision.MaxImageBytes,
		}).Capabilities()
		mergeNativeVisionCapabilities(&caps, nativeCaps)
		return caps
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
			mergeNativeVisionCapabilities(&caps, nativeCaps)
			return caps
		}
		caps := service.Capabilities()
		mergeNativeVisionCapabilities(&caps, nativeCaps)
		return caps
	default:
		caps := tools.NewFallbackVisionService().Capabilities()
		caps.Enabled = false
		caps.Mode = "unsupported"
		caps.Provider = string(cfg.Vision.Provider)
		caps.Model = string(cfg.Vision.Model)
		caps.Status = "vision provider is not supported yet"
		mergeNativeVisionCapabilities(&caps, nativeCaps)
		return caps
	}
}

func nativeVisionCapabilities(cfg *config.Config) types.VisionCapabilities {
	modelSummary := modelRuntimeSummaryForConfig(cfg)
	if !modelSummary.SupportsAttachments {
		return types.VisionCapabilities{}
	}
	return types.VisionCapabilities{
		Enabled:        true,
		Mode:           "native",
		Provider:       modelSummary.Provider,
		Model:          modelSummary.ModelID,
		NativeVision:   true,
		SupportsImages: true,
		Status:         "current chat model supports native image input",
	}
}

func mergeNativeVisionCapabilities(caps *types.VisionCapabilities, native types.VisionCapabilities) {
	if caps == nil || !native.NativeVision {
		return
	}
	caps.NativeVision = true
	caps.SupportsImages = true
	if caps.Provider == "" || caps.LocalFallback {
		caps.Provider = native.Provider
	}
	if caps.Model == "" || caps.LocalFallback {
		caps.Model = native.Model
	}
	if caps.Mode == "" || caps.Mode == "local_fallback" {
		caps.Mode = "native"
	}
	if caps.Status == "" || caps.Status == "fallback only" {
		caps.Status = native.Status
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

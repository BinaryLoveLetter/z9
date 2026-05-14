package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestNewOllamaProviderDefaults(t *testing.T) {
	cfg := ProviderConfig{
		Model: types.Model{
			ID:   "qwen3-coder:30b",
			Name: "Qwen 3 Coder 30B (Ollama)",
		},
	}
	p := newOllamaProvider(cfg)
	if p == nil {
		t.Fatal("expected non-nil provider")
	}
	op, ok := p.(*ollamaProvider)
	if !ok {
		t.Fatal("expected *ollamaProvider")
	}
	// Default BaseURL should be set
	if op.cfg.BaseURL != "http://localhost:11434/v1" {
		t.Errorf("default base URL = %q, want %q", op.cfg.BaseURL, "http://localhost:11434/v1")
	}
}

func TestNewOllamaProviderCustomURL(t *testing.T) {
	cfg := ProviderConfig{
		BaseURL: "http://127.0.0.1:9090/v1",
		Model: types.Model{
			ID: "llama4:latest",
		},
	}
	p := newOllamaProvider(cfg).(*ollamaProvider)
	if p.cfg.BaseURL != "http://127.0.0.1:9090/v1" {
		t.Errorf("BaseURL = %q, want custom value", p.cfg.BaseURL)
	}
}

func TestListOllamaModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		resp := map[string]any{
			"models": []map[string]any{
				{"name": "qwen3:30b", "size": 12345},
				{"name": "codestral:22b", "size": 67890},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	models, err := ListOllamaModels(server.URL)
	if err != nil {
		t.Fatalf("ListOllamaModels: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(models))
	}
	if models[0].ID != "ollama:qwen3:30b" {
		t.Errorf("model[0].ID = %q, want ollama:qwen3:30b", models[0].ID)
	}
	if models[1].Name != "codestral:22b (Ollama)" {
		t.Errorf("model[1].Name = %q", models[1].Name)
	}
}

func TestListOllamaModelsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := ListOllamaModels(server.URL)
	if err == nil {
		t.Error("expected error for non-200 response")
	}
}

func TestListOllamaModelsNoServer(t *testing.T) {
	_, err := ListOllamaModels("http://127.0.0.1:0")
	if err == nil {
		t.Error("expected error when server is unreachable")
	}
}

func TestRegisterOllamaPresets(t *testing.T) {
	registry := make(map[types.ModelID]types.Model)
	RegisterOllamaPresets(registry)
	if len(registry) != 4 {
		t.Errorf("expected 4 presets, got %d", len(registry))
	}
	expected := map[string]bool{
		"qwen3-coder:30b":    false,
		"deepseek-coder-v3":  false,
		"llama4:latest":      false,
		"codestral:22b":      false,
	}
	for id := range expected {
		if _, ok := registry[types.ModelID(id)]; !ok {
			t.Errorf("missing preset: %s", id)
		}
	}
	for id := range registry {
		if _, ok := expected[string(id)]; !ok {
			t.Errorf("unexpected preset: %s", string(id))
		}
	}
}

func TestOllamaProviderSendMessages(t *testing.T) {
	responses := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		responses++
		resp := map[string]any{
			"id":    "chatcmpl-001",
			"model": "qwen3:30b",
			"choices": []map[string]any{
				{
					"index": 0,
					"message": map[string]any{
						"role":    "assistant",
						"content": "Hello from Ollama",
					},
					"finish_reason": "stop",
				},
			},
			"usage": map[string]any{
				"prompt_tokens":     10,
				"completion_tokens":  5,
				"total_tokens":      15,
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	cfg := ProviderConfig{
		BaseURL: server.URL + "/v1",
		Model: types.Model{
			ID:      "qwen3-coder:30b",
			APIModel: "qwen3-coder:30b",
		},
	}
	p := newOllamaProvider(cfg)
	resp, err := p.SendMessages(t.Context(), []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "hi"}}},
	}, "", nil)
	if err != nil {
		t.Fatalf("SendMessages: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}
	content := ""
	for _, p := range resp.Content {
		if tc, ok := p.(types.TextContent); ok {
			content += tc.Text
		}
	}
	if content != "Hello from Ollama" {
		t.Errorf("content = %q, want %q", content, "Hello from Ollama")
	}
	if responserCount := responses; responserCount != 1 {
		t.Errorf("expected 1 request, got %d", responserCount)
	}
}

func TestOllamaProviderModel(t *testing.T) {
	cfg := ProviderConfig{
		Model: types.Model{
			ID:            "codestral:22b",
			Name:          "Codestral 22B (Ollama)",
			ContextWindow: 32768,
		},
	}
	p := newOllamaProvider(cfg)
	m := p.Model()
	if m.ID != "codestral:22b" {
		t.Errorf("model.ID = %q", m.ID)
	}
	if m.ContextWindow != 32768 {
		t.Errorf("ContextWindow = %d", m.ContextWindow)
	}
}

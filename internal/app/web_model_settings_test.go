package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

const webModelSettingsTestKey = "unit-test-placeholder-key"

func TestHandleModelSettingsTestUsesProviderWithoutLeakingAPIKey(t *testing.T) {
	providerServer := newOpenAICompatibleModelSettingsServer(t, "custom-model")
	defer providerServer.Close()

	cfg := newModelSettingsTestConfig(t, providerServer.URL+"/v1")
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	body := bytes.NewBufferString(`{"provider":"deepseek","base_url":"` + providerServer.URL + `/v1","model":"custom-model","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/test", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsTest(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), webModelSettingsTestKey) {
		t.Fatalf("response leaked API key: %s", rr.Body.String())
	}
	var got webModelSettingsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Applied {
		t.Fatalf("OK=%v Applied=%v, want OK true and Applied false", got.OK, got.Applied)
	}
	if got.Status != "pass" || got.Reason != "ok" {
		t.Fatalf("status=%q reason=%q, want pass/ok", got.Status, got.Reason)
	}
	if got.Provider != "deepseek" || got.Model != "custom-model" || got.BaseURL != providerServer.URL+"/v1" {
		t.Fatalf("provider/model/base_url = %q/%q/%q", got.Provider, got.Model, got.BaseURL)
	}
}

func TestHandleModelSettingsApplySupportsStableMiMoRequest(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "")
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		thinking, ok := payload["thinking"].(map[string]any)
		if payload["model"] != "mimo-v2.5-pro" || payload["max_completion_tokens"] != float64(16) || !ok || thinking["type"] != "disabled" {
			t.Fatalf("MiMo payload = %#v", payload)
		}
		if _, ok := payload["max_tokens"]; ok {
			t.Fatalf("MiMo payload included max_tokens: %#v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"OK"}}]}`))
	}))
	defer providerServer.Close()

	cfg := newModelSettingsTestConfig(t, providerServer.URL+"/v1")
	app := &App{Config: cfg, MultiProvider: provider.NewMultiProvider(), Vault: vault.New()}
	srv := newWebServer(app, cfg)
	body := bytes.NewBufferString(`{"provider":"mimo","base_url":"` + providerServer.URL + `/v1","model":"mimo-v2.5-pro","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/apply", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsApply(rr, req)

	if rr.Code != http.StatusOK || strings.Contains(rr.Body.String(), webModelSettingsTestKey) {
		t.Fatalf("status/body = %d/%s", rr.Code, rr.Body.String())
	}
	var got webModelSettingsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.Applied || got.Provider != "mimo" || got.Model != "mimo-v2.5-pro" {
		t.Fatalf("response = %#v", got)
	}
	if cfg.DefaultProvider != types.ProviderMiMo || os.Getenv("MIMO_API_KEY") != webModelSettingsTestKey {
		t.Fatalf("MiMo runtime settings were not applied")
	}
}

func TestHandleModelSettingsApplyUpdatesRuntimeStateWithoutLeakingAPIKey(t *testing.T) {
	providerServer := newOpenAICompatibleModelSettingsServer(t, "custom-model")
	defer providerServer.Close()
	t.Setenv("DEEPSEEK_API_KEY", "")

	cfg := newModelSettingsTestConfig(t, providerServer.URL+"/v1")
	app := &App{
		Config:        cfg,
		MultiProvider: provider.NewMultiProvider(),
		Vault:         vault.New(),
		CommandServices: &commands.ServiceContext{
			DefaultProvider: types.ProviderOpenAI,
			DefaultModel:    "gpt-4.1",
		},
	}
	app.Vault.Register(vault.CredentialEntry{
		Provider:   string(types.ProviderDeepSeek),
		EnvVarName: "DEEPSEEK_API_KEY",
		Scope:      vault.ScopeProvider,
		Source:     vault.SourceMissing,
		Status:     vault.StatusMissing,
	})
	srv := newWebServer(app, cfg)

	body := bytes.NewBufferString(`{"provider":"deepseek","base_url":"` + providerServer.URL + `/v1","model":"custom-model","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/apply", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsApply(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), webModelSettingsTestKey) {
		t.Fatalf("response leaked API key: %s", rr.Body.String())
	}
	var got webModelSettingsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.Applied {
		t.Fatalf("OK=%v Applied=%v, want both true", got.OK, got.Applied)
	}
	if cfg.DefaultProvider != types.ProviderDeepSeek || cfg.DefaultModel != "custom-model" {
		t.Fatalf("config default = %q/%q", cfg.DefaultProvider, cfg.DefaultModel)
	}
	pcfg := cfg.Providers[types.ProviderDeepSeek]
	if pcfg.BaseURL != providerServer.URL+"/v1" || pcfg.Model.ID != "custom-model" {
		t.Fatalf("provider config base/model = %q/%q", pcfg.BaseURL, pcfg.Model.ID)
	}
	if os.Getenv("DEEPSEEK_API_KEY") != webModelSettingsTestKey {
		t.Fatalf("runtime env was not updated")
	}
	vaultEntry, ok := app.Vault.Get(string(types.ProviderDeepSeek), vault.ScopeProvider)
	if !ok {
		t.Fatalf("vault entry for deepseek was not refreshed")
	}
	if vaultEntry.Source != vault.SourceEnvironment || vaultEntry.Status != vault.StatusLoaded || vaultEntry.EnvVarName != "DEEPSEEK_API_KEY" {
		t.Fatalf("vault entry = %#v, want loaded environment metadata", vaultEntry)
	}
	if app.CommandServices.DefaultProvider != types.ProviderDeepSeek || app.CommandServices.DefaultModel != "custom-model" {
		t.Fatalf("command services default = %q/%q", app.CommandServices.DefaultProvider, app.CommandServices.DefaultModel)
	}
	if _, ok := app.MultiProvider.Get(types.ProviderDeepSeek); !ok {
		t.Fatalf("runtime provider was not registered")
	}

	statusReq := httptest.NewRequest(http.MethodGet, "/api/model/settings", nil)
	statusRR := httptest.NewRecorder()
	srv.handleModelSettings(statusRR, statusReq)
	if statusRR.Code != http.StatusOK {
		t.Fatalf("status summary code = %d, body = %s", statusRR.Code, statusRR.Body.String())
	}
	var status map[string]any
	if err := json.NewDecoder(statusRR.Body).Decode(&status); err != nil {
		t.Fatalf("decode status summary: %v", err)
	}
	if status["provider"] != "deepseek" || status["model"] != "custom-model" || status["base_url"] != providerServer.URL+"/v1" {
		t.Fatalf("status summary = %#v", status)
	}
	if strings.Contains(statusRR.Body.String(), webModelSettingsTestKey) {
		t.Fatalf("status summary leaked API key: %s", statusRR.Body.String())
	}
}

func TestHandleModelSettingsApplyUsesEffectiveConfigWhenAppConfigMissing(t *testing.T) {
	providerServer := newOpenAICompatibleModelSettingsServer(t, "cfg-only-model")
	defer providerServer.Close()
	t.Setenv("DEEPSEEK_API_KEY", "")

	cfg := newModelSettingsTestConfig(t, providerServer.URL+"/v1")
	app := &App{
		MultiProvider: provider.NewMultiProvider(),
		Vault:         vault.New(),
		CommandServices: &commands.ServiceContext{
			DefaultProvider: types.ProviderOpenAI,
			DefaultModel:    "gpt-4.1",
		},
	}
	srv := newWebServer(app, cfg)

	body := bytes.NewBufferString(`{"provider":"deepseek","base_url":"` + providerServer.URL + `/v1","model":"cfg-only-model","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/apply", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsApply(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), webModelSettingsTestKey) {
		t.Fatalf("response leaked API key: %s", rr.Body.String())
	}
	var got webModelSettingsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || !got.Applied || !got.RuntimeOnly {
		t.Fatalf("OK=%v Applied=%v RuntimeOnly=%v, want true", got.OK, got.Applied, got.RuntimeOnly)
	}
	if app.Config != nil {
		t.Fatalf("apply should not require or synthesize writable app config")
	}
	if cfg.DefaultProvider != types.ProviderDeepSeek || cfg.DefaultModel != "cfg-only-model" {
		t.Fatalf("effective config default = %q/%q", cfg.DefaultProvider, cfg.DefaultModel)
	}
	if app.CommandServices.DefaultProvider != types.ProviderDeepSeek || app.CommandServices.DefaultModel != "cfg-only-model" {
		t.Fatalf("command services default = %q/%q", app.CommandServices.DefaultProvider, app.CommandServices.DefaultModel)
	}
	if _, ok := app.MultiProvider.Get(types.ProviderDeepSeek); !ok {
		t.Fatalf("runtime provider was not registered")
	}

	statusReq := httptest.NewRequest(http.MethodGet, "/api/model/settings", nil)
	statusRR := httptest.NewRecorder()
	srv.handleModelSettings(statusRR, statusReq)
	if statusRR.Code != http.StatusOK {
		t.Fatalf("status summary code = %d, body = %s", statusRR.Code, statusRR.Body.String())
	}
	if strings.Contains(statusRR.Body.String(), webModelSettingsTestKey) {
		t.Fatalf("status summary leaked API key: %s", statusRR.Body.String())
	}
	var status map[string]any
	if err := json.NewDecoder(statusRR.Body).Decode(&status); err != nil {
		t.Fatalf("decode status summary: %v", err)
	}
	if status["provider"] != "deepseek" || status["model"] != "cfg-only-model" || status["base_url"] != providerServer.URL+"/v1" {
		t.Fatalf("status summary = %#v", status)
	}
}

func TestHandleModelSettingsReturnsProviderDefaultsFromRegistry(t *testing.T) {
	cfg := newModelSettingsTestConfig(t, "https://deepseek.example.test/v1")
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/model/settings", nil)
	rr := httptest.NewRecorder()
	srv.handleModelSettings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var got struct {
		ProviderDefaults map[string]struct {
			BaseURL string `json:"base_url"`
			Model   string `json:"model"`
			EnvVar  string `json:"env_var"`
		} `json:"provider_defaults"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	openaiDefault := got.ProviderDefaults["openai"]
	if openaiDefault.BaseURL != "https://api.openai.com/v1" || openaiDefault.Model != "gpt-4.1" || openaiDefault.EnvVar != "OPENAI_API_KEY" {
		t.Fatalf("openai provider default = %#v", openaiDefault)
	}
	azureDefault := got.ProviderDefaults["azure"]
	if azureDefault.BaseURL != "" || azureDefault.Model != "" || azureDefault.EnvVar != "AZURE_OPENAI_API_KEY" {
		t.Fatalf("azure provider default = %#v", azureDefault)
	}
	mimoDefault := got.ProviderDefaults["mimo"]
	if mimoDefault.BaseURL != "https://token-plan-cn.xiaomimimo.com/v1" || mimoDefault.Model != "mimo-v2.5-pro" || mimoDefault.EnvVar != "MIMO_API_KEY" {
		t.Fatalf("mimo provider default = %#v", mimoDefault)
	}
}

func TestHandleModelSettingsModelsListsOpenAICompatibleModelsWithoutLeakingAPIKey(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Fatalf("path = %q, want /v1/models", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+webModelSettingsTestKey {
			t.Fatalf("Authorization header mismatch")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"z-model"},{"id":"a-model"},{"id":"a-model"},{"id":"bearer ****tail"}]}`))
	}))
	defer providerServer.Close()

	cfg := newModelSettingsTestConfig(t, providerServer.URL+"/v1")
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	body := bytes.NewBufferString(`{"provider":"deepseek","base_url":"` + providerServer.URL + `/v1","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/models", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsModels(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), webModelSettingsTestKey) {
		t.Fatalf("response leaked API key: %s", rr.Body.String())
	}
	var got webModelSettingsModelsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Status != "pass" || got.Reason != "ok" {
		t.Fatalf("OK/status/reason = %v/%q/%q", got.OK, got.Status, got.Reason)
	}
	if len(got.Models) != 3 || got.Models[0] != "a-model" || got.Models[1] != "bearer [redacted]" || got.Models[2] != "z-model" {
		t.Fatalf("models = %#v, want sorted unique IDs", got.Models)
	}
	if strings.Contains(rr.Body.String(), "****tail") {
		t.Fatalf("response leaked provider-supplied masked key tail: %s", rr.Body.String())
	}
	if got.HTTPStatus != http.StatusOK {
		t.Fatalf("http_status = %d, want 200", got.HTTPStatus)
	}
}

func TestHandleModelSettingsModelsUsesRequestedProviderConfig(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Fatalf("path = %q, want /v1/models", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"configured-model"}]}`))
	}))
	defer providerServer.Close()

	cfg := newModelSettingsTestConfig(t, "https://deepseek.example.test/v1")
	cfg.Providers[types.ProviderOpenAI] = provider.ProviderConfig{
		BaseURL:  providerServer.URL + "/v1",
		Provider: types.ProviderOpenAI,
		Model: types.Model{
			ID:               "gpt-test",
			Name:             "GPT Test",
			Provider:         types.ProviderOpenAI,
			APIModel:         "gpt-test",
			DefaultMaxTokens: 8192,
		},
	}
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	body := bytes.NewBufferString(`{"provider":"openai","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/models", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsModels(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var got webModelSettingsModelsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Provider != "openai" || got.BaseURL != providerServer.URL+"/v1" {
		t.Fatalf("response = %#v", got)
	}
	if len(got.Models) != 1 || got.Models[0] != "configured-model" {
		t.Fatalf("models = %#v", got.Models)
	}
}

func TestHandleModelSettingsUsesProviderDefaultBaseURLWhenProviderConfigMissing(t *testing.T) {
	cfg := newModelSettingsTestConfig(t, "https://deepseek.example.test/v1")
	cfg.DefaultProvider = types.ProviderOpenAI
	cfg.DefaultModel = "gpt-4.1"
	cfg.Providers = map[types.ModelProvider]provider.ProviderConfig{}
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/model/settings", nil)
	rr := httptest.NewRecorder()
	srv.handleModelSettings(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var got map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got["provider"] != "openai" || got["base_url"] != "https://api.openai.com/v1" || got["env_var"] != "OPENAI_API_KEY" {
		t.Fatalf("model settings summary = %#v", got)
	}
	if strings.Contains(rr.Body.String(), "deepseek.example.test") {
		t.Fatalf("summary inherited previous provider base_url: %s", rr.Body.String())
	}
}

func TestHandleModelSettingsProviderSwitchDoesNotInheritPreviousBaseURL(t *testing.T) {
	cfg := newModelSettingsTestConfig(t, "https://deepseek.example.test/v1")
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	resolved, err := srv.resolveModelSettingsConnectionRequest(webModelSettingsRequest{
		Provider: "openai",
		APIKey:   webModelSettingsTestKey,
	})
	if err != nil {
		t.Fatalf("resolve model settings: %v", err)
	}
	if resolved.Provider != types.ProviderOpenAI || resolved.BaseURL != "https://api.openai.com/v1" {
		t.Fatalf("resolved provider/base_url = %q/%q", resolved.Provider, resolved.BaseURL)
	}

	resolved, err = srv.resolveModelSettingsConnectionRequest(webModelSettingsRequest{
		Provider: "azure",
		APIKey:   webModelSettingsTestKey,
	})
	if err == nil {
		t.Fatalf("azure without base_url should fail")
	}
	if resolved.BaseURL != "" || !strings.Contains(err.Error(), "base_url required") {
		t.Fatalf("azure fallback = %q err=%v, want empty base_url required", resolved.BaseURL, err)
	}
}

func TestHandleModelSettingsModelsRedactsProviderErrors(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Fatalf("path = %q, want /v1/models", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Authentication failed, bearer ****tail is invalid"}}`))
	}))
	defer providerServer.Close()

	cfg := newModelSettingsTestConfig(t, providerServer.URL+"/v1")
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	body := bytes.NewBufferString(`{"provider":"deepseek","base_url":"` + providerServer.URL + `/v1","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/models", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsModels(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), webModelSettingsTestKey) || strings.Contains(rr.Body.String(), "****tail") {
		t.Fatalf("response leaked credential material: %s", rr.Body.String())
	}
	var got webModelSettingsModelsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.OK || got.Reason != "auth_failed" || got.HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("OK/reason/http_status = %v/%q/%d", got.OK, got.Reason, got.HTTPStatus)
	}
	if !strings.Contains(got.ErrorPreview, "[redacted]") {
		t.Fatalf("error preview was not redacted: %q", got.ErrorPreview)
	}
}

func TestHandleModelSettingsRejectsCredentialBearingBaseURL(t *testing.T) {
	cfg := newModelSettingsTestConfig(t, "https://api.example.test/v1")
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	body := bytes.NewBufferString(`{"provider":"deepseek","base_url":"https://user:pass@example.test/v1","model":"custom-model","api_key":"` + webModelSettingsTestKey + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/test", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsTest(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), webModelSettingsTestKey) || strings.Contains(rr.Body.String(), "user:pass") {
		t.Fatalf("response leaked credential material: %s", rr.Body.String())
	}
	var got webModelSettingsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.OK || got.Status != "block" || got.Reason != "invalid_request" {
		t.Fatalf("OK/status/reason = %v/%q/%q", got.OK, got.Status, got.Reason)
	}
}

func TestHandleModelSettingsRedactsMaskedKeyTailsFromProviderErrors(t *testing.T) {
	providerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Authentication failed, your api key: ****tail is invalid"}}`))
	}))
	defer providerServer.Close()

	cfg := newModelSettingsTestConfig(t, providerServer.URL+"/v1")
	srv := newWebServer(&App{Config: cfg, MultiProvider: provider.NewMultiProvider()}, cfg)

	body := bytes.NewBufferString(`{"provider":"deepseek","base_url":"` + providerServer.URL + `/v1","model":"custom-model","api_key":"` + webModelSettingsTestKey + `","timeout_seconds":5}`)
	req := httptest.NewRequest(http.MethodPost, "/api/model/settings/test", body)
	rr := httptest.NewRecorder()

	srv.handleModelSettingsTest(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), webModelSettingsTestKey) || strings.Contains(rr.Body.String(), "****tail") {
		t.Fatalf("response leaked credential material: %s", rr.Body.String())
	}
	var got webModelSettingsResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.OK || got.Reason != "auth_failed" {
		t.Fatalf("OK/reason = %v/%q", got.OK, got.Reason)
	}
	if !strings.Contains(got.ErrorPreview, "[redacted]") {
		t.Fatalf("error preview was not redacted: %q", got.ErrorPreview)
	}
}

func TestWebModelSettingsSafePreviewRedactsTokenPlanCredential(t *testing.T) {
	credential := strings.Join([]string{"tp", "fixturecredentialvalue1234567890"}, "-")
	preview := webModelSettingsSafePreview("provider echoed " + credential)
	if strings.Contains(preview, credential) || !strings.Contains(preview, "<redacted>") {
		t.Fatalf("preview was not redacted: %q", preview)
	}
}

func newOpenAICompatibleModelSettingsServer(t *testing.T, wantModel string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path = %q, want /v1/chat/completions", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+webModelSettingsTestKey {
			t.Fatalf("Authorization header mismatch")
		}
		var req struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode provider request: %v", err)
		}
		if req.Model != wantModel {
			t.Fatalf("model = %q, want %q", req.Model, wantModel)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"OK"}}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
	}))
}

func newModelSettingsTestConfig(t *testing.T, baseURL string) *config.Config {
	t.Helper()
	model := types.Model{
		ID:               "deepseek-v4-pro",
		Name:             "DeepSeek V4 Pro",
		Provider:         types.ProviderDeepSeek,
		APIModel:         "deepseek-v4-pro",
		DefaultMaxTokens: 8192,
	}
	return &config.Config{
		WorkingDir:          t.TempDir(),
		DataDir:             t.TempDir(),
		DefaultProvider:     types.ProviderDeepSeek,
		DefaultModel:        "deepseek-v4-pro",
		MaxTurns:            1,
		MaxToolCallsPerTurn: 1,
		PermissionMode:      types.ModeDefault,
		SandboxEnabled:      false,
		AllProviders:        nil,
		ModelRouting:        config.ModelRouting{},
		ModelEffort:         config.ModelEffort{},
		Vision:              config.VisionConfig{},
		CloudRunner:         config.CloudRunnerConfig{},
		Providers: map[types.ModelProvider]provider.ProviderConfig{
			types.ProviderDeepSeek: {
				BaseURL:   baseURL,
				Provider:  types.ProviderDeepSeek,
				Model:     model,
				MaxTokens: model.DefaultMaxTokens,
			},
		},
	}
}

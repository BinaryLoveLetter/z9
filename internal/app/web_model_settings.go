package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

const (
	webModelSettingsDefaultPrompt       = "Reply with OK only."
	webModelSettingsDefaultExpectedText = "OK"
	webModelSettingsDefaultTimeout      = 30 * time.Second
	webModelSettingsMaxPreviewChars     = 240
	webModelSettingsMaxRequestBytes     = 64 * 1024
	webModelSettingsMaxModelsBodyBytes  = 1024 * 1024
	webModelSettingsMaxModelsReturned   = 200
)

var (
	webModelSettingsAPIStatusRE  = regexp.MustCompile(`\((\d{3})\)`)
	webModelSettingsMaskedKeyRE  = regexp.MustCompile(`(?i)(api\s*key\s*:\s*)\*+[A-Za-z0-9._-]+`)
	webModelSettingsBearerTailRE = regexp.MustCompile(`(?i)(bearer\s+)\*+[A-Za-z0-9._-]+`)
)

type webModelSettingsRequest struct {
	Provider       string `json:"provider"`
	BaseURL        string `json:"base_url"`
	ModelID        string `json:"model"`
	APIKey         string `json:"api_key"`
	Prompt         string `json:"prompt"`
	ExpectedText   string `json:"expected_text"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

type webModelSettingsResponse struct {
	OK                 bool   `json:"ok"`
	Applied            bool   `json:"applied"`
	Status             string `json:"status"`
	Reason             string `json:"reason"`
	Message            string `json:"message"`
	Provider           string `json:"provider"`
	BaseURL            string `json:"base_url"`
	Model              string `json:"model"`
	EnvVar             string `json:"env_var,omitempty"`
	CredentialLoaded   bool   `json:"credential_loaded"`
	CredentialSource   string `json:"credential_source"`
	DurationMS         int64  `json:"duration_ms,omitempty"`
	HTTPStatus         int    `json:"http_status,omitempty"`
	AssistantPreview   string `json:"assistant_preview,omitempty"`
	ErrorPreview       string `json:"error_preview,omitempty"`
	ExpectedMatch      bool   `json:"expected_match"`
	StoresSecretValue  bool   `json:"stores_secret_value"`
	StoresFullResponse bool   `json:"stores_full_response"`
	RuntimeOnly        bool   `json:"runtime_only"`
}

type webModelSettingsProviderDefault struct {
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
	EnvVar  string `json:"env_var,omitempty"`
}

type webModelSettingsModelsResponse struct {
	OK                 bool     `json:"ok"`
	Status             string   `json:"status"`
	Reason             string   `json:"reason"`
	Message            string   `json:"message"`
	Provider           string   `json:"provider"`
	BaseURL            string   `json:"base_url"`
	EnvVar             string   `json:"env_var,omitempty"`
	CredentialLoaded   bool     `json:"credential_loaded"`
	CredentialSource   string   `json:"credential_source"`
	Models             []string `json:"models"`
	DurationMS         int64    `json:"duration_ms,omitempty"`
	HTTPStatus         int      `json:"http_status,omitempty"`
	ErrorPreview       string   `json:"error_preview,omitempty"`
	StoresSecretValue  bool     `json:"stores_secret_value"`
	StoresFullResponse bool     `json:"stores_full_response"`
	RuntimeOnly        bool     `json:"runtime_only"`
}

type webResolvedModelSettings struct {
	Provider         types.ModelProvider
	BaseURL          string
	Model            types.Model
	APIKey           string
	EnvVar           string
	CredentialLoaded bool
	CredentialSource string
	Prompt           string
	ExpectedText     string
	Timeout          time.Duration
}

func (s *webServer) handleModelSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	resolved := s.currentModelSettingsSummary()
	webJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"provider":          string(resolved.Provider),
		"base_url":          webModelSettingsSafeURL(resolved.BaseURL),
		"model":             string(resolved.Model.ID),
		"env_var":           resolved.EnvVar,
		"credential_loaded": resolved.CredentialLoaded,
		"credential_source": resolved.CredentialSource,
		"runtime_only":      true,
		"provider_defaults": webModelSettingsProviderDefaults(),
	})
}

func (s *webServer) handleModelSettingsModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	req, err := decodeWebModelSettingsRequest(w, r)
	if err != nil {
		webJSONError(w, http.StatusBadRequest, webFriendlyError(err))
		return
	}
	result := s.listModelSettingsModels(r.Context(), req)
	webJSON(w, http.StatusOK, result)
}

func (s *webServer) handleModelSettingsTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	req, err := decodeWebModelSettingsRequest(w, r)
	if err != nil {
		webJSONError(w, http.StatusBadRequest, webFriendlyError(err))
		return
	}
	result := s.testModelSettings(r.Context(), req)
	webJSON(w, http.StatusOK, result)
}

func (s *webServer) handleModelSettingsApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	req, err := decodeWebModelSettingsRequest(w, r)
	if err != nil {
		webJSONError(w, http.StatusBadRequest, webFriendlyError(err))
		return
	}
	result := s.testModelSettings(r.Context(), req)
	if !result.OK {
		webJSON(w, http.StatusOK, result)
		return
	}
	resolved, err := s.resolveModelSettingsRequest(req)
	if err != nil {
		webJSONError(w, http.StatusBadRequest, webFriendlyError(err))
		return
	}
	if err := s.applyModelSettings(resolved); err != nil {
		result.OK = false
		result.Status = "block"
		result.Reason = "apply_failed"
		result.Message = "模型连接通过，但应用到当前进程失败。"
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		webJSON(w, http.StatusOK, result)
		return
	}
	result.Applied = true
	result.Message = "模型连接已通过，并已应用到当前 Web 进程。"
	webJSON(w, http.StatusOK, result)
}

func decodeWebModelSettingsRequest(w http.ResponseWriter, r *http.Request) (webModelSettingsRequest, error) {
	var req webModelSettingsRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, webModelSettingsMaxRequestBytes)).Decode(&req); err != nil {
		return req, err
	}
	req.Provider = strings.TrimSpace(req.Provider)
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	req.ModelID = strings.TrimSpace(req.ModelID)
	req.APIKey = strings.TrimSpace(req.APIKey)
	req.Prompt = strings.TrimSpace(req.Prompt)
	req.ExpectedText = strings.TrimSpace(req.ExpectedText)
	return req, nil
}

func (s *webServer) currentModelSettingsSummary() webResolvedModelSettings {
	out := webResolvedModelSettings{
		Provider:         types.ProviderDeepSeek,
		BaseURL:          webModelSettingsDefaultBaseURL(types.ProviderDeepSeek),
		Model:            webModelForProvider(types.ProviderDeepSeek, "deepseek-v4-pro"),
		EnvVar:           webModelSettingsEnvVar(types.ProviderDeepSeek),
		CredentialSource: "missing",
		Prompt:           webModelSettingsDefaultPrompt,
		ExpectedText:     webModelSettingsDefaultExpectedText,
		Timeout:          webModelSettingsDefaultTimeout,
	}
	cfg := s.effectiveConfig()
	if cfg == nil {
		return out
	}
	if cfg.DefaultProvider != "" {
		out.Provider = cfg.DefaultProvider
	}
	out.BaseURL = webModelSettingsDefaultBaseURL(out.Provider)
	out.EnvVar = webModelSettingsEnvVar(out.Provider)
	if cfg.DefaultModel != "" {
		out.Model = webModelForProvider(out.Provider, string(cfg.DefaultModel))
	}
	if pcfg, ok := cfg.Providers[out.Provider]; ok {
		if strings.TrimSpace(pcfg.BaseURL) != "" {
			out.BaseURL = pcfg.BaseURL
		}
		if pcfg.Model.ID != "" {
			out.Model = pcfg.Model
		}
		if strings.TrimSpace(pcfg.APIKey) != "" {
			out.APIKey = pcfg.APIKey
			out.CredentialLoaded = true
			out.CredentialSource = "runtime"
		}
	}
	if out.EnvVar != "" && strings.TrimSpace(os.Getenv(out.EnvVar)) != "" {
		out.CredentialLoaded = true
		out.CredentialSource = "env"
	}
	if out.EnvVar == "" {
		out.CredentialLoaded = true
		out.CredentialSource = "not_required"
	}
	return out
}

func (s *webServer) resolveModelSettingsConnectionRequest(req webModelSettingsRequest) (webResolvedModelSettings, error) {
	current := s.currentModelSettingsSummary()
	resolved := current
	if req.Provider != "" {
		requestedProvider := types.ModelProvider(strings.ToLower(req.Provider))
		if requestedProvider != resolved.Provider {
			resolved.Provider = requestedProvider
			resolved.BaseURL = webModelSettingsDefaultBaseURL(requestedProvider)
			resolved.Model = webModelForProvider(requestedProvider, "")
			resolved.APIKey = ""
			resolved.CredentialLoaded = false
			resolved.CredentialSource = "missing"
		} else {
			resolved.Provider = requestedProvider
		}
	}
	if !webModelSettingsSupportedProvider(resolved.Provider) {
		return resolved, fmt.Errorf("unsupported provider: %s", resolved.Provider)
	}
	if cfg := s.effectiveConfig(); cfg != nil {
		if pcfg, ok := cfg.Providers[resolved.Provider]; ok {
			if strings.TrimSpace(pcfg.BaseURL) != "" {
				resolved.BaseURL = pcfg.BaseURL
			}
			if pcfg.Model.ID != "" {
				resolved.Model = pcfg.Model
			}
		}
	}
	if req.BaseURL != "" {
		if err := validateWebModelSettingsBaseURL(req.BaseURL); err != nil {
			return resolved, err
		}
		resolved.BaseURL = strings.TrimRight(req.BaseURL, "/")
	}
	if strings.TrimSpace(resolved.BaseURL) == "" {
		return resolved, fmt.Errorf("base_url required")
	}
	if err := validateWebModelSettingsBaseURL(resolved.BaseURL); err != nil {
		return resolved, err
	}
	resolved.EnvVar = webModelSettingsEnvVar(resolved.Provider)
	resolved.APIKey = ""
	resolved.CredentialLoaded = false
	resolved.CredentialSource = "missing"
	if req.APIKey != "" {
		resolved.APIKey = req.APIKey
		resolved.CredentialLoaded = true
		resolved.CredentialSource = "input"
	} else {
		if cfg := s.effectiveConfig(); cfg != nil {
			if pcfg, ok := cfg.Providers[resolved.Provider]; ok && strings.TrimSpace(pcfg.APIKey) != "" {
				resolved.APIKey = pcfg.APIKey
				resolved.CredentialLoaded = true
				resolved.CredentialSource = "runtime"
			}
		}
		if !resolved.CredentialLoaded && resolved.EnvVar != "" {
			if envValue := strings.TrimSpace(os.Getenv(resolved.EnvVar)); envValue != "" {
				resolved.APIKey = envValue
				resolved.CredentialLoaded = true
				resolved.CredentialSource = "env"
			}
		}
		if !resolved.CredentialLoaded && strings.TrimSpace(current.APIKey) != "" && current.Provider == resolved.Provider {
			resolved.APIKey = current.APIKey
			resolved.CredentialLoaded = true
			resolved.CredentialSource = "runtime"
		}
	}
	if resolved.EnvVar == "" {
		resolved.CredentialLoaded = true
		resolved.CredentialSource = "not_required"
	}
	if !resolved.CredentialLoaded {
		return resolved, fmt.Errorf("api_key required")
	}
	resolved.Timeout = webModelSettingsDefaultTimeout
	if req.TimeoutSeconds > 0 {
		resolved.Timeout = time.Duration(req.TimeoutSeconds) * time.Second
	}
	if resolved.Timeout < time.Second {
		resolved.Timeout = time.Second
	}
	if resolved.Timeout > 120*time.Second {
		resolved.Timeout = 120 * time.Second
	}
	return resolved, nil
}

func (s *webServer) resolveModelSettingsRequest(req webModelSettingsRequest) (webResolvedModelSettings, error) {
	resolved, err := s.resolveModelSettingsConnectionRequest(req)
	if err != nil {
		return resolved, err
	}
	if req.ModelID != "" {
		resolved.Model = webModelForProvider(resolved.Provider, req.ModelID)
	} else if resolved.Model.ID == "" || resolved.Model.Provider != resolved.Provider {
		if m, ok := models.DefaultModel(resolved.Provider); ok {
			resolved.Model = m
		}
	}
	if resolved.Model.ID == "" {
		return resolved, fmt.Errorf("model required")
	}
	resolved.Prompt = req.Prompt
	if resolved.Prompt == "" {
		resolved.Prompt = webModelSettingsDefaultPrompt
	}
	resolved.ExpectedText = req.ExpectedText
	if resolved.ExpectedText == "" {
		resolved.ExpectedText = webModelSettingsDefaultExpectedText
	}
	return resolved, nil
}

func (s *webServer) testModelSettings(ctx context.Context, req webModelSettingsRequest) webModelSettingsResponse {
	resolved, err := s.resolveModelSettingsRequest(req)
	result := webModelSettingsResponse{
		Status:             "block",
		Reason:             "invalid_request",
		Message:            "模型配置不完整。",
		Provider:           string(resolved.Provider),
		BaseURL:            webModelSettingsSafeURL(resolved.BaseURL),
		Model:              string(resolved.Model.ID),
		EnvVar:             resolved.EnvVar,
		CredentialLoaded:   resolved.CredentialLoaded,
		CredentialSource:   resolved.CredentialSource,
		StoresSecretValue:  false,
		StoresFullResponse: false,
		RuntimeOnly:        true,
	}
	if err != nil {
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		return result
	}
	result.Provider = string(resolved.Provider)
	result.BaseURL = webModelSettingsSafeURL(resolved.BaseURL)
	result.Model = string(resolved.Model.ID)
	result.EnvVar = resolved.EnvVar
	result.CredentialLoaded = resolved.CredentialLoaded
	result.CredentialSource = resolved.CredentialSource

	p, err := provider.NewProvider(resolved.Provider, provider.ProviderConfig{
		APIKey:    resolved.APIKey,
		BaseURL:   resolved.BaseURL,
		Provider:  resolved.Provider,
		Model:     resolved.Model,
		MaxTokens: 16,
	})
	if err != nil {
		result.Reason = "provider_init_failed"
		result.Message = "模型 Provider 初始化失败。"
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		return result
	}

	testCtx, cancel := context.WithTimeout(ctx, resolved.Timeout)
	defer cancel()
	started := time.Now()
	resp, err := p.SendMessages(testCtx, []types.Message{{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: resolved.Prompt}},
	}}, "", nil)
	result.DurationMS = time.Since(started).Milliseconds()
	if err != nil {
		result.HTTPStatus = webModelSettingsHTTPStatus(err.Error())
		result.Reason = webModelSettingsReasonForError(err, result.HTTPStatus)
		result.Status = webModelSettingsStatusForReason(result.Reason)
		result.Message = webModelSettingsMessageForReason(result.Reason)
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		return result
	}

	assistantText := webModelSettingsResponseText(resp)
	result.AssistantPreview = webModelSettingsSafePreview(assistantText)
	result.ExpectedMatch = resolved.ExpectedText == "" || strings.Contains(strings.ToLower(assistantText), strings.ToLower(resolved.ExpectedText))
	if strings.TrimSpace(assistantText) == "" {
		result.Status = "review"
		result.Reason = "empty_response"
		result.Message = "模型接口返回成功，但没有可见文本。"
		return result
	}
	result.OK = true
	if result.ExpectedMatch {
		result.Status = "pass"
		result.Reason = "ok"
		result.Message = "模型连接已通过。"
	} else {
		result.Status = "review"
		result.Reason = "expected_text_mismatch"
		result.Message = "模型接口可用，但测试回复没有匹配预期文本。"
	}
	return result
}

func (s *webServer) listModelSettingsModels(ctx context.Context, req webModelSettingsRequest) webModelSettingsModelsResponse {
	resolved, err := s.resolveModelSettingsConnectionRequest(req)
	result := webModelSettingsModelsResponse{
		Status:             "block",
		Reason:             "invalid_request",
		Message:            "模型 Provider 配置不完整。",
		Provider:           string(resolved.Provider),
		BaseURL:            webModelSettingsSafeURL(resolved.BaseURL),
		EnvVar:             resolved.EnvVar,
		CredentialLoaded:   resolved.CredentialLoaded,
		CredentialSource:   resolved.CredentialSource,
		StoresSecretValue:  false,
		StoresFullResponse: false,
		RuntimeOnly:        true,
	}
	if err != nil {
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		return result
	}
	result.Provider = string(resolved.Provider)
	result.BaseURL = webModelSettingsSafeURL(resolved.BaseURL)
	result.EnvVar = resolved.EnvVar
	result.CredentialLoaded = resolved.CredentialLoaded
	result.CredentialSource = resolved.CredentialSource

	endpoint := strings.TrimRight(resolved.BaseURL, "/") + "/models"
	listCtx, cancel := context.WithTimeout(ctx, resolved.Timeout)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(listCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		result.Reason = "invalid_request"
		result.Message = "模型列表请求构造失败。"
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		return result
	}
	if strings.TrimSpace(resolved.APIKey) != "" {
		httpReq.Header.Set("Authorization", "Bearer "+resolved.APIKey)
	}
	httpReq.Header.Set("Accept", "application/json")

	started := time.Now()
	resp, err := (&http.Client{Timeout: resolved.Timeout}).Do(httpReq)
	result.DurationMS = time.Since(started).Milliseconds()
	if err != nil {
		result.Reason = webModelSettingsReasonForError(err, 0)
		result.Status = webModelSettingsStatusForReason(result.Reason)
		result.Message = webModelSettingsMessageForReason(result.Reason)
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		return result
	}
	defer func() { _ = resp.Body.Close() }()
	result.HTTPStatus = resp.StatusCode
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, webModelSettingsMaxModelsBodyBytes))
	if readErr != nil {
		result.Reason = "provider_error"
		result.Message = "模型列表响应读取失败。"
		result.ErrorPreview = webModelSettingsSafePreview(readErr.Error())
		return result
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		result.Reason = webModelSettingsReasonForError(fmt.Errorf("API error (%d): %s", resp.StatusCode, string(body)), resp.StatusCode)
		result.Status = webModelSettingsStatusForReason(result.Reason)
		result.Message = webModelSettingsMessageForReason(result.Reason)
		result.ErrorPreview = webModelSettingsSafePreview(webModelSettingsErrorMessageFromBody(body))
		return result
	}

	modelsList, err := webModelSettingsParseModels(body)
	if err != nil {
		result.Reason = "provider_error"
		result.Message = "模型列表响应格式无法识别。"
		result.ErrorPreview = webModelSettingsSafePreview(err.Error())
		return result
	}
	result.Models = modelsList
	if len(modelsList) == 0 {
		result.Status = "review"
		result.Reason = "empty_models"
		result.Message = "Provider 返回成功，但没有模型 ID。"
		return result
	}
	result.OK = true
	result.Status = "pass"
	result.Reason = "ok"
	result.Message = "模型列表已读取。"
	return result
}

func (s *webServer) applyModelSettings(resolved webResolvedModelSettings) error {
	if s == nil {
		return fmt.Errorf("web server unavailable")
	}
	cfg := s.effectiveConfig()
	if cfg == nil {
		return fmt.Errorf("config unavailable")
	}
	pcfg := provider.ProviderConfig{
		APIKey:    resolved.APIKey,
		BaseURL:   resolved.BaseURL,
		Provider:  resolved.Provider,
		Model:     resolved.Model,
		MaxTokens: resolved.Model.DefaultMaxTokens,
	}
	p, err := provider.NewProvider(resolved.Provider, pcfg)
	if err != nil {
		return err
	}
	if cfg.Providers == nil {
		cfg.Providers = map[types.ModelProvider]provider.ProviderConfig{}
	}
	cfg.Providers[resolved.Provider] = pcfg
	cfg.DefaultProvider = resolved.Provider
	cfg.DefaultModel = resolved.Model.ID
	if s.app != nil {
		if s.app.Config != nil && s.app.Config != cfg {
			s.app.Config.DefaultProvider = resolved.Provider
			s.app.Config.DefaultModel = resolved.Model.ID
			if s.app.Config.Providers == nil {
				s.app.Config.Providers = map[types.ModelProvider]provider.ProviderConfig{}
			}
			s.app.Config.Providers[resolved.Provider] = pcfg
		}
		if s.app.MultiProvider == nil {
			s.app.MultiProvider = provider.NewMultiProvider()
		}
		s.app.MultiProvider.Register(p)
		s.app.MultiProvider.SetDefault(resolved.Provider)
		if s.app.CommandServices != nil {
			s.app.CommandServices.DefaultProvider = resolved.Provider
			s.app.CommandServices.DefaultModel = resolved.Model.ID
			s.app.CommandServices.ProviderList = s.app.MultiProvider.List()
		}
		if resolved.EnvVar != "" && strings.TrimSpace(resolved.APIKey) != "" {
			_ = os.Setenv(resolved.EnvVar, resolved.APIKey)
		}
		s.app.syncVaultFromProviders()
	}
	if s.app == nil && resolved.EnvVar != "" && strings.TrimSpace(resolved.APIKey) != "" {
		_ = os.Setenv(resolved.EnvVar, resolved.APIKey)
	}
	s.clearStatusCache()
	return nil
}

func webModelSettingsSupportedProvider(providerName types.ModelProvider) bool {
	switch providerName {
	case types.ProviderOpenAI, types.ProviderGroq, types.ProviderOpenRouter, types.ProviderXAI, types.ProviderAzure, types.ProviderLocal, types.ProviderDeepSeek, types.ProviderMiniMax, types.ProviderMiMo, types.ProviderOllama:
		return true
	default:
		return false
	}
}

func webModelSettingsDefaultBaseURL(providerName types.ModelProvider) string {
	for _, item := range provider.DetectableProviders {
		if item.Provider == providerName && strings.TrimSpace(item.BaseURL) != "" {
			return strings.TrimRight(item.BaseURL, "/")
		}
	}
	switch providerName {
	case types.ProviderOpenAI:
		return "https://api.openai.com/v1"
	default:
		return ""
	}
}

func webModelSettingsEnvVar(providerName types.ModelProvider) string {
	for _, item := range provider.DetectableProviders {
		if item.Provider == providerName {
			return item.EnvAPIKey
		}
	}
	return ""
}

func webModelSettingsProviderDefaults() map[string]webModelSettingsProviderDefault {
	providers := []types.ModelProvider{
		types.ProviderDeepSeek,
		types.ProviderOpenAI,
		types.ProviderOpenRouter,
		types.ProviderMiniMax,
		types.ProviderMiMo,
		types.ProviderGroq,
		types.ProviderXAI,
		types.ProviderAzure,
		types.ProviderLocal,
		types.ProviderOllama,
	}
	out := make(map[string]webModelSettingsProviderDefault, len(providers))
	for _, providerName := range providers {
		modelID := ""
		if m, ok := models.DefaultModel(providerName); ok {
			modelID = string(m.ID)
		}
		out[string(providerName)] = webModelSettingsProviderDefault{
			BaseURL: webModelSettingsSafeURL(webModelSettingsDefaultBaseURL(providerName)),
			Model:   modelID,
			EnvVar:  webModelSettingsEnvVar(providerName),
		}
	}
	return out
}

func webModelForProvider(providerName types.ModelProvider, modelID string) types.Model {
	id := types.ModelID(strings.TrimSpace(modelID))
	if id == "" {
		if m, ok := models.DefaultModel(providerName); ok {
			return m
		}
		return types.Model{}
	}
	if m, ok := models.GetModel(id); ok {
		originalProvider := m.Provider
		m.Provider = providerName
		if strings.TrimSpace(m.APIModel) == "" || originalProvider != providerName {
			m.APIModel = string(id)
		}
		if strings.TrimSpace(m.Name) == "" {
			m.Name = string(id)
		}
		if m.DefaultMaxTokens <= 0 {
			m.DefaultMaxTokens = 8192
		}
		return m
	}
	return types.Model{
		ID:               id,
		Name:             string(id),
		Provider:         providerName,
		APIModel:         string(id),
		ContextWindow:    131072,
		DefaultMaxTokens: 8192,
	}
}

func validateWebModelSettingsBaseURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid base_url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("base_url must use http or https")
	}
	if parsed.Host == "" {
		return fmt.Errorf("base_url host required")
	}
	if parsed.User != nil {
		return fmt.Errorf("base_url must not contain embedded credentials")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("base_url must not contain query or fragment")
	}
	return nil
}

func webModelSettingsResponseText(resp *types.ProviderResponse) string {
	if resp == nil {
		return ""
	}
	var b strings.Builder
	for _, part := range resp.Content {
		switch p := part.(type) {
		case types.TextContent:
			b.WriteString(p.Text)
		case types.ReasoningContent:
			b.WriteString(p.Content)
		}
	}
	return b.String()
}

func webModelSettingsReasonForError(err error, status int) string {
	if err == nil {
		return "ok"
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return "auth_failed"
	}
	if status == http.StatusNotFound {
		return "endpoint_or_model_not_found"
	}
	if status == http.StatusTooManyRequests || status >= 500 {
		return "provider_unavailable"
	}
	if errorsIsContextDeadline(err) {
		return "timeout"
	}
	return "provider_error"
}

func errorsIsContextDeadline(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), context.DeadlineExceeded.Error())
}

func webModelSettingsStatusForReason(reason string) string {
	switch reason {
	case "auth_failed", "invalid_request":
		return "block"
	case "provider_error":
		return "block"
	default:
		return "review"
	}
}

func webModelSettingsMessageForReason(reason string) string {
	switch reason {
	case "auth_failed":
		return "Provider 拒绝了当前 API Key。"
	case "endpoint_or_model_not_found":
		return "Provider 地址或模型名不可用。"
	case "provider_unavailable":
		return "Provider 当前限流或不可用。"
	case "timeout":
		return "Provider 请求超时。"
	default:
		return "模型连接测试失败。"
	}
}

func webModelSettingsParseModels(body []byte) ([]string, error) {
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []string `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	out := make([]string, 0, len(payload.Data)+len(payload.Models))
	for _, item := range payload.Data {
		modelID := webModelSettingsSafePreview(item.ID)
		if modelID == "" {
			continue
		}
		if _, ok := seen[modelID]; ok {
			continue
		}
		seen[modelID] = struct{}{}
		out = append(out, modelID)
	}
	for _, item := range payload.Models {
		modelID := webModelSettingsSafePreview(item)
		if modelID == "" {
			continue
		}
		if _, ok := seen[modelID]; ok {
			continue
		}
		seen[modelID] = struct{}{}
		out = append(out, modelID)
	}
	sort.Strings(out)
	if len(out) > webModelSettingsMaxModelsReturned {
		out = out[:webModelSettingsMaxModelsReturned]
	}
	return out, nil
}

func webModelSettingsErrorMessageFromBody(body []byte) string {
	var payload struct {
		Error any `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && payload.Error != nil {
		switch v := payload.Error.(type) {
		case string:
			return v
		case map[string]any:
			if message, ok := v["message"].(string); ok {
				return message
			}
		}
	}
	return string(body)
}

func webModelSettingsHTTPStatus(text string) int {
	matches := webModelSettingsAPIStatusRE.FindStringSubmatch(text)
	if len(matches) != 2 {
		return 0
	}
	status, _ := strconv.Atoi(matches[1])
	return status
}

func webModelSettingsSafeURL(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return webModelSettingsSafePreview(raw)
	}
	parsed.User = nil
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/")
}

func webModelSettingsSafePreview(text string) string {
	text = vault.ScrubSecrets(text)
	text = webModelSettingsMaskedKeyRE.ReplaceAllString(text, "${1}[redacted]")
	text = webModelSettingsBearerTailRE.ReplaceAllString(text, "${1}[redacted]")
	text = strings.TrimSpace(text)
	if len([]rune(text)) <= webModelSettingsMaxPreviewChars {
		return text
	}
	runes := []rune(text)
	return string(runes[:webModelSettingsMaxPreviewChars]) + "..."
}

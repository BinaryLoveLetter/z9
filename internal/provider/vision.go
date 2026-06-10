package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
	"google.golang.org/genai"
)

type OpenAIVisionConfig struct {
	APIKey        string
	BaseURL       string
	Model         string
	Provider      types.ModelProvider
	Detail        string
	MaxImageBytes int
	HTTPClient    *http.Client
}

type openAIVisionService struct {
	cfg OpenAIVisionConfig
}

type GeminiVisionConfig struct {
	APIKey        string
	BaseURL       string
	Model         string
	Provider      types.ModelProvider
	MaxImageBytes int
	HTTPClient    *http.Client
}

type AnthropicVisionConfig struct {
	APIKey        string
	BaseURL       string
	Model         string
	Provider      types.ModelProvider
	MaxImageBytes int
	HTTPClient    *http.Client
}

type geminiVisionService struct {
	cfg    GeminiVisionConfig
	client *genai.Client
}

type anthropicVisionService struct {
	cfg AnthropicVisionConfig
}

func NewOpenAIVisionService(cfg OpenAIVisionConfig) types.VisionService {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		cfg.BaseURL = openAIDefaultBaseURL
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = "gpt-4o-mini"
	}
	if strings.TrimSpace(cfg.Detail) == "" {
		cfg.Detail = "auto"
	}
	if cfg.Provider == "" {
		cfg.Provider = types.ProviderOpenAI
	}
	if cfg.MaxImageBytes <= 0 {
		cfg.MaxImageBytes = 4 * 1024 * 1024
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = http.DefaultClient
	}
	return &openAIVisionService{cfg: cfg}
}

func NewGeminiVisionService(ctx context.Context, cfg GeminiVisionConfig) (types.VisionService, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = "gemini-2.5-flash"
	}
	if cfg.Provider == "" {
		cfg.Provider = types.ProviderGemini
	}
	if cfg.MaxImageBytes <= 0 {
		cfg.MaxImageBytes = 4 * 1024 * 1024
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return &geminiVisionService{cfg: cfg}, nil
	}
	clientCfg := &genai.ClientConfig{
		APIKey:     cfg.APIKey,
		HTTPClient: cfg.HTTPClient,
	}
	if strings.TrimSpace(cfg.BaseURL) != "" {
		clientCfg.HTTPOptions = genai.HTTPOptions{BaseURL: cfg.BaseURL}
	}
	client, err := genai.NewClient(ctx, clientCfg)
	if err != nil {
		return nil, err
	}
	return &geminiVisionService{cfg: cfg, client: client}, nil
}

func NewAnthropicVisionService(cfg AnthropicVisionConfig) types.VisionService {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		cfg.BaseURL = anthropicDefaultBaseURL
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = "claude-sonnet-4-20250514"
	}
	if cfg.Provider == "" {
		cfg.Provider = types.ProviderAnthropic
	}
	if cfg.MaxImageBytes <= 0 {
		cfg.MaxImageBytes = 4 * 1024 * 1024
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = http.DefaultClient
	}
	return &anthropicVisionService{cfg: cfg}
}

func (s *openAIVisionService) Capabilities() types.VisionCapabilities {
	enabled := strings.TrimSpace(s.cfg.APIKey) != ""
	status := "configured"
	if !enabled {
		status = "missing API key"
	}
	return types.VisionCapabilities{
		Enabled:        enabled,
		Mode:           "adapter",
		Provider:       string(s.cfg.Provider),
		Model:          s.cfg.Model,
		NativeVision:   false,
		AdapterVision:  enabled,
		LocalFallback:  false,
		SupportsImages: true,
		Status:         status,
	}
}

func (s *openAIVisionService) Analyze(ctx context.Context, image types.ImageArtifact, prompt string, opts types.VisionOptions) (types.VisionObservation, error) {
	if strings.TrimSpace(s.cfg.APIKey) == "" {
		return types.VisionObservation{}, fmt.Errorf("vision API key not configured")
	}
	dataURL := strings.TrimSpace(image.DataURL)
	if dataURL == "" {
		return types.VisionObservation{}, fmt.Errorf("image data_url required")
	}
	if s.cfg.MaxImageBytes > 0 && len(dataURL) > s.cfg.MaxImageBytes*2 {
		return types.VisionObservation{}, fmt.Errorf("image data_url exceeds configured limit")
	}
	detail := strings.TrimSpace(opts.Detail)
	if detail == "" {
		detail = s.cfg.Detail
	}
	if detail == "" {
		detail = "auto"
	}
	if strings.TrimSpace(prompt) == "" {
		prompt = "Analyze this screenshot. Return concise UI observations, visible text, layout issues, risk flags, and suggested actions."
	}

	body := map[string]any{
		"model": s.cfg.Model,
		"input": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "input_text", "text": prompt},
				{"type": "input_image", "image_url": dataURL, "detail": detail},
			},
		}},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return types.VisionObservation{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.cfg.BaseURL, "/")+"/responses", bytes.NewReader(raw))
	if err != nil {
		return types.VisionObservation{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)

	resp, err := s.cfg.HTTPClient.Do(req)
	if err != nil {
		return types.VisionObservation{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return types.VisionObservation{}, fmt.Errorf("vision API read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return types.VisionObservation{}, fmt.Errorf("vision API error (%d): %s", resp.StatusCode, truncateVisionError(respBody))
	}
	text := extractOpenAIResponseText(respBody)
	if strings.TrimSpace(text) == "" {
		text = string(respBody)
	}
	return types.VisionObservation{
		Mode:       "adapter",
		Summary:    strings.TrimSpace(text),
		Confidence: "model",
	}, nil
}

func (s *geminiVisionService) Capabilities() types.VisionCapabilities {
	enabled := strings.TrimSpace(s.cfg.APIKey) != ""
	status := "configured"
	if !enabled {
		status = "missing API key"
	}
	return types.VisionCapabilities{
		Enabled:        enabled,
		Mode:           "adapter",
		Provider:       string(s.cfg.Provider),
		Model:          s.cfg.Model,
		NativeVision:   false,
		AdapterVision:  enabled,
		LocalFallback:  false,
		SupportsImages: true,
		Status:         status,
	}
}

func (s *geminiVisionService) Analyze(ctx context.Context, image types.ImageArtifact, prompt string, opts types.VisionOptions) (types.VisionObservation, error) {
	if strings.TrimSpace(s.cfg.APIKey) == "" {
		return types.VisionObservation{}, fmt.Errorf("vision API key not configured")
	}
	if s.client == nil {
		return types.VisionObservation{}, fmt.Errorf("vision client not initialized")
	}
	data, mimeType, err := decodeVisionDataURL(image.DataURL)
	if err != nil {
		return types.VisionObservation{}, err
	}
	if s.cfg.MaxImageBytes > 0 && len(data) > s.cfg.MaxImageBytes {
		return types.VisionObservation{}, fmt.Errorf("image data exceeds configured limit")
	}
	if strings.TrimSpace(prompt) == "" {
		prompt = "Analyze this screenshot. Return concise UI observations, visible text, layout issues, risk flags, and suggested actions."
	}
	contents := []*genai.Content{{
		Role: "user",
		Parts: []*genai.Part{
			genai.NewPartFromText(prompt),
			genai.NewPartFromBytes(data, mimeType),
		},
	}}
	resp, err := s.client.Models.GenerateContent(ctx, s.cfg.Model, contents, &genai.GenerateContentConfig{})
	if err != nil {
		return types.VisionObservation{}, err
	}
	text := strings.TrimSpace(resp.Text())
	if text == "" {
		raw, _ := json.Marshal(resp)
		text = string(raw)
	}
	return types.VisionObservation{
		Mode:       "adapter",
		Summary:    strings.TrimSpace(text),
		Confidence: "model",
	}, nil
}

func (s *anthropicVisionService) Capabilities() types.VisionCapabilities {
	enabled := strings.TrimSpace(s.cfg.APIKey) != ""
	status := "configured"
	if !enabled {
		status = "missing API key"
	}
	return types.VisionCapabilities{
		Enabled:        enabled,
		Mode:           "adapter",
		Provider:       string(s.cfg.Provider),
		Model:          s.cfg.Model,
		NativeVision:   false,
		AdapterVision:  enabled,
		LocalFallback:  false,
		SupportsImages: true,
		Status:         status,
	}
}

func (s *anthropicVisionService) Analyze(ctx context.Context, image types.ImageArtifact, prompt string, opts types.VisionOptions) (types.VisionObservation, error) {
	if strings.TrimSpace(s.cfg.APIKey) == "" {
		return types.VisionObservation{}, fmt.Errorf("vision API key not configured")
	}
	data, mimeType, err := decodeVisionDataURL(image.DataURL)
	if err != nil {
		return types.VisionObservation{}, err
	}
	if s.cfg.MaxImageBytes > 0 && len(data) > s.cfg.MaxImageBytes {
		return types.VisionObservation{}, fmt.Errorf("image data exceeds configured limit")
	}
	if strings.TrimSpace(prompt) == "" {
		prompt = "Analyze this screenshot. Return concise UI observations, visible text, layout issues, risk flags, and suggested actions."
	}
	body := map[string]any{
		"model":      s.cfg.Model,
		"max_tokens": 1024,
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "text", "text": prompt},
				{"type": "image", "source": map[string]any{
					"type":       "base64",
					"media_type": mimeType,
					"data":       base64.StdEncoding.EncodeToString(data),
				}},
			},
		}},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return types.VisionObservation{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.cfg.BaseURL, "/")+"/messages", bytes.NewReader(raw))
	if err != nil {
		return types.VisionObservation{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.cfg.APIKey)
	req.Header.Set("anthropic-version", anthropicVersion)

	resp, err := s.cfg.HTTPClient.Do(req)
	if err != nil {
		return types.VisionObservation{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return types.VisionObservation{}, fmt.Errorf("vision API read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return types.VisionObservation{}, fmt.Errorf("vision API error (%d): %s", resp.StatusCode, truncateVisionError(respBody))
	}
	text := extractAnthropicResponseText(respBody)
	if strings.TrimSpace(text) == "" {
		text = string(respBody)
	}
	return types.VisionObservation{
		Mode:       "adapter",
		Summary:    strings.TrimSpace(text),
		Confidence: "model",
	}, nil
}

func decodeVisionDataURL(dataURL string) ([]byte, string, error) {
	dataURL = strings.TrimSpace(dataURL)
	if dataURL == "" {
		return nil, "", fmt.Errorf("image data_url required")
	}
	const marker = ";base64,"
	idx := strings.Index(dataURL, marker)
	if !strings.HasPrefix(dataURL, "data:") || idx < 0 {
		return nil, "", fmt.Errorf("image data_url must be base64 data URL")
	}
	mimeType := strings.TrimPrefix(dataURL[:idx], "data:")
	if strings.TrimSpace(mimeType) == "" {
		mimeType = "image/png"
	}
	data, err := base64.StdEncoding.DecodeString(dataURL[idx+len(marker):])
	if err != nil {
		return nil, "", fmt.Errorf("decode image data_url: %w", err)
	}
	return data, mimeType, nil
}

func normalizeVisionDetail(detail string) string {
	switch strings.TrimSpace(detail) {
	case "low", "high":
		return strings.TrimSpace(detail)
	default:
		return "auto"
	}
}

func truncateVisionError(body []byte) string {
	text := strings.TrimSpace(string(body))
	if len(text) > 300 {
		return text[:300] + "..."
	}
	return text
}

func extractOpenAIResponseText(body []byte) string {
	var resp struct {
		OutputText string `json:"output_text"`
		Output     []struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return ""
	}
	if strings.TrimSpace(resp.OutputText) != "" {
		return resp.OutputText
	}
	var parts []string
	for _, item := range resp.Output {
		for _, content := range item.Content {
			if strings.TrimSpace(content.Text) != "" {
				parts = append(parts, content.Text)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func extractAnthropicResponseText(body []byte) string {
	var resp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return ""
	}
	var parts []string
	for _, content := range resp.Content {
		if strings.TrimSpace(content.Text) != "" {
			parts = append(parts, content.Text)
		}
	}
	return strings.Join(parts, "\n")
}

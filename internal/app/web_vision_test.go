package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleVisionAnalyzeRequiresURL(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodPost, "/api/vision/analyze", strings.NewReader(`{"prompt":"check"}`))
	rr := httptest.NewRecorder()

	srv.handleVisionAnalyze(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "url required") {
		t.Fatalf("unexpected response: %s", rr.Body.String())
	}
}

func TestHandleVisionAnalyzeUsesFallbackVision(t *testing.T) {
	srv := &webServer{
		app: &App{Config: &config.Config{WorkingDir: t.TempDir()}},
		newBrowser: func() webVisionBrowser {
			return &fakeVisionBrowser{}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/vision/analyze", strings.NewReader(`{"url":"http://127.0.0.1/","prompt":"check layout","detail":"high"}`))
	rr := httptest.NewRecorder()

	srv.handleVisionAnalyze(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK           bool                     `json:"ok"`
		Content      string                   `json:"content"`
		Vision       types.VisionObservation  `json:"vision"`
		Capabilities types.VisionCapabilities `json:"capabilities"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Vision.Mode != "local_fallback" {
		t.Fatalf("unexpected vision payload: %#v", got)
	}
	if !got.Capabilities.LocalFallback {
		t.Fatalf("expected fallback capabilities, got %#v", got.Capabilities)
	}
	if !strings.Contains(got.Content, "Vision Observation") {
		t.Fatalf("unexpected content: %q", got.Content)
	}
}

func TestHandleVisionAnalyzeUsesEffectiveConfigForCapabilities(t *testing.T) {
	srv := &webServer{
		app: &App{Config: &config.Config{
			DefaultModel:    types.ModelID("gpt-4.1"),
			DefaultProvider: types.ProviderOpenAI,
			WorkingDir:      t.TempDir(),
		}},
		newBrowser: func() webVisionBrowser {
			return &fakeVisionBrowser{}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/vision/analyze", strings.NewReader(`{"url":"http://127.0.0.1/","prompt":"check layout"}`))
	rr := httptest.NewRecorder()

	srv.handleVisionAnalyze(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Capabilities types.VisionCapabilities `json:"capabilities"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.Capabilities.NativeVision || got.Capabilities.Provider != string(types.ProviderOpenAI) || got.Capabilities.Model != "gpt-4.1" {
		t.Fatalf("vision analyze capabilities should use app config when server config is nil: %#v", got.Capabilities)
	}
}

type fakeVisionBrowser struct{}

func (fakeVisionBrowser) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	switch input["action"] {
	case "navigate":
		return types.ToolResult{Content: "navigated"}, nil
	case "screenshot_analyze":
		obs := types.VisionObservation{
			Mode:       "local_fallback",
			Summary:    "semantic visual understanding not available",
			Confidence: "low",
		}
		return types.ToolResult{
			Content: "Vision Observation\n- " + obs.Summary,
			Vision:  &obs,
		}, nil
	default:
		return types.ToolResult{IsError: true, Error: "unexpected action"}, nil
	}
}

func (fakeVisionBrowser) SetVisionService(types.VisionService) {}

func (fakeVisionBrowser) Close() {}

func TestPrepareWebStartImageRequestConvertsImageForTextOnlyModel(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{
		DefaultModel:    types.ModelID("minimax-m2.7"),
		DefaultProvider: types.ProviderMiniMax,
	}}}
	req := webStartRequest{
		Message: "看看这张图",
		Images:  []webStartImage{{URL: "data:image/png;base64,QUJD", Detail: "high"}},
	}

	got := srv.prepareWebStartImageRequest(context.Background(), req)

	if len(got.Images) != 0 {
		t.Fatalf("text-only model should receive textual observations instead of raw images: %#v", got.Images)
	}
	for _, want := range []string{
		"看看这张图",
		"The active chat model does not support native image input",
		"local_fallback",
		"semantic visual understanding not available",
	} {
		if !strings.Contains(got.Message, want) {
			t.Fatalf("converted message missing %q: %q", want, got.Message)
		}
	}
}

func TestPrepareWebStartImageRequestKeepsImageForNativeModel(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{
		DefaultModel:    types.ModelID("gpt-4.1"),
		DefaultProvider: types.ProviderOpenAI,
	}}}
	req := webStartRequest{
		Message: "inspect this",
		Images:  []webStartImage{{URL: "data:image/png;base64,QUJD", Detail: "high"}},
	}

	got := srv.prepareWebStartImageRequest(context.Background(), req)

	if len(got.Images) != 1 || got.Images[0].URL != req.Images[0].URL {
		t.Fatalf("native image model should keep raw image attachments: %#v", got.Images)
	}
	if got.Message != req.Message {
		t.Fatalf("native image request message changed: %q", got.Message)
	}
}

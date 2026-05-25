package app

import (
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
	srv := &webServer{app: &App{Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodPost, "/api/vision/analyze", strings.NewReader(`{"url":"https://example.com","prompt":"check layout","detail":"high"}`))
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

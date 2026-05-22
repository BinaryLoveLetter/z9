package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

type fallbackVisionService struct{}

func NewFallbackVisionService() types.VisionService {
	return fallbackVisionService{}
}

func (fallbackVisionService) Capabilities() types.VisionCapabilities {
	return types.VisionCapabilities{
		Enabled:        true,
		Mode:           "local_fallback",
		Provider:       "local",
		NativeVision:   false,
		AdapterVision:  false,
		LocalFallback:  true,
		SupportsImages: true,
		Status:         "fallback: screenshot metadata and DOM/text summary only",
	}
}

func (fallbackVisionService) Analyze(ctx context.Context, image types.ImageArtifact, prompt string, opts types.VisionOptions) (types.VisionObservation, error) {
	if err := ctx.Err(); err != nil {
		return types.VisionObservation{}, err
	}
	summary := "Screenshot captured. Native vision provider is not configured, so this fallback cannot semantically inspect pixels."
	if strings.TrimSpace(prompt) != "" {
		summary += " Requested focus: " + strings.TrimSpace(prompt)
	}
	if image.Width > 0 && image.Height > 0 {
		summary += fmt.Sprintf(" Image size: %dx%d.", image.Width, image.Height)
	}
	return types.VisionObservation{
		Mode:      "local_fallback",
		Summary:   summary,
		RiskFlags: []string{"native vision unavailable", "semantic visual understanding not available"},
		SuggestedActions: []string{
			"use browser read_page or find for DOM/text evidence",
			"configure a vision provider for Codex-like screenshot understanding",
		},
		Confidence: "low",
	}, nil
}

func FormatVisionObservation(obs types.VisionObservation) string {
	var b strings.Builder
	b.WriteString("[Vision Observation]\n")
	if obs.Mode != "" {
		b.WriteString("mode: " + obs.Mode + "\n")
	}
	if obs.Confidence != "" {
		b.WriteString("confidence: " + obs.Confidence + "\n")
	}
	if strings.TrimSpace(obs.Summary) != "" {
		b.WriteString("summary: " + strings.TrimSpace(obs.Summary) + "\n")
	}
	writeList := func(title string, values []string) {
		if len(values) == 0 {
			return
		}
		b.WriteString(title + ":\n")
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value != "" {
				b.WriteString("- " + value + "\n")
			}
		}
	}
	writeList("text_seen", obs.TextSeen)
	writeList("ui_elements", obs.UIElements)
	writeList("layout_issues", obs.LayoutIssues)
	writeList("risk_flags", obs.RiskFlags)
	writeList("suggested_actions", obs.SuggestedActions)
	return strings.TrimSpace(b.String())
}

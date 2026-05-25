package config

import (
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestResolveModelRouteDisabledUsesDefault(t *testing.T) {
	decision, ok := ResolveModelRoute(ModelRouting{
		Enabled:  false,
		Planner:  "claude-opus-4-20250514",
		Executor: "gpt-4.1-mini",
		Fallback: "gpt-4.1",
	}, ModelRouteRequest{
		Route:        ModelRoutePlanner,
		DefaultModel: "claude-sonnet-4-20250514",
	})
	if !ok {
		t.Fatal("ResolveModelRoute returned !ok")
	}
	if decision.ModelID != "claude-sonnet-4-20250514" {
		t.Fatalf("ModelID = %q, want default model", decision.ModelID)
	}
	if decision.Source != "default" || decision.RoutingEnabled {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestResolveModelRouteManualWins(t *testing.T) {
	decision, ok := ResolveModelRoute(ModelRouting{
		Enabled:  true,
		Planner:  "claude-opus-4-20250514",
		Executor: "gpt-4.1-mini",
		Fallback: "gpt-4.1",
	}, ModelRouteRequest{
		Route:        ModelRoutePlanner,
		DefaultModel: "claude-sonnet-4-20250514",
		ManualModel:  "gemini-2.5-flash",
	})
	if !ok {
		t.Fatal("ResolveModelRoute returned !ok")
	}
	if decision.ModelID != "gemini-2.5-flash" || decision.Source != "manual" {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestResolveModelRouteEnabledRoutesPlannerAndExecutor(t *testing.T) {
	routing := ModelRouting{
		Enabled:  true,
		Planner:  "claude-opus-4-20250514",
		Executor: "gpt-4.1-mini",
		Fallback: "gpt-4.1",
	}

	tests := []struct {
		name  string
		route ModelRoute
		want  types.ModelID
	}{
		{name: "planner", route: ModelRoutePlanner, want: "claude-opus-4-20250514"},
		{name: "executor", route: ModelRouteExecutor, want: "gpt-4.1-mini"},
		{name: "fallback", route: ModelRouteFallback, want: "gpt-4.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision, ok := ResolveModelRoute(routing, ModelRouteRequest{
				Route:        tt.route,
				DefaultModel: "claude-sonnet-4-20250514",
			})
			if !ok {
				t.Fatal("ResolveModelRoute returned !ok")
			}
			if decision.ModelID != tt.want {
				t.Fatalf("ModelID = %q, want %q", decision.ModelID, tt.want)
			}
			if decision.Source != string(tt.route) {
				t.Fatalf("Source = %q, want %q", decision.Source, tt.route)
			}
		})
	}
}

func TestResolveModelRouteUnknownConfiguredModelFallsBackSafely(t *testing.T) {
	decision, ok := ResolveModelRoute(ModelRouting{
		Enabled:  true,
		Planner:  "missing-model",
		Executor: "gpt-4.1-mini",
		Fallback: "gpt-4.1",
	}, ModelRouteRequest{
		Route:        ModelRoutePlanner,
		DefaultModel: "claude-sonnet-4-20250514",
	})
	if !ok {
		t.Fatal("ResolveModelRoute returned !ok")
	}
	if decision.ModelID != "gpt-4.1" || decision.Source != "fallback" {
		t.Fatalf("decision = %#v", decision)
	}
	if decision.FallbackReason == "" {
		t.Fatalf("FallbackReason is empty: %#v", decision)
	}
}

func TestResolveModelRouteUnknownConfiguredAndFallbackModelsUseDefault(t *testing.T) {
	decision, ok := ResolveModelRoute(ModelRouting{
		Enabled:  true,
		Planner:  "missing-model",
		Fallback: "also-missing",
	}, ModelRouteRequest{
		Route:        ModelRoutePlanner,
		DefaultModel: "claude-sonnet-4-20250514",
	})
	if !ok {
		t.Fatal("ResolveModelRoute returned !ok")
	}
	if decision.ModelID != "claude-sonnet-4-20250514" || decision.Source != "default" {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestResolveModelRouteMissingDefaultReturnsNotOK(t *testing.T) {
	_, ok := ResolveModelRoute(ModelRouting{}, ModelRouteRequest{
		Route:        ModelRoutePlanner,
		DefaultModel: "missing-model",
	})
	if ok {
		t.Fatal("ResolveModelRoute returned ok for missing default")
	}
}

func TestModelEffortForRouteUsesTaskSpecificFallback(t *testing.T) {
	effort := ModelEffort{
		Default: "LOW",
		Review:  " high ",
		Edit:    "",
		Summary: "medium",
	}

	if got := ModelEffortForRoute(effort, ModelRoutePlanner); got != "high" {
		t.Fatalf("planner effort = %q, want high", got)
	}
	if got := ModelEffortForRoute(effort, ModelRouteExecutor); got != "low" {
		t.Fatalf("executor effort should fall back to default, got %q", got)
	}
	if got := ModelEffortForRoute(effort, ModelRouteDefault); got != "low" {
		t.Fatalf("default effort = %q, want low", got)
	}
	if got := ModelEffortForSummary(effort); got != "medium" {
		t.Fatalf("summary effort = %q, want medium", got)
	}
}

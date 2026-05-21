package config

import (
	"strings"

	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/types"
)

// ModelRoute identifies a model-routing lane.
type ModelRoute string

const (
	ModelRouteDefault  ModelRoute = "default"
	ModelRoutePlanner  ModelRoute = "planner"
	ModelRouteExecutor ModelRoute = "executor"
	ModelRouteFallback ModelRoute = "fallback"
)

// ModelRouteRequest describes the inputs for pure model routing.
type ModelRouteRequest struct {
	Route        ModelRoute
	DefaultModel types.ModelID
	ManualModel  types.ModelID
}

// ModelRouteDecision is the resolved model and why it was selected.
type ModelRouteDecision struct {
	Route          ModelRoute    `json:"route"`
	Model          types.Model   `json:"model"`
	ModelID        types.ModelID `json:"model_id"`
	Source         string        `json:"source"`
	RoutingEnabled bool          `json:"routing_enabled"`
	FallbackReason string        `json:"fallback_reason,omitempty"`
}

// ResolveModelRoute resolves a task route without mutating runtime provider state.
func ResolveModelRoute(routing ModelRouting, req ModelRouteRequest) (ModelRouteDecision, bool) {
	route := normalizeModelRoute(req.Route)
	if req.ManualModel != "" {
		if model, ok := models.GetModel(req.ManualModel); ok {
			return modelRouteDecision(route, model, "manual", routing.Enabled, ""), true
		}
	}

	if !routing.Enabled {
		return resolveDefaultRoute(route, req.DefaultModel, routing.Enabled, "")
	}

	target := modelIDForRoute(routing, route)
	if target != "" {
		if model, ok := models.GetModel(target); ok {
			return modelRouteDecision(route, model, string(route), true, ""), true
		}
	}

	if route != ModelRouteFallback && routing.Fallback != "" {
		if model, ok := models.GetModel(routing.Fallback); ok {
			reason := "configured " + string(route) + " model is unavailable"
			if target == "" {
				reason = "configured " + string(route) + " model is empty"
			}
			return modelRouteDecision(route, model, "fallback", true, reason), true
		}
	}

	reason := ""
	if target != "" {
		reason = "configured " + string(route) + " model is unavailable"
	}
	return resolveDefaultRoute(route, req.DefaultModel, true, reason)
}

func normalizeModelRoute(route ModelRoute) ModelRoute {
	switch ModelRoute(strings.ToLower(strings.TrimSpace(string(route)))) {
	case ModelRoutePlanner:
		return ModelRoutePlanner
	case ModelRouteExecutor:
		return ModelRouteExecutor
	case ModelRouteFallback:
		return ModelRouteFallback
	default:
		return ModelRouteDefault
	}
}

func modelIDForRoute(routing ModelRouting, route ModelRoute) types.ModelID {
	switch route {
	case ModelRoutePlanner:
		return routing.Planner
	case ModelRouteExecutor:
		return routing.Executor
	case ModelRouteFallback:
		return routing.Fallback
	default:
		return ""
	}
}

func resolveDefaultRoute(route ModelRoute, defaultModel types.ModelID, enabled bool, reason string) (ModelRouteDecision, bool) {
	if defaultModel == "" {
		return ModelRouteDecision{}, false
	}
	model, ok := models.GetModel(defaultModel)
	if !ok {
		return ModelRouteDecision{}, false
	}
	return modelRouteDecision(route, model, "default", enabled, reason), true
}

func modelRouteDecision(route ModelRoute, model types.Model, source string, enabled bool, reason string) ModelRouteDecision {
	return ModelRouteDecision{
		Route:          route,
		Model:          model,
		ModelID:        model.ID,
		Source:         source,
		RoutingEnabled: enabled,
		FallbackReason: reason,
	}
}

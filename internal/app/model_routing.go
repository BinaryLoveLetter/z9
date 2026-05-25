package app

import (
	"fmt"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

func (a *App) providerForModelRoute(route config.ModelRoute) (provider.Provider, config.ModelRouteDecision, bool) {
	var decision config.ModelRouteDecision
	if a == nil || a.Config == nil {
		return nil, decision, false
	}
	decision, ok := config.ResolveModelRoute(a.Config.ModelRouting, config.ModelRouteRequest{
		Route:        route,
		DefaultModel: a.Config.DefaultModel,
	})
	if !ok {
		return nil, decision, false
	}
	effort := provider.ReasoningEffort(config.ModelEffortForRoute(a.Config.ModelEffort, route))
	if p, ok := a.newProviderForModel(decision.Model, effort); ok {
		return p, decision, true
	}
	return nil, decision, false
}

func (a *App) newProviderForModel(model types.Model, effort provider.ReasoningEffort) (provider.Provider, bool) {
	if model.ID == "" {
		return nil, false
	}
	if a == nil {
		return nil, false
	}
	if a.Config != nil {
		if cfg, ok := a.Config.Providers[model.Provider]; ok {
			cfg.Provider = model.Provider
			cfg.Model = model
			cfg.ReasoningEffort = effort
			p, err := provider.NewProvider(model.Provider, cfg)
			return p, err == nil
		}
	}
	if a.MultiProvider != nil {
		if p, ok := a.MultiProvider.Get(model.Provider); ok {
			return p, true
		}
	}
	return nil, false
}

func (a *App) defaultHarnessProvider() (provider.Provider, error) {
	if a == nil || a.MultiProvider == nil {
		return nil, fmt.Errorf("provider registry unavailable")
	}
	if a.Config != nil && a.Config.DefaultModel != "" {
		if model, ok := models.GetModel(a.Config.DefaultModel); ok {
			effort := provider.ReasoningEffort(config.ModelEffortForRoute(a.Config.ModelEffort, config.ModelRouteDefault))
			if p, ok := a.newProviderForModel(model, effort); ok {
				return p, nil
			}
		}
	}
	if a.Config != nil && a.Config.DefaultProvider != "" {
		if p, ok := a.MultiProvider.Get(a.Config.DefaultProvider); ok {
			return p, nil
		}
	}
	return a.MultiProvider.Default()
}

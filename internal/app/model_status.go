package app

import (
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/models"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

func modelRuntimeSummaryForConfig(cfg *config.Config) commands.ModelRuntimeSummary {
	summary := commands.ModelRuntimeSummary{
		Route:  string(config.ModelRouteDefault),
		Source: "unknown",
	}
	if cfg == nil {
		return summary
	}

	summary.RoutingEnabled = cfg.ModelRouting.Enabled
	decision, ok := config.ResolveModelRoute(cfg.ModelRouting, config.ModelRouteRequest{
		Route:        config.ModelRouteDefault,
		DefaultModel: cfg.DefaultModel,
	})
	if ok {
		summary.Route = string(decision.Route)
		summary.ModelID = string(decision.ModelID)
		summary.Source = decision.Source
		summary.FallbackReason = decision.FallbackReason
		summary.Provider = string(decision.Model.Provider)
	} else {
		summary.ModelID = string(cfg.DefaultModel)
		summary.Source = "unresolved"
	}

	model := types.Model{}
	if summary.ModelID != "" {
		if resolved, found := models.GetModel(types.ModelID(summary.ModelID)); found {
			model = resolved
			if summary.Provider == "" {
				summary.Provider = string(resolved.Provider)
			}
		}
	}

	providerType := types.ModelProvider(summary.Provider)
	if cfg.DefaultProvider != "" {
		providerType = cfg.DefaultProvider
	}
	if providerCfg, ok := cfg.Providers[providerType]; ok {
		if providerCfg.Provider != "" {
			providerType = providerCfg.Provider
			summary.Provider = string(providerCfg.Provider)
		} else {
			summary.Provider = string(providerType)
		}
		if providerCfg.Model.ID != "" {
			model = providerCfg.Model
			if summary.ModelID == "" {
				summary.ModelID = string(providerCfg.Model.ID)
			}
		}
		summary.ReasoningEffortConfigured = string(providerCfg.ReasoningEffort)
	}
	if effort := config.ModelEffortForRoute(cfg.ModelEffort, config.ModelRouteDefault); effort != "" {
		summary.ReasoningEffortConfigured = effort
	}
	if summary.Provider == "" && providerType != "" {
		summary.Provider = string(providerType)
	}

	caps := provider.ModelCapabilities(providerType, model)
	summary.UsesMaxCompletionTokens = caps.UsesMaxCompletionTokens
	summary.SupportsReasoningEffort = caps.SupportsReasoningEffort
	summary.SupportsThinkingBudget = caps.SupportsThinkingBudget
	summary.SupportsAttachments = model.SupportsAttachments
	if caps.SupportsReasoningEffort {
		if effort, valid := provider.NormalizeReasoningEffort(summary.ReasoningEffortConfigured); valid {
			summary.ReasoningEffortEffective = string(effort)
		}
	}
	summary.Routes = modelRouteRuntimeSummaries(cfg)

	return summary
}

func modelRouteRuntimeSummaries(cfg *config.Config) []commands.ModelRouteRuntimeSummary {
	if cfg == nil {
		return nil
	}
	routes := []config.ModelRoute{
		config.ModelRouteDefault,
		config.ModelRoutePlanner,
		config.ModelRouteExecutor,
		config.ModelRouteFallback,
	}
	out := make([]commands.ModelRouteRuntimeSummary, 0, len(routes))
	for _, route := range routes {
		decision, ok := config.ResolveModelRoute(cfg.ModelRouting, config.ModelRouteRequest{
			Route:        route,
			DefaultModel: cfg.DefaultModel,
		})
		item := commands.ModelRouteRuntimeSummary{Route: string(route)}
		if ok {
			item.ModelID = string(decision.ModelID)
			item.Provider = string(decision.Model.Provider)
			item.Source = decision.Source
			item.FallbackReason = decision.FallbackReason
			caps := provider.ModelCapabilities(decision.Model.Provider, decision.Model)
			item.ReasoningEffortConfigured = config.ModelEffortForRoute(cfg.ModelEffort, route)
			if caps.SupportsReasoningEffort {
				if effort, valid := provider.NormalizeReasoningEffort(item.ReasoningEffortConfigured); valid {
					item.ReasoningEffortEffective = string(effort)
				}
			}
			item.UsesMaxCompletionTokens = caps.UsesMaxCompletionTokens
			item.SupportsReasoningEffort = caps.SupportsReasoningEffort
			item.SupportsThinkingBudget = caps.SupportsThinkingBudget
			item.SupportsAttachments = decision.Model.SupportsAttachments
		} else {
			item.Source = "unresolved"
		}
		out = append(out, item)
	}
	return out
}

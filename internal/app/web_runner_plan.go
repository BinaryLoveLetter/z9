package app

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/runner"
)

const (
	webRunnerPlanModeLegacyHarness = "legacy_harness"
	webRunnerPlanModeLocalRunner   = "local_runner"
	webRunnerPlanModeLocalCommand  = "local_command"
)

type webRunnerPlan struct {
	TargetKind                string `json:"target_kind"`
	ExecutionMode             string `json:"execution_mode"`
	EnvironmentPackageVersion int    `json:"environment_package_version,omitempty"`
	FallbackTo                string `json:"fallback_to,omitempty"`
	FallbackReason            string `json:"fallback_reason,omitempty"`
}

func webRunnerPlanForStart(env runner.Environment, runHarness bool, useLocalRunner bool) webRunnerPlan {
	plan := webRunnerPlan{
		TargetKind:                string(runner.KindLocal),
		EnvironmentPackageVersion: env.Package.Version,
	}
	if runHarness {
		if useLocalRunner {
			plan.ExecutionMode = webRunnerPlanModeLocalRunner
			return plan
		}
		plan.ExecutionMode = webRunnerPlanModeLegacyHarness
		plan.FallbackTo = "web_harness"
		plan.FallbackReason = "runner_execution_not_enabled"
		return plan
	}
	plan.ExecutionMode = webRunnerPlanModeLocalCommand
	plan.FallbackReason = "handled_by_local_slash_command"
	return plan
}

func webRunnerPlanFromAny(raw any) map[string]any {
	switch plan := raw.(type) {
	case webRunnerPlan:
		return webRunnerPlanMap(plan)
	case *webRunnerPlan:
		if plan == nil {
			return nil
		}
		return webRunnerPlanMap(*plan)
	case map[string]any:
		out := map[string]any{}
		for _, key := range []string{"target_kind", "execution_mode", "fallback_to", "fallback_reason"} {
			if value := strings.TrimSpace(fmt.Sprint(plan[key])); value != "" && value != "<nil>" {
				out[key] = truncateForWebEvent(webRuntimeLogMessage(value), 120)
			}
		}
		if version, ok := webFinalReportInt(plan["environment_package_version"]); ok && version > 0 {
			out["environment_package_version"] = version
		}
		return out
	default:
		return nil
	}
}

func webRunnerPlanMap(plan webRunnerPlan) map[string]any {
	out := map[string]any{}
	if value := strings.TrimSpace(plan.TargetKind); value != "" {
		out["target_kind"] = truncateForWebEvent(webRuntimeLogMessage(value), 80)
	}
	if value := strings.TrimSpace(plan.ExecutionMode); value != "" {
		out["execution_mode"] = truncateForWebEvent(webRuntimeLogMessage(value), 80)
	}
	if plan.EnvironmentPackageVersion > 0 {
		out["environment_package_version"] = plan.EnvironmentPackageVersion
	}
	if value := strings.TrimSpace(plan.FallbackTo); value != "" {
		out["fallback_to"] = truncateForWebEvent(webRuntimeLogMessage(value), 80)
	}
	if value := strings.TrimSpace(plan.FallbackReason); value != "" {
		out["fallback_reason"] = truncateForWebEvent(webRuntimeLogMessage(value), 120)
	}
	return out
}

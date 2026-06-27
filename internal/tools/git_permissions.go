package tools

import (
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

func checkGitSideEffectPermission(toolName, operation string, ctx types.ToolContext) types.PermissionDecision {
	operation = redactCommandOutput(strings.TrimSpace(operation))
	if operation == "" {
		operation = toolName
	}
	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check(toolName, operation, ctx)
	}
	if ctx.Permissions != nil {
		switch ctx.Permissions.Mode {
		case types.ModeBypass:
			return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode"}
		case types.ModeDontAsk:
			return types.PermissionDecision{Behavior: "deny", Reason: "git operation requires confirmation", Rule: gitPermissionRule(toolName, operation)}
		case types.ModePlan:
			return types.PermissionDecision{Behavior: "deny", Reason: "write operations not allowed in plan mode", Rule: gitPermissionRule(toolName, operation)}
		}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "git operation requires confirmation", Rule: gitPermissionRule(toolName, operation)}
}

func gitPermissionRule(toolName, operation string) string {
	if operation == "" || operation == toolName {
		return toolName
	}
	return toolName + ":" + operation
}

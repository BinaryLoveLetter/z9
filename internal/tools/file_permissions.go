package tools

import (
	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

func denySensitiveFileMutationTargets(paths ...string) (types.ToolResult, bool) {
	for _, path := range paths {
		if permission.IsSensitivePermissionPath(path) {
			return types.ToolResult{Error: "sensitive file path denied", IsError: true}, true
		}
	}
	return types.ToolResult{}, false
}

func checkFileMutationPermissions(toolName string, paths []string, ctx types.ToolContext) types.PermissionDecision {
	if len(paths) == 0 {
		paths = []string{""}
	}

	var ask *types.PermissionDecision
	for _, path := range paths {
		decision := checkOneFileMutationPermission(toolName, path, ctx)
		switch decision.Behavior {
		case "deny":
			return decision
		case "ask":
			if ask == nil {
				copy := decision
				ask = &copy
			}
		}
	}
	if ask != nil {
		return *ask
	}
	return types.PermissionDecision{Behavior: "allow", Reason: "all file mutation targets allowed"}
}

func checkOneFileMutationPermission(toolName, path string, ctx types.ToolContext) types.PermissionDecision {
	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check(toolName, path, ctx)
	}
	engine := permission.NewEngine(permissionMode(ctx))
	engine.AddRules(permission.DefaultDenyRules())
	return engine.Check(toolName, path, ctx)
}

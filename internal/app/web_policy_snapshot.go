package app

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/safety"
	"github.com/alaric-ai/alaric/internal/sandbox"
)

const (
	webPolicySnapshotVersion = 1
	webPolicyListLimit       = 12
)

type webPolicySnapshot struct {
	Version             int                        `json:"version"`
	PermissionMode      string                     `json:"permission_mode"`
	Sandbox             webPolicySandboxSnapshot   `json:"sandbox"`
	ExecutionPolicy     webPolicyExecutionSnapshot `json:"execution_policy"`
	SensitiveRules      webPolicySensitiveSnapshot `json:"sensitive_rules"`
	GeneratedAtRunStart bool                       `json:"generated_at_run_start"`
}

type webPolicySandboxSnapshot struct {
	Enabled          bool     `json:"enabled"`
	Level            string   `json:"level"`
	Driver           string   `json:"driver"`
	NetworkLevel     string   `json:"network_level,omitempty"`
	NetworkAllowed   bool     `json:"network_allowed"`
	ProtectSensitive bool     `json:"protect_sensitive"`
	AllowedCommands  []string `json:"allowed_commands,omitempty"`
	DeniedCommands   []string `json:"denied_commands,omitempty"`
	WritableRoots    []string `json:"writable_roots,omitempty"`
	DeniedPaths      []string `json:"denied_paths,omitempty"`
}

type webPolicyExecutionSnapshot struct {
	Allowed []string `json:"allowed,omitempty"`
	Ask     []string `json:"ask,omitempty"`
	Deny    []string `json:"deny,omitempty"`
}

type webPolicySensitiveSnapshot struct {
	DenyPaths       []string `json:"deny_paths,omitempty"`
	ContentPatterns []string `json:"content_patterns,omitempty"`
	SecretScanning  bool     `json:"secret_scanning"`
}

func (s *webServer) policySnapshotForRun() webPolicySnapshot {
	snapshot := webPolicySnapshot{
		Version:             webPolicySnapshotVersion,
		GeneratedAtRunStart: true,
	}
	if s != nil {
		if s.cfg != nil {
			snapshot.PermissionMode = string(s.cfg.PermissionMode)
		}
		if snapshot.PermissionMode == "" && s.app != nil && s.app.Config != nil {
			snapshot.PermissionMode = string(s.app.Config.PermissionMode)
		}
		if snapshot.PermissionMode == "" && s.app != nil && s.app.CommandServices != nil {
			snapshot.PermissionMode = string(s.app.CommandServices.PermissionMode)
		}
		if s.app != nil {
			snapshot.Sandbox = webPolicySandboxFor(s.app.SandboxManager)
			snapshot.ExecutionPolicy = webPolicyExecutionFor(s.app.ExecPolicy)
		}
	}
	if snapshot.PermissionMode == "" {
		snapshot.PermissionMode = "unknown"
	}
	snapshot.SensitiveRules = webPolicySensitiveRules()
	return snapshot
}

func webPolicySandboxFor(manager interface {
	Status() sandbox.Status
	Config() sandbox.Config
}) webPolicySandboxSnapshot {
	if manager == nil {
		return webPolicySandboxSnapshot{Enabled: false, Level: "none", Driver: "none"}
	}
	status := manager.Status()
	cfg := manager.Config()
	return webPolicySandboxSnapshot{
		Enabled:          status.Enabled,
		Level:            webAuditSafeString(status.Level, 40),
		Driver:           webAuditSafeString(status.Driver, 40),
		NetworkLevel:     webAuditSafeString(string(cfg.NetworkLevel), 40),
		NetworkAllowed:   cfg.NetworkAllowed,
		ProtectSensitive: cfg.ProtectSensitive,
		AllowedCommands:  webPolicyLimitStrings(cfg.AllowedCommands, webPolicyListLimit),
		DeniedCommands:   webPolicyLimitStrings(cfg.DeniedCommands, webPolicyListLimit),
		WritableRoots:    webPolicyLimitStrings(cfg.WritablePaths, webPolicyListLimit),
		DeniedPaths:      webPolicyLimitStrings(cfg.DeniedPaths, webPolicyListLimit),
	}
}

func webPolicyExecutionFor(policy interface {
	Rules() []safety.ExecRule
}) webPolicyExecutionSnapshot {
	if policy == nil {
		return webPolicyExecutionSnapshot{}
	}
	out := webPolicyExecutionSnapshot{}
	for _, rule := range policy.Rules() {
		item := strings.TrimSpace(rule.Pattern)
		if rule.ProgramName != "" {
			item = strings.TrimSpace(rule.ProgramName + " " + rule.Pattern)
		}
		item = webAuditSafeString(item, 120)
		if item == "" {
			continue
		}
		switch rule.Decision {
		case safety.Reject:
			out.Deny = append(out.Deny, item)
		case safety.AskUser:
			out.Ask = append(out.Ask, item)
		case safety.AutoApprove:
			out.Allowed = append(out.Allowed, item)
		}
	}
	out.Allowed = webPolicyLimitStrings(uniqueStrings(out.Allowed), webPolicyListLimit)
	out.Ask = webPolicyLimitStrings(uniqueStrings(out.Ask), webPolicyListLimit)
	out.Deny = webPolicyLimitStrings(uniqueStrings(out.Deny), webPolicyListLimit)
	return out
}

func webPolicySensitiveRules() webPolicySensitiveSnapshot {
	checker := safety.DefaultFileChecker()
	patterns := make([]string, 0, len(checker.SensitiveContentPatterns))
	for _, pattern := range checker.SensitiveContentPatterns {
		if pattern == nil {
			continue
		}
		patterns = append(patterns, webAuditSafeString(pattern.String(), 160))
	}
	return webPolicySensitiveSnapshot{
		DenyPaths:       webPolicyLimitStrings(checker.DenyPaths, webPolicyListLimit),
		ContentPatterns: webPolicyLimitStrings(patterns, webPolicyListLimit),
		SecretScanning:  true,
	}
}

func webPolicySnapshotFromAny(raw any) map[string]any {
	switch snap := raw.(type) {
	case webPolicySnapshot:
		return webPolicySnapshotToMap(snap)
	case map[string]any:
		return webAuditPolicySnapshot(snap)
	default:
		return nil
	}
}

func webPolicySnapshotToMap(snapshot webPolicySnapshot) map[string]any {
	out := map[string]any{
		"version":                snapshot.Version,
		"permission_mode":        webAuditSafeString(snapshot.PermissionMode, 80),
		"generated_at_run_start": snapshot.GeneratedAtRunStart,
	}
	if sandboxMap := webPolicySandboxToMap(snapshot.Sandbox); len(sandboxMap) > 0 {
		out["sandbox"] = sandboxMap
	}
	if execMap := webPolicyExecutionToMap(snapshot.ExecutionPolicy); len(execMap) > 0 {
		out["execution_policy"] = execMap
	}
	if sensitiveMap := webPolicySensitiveToMap(snapshot.SensitiveRules); len(sensitiveMap) > 0 {
		out["sensitive_rules"] = sensitiveMap
	}
	return out
}

func webPolicySandboxToMap(snapshot webPolicySandboxSnapshot) map[string]any {
	out := map[string]any{
		"enabled":           snapshot.Enabled,
		"level":             webAuditSafeString(snapshot.Level, 40),
		"driver":            webAuditSafeString(snapshot.Driver, 40),
		"network_allowed":   snapshot.NetworkAllowed,
		"protect_sensitive": snapshot.ProtectSensitive,
	}
	if snapshot.NetworkLevel != "" {
		out["network_level"] = webAuditSafeString(snapshot.NetworkLevel, 40)
	}
	copyStringList(out, "allowed_commands", snapshot.AllowedCommands)
	copyStringList(out, "denied_commands", snapshot.DeniedCommands)
	copyStringList(out, "writable_roots", snapshot.WritableRoots)
	copyStringList(out, "denied_paths", snapshot.DeniedPaths)
	return out
}

func webPolicyExecutionToMap(snapshot webPolicyExecutionSnapshot) map[string]any {
	out := map[string]any{}
	copyStringList(out, "allowed", snapshot.Allowed)
	copyStringList(out, "ask", snapshot.Ask)
	copyStringList(out, "deny", snapshot.Deny)
	return out
}

func webPolicySensitiveToMap(snapshot webPolicySensitiveSnapshot) map[string]any {
	out := map[string]any{
		"secret_scanning": snapshot.SecretScanning,
	}
	copyStringList(out, "deny_paths", snapshot.DenyPaths)
	copyStringList(out, "content_patterns", snapshot.ContentPatterns)
	return out
}

func webAuditPolicySnapshot(data map[string]any) map[string]any {
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	copyAuditInt(out, data, "version")
	copyAuditString(out, data, "permission_mode", 80)
	if generated, ok := data["generated_at_run_start"].(bool); ok {
		out["generated_at_run_start"] = generated
	}
	if sandboxMap := webAuditPolicySandbox(webAuditMap(data["sandbox"])); len(sandboxMap) > 0 {
		out["sandbox"] = sandboxMap
	}
	if execMap := webAuditPolicyExecution(webAuditMap(data["execution_policy"])); len(execMap) > 0 {
		out["execution_policy"] = execMap
	}
	if sensitiveMap := webAuditPolicySensitive(webAuditMap(data["sensitive_rules"])); len(sensitiveMap) > 0 {
		out["sensitive_rules"] = sensitiveMap
	}
	return out
}

func webAuditPolicySandbox(data map[string]any) map[string]any {
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	copyAuditBool(out, data, "enabled")
	copyAuditBool(out, data, "network_allowed")
	copyAuditBool(out, data, "protect_sensitive")
	copyAuditString(out, data, "level", 40)
	copyAuditString(out, data, "driver", 40)
	copyAuditString(out, data, "network_level", 40)
	for _, key := range []string{"allowed_commands", "denied_commands", "writable_roots", "denied_paths"} {
		if values := webAuditStringList(data[key], webPolicyListLimit, 160); len(values) > 0 {
			out[key] = values
		}
	}
	return out
}

func webAuditPolicyExecution(data map[string]any) map[string]any {
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"allowed", "ask", "deny"} {
		if values := webAuditStringList(data[key], webPolicyListLimit, 160); len(values) > 0 {
			out[key] = values
		}
	}
	return out
}

func webAuditPolicySensitive(data map[string]any) map[string]any {
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	copyAuditBool(out, data, "secret_scanning")
	for _, key := range []string{"deny_paths", "content_patterns"} {
		if values := webAuditStringList(data[key], webPolicyListLimit, 180); len(values) > 0 {
			out[key] = values
		}
	}
	return out
}

func copyStringList(out map[string]any, key string, values []string) {
	if out == nil {
		return
	}
	if values = webPolicyLimitStrings(values, webPolicyListLimit); len(values) > 0 {
		out[key] = values
	}
}

func copyAuditBool(out map[string]any, data map[string]any, key string) {
	if out == nil || data == nil {
		return
	}
	if value, ok := data[key].(bool); ok {
		out[key] = value
	}
}

func copyAuditInt(out map[string]any, data map[string]any, key string) {
	if out == nil || data == nil {
		return
	}
	switch value := data[key].(type) {
	case int:
		out[key] = value
	case int32:
		out[key] = int(value)
	case int64:
		out[key] = int(value)
	case float64:
		out[key] = int(value)
	}
}

func webPolicyLimitStrings(values []string, limit int) []string {
	if limit <= 0 {
		limit = webPolicyListLimit
	}
	clean := make([]string, 0, len(values))
	for _, value := range values {
		value = webAuditSafeString(value, 180)
		if value == "" {
			continue
		}
		clean = append(clean, value)
	}
	sort.Strings(clean)
	if len(clean) > limit {
		clean = clean[:limit]
	}
	return clean
}

func webPolicySnapshotSummary(snapshot map[string]any) string {
	if len(snapshot) == 0 {
		return ""
	}
	mode := strings.TrimSpace(fmt.Sprint(snapshot["permission_mode"]))
	sandboxMap := webAuditMap(snapshot["sandbox"])
	level := strings.TrimSpace(fmt.Sprint(sandboxMap["level"]))
	if mode == "" || mode == "<nil>" {
		mode = "unknown"
	}
	if level == "" || level == "<nil>" {
		level = "unknown"
	}
	return "policy mode " + mode + ", sandbox " + level
}

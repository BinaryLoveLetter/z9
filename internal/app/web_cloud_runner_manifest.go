package app

import (
	"io/fs"
	"net/url"
	"path/filepath"
	"strings"
)

const (
	webCloudRunnerManifestSchemaVersion  = 1
	webCloudRunnerAdapterContractVersion = 1
	webCloudRunnerRequestEnvelopeVersion = 1
	webCloudRunnerManifestFileLimit      = 80
	webCloudRunnerManifestFileListLimit  = 20
	webCloudRunnerManifestMaxFileBytes   = int64(2 * 1024 * 1024)
	webCloudRunnerManifestMaxTotalBytes  = int64(16 * 1024 * 1024)
)

type webCloudRunnerDryRunManifest struct {
	SchemaVersion      int                                 `json:"schema_version"`
	Mode               string                              `json:"mode"`
	RunnerKind         string                              `json:"runner_kind"`
	RemoteWrite        bool                                `json:"remote_write"`
	Workspace          webCloudRunnerManifestWorkspace     `json:"workspace"`
	AllowedFiles       []webCloudRunnerManifestAllowedFile `json:"allowed_files,omitempty"`
	DeniedFiles        []webCloudRunnerManifestDeniedFile  `json:"denied_files,omitempty"`
	ValidationCommands []webCloudRunnerManifestCommand     `json:"validation_commands,omitempty"`
	PolicySnapshot     map[string]any                      `json:"policy_snapshot,omitempty"`
	Limits             webCloudRunnerManifestLimits        `json:"limits"`
	Summary            webCloudRunnerManifestSummary       `json:"summary"`
}

type webCloudRunnerManifestWorkspace struct {
	WorkingDir string `json:"working_dir,omitempty"`
	Branch     string `json:"branch,omitempty"`
	DirtyFiles int    `json:"dirty_files"`
}

type webCloudRunnerManifestAllowedFile struct {
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	SizeBytes int64  `json:"size_bytes"`
	Reason    string `json:"reason"`
}

type webCloudRunnerManifestDeniedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type webCloudRunnerManifestCommand struct {
	Category string `json:"category,omitempty"`
	Label    string `json:"label,omitempty"`
	Command  string `json:"command"`
	Source   string `json:"source,omitempty"`
}

type webCloudRunnerManifestLimits struct {
	MaxFiles       int   `json:"max_files"`
	MaxListedFiles int   `json:"max_listed_files"`
	MaxFileBytes   int64 `json:"max_file_bytes"`
	MaxTotalBytes  int64 `json:"max_total_bytes"`
}

type webCloudRunnerManifestSummary struct {
	Status       string `json:"status"`
	AllowedFiles int    `json:"allowed_files"`
	DeniedFiles  int    `json:"denied_files"`
	TotalBytes   int64  `json:"total_bytes"`
	Truncated    bool   `json:"truncated"`
	NoUpload     bool   `json:"no_upload"`
	NextAction   string `json:"next_action"`
}

type webCloudRunnerReviewDecision struct {
	Status            string   `json:"status"`
	NoUploadConfirmed bool     `json:"no_upload_confirmed"`
	ManifestStatus    string   `json:"manifest_status,omitempty"`
	ReadinessGate     string   `json:"readiness_gate,omitempty"`
	Reasons           []string `json:"reasons,omitempty"`
	RequiredActions   []string `json:"required_actions,omitempty"`
	NextAction        string   `json:"next_action"`
}

type webCloudRunnerAdapterReadiness struct {
	Status           string   `json:"status"`
	ContractVersion  int      `json:"contract_version"`
	RequiredInputs   []string `json:"required_inputs,omitempty"`
	BlockedReasons   []string `json:"blocked_reasons,omitempty"`
	ApprovalRequired []string `json:"approval_required,omitempty"`
	NextAction       string   `json:"next_action"`
}

type webCloudRunnerApprovalPreview struct {
	Status         string                              `json:"status"`
	PreviewOnly    bool                                `json:"preview_only"`
	Items          []webCloudRunnerApprovalPreviewItem `json:"items,omitempty"`
	BlockedReasons []string                            `json:"blocked_reasons,omitempty"`
	NextAction     string                              `json:"next_action"`
}

type webCloudRunnerApprovalPreviewItem struct {
	ID         string `json:"id"`
	Required   bool   `json:"required"`
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
	Risk       string `json:"risk,omitempty"`
	NextAction string `json:"next_action,omitempty"`
}

type webCloudRunnerProviderRequestEnvelope struct {
	Version               int             `json:"version"`
	Status                string          `json:"status"`
	NoUpload              bool            `json:"no_upload"`
	RemoteWrite           bool            `json:"remote_write"`
	Provider              string          `json:"provider,omitempty"`
	EndpointHost          string          `json:"endpoint_host,omitempty"`
	WorkspaceTemplate     string          `json:"workspace_template,omitempty"`
	NetworkPolicy         string          `json:"network_policy,omitempty"`
	RequiredEnvPresent    map[string]bool `json:"required_env_present,omitempty"`
	ManifestStatus        string          `json:"manifest_status,omitempty"`
	HandshakeHealthStatus string          `json:"handshake_health_status,omitempty"`
	ApprovalPreviewStatus string          `json:"approval_preview_status,omitempty"`
	BlockedReasons        []string        `json:"blocked_reasons,omitempty"`
	NextAction            string          `json:"next_action"`
}

func webCloudRunnerDryRunManifestForContext(ctx webCapabilityPlanContext) *webCloudRunnerDryRunManifest {
	workingDir := strings.TrimSpace(ctx.workingDir)
	manifest := &webCloudRunnerDryRunManifest{
		SchemaVersion: webCloudRunnerManifestSchemaVersion,
		Mode:          "dry_run",
		RunnerKind:    "cloud",
		RemoteWrite:   false,
		Workspace: webCloudRunnerManifestWorkspace{
			WorkingDir: truncateForWebEvent(webRuntimeLogMessage(workingDir), 220),
			Branch:     truncateForWebEvent(webRuntimeLogMessage(ctx.gitSummary.Branch), 120),
			DirtyFiles: ctx.gitSummary.DirtyFiles,
		},
		Limits: webCloudRunnerManifestLimits{
			MaxFiles:       webCloudRunnerManifestFileLimit,
			MaxListedFiles: webCloudRunnerManifestFileListLimit,
			MaxFileBytes:   webCloudRunnerManifestMaxFileBytes,
			MaxTotalBytes:  webCloudRunnerManifestMaxTotalBytes,
		},
		PolicySnapshot: webCloudRunnerPolicySnapshot(),
	}
	if workingDir != "" {
		webCloudRunnerCollectManifestFiles(manifest, workingDir)
	}
	if len(manifest.ValidationCommands) == 0 {
		manifest.ValidationCommands = []webCloudRunnerManifestCommand{{Category: "release", Label: "Secret scan", Command: "secret-scan", Source: "release_preflight"}}
	}
	manifest.ValidationCommands = webCloudRunnerSafeManifestCommands(manifest.ValidationCommands)
	manifest.Summary = webCloudRunnerManifestSummaryFor(manifest)
	return manifest
}

func webCloudRunnerCollectManifestFiles(manifest *webCloudRunnerDryRunManifest, workingDir string) {
	if manifest == nil || strings.TrimSpace(workingDir) == "" {
		return
	}
	visited := 0
	_ = filepath.WalkDir(workingDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == workingDir {
			return nil
		}
		rel, relErr := filepath.Rel(workingDir, path)
		if relErr != nil {
			return nil
		}
		rel = filepath.ToSlash(filepath.Clean(rel))
		if rel == "." || rel == "" {
			return nil
		}
		if d.IsDir() {
			if webCloudRunnerManifestDenyReason(rel, true, 0) != "" {
				webCloudRunnerAddDeniedManifestFile(manifest, rel, webCloudRunnerManifestDenyReason(rel, true, 0))
				return filepath.SkipDir
			}
			return nil
		}
		visited++
		if visited > webCloudRunnerManifestFileLimit {
			manifest.Summary.Truncated = true
			return filepath.SkipAll
		}
		info, statErr := d.Info()
		if statErr != nil {
			webCloudRunnerAddDeniedManifestFile(manifest, rel, "stat_unavailable")
			return nil
		}
		size := info.Size()
		if reason := webCloudRunnerManifestDenyReason(rel, false, size); reason != "" {
			webCloudRunnerAddDeniedManifestFile(manifest, rel, reason)
			return nil
		}
		if manifest.Summary.TotalBytes+size > webCloudRunnerManifestMaxTotalBytes {
			webCloudRunnerAddDeniedManifestFile(manifest, rel, "total_size_limit")
			return nil
		}
		webCloudRunnerAddAllowedManifestFile(manifest, rel, size)
		return nil
	})
}

func webCloudRunnerManifestDenyReason(path string, isDir bool, size int64) string {
	lower := strings.ToLower(filepath.ToSlash(strings.TrimSpace(path)))
	base := strings.ToLower(filepath.Base(lower))
	if lower == ".git" || strings.HasPrefix(lower, ".git/") || lower == "node_modules" || strings.HasPrefix(lower, "node_modules/") {
		return "excluded_directory"
	}
	if strings.HasPrefix(base, ".env") || strings.Contains(lower, "/.env") {
		return "sensitive_env_path"
	}
	if strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "credential") {
		return "sensitive_name"
	}
	switch filepath.Ext(base) {
	case ".pem", ".key", ".p12", ".pfx", ".sqlite", ".db":
		return "sensitive_or_database_file"
	}
	if isDir {
		return ""
	}
	if size > webCloudRunnerManifestMaxFileBytes {
		return "file_size_limit"
	}
	return ""
}

func webCloudRunnerAddAllowedManifestFile(manifest *webCloudRunnerDryRunManifest, path string, size int64) {
	if manifest == nil {
		return
	}
	manifest.Summary.TotalBytes += size
	if len(manifest.AllowedFiles) >= webCloudRunnerManifestFileListLimit {
		manifest.Summary.Truncated = true
		return
	}
	manifest.AllowedFiles = append(manifest.AllowedFiles, webCloudRunnerManifestAllowedFile{
		Path:      truncateForWebEvent(webRuntimeLogMessage(path), 220),
		Kind:      webCloudRunnerManifestFileKind(path),
		SizeBytes: size,
		Reason:    "workspace_candidate",
	})
}

func webCloudRunnerAddDeniedManifestFile(manifest *webCloudRunnerDryRunManifest, path, reason string) {
	if manifest == nil {
		return
	}
	if len(manifest.DeniedFiles) >= webCloudRunnerManifestFileListLimit {
		manifest.Summary.Truncated = true
		return
	}
	manifest.DeniedFiles = append(manifest.DeniedFiles, webCloudRunnerManifestDeniedFile{
		Path:   truncateForWebEvent(webRuntimeLogMessage(path), 220),
		Reason: truncateForWebEvent(webRuntimeLogMessage(reason), 120),
	})
}

func webCloudRunnerManifestFileKind(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go", ".ts", ".tsx", ".js", ".jsx", ".json", ".md", ".yml", ".yaml", ".toml", ".css", ".html":
		return "text"
	default:
		return "unknown"
	}
}

func webCloudRunnerPolicySnapshot() map[string]any {
	return map[string]any{
		"remote_write":      false,
		"no_upload":         true,
		"secret_scanning":   true,
		"deny_by_default":   true,
		"raw_output":        "excluded",
		"file_content":      "excluded",
		"credential_values": "excluded",
	}
}

func webCloudRunnerManifestSummaryFor(manifest *webCloudRunnerDryRunManifest) webCloudRunnerManifestSummary {
	if manifest == nil {
		return webCloudRunnerManifestSummary{Status: "missing", NoUpload: true, NextAction: "build dry-run manifest before provider adapter work"}
	}
	summary := manifest.Summary
	summary.AllowedFiles = len(manifest.AllowedFiles)
	summary.DeniedFiles = len(manifest.DeniedFiles)
	summary.NoUpload = true
	summary.Status = "dry_run_only"
	summary.NextAction = "review manifest summary; do not upload workspace or run remote provider"
	return summary
}

func webCloudRunnerManifestAuditMap(manifest *webCloudRunnerDryRunManifest) map[string]any {
	if manifest == nil {
		return nil
	}
	out := map[string]any{
		"schema_version": manifest.SchemaVersion,
		"mode":           manifest.Mode,
		"runner_kind":    manifest.RunnerKind,
		"remote_write":   manifest.RemoteWrite,
		"no_upload":      true,
		"summary": map[string]any{
			"status":        manifest.Summary.Status,
			"allowed_files": manifest.Summary.AllowedFiles,
			"denied_files":  manifest.Summary.DeniedFiles,
			"total_bytes":   manifest.Summary.TotalBytes,
			"truncated":     manifest.Summary.Truncated,
			"next_action":   manifest.Summary.NextAction,
		},
		"workspace": map[string]any{
			"working_dir": manifest.Workspace.WorkingDir,
			"branch":      manifest.Workspace.Branch,
			"dirty_files": manifest.Workspace.DirtyFiles,
		},
		"limits": map[string]any{
			"max_files":        manifest.Limits.MaxFiles,
			"max_listed_files": manifest.Limits.MaxListedFiles,
			"max_file_bytes":   manifest.Limits.MaxFileBytes,
			"max_total_bytes":  manifest.Limits.MaxTotalBytes,
		},
	}
	if len(manifest.AllowedFiles) > 0 {
		out["allowed_files"] = manifest.AllowedFiles
	}
	if len(manifest.DeniedFiles) > 0 {
		out["denied_files"] = manifest.DeniedFiles
	}
	if len(manifest.ValidationCommands) > 0 {
		out["validation_commands"] = webCloudRunnerSafeManifestCommands(manifest.ValidationCommands)
	}
	if len(manifest.PolicySnapshot) > 0 {
		out["policy_snapshot"] = manifest.PolicySnapshot
	}
	return out
}

func webCloudRunnerSafeManifestCommands(commands []webCloudRunnerManifestCommand) []webCloudRunnerManifestCommand {
	out := make([]webCloudRunnerManifestCommand, 0, len(commands))
	for _, command := range commands {
		safe := webCloudRunnerManifestCommand{
			Category: truncateForWebEvent(webRuntimeLogMessage(command.Category), 80),
			Label:    truncateForWebEvent(webRuntimeLogMessage(command.Label), 120),
			Command:  truncateForWebEvent(webRuntimeLogMessage(command.Command), 220),
			Source:   truncateForWebEvent(webRuntimeLogMessage(command.Source), 120),
		}
		if safe.Category == "" && safe.Label == "" && safe.Command == "" && safe.Source == "" {
			continue
		}
		out = append(out, safe)
	}
	return out
}

func webCloudRunnerManifestCommandsAuditFromAny(raw any) []webCloudRunnerManifestCommand {
	switch commands := raw.(type) {
	case []webCloudRunnerManifestCommand:
		return webCloudRunnerSafeManifestCommands(commands)
	case []map[string]any:
		out := make([]webCloudRunnerManifestCommand, 0, len(commands))
		for _, command := range commands {
			out = append(out, webCloudRunnerManifestCommandAuditFromMap(command))
		}
		return webCloudRunnerSafeManifestCommands(out)
	case []any:
		out := make([]webCloudRunnerManifestCommand, 0, len(commands))
		for _, item := range commands {
			switch command := item.(type) {
			case webCloudRunnerManifestCommand:
				out = append(out, command)
			case map[string]any:
				out = append(out, webCloudRunnerManifestCommandAuditFromMap(command))
			}
		}
		return webCloudRunnerSafeManifestCommands(out)
	default:
		return nil
	}
}

func webCloudRunnerManifestCommandAuditFromMap(data map[string]any) webCloudRunnerManifestCommand {
	if len(data) == 0 {
		return webCloudRunnerManifestCommand{}
	}
	return webCloudRunnerManifestCommand{
		Category: webAuditSafeString(data["category"], 80),
		Label:    webAuditSafeString(data["label"], 120),
		Command:  webAuditSafeString(data["command"], 220),
		Source:   webAuditSafeString(data["source"], 120),
	}
}

func webCloudRunnerReviewDecisionForPlan(plan webCloudRunnerPlan) webCloudRunnerReviewDecision {
	decision := webCloudRunnerReviewDecision{
		Status:            "review",
		NoUploadConfirmed: false,
		ReadinessGate:     webCloudRunnerReadinessGateStatus(plan.Status),
		Reasons:           []string{},
		RequiredActions:   []string{},
		NextAction:        "review cloud runner dry-run evidence before provider adapter work",
	}
	addReason := func(reason, action string) {
		if strings.TrimSpace(reason) != "" {
			decision.Reasons = append(decision.Reasons, strings.TrimSpace(reason))
		}
		if strings.TrimSpace(action) != "" {
			decision.RequiredActions = append(decision.RequiredActions, strings.TrimSpace(action))
		}
	}
	if plan.RemoteWrite {
		addReason("remote_write_requested", "keep cloud runner remote_write disabled")
	}
	if decision.ReadinessGate == "blocked" {
		addReason("readiness_gate_blocked", nonEmpty(plan.NextAction, "resolve cloud runner readiness blockers"))
	}
	if decision.ReadinessGate == "skipped" || strings.TrimSpace(plan.Status) == "not_configured" {
		addReason("cloud_runner_not_configured", "keep local execution or configure cloud runner metadata for dry-run review")
	}
	if plan.Manifest == nil {
		addReason("manifest_missing", "build dry-run manifest before provider adapter review")
		decision.Status = "blocked"
		decision.NextAction = "build cloud runner dry-run manifest; do not upload workspace"
		decision.Reasons = uniqueStrings(decision.Reasons)
		decision.RequiredActions = uniqueStrings(decision.RequiredActions)
		return decision
	}
	decision.ManifestStatus = strings.TrimSpace(plan.Manifest.Summary.Status)
	decision.NoUploadConfirmed = plan.Manifest.Summary.NoUpload && !plan.RemoteWrite
	if !decision.NoUploadConfirmed {
		addReason("no_upload_not_confirmed", "confirm no-upload before provider adapter review")
	}
	if decision.ManifestStatus != "dry_run_only" {
		addReason("manifest_not_dry_run_only", "regenerate dry-run manifest")
	}
	if len(plan.Manifest.DeniedFiles) > 0 {
		addReason("manifest_denied_files_present", "review denied file reasons before provider adapter work")
	}
	switch {
	case !decision.NoUploadConfirmed || decision.ReadinessGate == "blocked" || plan.RemoteWrite:
		decision.Status = "blocked"
		decision.NextAction = "resolve cloud runner review blockers; do not upload workspace"
	case len(plan.Manifest.DeniedFiles) > 0 || decision.ReadinessGate == "skipped" || strings.TrimSpace(plan.Status) == "not_configured":
		decision.Status = "review"
		decision.NextAction = "review manifest denied reasons and cloud runner metadata before provider adapter work"
	case decision.ManifestStatus == "dry_run_only":
		decision.Status = "ready"
		decision.NextAction = "ready for manual provider adapter review; remote upload remains disabled"
	default:
		decision.Status = "review"
	}
	decision.Reasons = uniqueStrings(decision.Reasons)
	decision.RequiredActions = uniqueStrings(decision.RequiredActions)
	return decision
}

func webCloudRunnerReviewDecisionAuditMap(decision webCloudRunnerReviewDecision) map[string]any {
	out := map[string]any{}
	for key, value := range map[string]string{
		"status":          decision.Status,
		"manifest_status": decision.ManifestStatus,
		"readiness_gate":  decision.ReadinessGate,
		"next_action":     decision.NextAction,
	} {
		if text := strings.TrimSpace(value); text != "" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		}
	}
	out["no_upload_confirmed"] = decision.NoUploadConfirmed
	if reasons := webAuditStringList(decision.Reasons, webAuditValidationLimit, 160); len(reasons) > 0 {
		out["reasons"] = reasons
	}
	if actions := webAuditStringList(decision.RequiredActions, webAuditValidationLimit, 220); len(actions) > 0 {
		out["required_actions"] = actions
	}
	return out
}

func webCloudRunnerReviewDecisionAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"status", "manifest_status", "readiness_gate", "next_action"} {
		copyAuditString(out, data, key, 220)
	}
	if noUpload, ok := data["no_upload_confirmed"].(bool); ok {
		out["no_upload_confirmed"] = noUpload
	}
	if reasons := webAuditStringList(data["reasons"], webAuditValidationLimit, 160); len(reasons) > 0 {
		out["reasons"] = reasons
	}
	if actions := webAuditStringList(data["required_actions"], webAuditValidationLimit, 220); len(actions) > 0 {
		out["required_actions"] = actions
	}
	return out
}

func webCloudRunnerAdapterReadinessForPlan(plan webCloudRunnerPlan) webCloudRunnerAdapterReadiness {
	decision := webCloudRunnerReviewDecisionForPlan(plan)
	readiness := webCloudRunnerAdapterReadiness{
		Status:          "review",
		ContractVersion: webCloudRunnerAdapterContractVersion,
		RequiredInputs: []string{
			"provider",
			"endpoint",
			"workspace_template",
			"network_policy",
			"dry_run_manifest",
			"review_decision_ready",
			"manual_remote_write_approval",
		},
		BlockedReasons:   []string{},
		ApprovalRequired: []string{"workspace_upload", "remote_execution", "provider_credentials", "remote_write"},
		NextAction:       "review provider adapter contract inputs before implementation",
	}
	addBlocked := func(reason string) {
		if text := strings.TrimSpace(reason); text != "" {
			readiness.BlockedReasons = append(readiness.BlockedReasons, text)
		}
	}
	for _, item := range plan.Missing {
		addBlocked(item)
	}
	if decision.Status != "ready" {
		addBlocked("review_decision_not_ready")
	}
	if plan.Manifest == nil {
		addBlocked("manifest_missing")
	} else {
		if strings.TrimSpace(plan.Manifest.Summary.Status) != "dry_run_only" {
			addBlocked("manifest_not_dry_run_only")
		}
		if !plan.Manifest.Summary.NoUpload {
			addBlocked("no_upload_not_confirmed")
		}
		if len(plan.Manifest.DeniedFiles) > 0 {
			addBlocked("manifest_denied_files_present")
		}
	}
	if plan.RemoteWrite {
		addBlocked("remote_write_requested")
	}
	if strings.TrimSpace(plan.Provider) == "" {
		addBlocked("missing_provider")
	}
	if strings.TrimSpace(plan.Endpoint) == "" {
		addBlocked("missing_endpoint")
	}
	if strings.TrimSpace(plan.WorkspaceTemplate) == "" {
		addBlocked("missing_workspace_template")
	}
	if strings.TrimSpace(plan.NetworkPolicy) == "" {
		addBlocked("missing_network_policy")
	}
	readiness.BlockedReasons = uniqueStrings(readiness.BlockedReasons)
	readiness.RequiredInputs = uniqueStrings(readiness.RequiredInputs)
	readiness.ApprovalRequired = uniqueStrings(readiness.ApprovalRequired)
	switch {
	case webCloudRunnerStringContains(readiness.BlockedReasons, "review_decision_not_ready") || webCloudRunnerStringContains(readiness.BlockedReasons, "manifest_missing") || webCloudRunnerStringContains(readiness.BlockedReasons, "remote_write_requested") || strings.TrimSpace(plan.Provider) == "" || strings.TrimSpace(plan.Endpoint) == "" || strings.TrimSpace(plan.WorkspaceTemplate) == "" || strings.TrimSpace(plan.NetworkPolicy) == "":
		readiness.Status = "blocked"
		readiness.NextAction = "resolve adapter readiness blockers; do not upload workspace"
	case len(readiness.BlockedReasons) > 0:
		readiness.Status = "review"
		readiness.NextAction = "review denied manifest entries and approval requirements before adapter design"
	default:
		readiness.Status = "ready_for_adapter_design"
		readiness.NextAction = "ready for provider adapter design review; upload and remote execution remain disabled"
	}
	return readiness
}

func webCloudRunnerStringContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func webCloudRunnerAdapterReadinessAuditMap(readiness webCloudRunnerAdapterReadiness) map[string]any {
	out := map[string]any{}
	for key, value := range map[string]string{
		"status":      readiness.Status,
		"next_action": readiness.NextAction,
	} {
		if text := strings.TrimSpace(value); text != "" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		}
	}
	if readiness.ContractVersion > 0 {
		out["contract_version"] = readiness.ContractVersion
	}
	if inputs := webAuditStringList(readiness.RequiredInputs, webAuditValidationLimit, 160); len(inputs) > 0 {
		out["required_inputs"] = inputs
	}
	if reasons := webAuditStringList(readiness.BlockedReasons, webAuditValidationLimit, 160); len(reasons) > 0 {
		out["blocked_reasons"] = reasons
	}
	if approvals := webAuditStringList(readiness.ApprovalRequired, webAuditValidationLimit, 160); len(approvals) > 0 {
		out["approval_required"] = approvals
	}
	return out
}

func webCloudRunnerAdapterReadinessAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"status", "next_action"} {
		copyAuditString(out, data, key, 220)
	}
	if version, ok := webFinalReportInt(data["contract_version"]); ok {
		out["contract_version"] = version
	}
	if inputs := webAuditStringList(data["required_inputs"], webAuditValidationLimit, 160); len(inputs) > 0 {
		out["required_inputs"] = inputs
	}
	if reasons := webAuditStringList(data["blocked_reasons"], webAuditValidationLimit, 160); len(reasons) > 0 {
		out["blocked_reasons"] = reasons
	}
	if approvals := webAuditStringList(data["approval_required"], webAuditValidationLimit, 160); len(approvals) > 0 {
		out["approval_required"] = approvals
	}
	return out
}

func webCloudRunnerApprovalPreviewForPlan(plan webCloudRunnerPlan) webCloudRunnerApprovalPreview {
	readiness := webCloudRunnerAdapterReadinessForPlan(plan)
	preview := webCloudRunnerApprovalPreview{
		Status:      "review",
		PreviewOnly: true,
		Items: []webCloudRunnerApprovalPreviewItem{
			{ID: "workspace_upload", Status: "preview_only", Risk: "workspace contents may leave the local machine", NextAction: "keep no-upload enabled until manual approval"},
			{ID: "provider_credentials", Status: "preview_only", Risk: "provider credentials are required but values must never be stored in audit output", NextAction: "verify required credential names only"},
			{ID: "remote_execution", Status: "preview_only", Risk: "remote provider would execute commands outside the local workspace", NextAction: "require explicit manual approval before remote execution"},
			{ID: "remote_write", Status: "preview_only", Risk: "remote write can change external state", NextAction: "keep remote_write disabled"},
			{ID: "cost_and_quota", Status: "preview_only", Risk: "provider usage may consume quota or money", NextAction: "review provider quota and cost policy before enabling"},
		},
		BlockedReasons: []string{},
		NextAction:     "preview only; no approval is saved and upload remains disabled",
	}
	itemIndex := map[string]int{}
	for idx := range preview.Items {
		itemIndex[preview.Items[idx].ID] = idx
	}
	markRequired := func(id, reason string) {
		idx, ok := itemIndex[id]
		if !ok {
			return
		}
		preview.Items[idx].Required = true
		if preview.Items[idx].Status == "preview_only" {
			preview.Items[idx].Status = "required"
		}
		if text := strings.TrimSpace(reason); text != "" {
			preview.Items[idx].Reason = text
		}
	}
	markBlocked := func(id, reason string) {
		if text := strings.TrimSpace(reason); text != "" {
			preview.BlockedReasons = append(preview.BlockedReasons, text)
		}
		idx, ok := itemIndex[id]
		if !ok {
			return
		}
		preview.Items[idx].Required = true
		preview.Items[idx].Status = "blocked"
		if text := strings.TrimSpace(reason); text != "" {
			preview.Items[idx].Reason = text
		}
	}
	for _, approval := range readiness.ApprovalRequired {
		markRequired(approval, "manual approval required before provider adapter implementation")
	}
	markRequired("cost_and_quota", "manual quota and cost review required before provider execution")
	if readiness.Status != "ready_for_adapter_design" {
		preview.BlockedReasons = append(preview.BlockedReasons, "adapter_readiness_not_ready")
		preview.BlockedReasons = append(preview.BlockedReasons, readiness.BlockedReasons...)
		markBlocked("remote_execution", "adapter_readiness_not_ready")
	}
	if plan.Manifest == nil {
		markBlocked("workspace_upload", "manifest_missing")
	} else if !plan.Manifest.Summary.NoUpload {
		markBlocked("workspace_upload", "no_upload_not_confirmed")
	}
	if strings.TrimSpace(plan.Provider) == "" || strings.TrimSpace(plan.Endpoint) == "" || len(webCloudRunnerMissingRequiredEnv(plan.Missing)) > 0 {
		markBlocked("provider_credentials", "provider_credentials_not_ready")
	}
	if plan.RemoteWrite {
		markBlocked("remote_write", "remote_write_requested")
	}
	preview.BlockedReasons = uniqueStrings(preview.BlockedReasons)
	if len(preview.BlockedReasons) > 0 {
		preview.Status = "blocked"
		preview.NextAction = "resolve approval preview blockers; no approval is saved and upload remains disabled"
		return preview
	}
	preview.Status = "ready_for_manual_approval"
	preview.NextAction = "ready for manual approval review; preview only, no approval is saved and upload remains disabled"
	return preview
}

func webCloudRunnerMissingRequiredEnv(missing []string) []string {
	out := []string{}
	for _, item := range missing {
		if strings.HasPrefix(strings.TrimSpace(item), "missing_env:") {
			out = append(out, item)
		}
	}
	return out
}

func webCloudRunnerApprovalPreviewAuditMap(preview webCloudRunnerApprovalPreview) map[string]any {
	out := map[string]any{}
	for key, value := range map[string]string{
		"status":      preview.Status,
		"next_action": preview.NextAction,
	} {
		if text := strings.TrimSpace(value); text != "" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		}
	}
	out["preview_only"] = preview.PreviewOnly
	if reasons := webAuditStringList(preview.BlockedReasons, webAuditValidationLimit, 160); len(reasons) > 0 {
		out["blocked_reasons"] = reasons
	}
	if items := webCloudRunnerApprovalPreviewStructItemsAudit(preview.Items); len(items) > 0 {
		out["items"] = items
	}
	return out
}

func webCloudRunnerApprovalPreviewAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"status", "next_action"} {
		copyAuditString(out, data, key, 220)
	}
	if previewOnly, ok := data["preview_only"].(bool); ok {
		out["preview_only"] = previewOnly
	}
	if reasons := webAuditStringList(data["blocked_reasons"], webAuditValidationLimit, 160); len(reasons) > 0 {
		out["blocked_reasons"] = reasons
	}
	if items := webCloudRunnerApprovalPreviewMapItemsAudit(webAuditMapList(data["items"])); len(items) > 0 {
		out["items"] = items
	}
	return out
}

func webCloudRunnerApprovalPreviewStructItemsAudit(items []webCloudRunnerApprovalPreviewItem) []map[string]any {
	out := []map[string]any{}
	for _, item := range items {
		if len(out) >= webAuditValidationLimit {
			break
		}
		safe := map[string]any{}
		for key, value := range map[string]string{
			"id":          item.ID,
			"status":      item.Status,
			"reason":      item.Reason,
			"risk":        item.Risk,
			"next_action": item.NextAction,
		} {
			if text := strings.TrimSpace(value); text != "" {
				safe[key] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
			}
		}
		safe["required"] = item.Required
		out = append(out, safe)
	}
	return out
}

func webCloudRunnerApprovalPreviewMapItemsAudit(items []map[string]any) []map[string]any {
	out := []map[string]any{}
	for _, item := range items {
		if len(out) >= webAuditValidationLimit {
			break
		}
		safe := map[string]any{}
		for _, key := range []string{"id", "status", "reason", "risk", "next_action"} {
			copyAuditString(safe, item, key, 220)
		}
		if required, ok := item["required"].(bool); ok {
			safe["required"] = required
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webCloudRunnerProviderRequestEnvelopeForPlan(plan webCloudRunnerPlan) webCloudRunnerProviderRequestEnvelope {
	manifestStatus := ""
	noUpload := !plan.RemoteWrite
	if plan.Manifest != nil {
		manifestStatus = strings.TrimSpace(plan.Manifest.Summary.Status)
		noUpload = plan.Manifest.Summary.NoUpload && !plan.RemoteWrite
	}
	health := webCloudRunnerHandshakeHealthForPlan(plan)
	readiness := webCloudRunnerAdapterReadinessForPlan(plan)
	approval := webCloudRunnerApprovalPreviewForPlan(plan)
	envelope := webCloudRunnerProviderRequestEnvelope{
		Version:               webCloudRunnerRequestEnvelopeVersion,
		Status:                "review",
		NoUpload:              noUpload,
		RemoteWrite:           plan.RemoteWrite,
		Provider:              strings.TrimSpace(plan.Provider),
		EndpointHost:          webCloudRunnerEndpointHost(plan.Endpoint),
		WorkspaceTemplate:     strings.TrimSpace(plan.WorkspaceTemplate),
		NetworkPolicy:         strings.TrimSpace(plan.NetworkPolicy),
		RequiredEnvPresent:    plan.RequiredEnvPresent,
		ManifestStatus:        manifestStatus,
		HandshakeHealthStatus: strings.TrimSpace(health.Status),
		ApprovalPreviewStatus: strings.TrimSpace(approval.Status),
		BlockedReasons:        []string{},
		NextAction:            "review provider request envelope before adapter implementation; no upload or remote execution is allowed",
	}
	addBlocked := func(reason string) {
		if text := strings.TrimSpace(reason); text != "" {
			envelope.BlockedReasons = append(envelope.BlockedReasons, text)
		}
	}
	if !envelope.NoUpload {
		addBlocked("no_upload_not_confirmed")
	}
	if envelope.RemoteWrite {
		addBlocked("remote_write_requested")
	}
	if envelope.Provider == "" {
		addBlocked("missing_provider")
	}
	if envelope.EndpointHost == "" {
		addBlocked("missing_endpoint_host")
	}
	if envelope.WorkspaceTemplate == "" {
		addBlocked("missing_workspace_template")
	}
	if envelope.NetworkPolicy == "" {
		addBlocked("missing_network_policy")
	}
	if manifestStatus == "" {
		addBlocked("manifest_missing")
	} else if manifestStatus != "dry_run_only" {
		addBlocked("manifest_not_dry_run_only")
	}
	if strings.TrimSpace(readiness.Status) != "ready_for_adapter_design" {
		addBlocked("adapter_readiness_not_ready")
		for _, reason := range readiness.BlockedReasons {
			addBlocked(reason)
		}
	}
	if strings.TrimSpace(approval.Status) != "ready_for_manual_approval" {
		addBlocked("approval_preview_not_ready")
		for _, reason := range approval.BlockedReasons {
			addBlocked(reason)
		}
	}
	switch strings.TrimSpace(health.Status) {
	case "blocked":
		addBlocked("handshake_health_blocked")
		if health.Category != "" {
			addBlocked("handshake_health:" + health.Category)
		}
	case "":
		addBlocked("handshake_health_missing")
	}
	envelope.BlockedReasons = uniqueStrings(envelope.BlockedReasons)
	switch {
	case webCloudRunnerStringContains(envelope.BlockedReasons, "no_upload_not_confirmed") || webCloudRunnerStringContains(envelope.BlockedReasons, "remote_write_requested") || webCloudRunnerStringContains(envelope.BlockedReasons, "adapter_readiness_not_ready") || webCloudRunnerStringContains(envelope.BlockedReasons, "approval_preview_not_ready") || webCloudRunnerStringContains(envelope.BlockedReasons, "handshake_health_blocked"):
		envelope.Status = "blocked"
		envelope.NextAction = "resolve provider request envelope blockers; do not upload workspace or create remote jobs"
	case len(envelope.BlockedReasons) > 0:
		envelope.Status = "review"
		envelope.NextAction = "review provider request envelope gaps before adapter work; no network request is sent"
	default:
		envelope.Status = "ready"
		envelope.NextAction = "ready for provider request envelope review; still no upload, no remote execution, and no remote write"
	}
	return envelope
}

func webCloudRunnerEndpointHost(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Hostname() == "" {
		return truncateForWebEvent(webRuntimeLogMessage(strings.Split(endpoint, "/")[0]), 160)
	}
	host := parsed.Hostname()
	if port := parsed.Port(); port != "" {
		host += ":" + port
	}
	return truncateForWebEvent(webRuntimeLogMessage(host), 160)
}

func webCloudRunnerProviderRequestEnvelopeAuditMap(envelope webCloudRunnerProviderRequestEnvelope) map[string]any {
	if envelope.Version == 0 {
		return nil
	}
	out := map[string]any{
		"version":      envelope.Version,
		"no_upload":    envelope.NoUpload,
		"remote_write": envelope.RemoteWrite,
	}
	for key, value := range map[string]string{
		"status":                  envelope.Status,
		"provider":                envelope.Provider,
		"endpoint_host":           envelope.EndpointHost,
		"workspace_template":      envelope.WorkspaceTemplate,
		"network_policy":          envelope.NetworkPolicy,
		"manifest_status":         envelope.ManifestStatus,
		"handshake_health_status": envelope.HandshakeHealthStatus,
		"approval_preview_status": envelope.ApprovalPreviewStatus,
		"next_action":             envelope.NextAction,
	} {
		if text := strings.TrimSpace(value); text != "" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		}
	}
	if present := webCloudRunnerRequiredEnvPresenceAuditMap(envelope.RequiredEnvPresent); len(present) > 0 {
		out["required_env_present"] = present
	}
	if reasons := webAuditStringList(envelope.BlockedReasons, webAuditValidationLimit, 160); len(reasons) > 0 {
		out["blocked_reasons"] = reasons
	}
	return out
}

func webCloudRunnerProviderRequestEnvelopeAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	if version, ok := webFinalReportInt(data["version"]); ok {
		out["version"] = version
	}
	for _, key := range []string{"status", "provider", "endpoint_host", "workspace_template", "network_policy", "manifest_status", "handshake_health_status", "approval_preview_status", "next_action"} {
		copyAuditString(out, data, key, 220)
	}
	for _, key := range []string{"no_upload", "remote_write"} {
		if value, ok := data[key].(bool); ok {
			out[key] = value
		}
	}
	if present := webCloudRunnerRequiredEnvPresenceAuditFromAny(data["required_env_present"]); len(present) > 0 {
		out["required_env_present"] = present
	}
	if reasons := webAuditStringList(data["blocked_reasons"], webAuditValidationLimit, 160); len(reasons) > 0 {
		out["blocked_reasons"] = reasons
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func webCloudRunnerManifestAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"mode", "runner_kind"} {
		copyAuditString(out, data, key, 80)
	}
	if version, ok := webFinalReportInt(data["schema_version"]); ok {
		out["schema_version"] = version
	}
	if remoteWrite, ok := data["remote_write"].(bool); ok {
		out["remote_write"] = remoteWrite
	}
	if noUpload, ok := data["no_upload"].(bool); ok {
		out["no_upload"] = noUpload
	}
	if summary := webCloudRunnerManifestSummaryAuditFromAny(data["summary"]); len(summary) > 0 {
		out["summary"] = summary
	}
	if denied := webAuditMapList(data["denied_files"]); len(denied) > 0 {
		out["denied_files"] = webCloudRunnerManifestDeniedAudit(denied)
	}
	if allowed := webAuditMapList(data["allowed_files"]); len(allowed) > 0 {
		out["allowed_files"] = webCloudRunnerManifestAllowedAudit(allowed)
	}
	if commands := webCloudRunnerManifestCommandsAuditFromAny(data["validation_commands"]); len(commands) > 0 {
		out["validation_commands"] = commands
	}
	return out
}

func webCloudRunnerManifestSummaryAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"status", "next_action"} {
		copyAuditString(out, data, key, 220)
	}
	for _, key := range []string{"allowed_files", "denied_files", "total_bytes"} {
		if n, ok := webFinalReportInt(data[key]); ok {
			out[key] = n
		}
	}
	if truncated, ok := data["truncated"].(bool); ok {
		out["truncated"] = truncated
	}
	return out
}

func webCloudRunnerManifestDeniedAudit(items []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, min(len(items), webCloudRunnerManifestFileListLimit))
	for _, item := range items {
		safe := map[string]any{}
		for _, key := range []string{"path", "reason"} {
			copyAuditString(safe, item, key, 220)
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webCloudRunnerManifestAllowedAudit(items []map[string]any) []map[string]any {
	out := make([]map[string]any, 0, min(len(items), webCloudRunnerManifestFileListLimit))
	for _, item := range items {
		safe := map[string]any{}
		for _, key := range []string{"path", "kind", "reason"} {
			copyAuditString(safe, item, key, 220)
		}
		if size, ok := webFinalReportInt64(item["size_bytes"]); ok {
			safe["size_bytes"] = size
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

package app

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/git"
	"github.com/alaric-ai/alaric/internal/types"
)

type webCapabilityPlan struct {
	Version      int                          `json:"version"`
	TaskKind     string                       `json:"task_kind"`
	Confidence   string                       `json:"confidence"`
	Tools        []webCapabilityPlanTool      `json:"tools"`
	Evidence     []string                     `json:"evidence"`
	Approvals    []string                     `json:"approvals,omitempty"`
	Warnings     []string                     `json:"warnings,omitempty"`
	Degradations []webCapabilityDegradation   `json:"degradations,omitempty"`
	CloudRunner  webCloudRunnerPlan           `json:"cloud_runner,omitempty"`
	Status       webCapabilityPlanStatus      `json:"status"`
	Environment  webCapabilityPlanEnvironment `json:"environment"`
}

type webCapabilityPlanTool struct {
	ID        string `json:"id"`
	Need      bool   `json:"need"`
	Mode      string `json:"mode"`
	Reason    string `json:"reason"`
	Available bool   `json:"available"`
}

type webCapabilityPlanStatus struct {
	GitHub  string `json:"github"`
	Vision  string `json:"vision"`
	Desktop string `json:"desktop"`
}

type webCapabilityDegradation struct {
	Capability string `json:"capability"`
	Status     string `json:"status"`
	Reason     string `json:"reason"`
	Impact     string `json:"impact"`
	NextAction string `json:"next_action"`
}

type webCloudRunnerPlan struct {
	TargetKind         string                             `json:"target_kind"`
	ExecutionMode      string                             `json:"execution_mode"`
	Status             string                             `json:"status"`
	RemoteWrite        bool                               `json:"remote_write"`
	Provider           string                             `json:"provider,omitempty"`
	Endpoint           string                             `json:"endpoint,omitempty"`
	WorkspaceTemplate  string                             `json:"workspace_template,omitempty"`
	Timeout            string                             `json:"timeout,omitempty"`
	NetworkPolicy      string                             `json:"network_policy,omitempty"`
	RequiredEnv        []string                           `json:"required_env,omitempty"`
	RequiredEnvPresent map[string]bool                    `json:"required_env_present,omitempty"`
	Missing            []string                           `json:"missing,omitempty"`
	PermissionStatus   string                             `json:"permission_status,omitempty"`
	NextAction         string                             `json:"next_action,omitempty"`
	Handshake          *config.CloudRunnerHandshakeResult `json:"handshake,omitempty"`
	Manifest           *webCloudRunnerDryRunManifest      `json:"manifest,omitempty"`
}

type webCloudRunnerHandshakeHealth struct {
	Status     string `json:"status"`
	Category   string `json:"category"`
	Severity   string `json:"severity"`
	Reason     string `json:"reason,omitempty"`
	NextAction string `json:"next_action,omitempty"`
}

type webCapabilityPlanEnvironment struct {
	WorkingDir     string `json:"working_dir,omitempty"`
	GitBranch      string `json:"git_branch,omitempty"`
	DirtyFiles     int    `json:"dirty_files"`
	HasImages      bool   `json:"has_images"`
	PermissionMode string `json:"permission_mode,omitempty"`
}

type webCapabilityPlanContext struct {
	message        string
	imageCount     int
	workingDir     string
	permissionMode string
	gitSummary     webGitSummary
	githubStatus   git.GitHubStatus
	vision         types.VisionCapabilities
	desktop        desktop.Capabilities
	cloudRunner    config.CloudRunnerConfig
}

func (s *webServer) handleCapabilityPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		webJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var body struct {
		Message string          `json:"message"`
		Images  []webStartImage `json:"images,omitempty"`
	}
	// 全局中间件限制 6MB，此处设置更严格的 1MB 限制
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1*1024*1024)).Decode(&body); err != nil {
		webJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	webJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"plan": s.capabilityPlanFor(body.Message, len(body.Images)),
	})
}

func (s *webServer) capabilityPlanFor(message string, imageCount int) webCapabilityPlan {
	return buildWebCapabilityPlan(s.capabilityPlanContext(message, imageCount))
}

func (s *webServer) capabilityPlanContext(message string, imageCount int) webCapabilityPlanContext {
	cfg := (*config.Config)(nil)
	if s != nil {
		cfg = s.cfg
		if cfg == nil && s.app != nil {
			cfg = s.app.Config
		}
	}
	workingDir := ""
	permissionMode := ""
	if cfg != nil {
		workingDir = strings.TrimSpace(cfg.WorkingDir)
		permissionMode = string(cfg.PermissionMode)
	}
	if s != nil && s.app != nil && s.app.CommandServices != nil {
		if wd := strings.TrimSpace(s.app.CommandServices.WorkingDir); wd != "" {
			workingDir = wd
		}
		if s.app.CommandServices.PermissionMode != "" {
			permissionMode = string(s.app.CommandServices.PermissionMode)
		}
	}
	ctx := webCapabilityPlanContext{
		message:        message,
		imageCount:     imageCount,
		workingDir:     workingDir,
		permissionMode: permissionMode,
		gitSummary:     webGitSummary{Branch: "unknown", Files: []webGitFileSummary{}},
		vision:         webVisionCapabilities(cfg),
		desktop:        webDesktopCapabilities(),
	}
	if cfg != nil {
		ctx.cloudRunner = cfg.CloudRunner
	}
	if workingDir != "" {
		ctx.gitSummary = webGitSummaryFor(workingDir)
		ctx.githubStatus = git.CheckGitHubStatus(workingDir)
	} else {
		ctx.githubStatus = git.GitHubStatus{State: "not_git", Message: "Working directory is not configured."}
	}
	return ctx
}

func buildWebCapabilityPlan(ctx webCapabilityPlanContext) webCapabilityPlan {
	intent := inferWebTaskIntent(ctx.message, ctx.imageCount)
	normalized := strings.ToLower(strings.TrimSpace(ctx.message))
	plan := webCapabilityPlan{
		Version:    1,
		TaskKind:   string(intent.Kind),
		Confidence: intent.Confidence,
		Evidence:   []string{"final_report"},
		Status: webCapabilityPlanStatus{
			GitHub:  nonEmpty(ctx.githubStatus.State, "unknown"),
			Vision:  nonEmpty(ctx.vision.Mode, "unknown"),
			Desktop: nonEmpty(ctx.desktop.Status, "unknown"),
		},
		Environment: webCapabilityPlanEnvironment{
			WorkingDir:     ctx.workingDir,
			GitBranch:      ctx.gitSummary.Branch,
			DirtyFiles:     ctx.gitSummary.DirtyFiles,
			HasImages:      ctx.imageCount > 0,
			PermissionMode: ctx.permissionMode,
		},
	}
	plan.CloudRunner = webCloudRunnerPlanForConfig(ctx.cloudRunner)
	plan.CloudRunner.Manifest = webCloudRunnerDryRunManifestForContext(ctx)
	needsWrite := intent.Kind == taskIntentCode || intent.Kind == taskIntentDebug || planTextContainsAny(normalized, "修改", "修复", "实现", "新增", "edit", "fix", "implement", "add")
	needsValidation := intent.Kind == taskIntentValidate || needsWrite || planTextContainsAny(normalized, "测试", "验证", "build", "lint", "test")
	needsGitHub := planTextContainsAny(normalized, "github", "pull request", " pr ", "pr ", "review comment", "ci", "checks", "评论")
	needsDesktop := intent.Kind == taskIntentUI || planTextContainsAny(normalized, "桌面", "窗口", "截图", "点击", "浏览器", "页面", "desktop", "window", "screenshot", "click", "browser")
	needsVision := ctx.imageCount > 0 || planTextContainsAny(normalized, "图片", "截图", "看图", "视觉", "image", "screenshot", "vision")

	addTool := func(id string, need bool, mode, reason string, available bool) {
		plan.Tools = append(plan.Tools, webCapabilityPlanTool{ID: id, Need: need, Mode: mode, Reason: reason, Available: available})
	}
	addTool("workspace", true, mapBoolMode(needsWrite, "read_write", "read_only"), "读取项目上下文并按任务需要修改文件", ctx.workingDir != "")
	addTool("shell", needsValidation, "validation", "运行测试、lint、build 或用户要求的命令", ctx.workingDir != "")
	addTool("git", needsWrite || needsGitHub, "status_diff", "检查分支、工作树和本次变更证据", ctx.gitSummary.Error == "")
	addTool("github", needsGitHub, "read_or_dry_run", "读取 PR、checks、评论，远端写入默认 dry-run", ctx.githubStatus.State == "available")
	addTool("desktop", needsDesktop, "observe_or_approved_input", "观察桌面、截图分析或审批后的低风险输入", ctx.desktop.Available)
	addTool("vision", needsVision, "image_understanding", "分析图片、截图或视觉状态", ctx.vision.Enabled)

	if needsWrite {
		plan.Evidence = append(plan.Evidence, "git_diff", "changed_files")
	}
	if needsValidation {
		plan.Evidence = append(plan.Evidence, "validation_summary")
	}
	if needsGitHub {
		plan.Evidence = append(plan.Evidence, "github_status")
		if ctx.githubStatus.State != "available" {
			addDegradation(&plan, "github", nonEmpty(ctx.githubStatus.State, "unavailable"), ctx.githubStatus.Message, "GitHub 只读信息或远端 dry-run 可能不可用", githubNextAction(ctx.githubStatus.State))
		}
	}
	if needsDesktop {
		plan.Approvals = append(plan.Approvals, "desktop_input")
		if !ctx.desktop.Available {
			reason := nonEmpty(ctx.desktop.Error, ctx.desktop.Status)
			addDegradation(&plan, "desktop", nonEmpty(ctx.desktop.Status, "unavailable"), reason, "桌面观察、截图或输入动作不可用", "检查当前平台和桌面权限")
		}
	}
	if needsVision && !ctx.vision.SupportsImages {
		addDegradation(&plan, "vision", nonEmpty(ctx.vision.Status, "unavailable"), "semantic image understanding is not configured", "图片只能使用低置信 fallback 或文本信息处理", "配置可用的视觉模型或改用文字描述")
	}
	addRunnerDegradations(&plan, plan.CloudRunner)
	if needsWrite {
		plan.Approvals = append(plan.Approvals, "file_write_review")
	}
	if needsGitHub {
		plan.Approvals = append(plan.Approvals, "remote_write_confirm")
	}
	plan.Evidence = uniqueStrings(plan.Evidence)
	plan.Approvals = uniqueStrings(plan.Approvals)
	plan.Warnings = uniqueStrings(plan.Warnings)
	return plan
}

func addRunnerDegradations(plan *webCapabilityPlan, cloudPlan webCloudRunnerPlan) {
	status := nonEmpty(cloudPlan.Status, "not_configured")
	reason := strings.Join(cloudPlan.Missing, ", ")
	if reason == "" {
		reason = "cloud runner remote execution is not enabled"
	}
	nextAction := nonEmpty(cloudPlan.NextAction, "继续使用本地执行，或后续配置 cloud runner")
	addDegradation(plan, "runner.cloud", status, reason, "云端托管任务不可用，当前只能使用本地 runner", nextAction)
}

func webCloudRunnerPlanForConfig(raw config.CloudRunnerConfig) webCloudRunnerPlan {
	cfg := config.NormalizeCloudRunnerConfig(raw)
	plan := webCloudRunnerPlan{
		TargetKind:         "cloud",
		ExecutionMode:      "dry_run",
		Status:             "not_configured",
		RemoteWrite:        false,
		Provider:           cfg.Provider,
		Endpoint:           cfg.Endpoint,
		WorkspaceTemplate:  cfg.WorkspaceTemplate,
		Timeout:            cfg.Timeout,
		NetworkPolicy:      cfg.NetworkPolicy,
		RequiredEnv:        append([]string(nil), cfg.RequiredEnv...),
		RequiredEnvPresent: webCloudRunnerRequiredEnvPresence(cfg.RequiredEnv),
		PermissionStatus:   "not_required",
		NextAction:         "配置 cloud_runner 元信息后再查看 dry-run 预览",
	}
	missing := config.CloudRunnerMissingReasons(cfg)
	if cfg.Enabled && len(cfg.RequiredEnv) > 0 {
		missingEnv := missingRequiredEnvNames(cfg.RequiredEnv)
		if len(missingEnv) > 0 {
			missing = append(missing, missingEnv...)
			plan.PermissionStatus = "missing_required_env"
		} else {
			plan.PermissionStatus = "required_env_present"
		}
	}
	if cfg.Enabled && plan.PermissionStatus == "not_required" {
		plan.PermissionStatus = "metadata_only"
	}
	plan.Missing = uniqueStrings(missing)
	switch {
	case !cfg.Enabled:
		plan.Status = "not_configured"
		plan.NextAction = "保持本地执行，或在 .alaric.toml 中显式配置 cloud_runner"
	case len(plan.Missing) > 0:
		plan.Status = "blocked"
		plan.NextAction = "补齐 cloud_runner 元信息和所需环境变量名后重新 dry-run"
	default:
		plan.Status = "dry_run_ready"
		plan.NextAction = "仅可预览 cloud runner plan；真实远端执行仍未启用"
	}
	return plan
}

func missingRequiredEnvNames(names []string) []string {
	out := []string{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, ok := os.LookupEnv(name); !ok {
			out = append(out, "missing_env:"+name)
		}
	}
	return out
}

func webCloudRunnerRequiredEnvPresence(names []string) map[string]bool {
	out := map[string]bool{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		_, ok := os.LookupEnv(name)
		out[name] = ok
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func webCloudRunnerRequiredEnvPresenceAuditMap(values map[string]bool) map[string]any {
	if len(values) == 0 {
		return nil
	}
	out := map[string]any{}
	for key, value := range values {
		key = truncateForWebEvent(webRuntimeLogMessage(strings.TrimSpace(key)), 120)
		if key == "" {
			continue
		}
		out[key] = value
	}
	return out
}

func webCloudRunnerRequiredEnvPresenceAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for key, value := range data {
		key = truncateForWebEvent(webRuntimeLogMessage(strings.TrimSpace(key)), 120)
		if key == "" {
			continue
		}
		if present, ok := value.(bool); ok {
			out[key] = present
		}
	}
	return out
}

func webCloudRunnerPlanAuditMap(plan webCloudRunnerPlan) map[string]any {
	out := map[string]any{}
	for key, value := range map[string]string{
		"target_kind":        plan.TargetKind,
		"execution_mode":     plan.ExecutionMode,
		"status":             plan.Status,
		"provider":           plan.Provider,
		"endpoint":           plan.Endpoint,
		"workspace_template": plan.WorkspaceTemplate,
		"timeout":            plan.Timeout,
		"network_policy":     plan.NetworkPolicy,
		"permission_status":  plan.PermissionStatus,
		"next_action":        plan.NextAction,
	} {
		if text := strings.TrimSpace(value); text != "" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		}
	}
	out["remote_write"] = plan.RemoteWrite
	if gate := webCloudRunnerReadinessGateStatus(plan.Status); gate != "" {
		out["readiness_gate"] = gate
	}
	if required := webAuditStringList(plan.RequiredEnv, webAuditValidationLimit, 120); len(required) > 0 {
		out["required_env"] = required
	}
	if present := webCloudRunnerRequiredEnvPresenceAuditMap(plan.RequiredEnvPresent); len(present) > 0 {
		out["required_env_present"] = present
	}
	if missing := webAuditStringList(plan.Missing, webAuditValidationLimit, 120); len(missing) > 0 {
		out["missing"] = missing
		if webCloudRunnerReadinessGateStatus(plan.Status) == "blocked" {
			out["blocked_reasons"] = append([]string(nil), missing...)
		}
	}
	if manifest := webCloudRunnerManifestAuditMap(plan.Manifest); len(manifest) > 0 {
		out["manifest"] = manifest
		out["package_manifest_status"] = webAuditSafeString(webAuditMap(manifest["summary"])["status"], 80)
		out["package_manifest_no_upload"] = true
	}
	out["review_decision"] = webCloudRunnerReviewDecisionAuditMap(webCloudRunnerReviewDecisionForPlan(plan))
	out["adapter_readiness"] = webCloudRunnerAdapterReadinessAuditMap(webCloudRunnerAdapterReadinessForPlan(plan))
	out["approval_preview"] = webCloudRunnerApprovalPreviewAuditMap(webCloudRunnerApprovalPreviewForPlan(plan))
	copyCloudRunnerHandshakeAudit(out, plan.Handshake)
	if health := webCloudRunnerHandshakeHealthAuditMap(webCloudRunnerHandshakeHealthForPlan(plan)); len(health) > 0 {
		out["handshake_health"] = health
	}
	if envelope := webCloudRunnerProviderRequestEnvelopeAuditMap(webCloudRunnerProviderRequestEnvelopeForPlan(plan)); len(envelope) > 0 {
		out["provider_request_envelope"] = envelope
	}
	return out
}

func webCloudRunnerPlanAuditFromAny(raw any) map[string]any {
	switch plan := raw.(type) {
	case webCloudRunnerPlan:
		return webCloudRunnerPlanAuditMap(plan)
	case *webCloudRunnerPlan:
		if plan == nil {
			return nil
		}
		return webCloudRunnerPlanAuditMap(*plan)
	case map[string]any:
		out := map[string]any{}
		for _, key := range []string{"target_kind", "execution_mode", "status", "provider", "endpoint", "workspace_template", "timeout", "network_policy", "permission_status", "next_action", "handshake_status", "handshake_reason", "handshake_message", "handshake_next_action"} {
			copyAuditString(out, plan, key, 220)
		}
		if remoteWrite, ok := plan["remote_write"].(bool); ok {
			out["remote_write"] = remoteWrite
		}
		if gate := webCloudRunnerReadinessGateStatus(webAuditSafeString(plan["status"], 80)); gate != "" {
			out["readiness_gate"] = gate
		}
		if required := webAuditStringList(plan["required_env"], webAuditValidationLimit, 120); len(required) > 0 {
			out["required_env"] = required
		}
		if present := webCloudRunnerRequiredEnvPresenceAuditFromAny(plan["required_env_present"]); len(present) > 0 {
			out["required_env_present"] = present
		}
		if missing := webAuditStringList(plan["missing"], webAuditValidationLimit, 120); len(missing) > 0 {
			out["missing"] = missing
			if webCloudRunnerReadinessGateStatus(webAuditSafeString(plan["status"], 80)) == "blocked" {
				out["blocked_reasons"] = append([]string(nil), missing...)
			}
		}
		if capabilities := webAuditStringList(plan["handshake_capabilities"], webAuditValidationLimit, 120); len(capabilities) > 0 {
			out["handshake_capabilities"] = capabilities
		}
		if handshake, _ := plan["handshake"].(map[string]any); len(handshake) > 0 {
			copyCloudRunnerHandshakeAuditFromMap(out, handshake)
		}
		if health := webCloudRunnerHandshakeHealthAuditFromAny(plan["handshake_health"]); len(health) > 0 {
			out["handshake_health"] = health
		}
		if manifest := webCloudRunnerManifestAuditFromAny(plan["manifest"]); len(manifest) > 0 {
			out["manifest"] = manifest
			out["package_manifest_status"] = webAuditSafeString(webAuditMap(manifest["summary"])["status"], 80)
			out["package_manifest_no_upload"] = true
		}
		if decision := webCloudRunnerReviewDecisionAuditFromAny(plan["review_decision"]); len(decision) > 0 {
			out["review_decision"] = decision
		}
		if readiness := webCloudRunnerAdapterReadinessAuditFromAny(plan["adapter_readiness"]); len(readiness) > 0 {
			out["adapter_readiness"] = readiness
		}
		if approval := webCloudRunnerApprovalPreviewAuditFromAny(plan["approval_preview"]); len(approval) > 0 {
			out["approval_preview"] = approval
		}
		if envelope := webCloudRunnerProviderRequestEnvelopeAuditFromAny(plan["provider_request_envelope"]); len(envelope) > 0 {
			out["provider_request_envelope"] = envelope
		}
		return out
	default:
		return nil
	}
}

func webCloudRunnerHandshakeHealthForPlan(plan webCloudRunnerPlan) webCloudRunnerHandshakeHealth {
	if plan.Handshake == nil {
		status := strings.TrimSpace(plan.Status)
		switch {
		case status == "blocked":
			return webCloudRunnerHandshakeHealth{
				Status:     "blocked",
				Category:   "readiness_gate",
				Severity:   "blocked",
				Reason:     firstNonEmptyString(plan.Missing, "readiness_gate_blocked"),
				NextAction: nonEmpty(plan.NextAction, "补齐 cloud runner 元信息后重新检查"),
			}
		case status == "not_configured":
			return webCloudRunnerHandshakeHealth{
				Status:     "skipped",
				Category:   "not_configured",
				Severity:   "info",
				Reason:     "cloud_runner_disabled",
				NextAction: nonEmpty(plan.NextAction, "保持本地执行，或显式配置 cloud runner"),
			}
		case strings.TrimSpace(plan.NetworkPolicy) == config.CloudNetworkPolicyDisabled:
			return webCloudRunnerHandshakeHealth{
				Status:     "skipped",
				Category:   "network_disabled",
				Severity:   "review",
				Reason:     "network_policy_disabled",
				NextAction: "保持本地执行，或调整 cloud runner network_policy 后再做 no-upload handshake",
			}
		default:
			return webCloudRunnerHandshakeHealth{}
		}
	}
	handshake := *plan.Handshake
	reason := strings.TrimSpace(handshake.Reason)
	nextAction := strings.TrimSpace(handshake.NextAction)
	switch strings.TrimSpace(handshake.Status) {
	case "ready":
		return webCloudRunnerHandshakeHealth{
			Status:     "ready",
			Category:   "provider_ready",
			Severity:   "info",
			Reason:     nonEmpty(reason, "ok"),
			NextAction: nonEmpty(nextAction, "继续 no-upload 复核；handshake ready 不代表批准上传或远端执行"),
		}
	case "blocked":
		return webCloudRunnerHandshakeHealth{
			Status:     "blocked",
			Category:   "readiness_gate",
			Severity:   "blocked",
			Reason:     nonEmpty(reason, "not_configured"),
			NextAction: nonEmpty(nextAction, "补齐 cloud runner 元信息和 required env 后重试"),
		}
	case "unavailable":
		switch reason {
		case "auth_missing":
			return webCloudRunnerHandshakeHealth{Status: "blocked", Category: "credential", Severity: "blocked", Reason: reason, NextAction: nonEmpty(nextAction, "检查本机 required env 是否存在且 provider 侧权限有效")}
		case "capacity_unavailable":
			return webCloudRunnerHandshakeHealth{Status: "review", Category: "provider_capacity", Severity: "review", Reason: reason, NextAction: nonEmpty(nextAction, "稍后重试，或检查 provider 容量和配额")}
		case "timeout":
			return webCloudRunnerHandshakeHealth{Status: "review", Category: "network_timeout", Severity: "review", Reason: reason, NextAction: nonEmpty(nextAction, "检查 endpoint 网络连通性或缩短 provider 链路后重试")}
		case "invalid_response":
			return webCloudRunnerHandshakeHealth{Status: "blocked", Category: "protocol_mismatch", Severity: "blocked", Reason: reason, NextAction: nonEmpty(nextAction, "确认 provider handshake 响应符合 cloud-handshake.v1")}
		default:
			return webCloudRunnerHandshakeHealth{Status: "review", Category: "provider_error", Severity: "review", Reason: nonEmpty(reason, "provider_error"), NextAction: nonEmpty(nextAction, "检查 provider endpoint 后重试 no-upload handshake")}
		}
	default:
		return webCloudRunnerHandshakeHealth{}
	}
}

func webCloudRunnerHandshakeHealthAuditMap(health webCloudRunnerHandshakeHealth) map[string]any {
	if strings.TrimSpace(health.Status) == "" {
		return nil
	}
	out := map[string]any{}
	for key, value := range map[string]string{
		"status":      health.Status,
		"category":    health.Category,
		"severity":    health.Severity,
		"reason":      health.Reason,
		"next_action": health.NextAction,
	} {
		if text := strings.TrimSpace(value); text != "" {
			out[key] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
		}
	}
	return out
}

func webCloudRunnerHandshakeHealthAuditFromAny(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"status", "category", "severity", "reason", "next_action"} {
		copyAuditString(out, data, key, 220)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func copyCloudRunnerHandshakeAudit(out map[string]any, handshake *config.CloudRunnerHandshakeResult) {
	if out == nil || handshake == nil {
		return
	}
	if text := strings.TrimSpace(handshake.Status); text != "" {
		out["handshake_status"] = truncateForWebEvent(webRuntimeLogMessage(text), 80)
	}
	if text := strings.TrimSpace(handshake.Reason); text != "" {
		out["handshake_reason"] = truncateForWebEvent(webRuntimeLogMessage(text), 120)
	}
	if capabilities := webAuditStringList(handshake.Capabilities, webAuditValidationLimit, 120); len(capabilities) > 0 {
		out["handshake_capabilities"] = capabilities
	}
	if text := strings.TrimSpace(handshake.Message); text != "" {
		out["handshake_message"] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
	}
	if text := strings.TrimSpace(handshake.NextAction); text != "" {
		out["handshake_next_action"] = truncateForWebEvent(webRuntimeLogMessage(text), 220)
	}
}

func firstNonEmptyString(values []string, fallback string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return fallback
}

func copyCloudRunnerHandshakeAuditFromMap(out map[string]any, handshake map[string]any) {
	if out == nil || len(handshake) == 0 {
		return
	}
	for source, target := range map[string]string{
		"status":      "handshake_status",
		"reason":      "handshake_reason",
		"message":     "handshake_message",
		"next_action": "handshake_next_action",
	} {
		if value := strings.TrimSpace(webAuditSafeString(handshake[source], 220)); value != "" {
			out[target] = truncateForWebEvent(webRuntimeLogMessage(value), 220)
		}
	}
	if capabilities := webAuditStringList(handshake["capabilities"], webAuditValidationLimit, 120); len(capabilities) > 0 {
		out["handshake_capabilities"] = capabilities
	}
}

func webCloudRunnerReadinessGateStatus(status string) string {
	switch strings.TrimSpace(status) {
	case "not_configured":
		return "skipped"
	case "blocked":
		return "blocked"
	case "dry_run_ready":
		return "ready"
	default:
		return ""
	}
}

func addDegradation(plan *webCapabilityPlan, capability, status, reason, impact, nextAction string) {
	if plan == nil {
		return
	}
	deg := webCapabilityDegradation{
		Capability: strings.TrimSpace(capability),
		Status:     strings.TrimSpace(status),
		Reason:     strings.TrimSpace(reason),
		Impact:     strings.TrimSpace(impact),
		NextAction: strings.TrimSpace(nextAction),
	}
	if deg.Capability == "" {
		return
	}
	if deg.Status == "" {
		deg.Status = "unavailable"
	}
	if deg.Reason == "" {
		deg.Reason = "capability is unavailable"
	}
	plan.Degradations = append(plan.Degradations, deg)
	if deg.Reason != "" {
		plan.Warnings = append(plan.Warnings, deg.Capability+": "+deg.Reason)
	}
}

func githubNextAction(state string) string {
	switch state {
	case "gh_missing":
		return "安装 GitHub CLI 或使用手动 PR URL"
	case "auth_missing":
		return "运行 gh auth login 后重试"
	case "no_remote":
		return "配置 Git origin remote 后重试"
	case "non_github_remote":
		return "切换到 GitHub remote 或跳过 GitHub 能力"
	case "not_git":
		return "在 Git 仓库工作区中重试"
	default:
		return "查看 GitHub 状态并按提示修复"
	}
}

func mapBoolMode(ok bool, trueValue, falseValue string) string {
	if ok {
		return trueValue
	}
	return falseValue
}

func planTextContainsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		needle = strings.ToLower(strings.TrimSpace(needle))
		if needle != "" && strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func nonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func uniqueStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(in))
	for _, value := range in {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

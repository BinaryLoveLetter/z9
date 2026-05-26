package app

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/git"
	"github.com/alaric-ai/alaric/internal/types"
)

type webCapabilityPlan struct {
	Version     int                          `json:"version"`
	TaskKind    string                       `json:"task_kind"`
	Confidence  string                       `json:"confidence"`
	Tools       []webCapabilityPlanTool      `json:"tools"`
	Evidence    []string                     `json:"evidence"`
	Approvals   []string                     `json:"approvals,omitempty"`
	Warnings    []string                     `json:"warnings,omitempty"`
	Status      webCapabilityPlanStatus      `json:"status"`
	Environment webCapabilityPlanEnvironment `json:"environment"`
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
}

func (s *webServer) handleCapabilityPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Message string          `json:"message"`
		Images  []webStartImage `json:"images,omitempty"`
	}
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
			plan.Warnings = append(plan.Warnings, "GitHub capability is requested but not available: "+ctx.githubStatus.Message)
		}
	}
	if needsDesktop {
		plan.Approvals = append(plan.Approvals, "desktop_input")
		if !ctx.desktop.Available {
			plan.Warnings = append(plan.Warnings, "Desktop capability is requested but not available: "+ctx.desktop.Error)
		}
	}
	if needsVision && !ctx.vision.SupportsImages {
		plan.Warnings = append(plan.Warnings, "Vision capability is requested but semantic image understanding is not configured.")
	}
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

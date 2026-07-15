package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// 验证命令常量（避免重复硬编码）
const (
	cmdGoTestShort   = "go test -short -count=1 ./..."
	cmdFrontendLint  = "cd frontend && npm run lint"
	cmdFrontendTest  = "cd frontend && npm test"
	cmdFrontendBuild = "cd frontend && npm run build:embed"
	cmdGitDiffCheck  = "git diff --check"
	cmdDevWebCheck   = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly"
)

// 验证检查数量限制
const (
	maxValidationChecks    = 8
	maxAuditFieldLength    = 220
	maxRecentContextLength = 180
)

type validationRecommendation struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Command string `json:"command,omitempty"`
	Reason  string `json:"reason"`
}

type validationStrategy struct {
	Intent string                     `json:"intent"`
	Checks []validationRecommendation `json:"checks"`
}

func webExecutionSummaryEvent(metadata map[string]any) map[string]any {
	if len(metadata) == 0 {
		return nil
	}
	intentPayload, _ := metadata["task_intent"].(map[string]any)
	validationPayload, _ := metadata["validation_strategy"].(map[string]any)
	if len(intentPayload) == 0 && len(validationPayload) == 0 {
		return nil
	}
	data := map[string]any{}
	if len(intentPayload) > 0 {
		kind := strings.TrimSpace(fmt.Sprint(intentPayload["kind"]))
		if kind != "" {
			data["intent"] = kind
			data["intent_label"] = taskIntentLabel(kind)
		}
		confidence := strings.TrimSpace(fmt.Sprint(intentPayload["confidence"]))
		if confidence != "" {
			data["confidence"] = confidence
		}
	}
	if checks, ok := validationPayload["checks"].([]map[string]any); ok {
		data["checks"] = executionSummaryChecks(checks)
	} else if checks, ok := validationPayload["checks"].([]any); ok {
		data["checks"] = executionSummaryAnyChecks(checks)
	}
	if len(data) == 0 {
		return nil
	}
	return map[string]any{"event": "execution_summary", "data": data}
}

func webExecutionPlanEvent(metadata map[string]any) map[string]any {
	if len(metadata) == 0 {
		return nil
	}
	data := map[string]any{"schema_version": 1}
	intentPayload, _ := metadata["task_intent"].(map[string]any)
	if kind := webAuditSafeString(intentPayload["kind"], 80); kind != "" {
		data["intent"] = kind
		data["intent_label"] = taskIntentLabel(kind)
	}
	if confidence := webAuditSafeString(intentPayload["confidence"], 40); confidence != "" {
		data["confidence"] = confidence
	}
	loop, _ := metadata["execution_loop"].(map[string]any)
	if mode := webAuditSafeString(loop["mode"], 80); mode != "" {
		data["execution_mode"] = mode
	}
	if retry, ok := webFinalReportInt(loop["max_retries"]); ok {
		data["max_retries"] = retry
	}
	if checks := webExecutionPlanValidationChecks(metadata["validation_strategy"]); len(checks) > 0 {
		data["validation_checks"] = checks
	}
	if runner := webRunnerPlanFromAny(metadata["runner_plan"]); len(runner) > 0 {
		data["runner_plan"] = runner
	}
	if recent := webAuditMap(metadata["recent_run_context"]); len(recent) > 0 {
		data["recent_run_context"] = webExecutionPlanRecentRunContext(recent)
	}
	quality := webExecutionPlanQuality(data)
	if len(quality) > 0 {
		data["quality_checks"] = quality
	}
	if len(data) <= 1 {
		return nil
	}
	return map[string]any{"event": "execution_plan", "data": data}
}

func webExecutionPlanValidationChecks(raw any) []map[string]any {
	strategy := webAuditMap(raw)
	items := webAuditMapList(strategy["checks"])
	out := make([]map[string]any, 0, min(len(items), maxValidationChecks))
	for _, item := range items {
		if len(out) >= maxValidationChecks {
			break
		}
		safe := map[string]any{}
		for _, key := range []string{"id", "title", "command", "reason"} {
			copyAuditString(safe, item, key, maxAuditFieldLength)
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webExecutionPlanRecentRunContext(raw map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"run_id", "status", "summary", "validation_status", "next_step"} {
		copyAuditString(out, raw, key, maxRecentContextLength)
	}
	if failure := webAuditValidationFailure(raw["validation_failure"]); len(failure) > 0 {
		out["validation_failure"] = failure
	}
	return out
}

func webExecutionPlanQuality(data map[string]any) []map[string]any {
	checks := []struct {
		id     string
		ok     bool
		reason string
	}{
		{"intent_detected", strings.TrimSpace(fmt.Sprint(data["intent"])) != "", "task intent is available"},
		{"validation_planned", len(webAuditMapList(data["validation_checks"])) > 0, "validation strategy has at least one check"},
		{"runner_selected", len(webAuditMap(data["runner_plan"])) > 0, "runner plan is available"},
		{"recent_context_checked", true, "recent run context was checked"},
	}
	out := make([]map[string]any, 0, len(checks))
	for _, check := range checks {
		status := "passed"
		if !check.ok {
			status = "missing"
		}
		out = append(out, map[string]any{
			"id":     check.id,
			"status": status,
			"reason": check.reason,
		})
	}
	return out
}

func taskIntentLabel(kind string) string {
	switch taskIntentKind(kind) {
	case taskIntentDebug:
		return "调试修复"
	case taskIntentUI:
		return "界面验证"
	case taskIntentValidate:
		return "验证构建"
	case taskIntentDocument:
		return "文档"
	case taskIntentPR:
		return "提交流程"
	case taskIntentRegress:
		return "综合回归"
	case taskIntentResearch:
		return "深度研究"
	case taskIntentCode:
		return "代码修改"
	case taskIntentQuestion:
		return "问题咨询"
	case taskIntentCommand:
		return "命令"
	default:
		return "常规任务"
	}
}

func executionSummaryChecks(checks []map[string]any) []map[string]any {
	if len(checks) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(checks))
	for _, check := range checks {
		id := strings.TrimSpace(fmt.Sprint(check["id"]))
		title := strings.TrimSpace(fmt.Sprint(check["title"]))
		if id == "" && title == "" {
			continue
		}
		out = append(out, map[string]any{
			"id":    id,
			"title": title,
		})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func executionSummaryAnyChecks(checks []any) []map[string]any {
	if len(checks) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(checks))
	for _, item := range checks {
		check, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id := strings.TrimSpace(fmt.Sprint(check["id"]))
		title := strings.TrimSpace(fmt.Sprint(check["title"]))
		if id == "" && title == "" {
			continue
		}
		out = append(out, map[string]any{
			"id":    id,
			"title": title,
		})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func inferValidationStrategy(intent taskIntent, files []string) validationStrategy {
	strategy := validationStrategy{Intent: string(intent.Kind)}
	add := func(id, title, command, reason string) {
		for _, existing := range strategy.Checks {
			if existing.ID == id {
				return
			}
		}
		strategy.Checks = append(strategy.Checks, validationRecommendation{
			ID:      id,
			Title:   title,
			Command: command,
			Reason:  reason,
		})
	}

	hasGo := hasFileExt(files, ".go")
	hasFrontend := hasFrontendValidationFile(files)
	hasFrontendSource := hasAnyFilePrefixExt(files, "frontend/src/", ".ts", ".tsx")
	hasEmbed := hasAnyFilePrefix(files, "internal/app/dist/")
	hasScript := hasAnyFilePrefix(files, "scripts/")
	hasDocs := hasFileExt(files, ".md", ".mdx", ".txt")
	hasConfig := hasFileExt(files, ".toml", ".yaml", ".yml", ".json") || hasAnyFileBase(files, "go.mod", "go.sum", "package.json", "package-lock.json")

	switch intent.Kind {
	case taskIntentResearch:
		return strategy
	case taskIntentRegress:
		add("regression-preflight", "Regression preflight", ".\\scripts\\regression-preflight.ps1", "性能与架构稳定性任务建议复跑综合回归入口")
	case taskIntentValidate:
		add("go-test-short", "Go short tests", cmdGoTestShort, "用户请求验证或构建")
		add("frontend-lint", "Frontend lint", cmdFrontendLint, "用户请求验证或构建")
		add("frontend-build", "Frontend build", cmdFrontendBuild, "用户请求验证或构建")
	case taskIntentUI:
		add("frontend-lint", "Frontend lint", cmdFrontendLint, "UI/前端任务需要 lint")
		add("frontend-build", "Frontend build", cmdFrontendBuild, "UI/前端任务需要构建")
		add("web-vision-smoke", "Web vision smoke", "", "UI/视觉任务建议截图分析")
	case taskIntentDebug, taskIntentCode:
		if hasGo && len(files) > 0 {
			add("go-test-short", "Go changed package tests", goChangedPackageTestCommand(files), "Go 文件变更，按 diff package 运行最小测试")
		} else if hasGo || len(files) == 0 {
			add("go-test-short", "Go short tests", cmdGoTestShort, "代码修改或修复建议先跑快速 Go 测试")
		}
		if hasFrontend || len(files) == 0 {
			add("frontend-lint", "Frontend lint", cmdFrontendLint, "前端相关修改建议 lint")
			if hasFrontendSource || len(files) == 0 {
				add("frontend-test", "Frontend unit tests", cmdFrontendTest, "前端源码变更建议运行单元测试")
			}
			add("frontend-build", "Frontend build", cmdFrontendBuild, "前端相关修改建议同步 embed 构建")
		}
	case taskIntentDocument:
		add("git-diff-check", "Git diff check", cmdGitDiffCheck, "文档改动需要检查 diff 格式")
		add("secret-scan", "Secret scan", "", "文档改动需要检查是否误写敏感值")
	case taskIntentPR:
		add("git-diff-check", "Git diff check", cmdGitDiffCheck, "提交或 PR 前需要检查 diff")
		add("secret-scan", "Secret scan", "", "提交或 PR 前需要检查敏感值")
	default:
		if hasGo {
			add("go-test-short", "Go changed package tests", goChangedPackageTestCommand(files), "Go 文件变更，按 diff package 运行最小测试")
		}
		if hasFrontend {
			add("frontend-lint", "Frontend lint", cmdFrontendLint, "前端文件变更")
			if hasFrontendSource {
				add("frontend-test", "Frontend unit tests", cmdFrontendTest, "前端源码变更")
			}
			add("frontend-build", "Frontend build", cmdFrontendBuild, "前端文件变更")
		}
	}

	if hasEmbed && !hasFrontend {
		add("frontend-build", "Frontend build", cmdFrontendBuild, "嵌入式前端产物变更需要确认 build:embed")
	}
	if hasScript {
		add("dev-web-check", "Local Web startup check", cmdDevWebCheck, "脚本变更需要检查本地 Web 启动入口")
	}
	if hasConfig {
		add("git-diff-check", "Git diff check", cmdGitDiffCheck, "配置或依赖文件变更需要检查 diff")
	}
	if len(strategy.Checks) == 0 && !hasDocs {
		add("git-diff-check", "Git diff check", "git diff --check", "默认轻量检查")
	}
	return strategy
}

func goChangedPackageTestCommand(files []string) string {
	packages := goChangedPackages(files)
	if len(packages) == 0 {
		return cmdGoTestShort
	}
	return "go test -count=1 " + strings.Join(packages, " ")
}

func goChangedPackages(files []string) []string {
	seen := map[string]struct{}{}
	for _, file := range files {
		path := filepath.ToSlash(strings.TrimSpace(file))
		if path == "" || strings.ToLower(filepath.Ext(path)) != ".go" {
			continue
		}
		dir := strings.TrimSpace(pathDirSlash(path))
		if dir == "." || dir == "" {
			continue
		}
		seen["./"+dir] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for pkg := range seen {
		out = append(out, pkg)
	}
	sort.Strings(out)
	return out
}

func pathDirSlash(path string) string {
	path = filepath.ToSlash(strings.TrimSpace(path))
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		return path[:idx]
	}
	return "."
}

func hasFrontendValidationFile(files []string) bool {
	return hasAnyFilePrefixExt(files, "frontend/", ".ts", ".tsx", ".js", ".jsx", ".json", ".css", ".html")
}

func webGitChangedPaths(git webGitSummary) []string {
	paths := make([]string, 0, len(git.Files))
	for _, file := range git.Files {
		path := strings.TrimSpace(filepath.ToSlash(file.Path))
		if path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

func validationStrategyPayload(strategy validationStrategy) map[string]any {
	checks := make([]map[string]any, 0, len(strategy.Checks))
	for _, check := range strategy.Checks {
		item := map[string]any{
			"id":     check.ID,
			"title":  check.Title,
			"reason": check.Reason,
		}
		if strings.TrimSpace(check.Command) != "" {
			item["command"] = check.Command
		}
		checks = append(checks, item)
	}
	return map[string]any{
		"intent": strategy.Intent,
		"checks": checks,
	}
}

func hasFileExt(files []string, exts ...string) bool {
	wanted := map[string]struct{}{}
	for _, ext := range exts {
		wanted[strings.ToLower(ext)] = struct{}{}
	}
	for _, file := range files {
		if _, ok := wanted[strings.ToLower(filepath.Ext(file))]; ok {
			return true
		}
	}
	return false
}

func hasAnyFilePrefix(files []string, prefixes ...string) bool {
	for _, file := range files {
		path := strings.ToLower(filepath.ToSlash(file))
		for _, prefix := range prefixes {
			if strings.HasPrefix(path, strings.ToLower(prefix)) {
				return true
			}
		}
	}
	return false
}

func hasAnyFilePrefixExt(files []string, prefix string, exts ...string) bool {
	wanted := map[string]struct{}{}
	for _, ext := range exts {
		wanted[strings.ToLower(ext)] = struct{}{}
	}
	prefix = strings.ToLower(filepath.ToSlash(prefix))
	for _, file := range files {
		path := strings.ToLower(filepath.ToSlash(file))
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		if _, ok := wanted[strings.ToLower(filepath.Ext(path))]; ok {
			return true
		}
	}
	return false
}

func hasAnyFileBase(files []string, bases ...string) bool {
	want := map[string]struct{}{}
	for _, base := range bases {
		want[strings.ToLower(base)] = struct{}{}
	}
	for _, file := range files {
		if _, ok := want[strings.ToLower(filepath.Base(file))]; ok {
			return true
		}
	}
	return false
}

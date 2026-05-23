package app

import (
	"path/filepath"
	"strings"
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
	hasFrontend := hasAnyFilePrefix(files, "frontend/") || hasFileExt(files, ".ts", ".tsx", ".js", ".jsx", ".css")
	hasDocs := hasFileExt(files, ".md", ".mdx", ".txt")
	hasConfig := hasFileExt(files, ".toml", ".yaml", ".yml", ".json") || hasAnyFileBase(files, "go.mod", "go.sum", "package.json", "package-lock.json")

	switch intent.Kind {
	case taskIntentValidate:
		add("go-test-short", "Go short tests", "go test -short -count=1 ./...", "用户请求验证或构建")
		add("frontend-lint", "Frontend lint", "cd frontend && npm run lint", "用户请求验证或构建")
		add("frontend-build", "Frontend build", "cd frontend && npm run build", "用户请求验证或构建")
	case taskIntentUI:
		add("frontend-lint", "Frontend lint", "cd frontend && npm run lint", "UI/前端任务需要 lint")
		add("frontend-build", "Frontend build", "cd frontend && npm run build", "UI/前端任务需要构建")
		add("web-vision-smoke", "Web vision smoke", "", "UI/视觉任务建议截图分析")
	case taskIntentDebug, taskIntentCode:
		if hasGo || len(files) == 0 {
			add("go-test-short", "Go short tests", "go test -short -count=1 ./...", "代码修改或修复建议先跑快速 Go 测试")
		}
		if hasFrontend || len(files) == 0 {
			add("frontend-lint", "Frontend lint", "cd frontend && npm run lint", "前端相关修改建议 lint")
			add("frontend-build", "Frontend build", "cd frontend && npm run build", "前端相关修改建议构建")
		}
	case taskIntentDocument:
		add("git-diff-check", "Git diff check", "git diff --check", "文档改动需要检查 diff 格式")
		add("secret-scan", "Secret scan", "", "文档改动需要检查是否误写敏感值")
	case taskIntentPR:
		add("git-diff-check", "Git diff check", "git diff --check", "提交或 PR 前需要检查 diff")
		add("secret-scan", "Secret scan", "", "提交或 PR 前需要检查敏感值")
	default:
		if hasGo {
			add("go-test-short", "Go short tests", "go test -short -count=1 ./...", "Go 文件变更")
		}
		if hasFrontend {
			add("frontend-lint", "Frontend lint", "cd frontend && npm run lint", "前端文件变更")
			add("frontend-build", "Frontend build", "cd frontend && npm run build", "前端文件变更")
		}
	}

	if hasConfig {
		add("git-diff-check", "Git diff check", "git diff --check", "配置或依赖文件变更需要检查 diff")
	}
	if len(strategy.Checks) == 0 && !hasDocs {
		add("git-diff-check", "Git diff check", "git diff --check", "默认轻量检查")
	}
	return strategy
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

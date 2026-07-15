package app

import (
	"strings"
)

// 置信度常量
const (
	confidenceLow    = "low"
	confidenceMedium = "medium"
	confidenceHigh   = "high"
)

// 信号数量阈值
const (
	signalThresholdLow  = 0 // 0 个信号 → low 置信度
	signalThresholdHigh = 3 // 3+ 个信号 → high 置信度
)

// 信号词表（统一定义，避免重复）
var (
	uiTerms       = []string{"截图", "屏幕", "页面", "界面", "样式", "布局", "白屏", "错位", "视觉", "前端", "mobile", "desktop"}
	validateTerms = []string{"测试", "构建", "lint", "build", "go test", "npm run build", "check"}
	regressTerms  = []string{"回归", "综合回归", "预检", "preflight", "regression", "性能", "架构稳定", "architecture", "performance"}
	researchTerms = []string{
		"调研", "市场研究", "竞品", "账号分析", "博主分析", "受众群体", "用户画像",
		"整体作品", "下一条视频", "内容策略", "research", "creator analysis", "audience analysis",
	}
	debugTerms    = []string{"修复", "排查", "报错", "错误", "失败", "崩溃", "bug", "debug", "问题", "异常"}
	documentTerms = []string{"文档", "说明", "readme", "docs", "markdown"}
	prTerms       = []string{"提交", "commit", "pr", "pull request", "创建 pr"}
	changeTerms   = []string{"改", "实现", "优化", "添加", "新增", "调整", "重构", "更新"}
)

type taskIntentKind string

const (
	taskIntentGeneral  taskIntentKind = "general"
	taskIntentQuestion taskIntentKind = "question"
	taskIntentCode     taskIntentKind = "code_change"
	taskIntentDebug    taskIntentKind = "debug_fix"
	taskIntentUI       taskIntentKind = "ui_verify"
	taskIntentValidate taskIntentKind = "test_build"
	taskIntentDocument taskIntentKind = "document"
	taskIntentPR       taskIntentKind = "pr_prep"
	taskIntentCommand  taskIntentKind = "command"
	taskIntentRegress  taskIntentKind = "regression_preflight"
	taskIntentResearch taskIntentKind = "research"
)

type taskIntent struct {
	Kind       taskIntentKind
	Confidence string
	Reason     string
}

func inferWebTaskIntent(input string, imageCount int) taskIntent {
	trimmed := strings.TrimSpace(input)
	lower := strings.ToLower(trimmed)
	signals := []string{}

	appendSignal := func(cond bool, label string) {
		if cond {
			signals = append(signals, label)
		}
	}

	if trimmed == "" {
		return taskIntent{Kind: taskIntentGeneral, Confidence: "low", Reason: "empty input"}
	}

	if strings.HasPrefix(trimmed, "/") {
		cmd := firstToken(lower)
		switch cmd {
		case "/goal", "/ship", "/commit", "/apply":
			appendSignal(true, "workflow command")
			return buildTaskIntent(taskIntentCode, signals, "workflow command")
		case "/review":
			appendSignal(true, "review command")
			return buildTaskIntent(taskIntentPR, signals, "review command")
		case "/doctor", "/status", "/help":
			appendSignal(true, "diagnostic command")
			return buildTaskIntent(taskIntentQuestion, signals, "diagnostic command")
		default:
			appendSignal(true, "slash command")
			return buildTaskIntent(taskIntentCommand, signals, "slash command")
		}
	}

	appendSignal(imageCount > 0, "has images")
	appendSignal(hasAny(lower, uiTerms...), "ui terms")
	appendSignal(hasAny(lower, validateTerms...), "validation terms")
	appendSignal(hasAny(lower, regressTerms...), "regression terms")
	appendSignal(hasAny(lower, researchTerms...), "research terms")
	appendSignal(hasAny(lower, debugTerms...), "debug terms")
	appendSignal(hasAny(lower, documentTerms...), "document terms")
	appendSignal(hasAny(lower, prTerms...), "pr terms")
	appendSignal(hasAny(lower, changeTerms...), "change terms")
	appendSignal(hasQuestion(lower), "question mark")

	switch {
	case containsAny(lower, regressTerms...):
		return buildTaskIntent(taskIntentRegress, signals, "regression terms")
	case containsAny(lower, researchTerms...):
		return buildTaskIntent(taskIntentResearch, signals, "research terms")
	case hasQuestion(lower) && !containsAny(lower, debugTerms...) && !containsAny(lower, changeTerms...):
		return buildTaskIntent(taskIntentQuestion, signals, "question form")
	case containsAny(lower, debugTerms...):
		return buildTaskIntent(taskIntentDebug, signals, "debug terms")
	case containsAny(lower, uiTerms...) || (imageCount > 0 && hasAny(lower, "看", "检查", "分析", "验证")):
		return buildTaskIntent(taskIntentUI, signals, "ui or vision terms")
	case containsAny(lower, validateTerms...):
		return buildTaskIntent(taskIntentValidate, signals, "validation terms")
	case containsAny(lower, documentTerms...):
		return buildTaskIntent(taskIntentDocument, signals, "document terms")
	case containsAny(lower, prTerms...):
		return buildTaskIntent(taskIntentPR, signals, "pr terms")
	case containsAny(lower, changeTerms...):
		return buildTaskIntent(taskIntentCode, signals, "change terms")
	default:
		return buildTaskIntent(taskIntentGeneral, signals, "general task")
	}
}

func buildTaskIntent(kind taskIntentKind, signals []string, reason string) taskIntent {
	confidence := confidenceMedium
	if len(signals) == signalThresholdLow {
		confidence = confidenceLow
	} else if len(signals) >= signalThresholdHigh {
		confidence = confidenceHigh
	}
	return taskIntent{
		Kind:       kind,
		Confidence: confidence,
		Reason:     reason,
	}
}

func firstToken(text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func containsAny(text string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(text, strings.ToLower(term)) {
			return true
		}
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func hasAny(text string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(text, strings.ToLower(term)) || strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func hasQuestion(text string) bool {
	if strings.Contains(text, "?") || strings.Contains(text, "？") {
		return true
	}
	questionTerms := []string{"为什么", "怎么", "如何", "是什么", "能否", "是否", "请问", "help"}
	for _, term := range questionTerms {
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}

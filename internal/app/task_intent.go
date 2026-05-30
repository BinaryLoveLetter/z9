package app

import (
	"strings"
)

type taskIntentKind string

const (
	taskIntentGeneral  taskIntentKind = "general"
	taskIntentChat     taskIntentKind = "chat"          // 聊天消息
	taskIntentQuestion taskIntentKind = "question"
	taskIntentCode     taskIntentKind = "code_change"
	taskIntentDebug    taskIntentKind = "debug_fix"
	taskIntentUI       taskIntentKind = "ui_verify"
	taskIntentValidate taskIntentKind = "test_build"
	taskIntentDocument taskIntentKind = "document"
	taskIntentPR       taskIntentKind = "pr_prep"
	taskIntentCommand  taskIntentKind = "command"
	taskIntentRegress  taskIntentKind = "regression_preflight"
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

	// 检测聊天消息（问候、闲聊）
	if isChatMessage(lower) {
		return taskIntent{Kind: taskIntentChat, Confidence: "high", Reason: "chat message"}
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
	appendSignal(hasAny(lower, "截图", "屏幕", "页面", "界面", "样式", "布局", "白屏", "错位", "视觉", "前端", "mobile", "desktop"), "ui terms")
	appendSignal(hasAny(lower, "测试", "构建", "lint", "build", "go test", "npm run build", "check"), "validation terms")
	appendSignal(hasAny(lower, "回归", "综合回归", "预检", "preflight", "regression", "性能", "架构稳定", "architecture", "performance"), "regression terms")
	appendSignal(hasAny(lower, "修复", "排查", "报错", "错误", "失败", "崩溃", "bug", "debug", "问题", "异常"), "debug terms")
	appendSignal(hasAny(lower, "文档", "说明", "readme", "docs", "markdown"), "document terms")
	appendSignal(hasAny(lower, "提交", "commit", "pr", "pull request", "创建 pr"), "pr terms")
	appendSignal(hasAny(lower, "改", "实现", "优化", "添加", "新增", "调整", "重构", "更新"), "change terms")
	appendSignal(hasQuestion(lower), "question mark")

	switch {
	case containsAny(lower, "回归", "综合回归", "预检", "preflight", "regression", "性能", "架构稳定", "architecture", "performance"):
		return buildTaskIntent(taskIntentRegress, signals, "regression terms")
	case hasQuestion(lower) && !containsAny(lower, "修复", "排查", "报错", "错误", "失败", "崩溃", "bug", "debug", "问题", "异常", "改", "实现", "优化", "添加", "新增", "调整", "重构", "更新"):
		return buildTaskIntent(taskIntentQuestion, signals, "question form")
	case containsAny(lower, "修复", "排查", "报错", "错误", "失败", "崩溃", "bug", "debug", "问题", "异常"):
		return buildTaskIntent(taskIntentDebug, signals, "debug terms")
	case containsAny(lower, "截图", "屏幕", "页面", "界面", "样式", "布局", "白屏", "错位", "视觉", "前端", "mobile", "desktop") || (imageCount > 0 && hasAny(lower, "看", "检查", "分析", "验证")):
		return buildTaskIntent(taskIntentUI, signals, "ui or vision terms")
	case containsAny(lower, "测试", "构建", "lint", "build") || strings.Contains(lower, "go test") || strings.Contains(lower, "npm run build"):
		return buildTaskIntent(taskIntentValidate, signals, "validation terms")
	case containsAny(lower, "文档", "说明", "readme", "docs", "markdown"):
		return buildTaskIntent(taskIntentDocument, signals, "document terms")
	case containsAny(lower, "提交", "commit", "pr", "pull request", "创建 pr"):
		return buildTaskIntent(taskIntentPR, signals, "pr terms")
	case containsAny(lower, "改", "实现", "优化", "添加", "新增", "调整", "重构", "更新"):
		return buildTaskIntent(taskIntentCode, signals, "change terms")
	default:
		return buildTaskIntent(taskIntentGeneral, signals, "general task")
	}
}

func buildTaskIntent(kind taskIntentKind, signals []string, reason string) taskIntent {
	confidence := "medium"
	if len(signals) == 0 {
		confidence = "low"
	} else if len(signals) >= 3 {
		confidence = "high"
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

// isChatMessage 检测是否是聊天消息（问候、闲聊、能力询问）
func isChatMessage(text string) bool {
	// 问候语
	greetings := []string{
		"你好", "您好", "嗨", "hi", "hello", "hey",
		"早上好", "下午好", "晚上好", "早安", "晚安",
		"在吗", "在不在", "有人吗",
	}
	for _, g := range greetings {
		if text == g || text == g+"!" || text == g+"！" || text == g+"~" || text == g+"～" {
			return true
		}
	}

	// 能力询问（不应该触发任务执行）
	capabilityQuestions := []string{
		"你能做什么", "你可以做什么", "你有什么功能", "你擅长什么",
		"你会什么", "你能帮我什么", "你的能力",
		"what can you do", "what are you capable of",
		"how can you help", "what do you do",
	}
	for _, q := range capabilityQuestions {
		if strings.Contains(text, q) {
			return true
		}
	}

	// 简单问题（包含疑问词但没有任务动词）
	questionWords := []string{"是什么", "什么是", "怎么", "如何", "为什么", "能不能", "可以吗"}
	hasQuestionWord := false
	for _, qw := range questionWords {
		if strings.Contains(text, qw) {
			hasQuestionWord = true
			break
		}
	}
	if hasQuestionWord {
		// 检查是否有明确的任务动词
		taskVerbs := []string{"帮我", "请", "修复", "添加", "删除", "优化", "创建", "修改", "实现", "写", "改"}
		hasTaskVerb := false
		for _, tv := range taskVerbs {
			if strings.Contains(text, tv) {
				hasTaskVerb = true
				break
			}
		}
		if !hasTaskVerb {
			return true
		}
	}

	// 简短闲聊（长度小于10且没有任务关键词）
	if len([]rune(text)) < 10 {
		taskKeywords := []string{
			"帮我", "请", "修复", "添加", "删除", "优化", "创建", "修改", "实现",
			"写", "改", "弄", "搞", "搞个", "写个",
			"bug", "fix", "add", "create", "implement", "write",
		}
		hasTaskKeyword := false
		for _, kw := range taskKeywords {
			if strings.Contains(text, kw) {
				hasTaskKeyword = true
				break
			}
		}
		if !hasTaskKeyword {
			return true
		}
	}

	return false
}

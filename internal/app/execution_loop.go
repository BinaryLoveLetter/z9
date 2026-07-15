package app

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/types"
)

type executionLoopProfile struct {
	Enabled     bool
	Mode        string
	MaxRetries  int
	Steps       []string
	FinalReport []string
}

func executionLoopForIntent(intent taskIntent) executionLoopProfile {
	switch intent.Kind {
	case taskIntentResearch:
		return executionLoopProfile{
			Enabled:    true,
			Mode:       "deep_research",
			MaxRetries: 1,
			Steps: []string{
				"先拆分研究问题和完成契约，再自主选择真实可用的数据来源。",
				"用读取工具取得可观察证据；搜索线索、占位结果、失败页面和验证页不算证据。",
				"明确分开事实、推断和缺失数据，账号分析需要达到作品样本深度。",
				"最终调用 research_report_submit；若契约仍有缺口，只补齐缺口并最多续跑 1 次。",
			},
			FinalReport: []string{
				"说明覆盖范围、有效来源和样本数量。",
				"区分可观察事实、基于证据的推断和仍缺失的数据。",
				"给出有依据的可执行建议；账号分析包含下一条内容建议。",
			},
		}
	case taskIntentRegress:
		return executionLoopProfile{
			Enabled:    true,
			Mode:       "regression_preflight",
			MaxRetries: 0,
			Steps: []string{
				"运行推荐的综合回归入口，优先确认当前工程状态。",
				"不要主动修改代码，除非回归失败且用户明确要求修复。",
				"提取失败命令、失败阶段和最小后续动作。",
			},
			FinalReport: []string{
				"说明综合回归覆盖了哪些范围。",
				"说明通过或失败的具体结果。",
				"失败时列出下一步最小修复入口。",
			},
		}
	case taskIntentCode, taskIntentDebug, taskIntentUI:
		return executionLoopProfile{
			Enabled:    true,
			Mode:       "change_verify_retry",
			MaxRetries: 1,
			Steps: []string{
				"先读取相关上下文和文件，不要直接猜测接口或业务行为。",
				"做最小必要改动，避免无关重构。",
				"根据任务类型和变更范围运行建议验证。",
				"如果验证失败，基于错误摘要最多重试修复 1 次。",
			},
			FinalReport: []string{
				"说明修改了什么。",
				"说明运行了哪些验证以及结果。",
				"列出仍未完成或需要人工确认的事项。",
			},
		}
	case taskIntentValidate:
		return executionLoopProfile{
			Enabled:    true,
			Mode:       "validate_summarize",
			MaxRetries: 0,
			Steps: []string{
				"按建议验证策略运行检查。",
				"不要主动修改代码，除非用户明确要求修复。",
				"提取失败命令和关键错误摘要。",
			},
			FinalReport: []string{
				"说明验证范围和结果。",
				"失败时列出最可能的修复入口。",
			},
		}
	default:
		return executionLoopProfile{}
	}
}

func executionLoopPayload(profile executionLoopProfile) map[string]any {
	if !profile.Enabled {
		return nil
	}
	return map[string]any{
		"mode":         profile.Mode,
		"max_retries":  profile.MaxRetries,
		"steps":        append([]string(nil), profile.Steps...),
		"final_report": append([]string(nil), profile.FinalReport...),
	}
}

func appendExecutionLoopSystemMessage(messages []types.Message, profile executionLoopProfile, strategy validationStrategy) []types.Message {
	if !profile.Enabled {
		return messages
	}
	var b strings.Builder
	b.WriteString("[Alaric execution loop]\n")
	b.WriteString("Follow this internal execution loop for this task. Keep user-facing output concise.\n")
	for i, step := range profile.Steps {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, step))
	}
	if len(strategy.Checks) > 0 {
		b.WriteString("\nRecommended validation checks:\n")
		for _, check := range strategy.Checks {
			label := strings.TrimSpace(check.Title)
			if label == "" {
				label = check.ID
			}
			if cmd := strings.TrimSpace(check.Command); cmd != "" {
				b.WriteString(fmt.Sprintf("- %s: %s\n", label, cmd))
			} else {
				b.WriteString(fmt.Sprintf("- %s\n", label))
			}
		}
	}
	if len(profile.FinalReport) > 0 {
		b.WriteString("\nFinal response must include:\n")
		for _, item := range profile.FinalReport {
			b.WriteString("- " + item + "\n")
		}
	}
	return append([]types.Message{{
		Role:  types.RoleSystem,
		Parts: []types.ContentPart{types.TextContent{Text: b.String()}},
	}}, messages...)
}

func webExecutionLoopEvent(metadata map[string]any) map[string]any {
	if len(metadata) == 0 {
		return nil
	}
	loop, _ := metadata["execution_loop"].(map[string]any)
	if len(loop) == 0 {
		return nil
	}
	return map[string]any{"event": "execution_loop", "data": loop}
}

func shouldRetryExecutionLoop(metadata map[string]any, attempt int, checklist release.Checklist) bool {
	if attempt < 1 || len(metadata) == 0 {
		return false
	}
	loop, _ := metadata["execution_loop"].(map[string]any)
	if len(loop) == 0 {
		return false
	}
	maxRetries := 0
	switch v := loop["max_retries"].(type) {
	case int:
		maxRetries = v
	case float64:
		maxRetries = int(v)
	}
	return attempt <= maxRetries && checklist.Counts()[release.StatusFailed] > 0
}

func executionLoopRetryMessage(attempt int, checklist release.Checklist) types.Message {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("[Alaric execution loop retry %d]\n", attempt))
	b.WriteString("Automatic validation failed. Use the failure summary below to make the smallest corrective change, then stop for validation again.\n")
	for _, run := range checklist.Runs {
		if run.Status != release.StatusFailed {
			continue
		}
		label := strings.TrimSpace(run.Definition.Title)
		if label == "" {
			label = run.Definition.ID
		}
		b.WriteString("- " + label + " failed")
		if summary := strings.TrimSpace(run.Summary); summary != "" {
			b.WriteString(": " + summary)
		}
		b.WriteString("\n")
	}
	return types.Message{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: b.String()}},
	}
}

func webExecutionRetryEvent(attempt int, checklist release.Checklist) map[string]any {
	if attempt <= 0 {
		return nil
	}
	failed := 0
	for _, run := range checklist.Runs {
		if run.Status == release.StatusFailed {
			failed++
		}
	}
	return map[string]any{
		"event": "execution_retry",
		"data": map[string]any{
			"attempt": attempt,
			"failed":  failed,
		},
	}
}

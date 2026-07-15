package goal

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

const (
	// DefaultMaxIterations 是显式完成契约未设置上限时的安全默认值。
	DefaultMaxIterations = 3
	// MaxAutoIterations 防止错误配置造成失控的自动迭代。
	MaxAutoIterations = 20
)

// RubricItem 评分规则条目
type RubricItem struct {
	Criterion     string  `json:"criterion"`
	Weight        float64 `json:"weight"`
	PassThreshold float64 `json:"pass_threshold"`
}

// Gap 评估缺口
type Gap struct {
	Criterion string  `json:"criterion"`
	Score     float64 `json:"score"`
	Required  float64 `json:"required"`
	Message   string  `json:"message"`
}

// EvaluationResult 评估结果
type EvaluationResult struct {
	Score            float64   `json:"score"`
	Passed           bool      `json:"passed"`
	Gaps             []Gap     `json:"gaps,omitempty"`
	SuggestedActions []string  `json:"suggested_actions,omitempty"`
	EvaluatedAt      time.Time `json:"evaluated_at"`
}

// SetOutcome 设置验收标准和评分规则
func (g *Goal) SetOutcome(outcomeDescription string, rubric []RubricItem, maxIterations int) error {
	if maxIterations < 0 {
		return fmt.Errorf("max_iterations cannot be negative")
	}
	if maxIterations > MaxAutoIterations {
		return fmt.Errorf("max_iterations cannot exceed %d", MaxAutoIterations)
	}
	for _, item := range rubric {
		if !supportedRubricCriterion(item.Criterion) {
			return fmt.Errorf("unsupported rubric criterion: %s", item.Criterion)
		}
		if item.Weight <= 0 {
			return fmt.Errorf("rubric weight must be greater than zero")
		}
		if item.PassThreshold <= 0 || item.PassThreshold > 1 {
			return fmt.Errorf("rubric pass_threshold must be in (0, 1]")
		}
	}
	if maxIterations == 0 {
		maxIterations = DefaultMaxIterations
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	outcomeDescription = strings.TrimSpace(outcomeDescription)
	changed := g.OutcomeDescription != outcomeDescription || !reflect.DeepEqual(g.Rubric, rubric) || g.MaxIterations != maxIterations
	g.OutcomeDescription = outcomeDescription
	g.Rubric = append([]RubricItem(nil), rubric...)
	g.MaxIterations = maxIterations
	if changed {
		g.IterationCount = 0
		g.EvaluationResult = nil
		g.LastRunID = ""
	}
	return nil
}

// SetEvaluation 设置评估结果
func (g *Goal) SetEvaluation(result *EvaluationResult) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.EvaluationResult = cloneEvaluationResult(result)
}

// ShouldIterate 判断是否需要下一轮迭代
func (g *Goal) ShouldIterate() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Status != StatusActive || !g.hasCompletionContractLocked() || g.Accounting.IsBudgetExhausted() {
		return false
	}
	if g.EvaluationResult == nil {
		return true
	}
	if g.EvaluationResult.Passed {
		return false
	}
	return g.IterationCount < effectiveMaxIterations(g.MaxIterations)
}

func effectiveMaxIterations(configured int) int {
	if configured <= 0 {
		return DefaultMaxIterations
	}
	if configured > MaxAutoIterations {
		return MaxAutoIterations
	}
	return configured
}

func supportedRubricCriterion(criterion string) bool {
	switch strings.TrimSpace(criterion) {
	case "steps_complete", "步骤完成", "步骤完成率",
		"no_errors", "无错误", "无失败步骤",
		"tests_pass", "测试通过", "测试通过率":
		return true
	default:
		return false
	}
}

func (g *Goal) hasCompletionContractLocked() bool {
	return strings.TrimSpace(g.OutcomeDescription) != "" || len(g.Rubric) > 0 || len(g.steps) > 0
}

func cloneEvaluationResult(result *EvaluationResult) *EvaluationResult {
	if result == nil {
		return nil
	}
	clone := *result
	clone.Gaps = append([]Gap(nil), result.Gaps...)
	clone.SuggestedActions = append([]string(nil), result.SuggestedActions...)
	return &clone
}

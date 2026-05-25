package goal

import (
	"time"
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
func (g *Goal) SetOutcome(outcomeDescription string, rubric []RubricItem, maxIterations int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.OutcomeDescription = outcomeDescription
	g.Rubric = rubric
	if maxIterations > 0 {
		g.MaxIterations = maxIterations
	}
}

// SetEvaluation 设置评估结果
func (g *Goal) SetEvaluation(result *EvaluationResult) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.EvaluationResult = result
	if result != nil {
		g.IterationCount++
	}
}

// ShouldIterate 判断是否需要下一轮迭代
func (g *Goal) ShouldIterate() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.EvaluationResult == nil {
		return true
	}
	if g.EvaluationResult.Passed {
		return false
	}
	if g.MaxIterations <= 0 {
		return true
	}
	return g.IterationCount < g.MaxIterations
}

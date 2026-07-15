package goal

import (
	"fmt"
	"time"
)

// Evaluator 基于规则的 Goal 评估器
// 不直接调用 LLM，而是根据步骤完成率、Rubric 规则等计算评分
type Evaluator struct{}

// NewEvaluator 创建评估器
func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

// Evaluate 评估 Goal 当前状态，输出评分和缺口
func (e *Evaluator) Evaluate(g *Goal) *EvaluationResult {
	if g == nil {
		return &EvaluationResult{Score: 0, Passed: false, EvaluatedAt: time.Now()}
	}
	snap := g.Snapshot()

	return e.evaluateSnapshot(snap)
}

func (e *Evaluator) evaluateSnapshot(snap Snapshot) *EvaluationResult {
	if len(snap.Rubric) == 0 {
		return e.evaluateBySteps(snap)
	}
	return e.evaluateByRubric(snap)
}

// evaluateBySteps 无 Rubric 时，基于步骤完成率评估
func (e *Evaluator) evaluateBySteps(snap Snapshot) *EvaluationResult {
	steps := snap.Steps
	if len(steps) == 0 {
		return &EvaluationResult{
			Score:       0,
			Passed:      false,
			EvaluatedAt: time.Now(),
			Gaps: []Gap{{
				Criterion: "步骤",
				Score:     0,
				Required:  1,
				Message:   "无步骤定义",
			}},
			SuggestedActions: []string{"添加步骤并执行"},
		}
	}

	var completed, failed, skipped int
	for _, s := range steps {
		switch s.Status {
		case GoalStepComplete:
			completed++
		case GoalStepFailed:
			failed++
		case GoalStepSkipped:
			skipped++
		}
	}

	score := float64(completed) / float64(len(steps))
	passed := completed == len(steps)

	var gaps []Gap
	var actions []string

	if failed > 0 {
		gaps = append(gaps, Gap{
			Criterion: "失败步骤",
			Score:     float64(len(steps)-failed) / float64(len(steps)),
			Required:  1.0,
			Message:   "存在失败的步骤",
		})
		actions = append(actions, "修复失败步骤后重试")
	}

	if skipped > 0 {
		gaps = append(gaps, Gap{
			Criterion: "跳过步骤",
			Score:     float64(len(steps)-skipped) / float64(len(steps)),
			Required:  1.0,
			Message:   "存在跳过的步骤",
		})
		actions = append(actions, "补充跳过的步骤")
	}

	if !passed && failed == 0 && skipped == 0 {
		actions = append(actions, "继续执行未完成的步骤")
	}

	return &EvaluationResult{
		Score:            score,
		Passed:           passed,
		Gaps:             gaps,
		SuggestedActions: actions,
		EvaluatedAt:      time.Now(),
	}
}

// evaluateByRubric 有 Rubric 时，逐项检查评分规则
func (e *Evaluator) evaluateByRubric(snap Snapshot) *EvaluationResult {
	steps := snap.Steps
	stepsCompleted := 0
	stepsTotal := len(steps)
	for _, s := range steps {
		if s.Status == GoalStepComplete {
			stepsCompleted++
		}
	}
	stepsScore := 0.0
	if stepsTotal > 0 {
		stepsScore = float64(stepsCompleted) / float64(stepsTotal)
	}

	var totalWeight float64
	var weightedScore float64
	var gaps []Gap
	var actions []string

	for _, item := range snap.Rubric {
		if !supportedRubricCriterion(item.Criterion) || item.Weight <= 0 || item.PassThreshold <= 0 || item.PassThreshold > 1 {
			gaps = append(gaps, Gap{
				Criterion: item.Criterion,
				Score:     0,
				Required:  item.PassThreshold,
				Message:   "评分规则无效或不受支持",
			})
			actions = append(actions, "修正评分规则 "+item.Criterion)
			continue
		}
		totalWeight += item.Weight

		var itemScore float64
		switch item.Criterion {
		case "steps_complete", "步骤完成", "步骤完成率":
			itemScore = stepsScore
		case "no_errors", "无错误", "无失败步骤":
			hasFailed := false
			for _, s := range steps {
				if s.Status == GoalStepFailed {
					hasFailed = true
					break
				}
			}
			if hasFailed {
				itemScore = 0
			} else {
				itemScore = 1
			}
		case "tests_pass", "测试通过", "测试通过率":
			hasFailedStep := false
			for _, s := range steps {
				if s.Status == GoalStepFailed {
					hasFailedStep = true
					break
				}
			}
			if hasFailedStep {
				itemScore = 0.5
			} else if stepsCompleted == stepsTotal && stepsTotal > 0 {
				itemScore = 1.0
			} else {
				itemScore = stepsScore
			}
		default:
			itemScore = 0
		}

		weightedScore += itemScore * item.Weight

		if itemScore < item.PassThreshold {
			gaps = append(gaps, Gap{
				Criterion: item.Criterion,
				Score:     itemScore,
				Required:  item.PassThreshold,
				Message:   "未达到通过阈值",
			})
			actions = append(actions, "改进 "+item.Criterion+" (当前 "+formatScore(itemScore)+", 需要 "+formatScore(item.PassThreshold)+")")
		}
	}

	finalScore := 0.0
	if totalWeight > 0 {
		finalScore = weightedScore / totalWeight
	}

	passed := len(gaps) == 0

	return &EvaluationResult{
		Score:            finalScore,
		Passed:           passed,
		Gaps:             gaps,
		SuggestedActions: actions,
		EvaluatedAt:      time.Now(),
	}
}

// ShouldIterate 判断 Goal 是否需要继续迭代
func (e *Evaluator) ShouldIterate(g *Goal) bool {
	return g.ShouldIterate()
}

func formatScore(f float64) string {
	return fmt.Sprintf("%.0f%%", f*100)
}

package goal

import (
	"strings"
	"time"
)

// RunStopReason 描述 Harness 一次运行停止的真实原因。
type RunStopReason string

const (
	RunStopComplete         RunStopReason = "complete"
	RunStopMaxTurns         RunStopReason = "max_turns"
	RunStopValidationFailed RunStopReason = "validation_failed"
	RunStopAborted          RunStopReason = "aborted"
	RunStopError            RunStopReason = "error"
)

// RunDecision 是完成契约评估后的下一步决定。
type RunDecision string

const (
	RunDecisionContinue      RunDecision = "continue"
	RunDecisionComplete      RunDecision = "complete"
	RunDecisionPaused        RunDecision = "paused"
	RunDecisionBudgetLimited RunDecision = "budget_limited"
	RunDecisionExhausted     RunDecision = "exhausted"
	RunDecisionFailed        RunDecision = "failed"
)

// RunObservation 是一次 Harness Run 结束时提交给 Goal 的权威事实。
type RunObservation struct {
	RunID         string
	StopReason    RunStopReason
	Turns         uint32
	ToolCalls     uint32
	InputTokens   uint32
	OutputTokens  uint32
	Elapsed       time.Duration
	FailureReason string
}

// RunResolution 是 Goal 在吸收一次 Run 事实后的稳定状态。
type RunResolution struct {
	Decision         RunDecision
	Status           Status
	ContractEnforced bool
	ShouldContinue   bool
	Evaluation       *EvaluationResult
	Reason           string
	Duplicate        bool
}

// ResolveRun 原子完成记账、验收评估和状态迁移。
func (g *Goal) ResolveRun(observation RunObservation, evaluator *Evaluator) RunResolution {
	if g == nil {
		return RunResolution{Decision: RunDecisionFailed, Status: StatusFailed, Reason: "goal is nil"}
	}
	if evaluator == nil {
		evaluator = NewEvaluator()
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if observation.RunID != "" && observation.RunID == g.LastRunID {
		resolution := g.currentRunResolutionLocked()
		resolution.Duplicate = true
		return resolution
	}
	if g.Status.IsTerminal() {
		resolution := g.currentRunResolutionLocked()
		resolution.Duplicate = true
		return resolution
	}

	tokens := saturatingAddUint32(observation.InputTokens, observation.OutputTokens)
	g.Accounting.AccountRun(observation.Turns, observation.ToolCalls, tokens, observation.Elapsed)
	g.LastRunID = observation.RunID
	contractEnforced := g.hasCompletionContractLocked()

	switch observation.StopReason {
	case RunStopAborted:
		g.Status = StatusPaused
		return RunResolution{Decision: RunDecisionPaused, Status: g.Status, ContractEnforced: contractEnforced, Reason: "执行已中止"}
	case RunStopError:
		reason := strings.TrimSpace(observation.FailureReason)
		if reason == "" {
			reason = "运行失败"
		}
		g.Status = StatusFailed
		g.CheckpointData = reason
		return RunResolution{Decision: RunDecisionFailed, Status: g.Status, ContractEnforced: contractEnforced, Reason: reason}
	}

	if !contractEnforced {
		if observation.StopReason == "" || observation.StopReason == RunStopComplete {
			g.Status = StatusComplete
			return RunResolution{Decision: RunDecisionComplete, Status: g.Status}
		}
		g.Status = StatusIncomplete
		g.CheckpointData = "运行已停止，但没有可验证的完成结果"
		return RunResolution{Decision: RunDecisionExhausted, Status: g.Status, Reason: g.CheckpointData}
	}

	result := evaluator.evaluateSnapshot(g.snapshotLocked())
	if observation.StopReason == RunStopValidationFailed {
		result.Passed = false
		result.Gaps = append(result.Gaps, Gap{
			Criterion: "validation",
			Score:     0,
			Required:  1,
			Message:   "运行后的验证未通过",
		})
		result.SuggestedActions = append(result.SuggestedActions, "修复验证失败后重试")
	}
	g.EvaluationResult = cloneEvaluationResult(result)
	g.IterationCount++
	resolution := RunResolution{ContractEnforced: true, Evaluation: cloneEvaluationResult(result)}
	if result.Passed {
		g.Status = StatusComplete
		resolution.Decision = RunDecisionComplete
		resolution.Status = g.Status
		return resolution
	}
	if g.Accounting.IsBudgetExhausted() {
		g.Status = StatusBudgetLimited
		resolution.Decision = RunDecisionBudgetLimited
		resolution.Status = g.Status
		resolution.Reason = "运行预算已耗尽，验收尚未通过"
		return resolution
	}
	if g.IterationCount >= effectiveMaxIterations(g.MaxIterations) {
		g.Status = StatusIncomplete
		g.CheckpointData = "达到最大迭代次数，验收仍未通过"
		resolution.Decision = RunDecisionExhausted
		resolution.Status = g.Status
		resolution.Reason = g.CheckpointData
		return resolution
	}
	g.Status = StatusActive
	resolution.Decision = RunDecisionContinue
	resolution.Status = g.Status
	resolution.ShouldContinue = true
	resolution.Reason = "验收尚未通过，继续下一轮"
	return resolution
}

func (g *Goal) currentRunResolutionLocked() RunResolution {
	resolution := RunResolution{
		Status:           g.Status,
		ContractEnforced: g.hasCompletionContractLocked(),
		Evaluation:       cloneEvaluationResult(g.EvaluationResult),
	}
	switch g.Status {
	case StatusComplete:
		resolution.Decision = RunDecisionComplete
	case StatusPaused:
		resolution.Decision = RunDecisionPaused
	case StatusBudgetLimited:
		resolution.Decision = RunDecisionBudgetLimited
	case StatusIncomplete:
		resolution.Decision = RunDecisionExhausted
	case StatusFailed:
		resolution.Decision = RunDecisionFailed
	default:
		resolution.Decision = RunDecisionContinue
		resolution.ShouldContinue = true
	}
	return resolution
}

func (g *Goal) snapshotLocked() Snapshot {
	return Snapshot{
		ID:                 g.ID,
		Description:        g.Description,
		Status:             g.Status,
		Accounting:         g.Accounting,
		ParentID:           g.ParentID,
		CheckpointData:     g.CheckpointData,
		CheckpointToken:    g.CheckpointToken,
		OutcomeDescription: g.OutcomeDescription,
		Rubric:             append([]RubricItem(nil), g.Rubric...),
		MaxIterations:      g.MaxIterations,
		IterationCount:     g.IterationCount,
		EvaluationResult:   cloneEvaluationResult(g.EvaluationResult),
		LastRunID:          g.LastRunID,
		Steps:              cloneGoalSteps(g.steps),
	}
}

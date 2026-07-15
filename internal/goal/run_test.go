package goal

import (
	"testing"
	"time"
)

func TestResolveRunDecisionTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		buildGoal      func(t *testing.T) *Goal
		observation    RunObservation
		wantDecision   RunDecision
		wantStatus     Status
		wantContinue   bool
		wantEvaluation bool
	}{
		{
			name: "验收通过才完成",
			buildGoal: func(t *testing.T) *Goal {
				g := contractGoal(t, 1000, 2)
				step := g.Steps()[0]
				if err := g.CompleteStep(step.ID); err != nil {
					t.Fatalf("CompleteStep failed: %v", err)
				}
				return g
			},
			observation: RunObservation{
				RunID: "run-passed", StopReason: RunStopComplete,
				Turns: 2, ToolCalls: 3, InputTokens: 10, OutputTokens: 5, Elapsed: 2 * time.Second,
			},
			wantDecision: RunDecisionComplete, wantStatus: StatusComplete, wantEvaluation: true,
		},
		{
			name: "验收未通过且仍有预算时继续",
			buildGoal: func(t *testing.T) *Goal {
				return contractGoal(t, 1000, 2)
			},
			observation:  RunObservation{RunID: "run-continue", StopReason: RunStopComplete, Turns: 1, InputTokens: 10, OutputTokens: 5},
			wantDecision: RunDecisionContinue, wantStatus: StatusActive, wantContinue: true, wantEvaluation: true,
		},
		{
			name: "Token 预算耗尽时保持未完成",
			buildGoal: func(t *testing.T) *Goal {
				return contractGoal(t, 10, 3)
			},
			observation:  RunObservation{RunID: "run-budget", StopReason: RunStopComplete, Turns: 1, InputTokens: 8, OutputTokens: 4},
			wantDecision: RunDecisionBudgetLimited, wantStatus: StatusBudgetLimited, wantEvaluation: true,
		},
		{
			name: "达到迭代上限时明确未完成",
			buildGoal: func(t *testing.T) *Goal {
				return contractGoal(t, 1000, 1)
			},
			observation:  RunObservation{RunID: "run-exhausted", StopReason: RunStopComplete, Turns: 1, InputTokens: 8, OutputTokens: 4},
			wantDecision: RunDecisionExhausted, wantStatus: StatusIncomplete, wantEvaluation: true,
		},
		{
			name: "用户中止时暂停且不评估",
			buildGoal: func(t *testing.T) *Goal {
				return contractGoal(t, 1000, 3)
			},
			observation:  RunObservation{RunID: "run-aborted", StopReason: RunStopAborted, Turns: 1, InputTokens: 3, Elapsed: time.Second},
			wantDecision: RunDecisionPaused, wantStatus: StatusPaused,
		},
		{
			name: "执行错误时失败且不评估",
			buildGoal: func(t *testing.T) *Goal {
				return contractGoal(t, 1000, 3)
			},
			observation:  RunObservation{RunID: "run-error", StopReason: RunStopError, Turns: 1, InputTokens: 3, FailureReason: "provider failed"},
			wantDecision: RunDecisionFailed, wantStatus: StatusFailed,
		},
		{
			name: "达到 Harness 最大轮次不能伪装完成",
			buildGoal: func(t *testing.T) *Goal {
				return contractGoal(t, 1000, 2)
			},
			observation:  RunObservation{RunID: "run-max-turns", StopReason: RunStopMaxTurns, Turns: 5, InputTokens: 30, OutputTokens: 10},
			wantDecision: RunDecisionContinue, wantStatus: StatusActive, wantContinue: true, wantEvaluation: true,
		},
		{
			name: "无完成契约的旧 Goal 保持兼容",
			buildGoal: func(t *testing.T) *Goal {
				return NewGoal("legacy", 1000, 0)
			},
			observation:  RunObservation{RunID: "run-legacy", StopReason: RunStopComplete, Turns: 1, InputTokens: 3, OutputTokens: 2},
			wantDecision: RunDecisionComplete, wantStatus: StatusComplete,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := tt.buildGoal(t)
			got := g.ResolveRun(tt.observation, NewEvaluator())
			if got.Decision != tt.wantDecision || got.Status != tt.wantStatus {
				t.Fatalf("resolution = %#v, want decision=%s status=%s", got, tt.wantDecision, tt.wantStatus)
			}
			if got.ShouldContinue != tt.wantContinue {
				t.Fatalf("ShouldContinue = %v, want %v", got.ShouldContinue, tt.wantContinue)
			}
			if (got.Evaluation != nil) != tt.wantEvaluation {
				t.Fatalf("Evaluation = %#v, wantEvaluation=%v", got.Evaluation, tt.wantEvaluation)
			}
			snap := g.Snapshot()
			if snap.Accounting.TurnCount != tt.observation.Turns {
				t.Fatalf("TurnCount = %d, want %d", snap.Accounting.TurnCount, tt.observation.Turns)
			}
			if snap.Accounting.ToolCallCount != tt.observation.ToolCalls {
				t.Fatalf("ToolCallCount = %d, want %d", snap.Accounting.ToolCallCount, tt.observation.ToolCalls)
			}
			wantTokens := tt.observation.InputTokens + tt.observation.OutputTokens
			if snap.Accounting.TokenCount != wantTokens {
				t.Fatalf("TokenCount = %d, want %d", snap.Accounting.TokenCount, wantTokens)
			}
			if snap.LastRunID != tt.observation.RunID {
				t.Fatalf("LastRunID = %q, want %q", snap.LastRunID, tt.observation.RunID)
			}
		})
	}
}

func TestResolveRunIsIdempotentForSameRunID(t *testing.T) {
	t.Parallel()
	g := contractGoal(t, 1000, 3)
	observation := RunObservation{
		RunID: "same-run", StopReason: RunStopComplete,
		Turns: 2, ToolCalls: 3, InputTokens: 10, OutputTokens: 5, Elapsed: time.Second,
	}
	first := g.ResolveRun(observation, NewEvaluator())
	before := g.Snapshot()
	second := g.ResolveRun(observation, NewEvaluator())
	after := g.Snapshot()

	if first.Decision != RunDecisionContinue || second.Decision != RunDecisionContinue || !second.Duplicate {
		t.Fatalf("unexpected resolutions: first=%#v second=%#v", first, second)
	}
	if after.Accounting != before.Accounting || after.IterationCount != before.IterationCount {
		t.Fatalf("duplicate run changed accounting: before=%#v after=%#v", before, after)
	}
}

func TestValidationFailureCannotPassCompletedStepRubric(t *testing.T) {
	t.Parallel()
	g := contractGoal(t, 1000, 2)
	step := g.Steps()[0]
	if err := g.CompleteStep(step.ID); err != nil {
		t.Fatalf("CompleteStep failed: %v", err)
	}

	resolution := g.ResolveRun(RunObservation{
		RunID: "validation-failed", StopReason: RunStopValidationFailed,
	}, NewEvaluator())
	if resolution.Decision != RunDecisionContinue || !resolution.ShouldContinue {
		t.Fatalf("validation failure should continue instead of complete: %#v", resolution)
	}
	if resolution.Evaluation == nil || resolution.Evaluation.Passed || len(resolution.Evaluation.Gaps) == 0 {
		t.Fatalf("validation failure should persist a failed evaluation gap: %#v", resolution.Evaluation)
	}
}

func TestManualEvaluationDoesNotConsumeRunIteration(t *testing.T) {
	t.Parallel()
	g := contractGoal(t, 1000, 3)
	g.SetEvaluation(NewEvaluator().Evaluate(g))
	if got := g.Snapshot().IterationCount; got != 0 {
		t.Fatalf("manual evaluation consumed iteration: %d", got)
	}

	g.ResolveRun(RunObservation{RunID: "iteration-1", StopReason: RunStopComplete}, NewEvaluator())
	if got := g.Snapshot().IterationCount; got != 1 {
		t.Fatalf("completed run should consume exactly one iteration, got %d", got)
	}
}

func TestOutcomeContractDefaultsAndResetsStaleEvaluation(t *testing.T) {
	t.Parallel()
	g := NewGoal("contract", 1000, 0)
	g.SetSteps([]string{"one"})
	if err := g.SetOutcome("finish one", nil, 0); err != nil {
		t.Fatalf("SetOutcome failed: %v", err)
	}
	if got := g.Snapshot().MaxIterations; got != DefaultMaxIterations {
		t.Fatalf("MaxIterations = %d, want safe default %d", got, DefaultMaxIterations)
	}
	g.ResolveRun(RunObservation{RunID: "old", StopReason: RunStopComplete}, NewEvaluator())
	if g.Snapshot().EvaluationResult == nil || g.Snapshot().IterationCount != 1 {
		t.Fatalf("expected first evaluation: %#v", g.Snapshot())
	}
	if err := g.SetOutcome("changed contract", nil, 2); err != nil {
		t.Fatalf("SetOutcome changed failed: %v", err)
	}
	snap := g.Snapshot()
	if snap.EvaluationResult != nil || snap.IterationCount != 0 || snap.LastRunID != "" {
		t.Fatalf("changed contract retained stale run state: %#v", snap)
	}
}

func TestOutcomeContractRejectsUnsafeRubric(t *testing.T) {
	t.Parallel()
	tests := []RubricItem{
		{Criterion: "unknown", Weight: 1, PassThreshold: 1},
		{Criterion: "steps_complete", Weight: 0, PassThreshold: 1},
		{Criterion: "steps_complete", Weight: 1, PassThreshold: 0},
		{Criterion: "steps_complete", Weight: 1, PassThreshold: 1.1},
	}
	for _, item := range tests {
		g := NewGoal("unsafe rubric", 1000, 0)
		if err := g.SetOutcome("must not fail open", []RubricItem{item}, 2); err == nil {
			t.Fatalf("unsafe rubric accepted: %#v", item)
		}
	}
}

func contractGoal(t *testing.T, tokenBudget uint32, maxIterations int) *Goal {
	t.Helper()
	g := NewGoal("contract goal", tokenBudget, 0)
	g.SetSteps([]string{"collect evidence"})
	if err := g.SetOutcome("all evidence collected", []RubricItem{{
		Criterion: "steps_complete", Weight: 1, PassThreshold: 1,
	}}, maxIterations); err != nil {
		t.Fatalf("SetOutcome failed: %v", err)
	}
	return g
}

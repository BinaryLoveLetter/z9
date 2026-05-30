package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/release"
)

func TestWebFinalReportPlanReview_RunnerModeChangedBlocksAutoRetry(t *testing.T) {
	metadata := map[string]any{
		"task_intent": map[string]any{
			"kind":       string(taskIntentCode),
			"confidence": "high",
		},
		"validation_strategy": validationStrategyPayload(validationStrategy{
			Intent: string(taskIntentCode),
			Checks: []validationRecommendation{{ID: "go-test-short", Title: "Go short tests"}},
		}),
		"execution_loop": map[string]any{"mode": "change_verify_retry", "max_retries": 1},
		"runner_plan":    map[string]any{"target_kind": "local", "execution_mode": webRunnerPlanModeLocalRunner},
	}
	report := map[string]any{
		"intent":      string(taskIntentCode),
		"validation":  map[string]any{"status": "passed"},
		"runner_plan": map[string]any{"target_kind": "local", "execution_mode": webRunnerPlanModeLegacyHarness},
	}

	review := webFinalReportPlanReview(metadata, report)
	if review == nil {
		t.Fatal("expected plan_review")
	}
	if review["status"] != "review" {
		t.Fatalf("plan_review status = %v, want review", review["status"])
	}

	retryPolicy, _ := review["retry_policy"].(map[string]any)
	if retryPolicy == nil {
		t.Fatal("expected retry_policy when runner mode changed")
	}
	if retryPolicy["decision"] != "manual_review" {
		t.Fatalf("retry_policy decision = %v, want manual_review", retryPolicy["decision"])
	}
	if allowed, _ := retryPolicy["auto_retry_allowed"].(bool); allowed {
		t.Fatal("runner_mode_changed should NOT allow auto retry")
	}
	if retryPolicy["cause"] != "runner_mode_changed" {
		t.Fatalf("retry_policy cause = %v, want runner_mode_changed", retryPolicy["cause"])
	}

	items, _ := review["items"].([]map[string]any)
	foundRunnerChanged := false
	for _, item := range items {
		if item["id"] == "runner" && item["status"] == "changed" {
			foundRunnerChanged = true
			action, _ := item["next_action"].(string)
			if !strings.Contains(action, "复核运行器配置") {
				t.Fatalf("runner next_action = %v", action)
			}
		}
	}
	if !foundRunnerChanged {
		t.Fatalf("expected runner changed item, got: %#v", items)
	}
}

func TestWebFinalReportPlanReview_PlanQualityIncompleteBlocksAutoRetry(t *testing.T) {
	// When plan data is complete (intent + validation + runner), quality checks all pass → aligned.
	metadata := map[string]any{
		"task_intent": map[string]any{
			"kind":       string(taskIntentCode),
			"confidence": "high",
		},
		"validation_strategy": validationStrategyPayload(validationStrategy{
			Intent: string(taskIntentCode),
			Checks: []validationRecommendation{{ID: "go-test-short", Title: "Go short tests"}},
		}),
		"execution_loop": map[string]any{"mode": "change_verify_retry", "max_retries": 1},
		"runner_plan":    map[string]any{"target_kind": "local", "execution_mode": webRunnerPlanModeLegacyHarness},
	}
	report := map[string]any{
		"intent":      string(taskIntentCode),
		"validation":  map[string]any{"status": "passed"},
		"runner_plan": map[string]any{"target_kind": "local", "execution_mode": webRunnerPlanModeLegacyHarness},
	}

	review := webFinalReportPlanReview(metadata, report)
	if review == nil {
		t.Fatal("expected plan_review")
	}
	if review["status"] != "aligned" {
		t.Fatalf("plan_review status = %v, want aligned (all plan data present)", review["status"])
	}

	// When runner_plan is missing from metadata, runner_selected quality check fails
	// → plan_quality_incomplete → replan, auto_retry_allowed: false
	metadataNoRunner := map[string]any{
		"task_intent": map[string]any{
			"kind":       string(taskIntentCode),
			"confidence": "high",
		},
		"validation_strategy": validationStrategyPayload(validationStrategy{
			Intent: string(taskIntentCode),
			Checks: []validationRecommendation{{ID: "go-test-short", Title: "Go short tests"}},
		}),
		"execution_loop": map[string]any{"mode": "change_verify_retry", "max_retries": 1},
	}
	reportNoRunner := map[string]any{
		"intent":     string(taskIntentCode),
		"validation": map[string]any{"status": "passed"},
	}

	reviewNoRunner := webFinalReportPlanReview(metadataNoRunner, reportNoRunner)
	if reviewNoRunner == nil {
		t.Fatal("expected plan_review")
	}
	if reviewNoRunner["status"] != "review" {
		t.Fatalf("plan_review status = %v, want review (missing runner)", reviewNoRunner["status"])
	}

	retryPolicy, _ := reviewNoRunner["retry_policy"].(map[string]any)
	if retryPolicy == nil {
		t.Fatal("expected retry_policy when quality incomplete")
	}
	if retryPolicy["decision"] != "replan" {
		t.Fatalf("retry_policy decision = %v, want replan", retryPolicy["decision"])
	}
	if allowed, _ := retryPolicy["auto_retry_allowed"].(bool); allowed {
		t.Fatal("plan_quality_incomplete should NOT allow auto retry")
	}
	if retryPolicy["cause"] != "plan_quality_incomplete" {
		t.Fatalf("retry_policy cause = %v, want plan_quality_incomplete", retryPolicy["cause"])
	}
}

func TestMaybeRunRetryPolicyValidation_RunsWhenAllowed(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "Retry Policy Accept", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	runner := fakeValidationRunner{status: release.StatusPassed}
	workingDir := t.TempDir()
	srv := &webServer{
		app: &App{
			DB:     database,
			Config: &config.Config{WorkingDir: workingDir},
		},
		runValidation: func(workingDir string, timeout time.Duration) webValidationRunner {
			return runner
		},
	}

	// Metadata with validation_not_run → auto_retry_allowed: true → validation runs
	pr := &pollRequest{
		sessionID: session.ID,
		requestID: "req-fr-3",
		runID:     "run-fr-3",
		metadata: map[string]any{
			"task_intent": map[string]any{
				"kind":       string(taskIntentCode),
				"confidence": "high",
			},
			"validation_strategy": validationStrategyPayload(validationStrategy{
				Intent: string(taskIntentCode),
				Checks: []validationRecommendation{{ID: "go-test-short", Title: "Go short tests"}},
			}),
			"runner_plan": map[string]any{
				"target_kind":    "local",
				"execution_mode": webRunnerPlanModeLegacyHarness,
			},
		},
	}

	result := srv.maybeRunRetryPolicyValidation(context.Background(), pr, pr.metadata, release.Checklist{})
	if len(result.Runs) == 0 {
		t.Fatal("validation_not_run should trigger retry policy validation")
	}

	hasValidationStart := false
	for _, evt := range pr.eventSnapshot() {
		if evt["event"] == "validation_start" {
			hasValidationStart = true
			data, _ := evt["data"].(map[string]any)
			if data["source"] != "retry_policy" {
				t.Fatalf("validation_start source = %v, want retry_policy", data["source"])
			}
		}
	}
	if !hasValidationStart {
		t.Fatal("expected validation_start event from retry policy")
	}
}

func TestWebFinalReportNextSteps_IncludeHighRiskPlanReviewGuidance(t *testing.T) {
	metadata := map[string]any{
		"task_intent": map[string]any{
			"kind":       string(taskIntentCode),
			"confidence": "high",
		},
		"validation_strategy": validationStrategyPayload(validationStrategy{
			Intent: string(taskIntentCode),
			Checks: []validationRecommendation{{ID: "go-test-short", Title: "Go short tests"}},
		}),
		"execution_loop": map[string]any{"mode": "change_verify_retry", "max_retries": 1},
		"runner_plan":    map[string]any{"target_kind": "local", "execution_mode": webRunnerPlanModeLocalRunner},
	}
	report := map[string]any{
		"intent":      string(taskIntentCode),
		"validation":  map[string]any{"status": "passed"},
		"runner_plan": map[string]any{"target_kind": "local", "execution_mode": webRunnerPlanModeLegacyHarness},
	}

	review := webFinalReportPlanReview(metadata, report)
	items, _ := review["items"].([]map[string]any)
	runnerItem := map[string]any{}
	for _, item := range items {
		if item["id"] == "runner" {
			runnerItem = item
		}
	}
	nextAction, _ := runnerItem["next_action"].(string)
	if !strings.Contains(nextAction, "复核运行器配置") {
		t.Fatalf("runner next_action = %v", nextAction)
	}

	baseSteps := []string{"根据错误事件修复后重新运行任务。"}
	enriched := webFinalReportNextStepsWithPlanReview(baseSteps, review)
	hasGuidance := false
	for _, step := range enriched {
		if strings.Contains(step, "复核运行器配置") {
			hasGuidance = true
		}
	}
	if !hasGuidance {
		t.Fatalf("next_steps should include runner guidance: %v", enriched)
	}
}

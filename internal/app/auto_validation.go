package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/release"
)

type webValidationRunner interface {
	Run(context.Context, []release.Definition, ...string) release.Checklist
}

type webValidationRunnerFactory func(workingDir string, timeout time.Duration) webValidationRunner

func (s *webServer) maybeStartAutoValidation(ctx context.Context, pr *pollRequest, metadata map[string]any) release.Checklist {
	var empty release.Checklist
	if s == nil || pr == nil || len(metadata) == 0 {
		return empty
	}
	includeHeavy := s.autoRunHeavyValidation()
	ids := autoValidationIDs(metadata, includeHeavy)
	if len(ids) == 0 {
		if skipped := skippedAutoValidationChecks(metadata, includeHeavy); len(skipped) > 0 {
			pr.appendTaskRunStatus("validating", "自动验证已跳过重型检查", map[string]any{"skipped": skipped})
			pr.appendEvent(webValidationSummaryEvent(release.Checklist{}, "skipped", "heavy validation checks are suggested but auto-run heavy validation is disabled"))
		}
		return empty
	}
	workingDir := strings.TrimSpace(s.webWorkingDir())
	if workingDir == "" {
		pr.appendTaskRunStatus("validating", "自动验证已跳过", map[string]any{"reason": "missing_working_dir"})
		pr.appendEvent(webValidationSummaryEvent(release.Checklist{}, "skipped", "working directory is not configured; auto validation skipped"))
		return empty
	}
	runner := s.createValidationRunner(workingDir, 2*time.Minute)
	defs := releaseDefinitionsForIDs(ids)

	pr.appendTaskRunStatus("validating", "正在运行自动验证", map[string]any{"checks": validationEventChecks(defs)})
	pr.appendEvent(map[string]any{
		"event": "validation_start",
		"data": map[string]any{
			"checks": validationEventChecks(defs),
		},
	})
	checklist := runner.Run(ctx, defs, ids...)
	status := "passed"
	if checklist.Counts()[release.StatusFailed] > 0 {
		status = "failed"
	}
	pr.appendEvent(webValidationSummaryEvent(checklist, status, ""))
	return checklist
}

func (s *webServer) maybeRunRetryPolicyValidation(ctx context.Context, pr *pollRequest, metadata map[string]any, checklist release.Checklist) release.Checklist {
	if s == nil || pr == nil || len(metadata) == 0 || len(checklist.Runs) > 0 {
		return checklist
	}
	if data := webFinalReportLatestValidationSummary(pr.eventSnapshot()); len(data) > 0 {
		return checklist
	}
	report := map[string]any{
		"validation": map[string]any{"status": "not_run"},
	}
	if intent, label := webFinalReportIntent(metadata); intent != "" {
		report["intent"] = intent
		if label != "" {
			report["intent_label"] = label
		}
	}
	if runnerPlan := webRunnerPlanFromAny(metadata["runner_plan"]); len(runnerPlan) > 0 {
		report["runner_plan"] = runnerPlan
	}
	review := webFinalReportPlanReview(metadata, report)
	policy := webAuditMap(review["retry_policy"])
	if webAuditSafeString(policy["decision"], 80) != "retry_validation" {
		return checklist
	}
	if allowed, _ := policy["auto_retry_allowed"].(bool); !allowed {
		return checklist
	}
	ids := autoValidationIDs(metadata, true)
	if len(ids) == 0 {
		return checklist
	}
	workingDir := strings.TrimSpace(s.webWorkingDir())
	if workingDir == "" {
		return checklist
	}
	runner := s.createValidationRunner(workingDir, 2*time.Minute)
	defs := releaseDefinitionsForIDs(ids)
	if len(defs) == 0 {
		return checklist
	}
	pr.appendTaskRunStatus("validating", "正在按重试策略补跑验证", map[string]any{
		"retry_policy": policy,
		"checks":       validationEventChecks(defs),
	})
	pr.appendEvent(map[string]any{
		"event": "validation_start",
		"data": map[string]any{
			"source":       "retry_policy",
			"retry_policy": policy,
			"checks":       validationEventChecks(defs),
		},
	})
	checklist = runner.Run(ctx, defs, ids...)
	status := "passed"
	if checklist.Counts()[release.StatusFailed] > 0 {
		status = "failed"
	}
	pr.appendEvent(webValidationSummaryEvent(checklist, status, "retry policy validation completed"))
	return checklist
}

func webValidationChecklistFailed(checklist release.Checklist) bool {
	return checklist.Counts()[release.StatusFailed] > 0
}

func (s *webServer) createValidationRunner(workingDir string, timeout time.Duration) webValidationRunner {
	if s != nil && s.runValidation != nil {
		return s.runValidation(workingDir, timeout)
	}
	return release.Runner{WorkingDir: workingDir, Timeout: timeout}
}

func (s *webServer) autoRunHeavyValidation() bool {
	if s == nil || s.settings == nil {
		return false
	}
	s.settings.mu.RLock()
	defer s.settings.mu.RUnlock()
	return s.settings.AutoRunHeavyValidation
}

func autoValidationIDs(metadata map[string]any, includeHeavy bool) []string {
	rawChecks := validationStrategyChecks(metadata)
	allowed := autoValidationAllowedIDs(includeHeavy)
	seen := map[string]struct{}{}
	var ids []string
	for _, check := range rawChecks {
		id := strings.TrimSpace(fmt.Sprint(check["id"]))
		if _, ok := allowed[id]; !ok {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func validationStrategyChecks(metadata map[string]any) []map[string]any {
	strategy, _ := metadata["validation_strategy"].(map[string]any)
	rawChecks, ok := strategy["checks"].([]map[string]any)
	if !ok {
		if raw, ok := strategy["checks"].([]any); ok {
			rawChecks = validationStrategyAnyChecks(raw)
		}
	}
	return rawChecks
}

func validationStrategyAnyChecks(checks []any) []map[string]any {
	out := make([]map[string]any, 0, len(checks))
	for _, item := range checks {
		check, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id := strings.TrimSpace(fmt.Sprint(check["id"]))
		title := strings.TrimSpace(fmt.Sprint(check["title"]))
		if id == "" && title == "" {
			continue
		}
		copied := map[string]any{
			"id":    id,
			"title": title,
		}
		if reason := strings.TrimSpace(fmt.Sprint(check["reason"])); reason != "" && reason != "<nil>" {
			copied["reason"] = reason
		}
		if command := strings.TrimSpace(fmt.Sprint(check["command"])); command != "" && command != "<nil>" {
			copied["command"] = command
		}
		out = append(out, copied)
	}
	return out
}

func autoValidationAllowedIDs(includeHeavy bool) map[string]struct{} {
	allowed := map[string]struct{}{
		"git-diff-check": {},
		"secret-scan":    {},
	}
	if includeHeavy {
		for _, id := range []string{"go-test-short", "frontend-lint", "frontend-test", "frontend-build", "dev-web-check", "regression-preflight"} {
			allowed[id] = struct{}{}
		}
	}
	return allowed
}

func skippedAutoValidationChecks(metadata map[string]any, includeHeavy bool) []map[string]any {
	if includeHeavy {
		return nil
	}
	allowed := autoValidationAllowedIDs(includeHeavy)
	seen := map[string]struct{}{}
	var skipped []map[string]any
	for _, check := range validationStrategyChecks(metadata) {
		id := strings.TrimSpace(fmt.Sprint(check["id"]))
		if id == "" {
			continue
		}
		if _, ok := allowed[id]; ok {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		item := map[string]any{"id": id}
		if title := strings.TrimSpace(fmt.Sprint(check["title"])); title != "" && title != "<nil>" {
			item["title"] = title
		}
		if reason := strings.TrimSpace(fmt.Sprint(check["reason"])); reason != "" && reason != "<nil>" {
			item["reason"] = reason
		}
		if command := strings.TrimSpace(fmt.Sprint(check["command"])); command != "" && command != "<nil>" {
			item["command"] = command
		}
		skipped = append(skipped, item)
	}
	return skipped
}

func releaseDefinitionsForIDs(ids []string) []release.Definition {
	wanted := map[string]struct{}{}
	for _, id := range ids {
		wanted[id] = struct{}{}
	}
	var defs []release.Definition
	for _, def := range release.DefaultDefinitions() {
		if _, ok := wanted[def.ID]; ok {
			defs = append(defs, def)
		}
	}
	return defs
}

func validationEventChecks(defs []release.Definition) []map[string]any {
	out := make([]map[string]any, 0, len(defs))
	for _, def := range defs {
		out = append(out, map[string]any{
			"id":    def.ID,
			"title": def.Title,
		})
	}
	return out
}

func webValidationSummaryEvent(checklist release.Checklist, status string, message string) map[string]any {
	data := map[string]any{
		"status": status,
	}
	if strings.TrimSpace(message) != "" {
		data["message"] = message
	}
	if len(checklist.Runs) > 0 {
		results := make([]map[string]any, 0, len(checklist.Runs))
		for _, run := range checklist.Runs {
			item := map[string]any{
				"id":      run.Definition.ID,
				"title":   run.Definition.Title,
				"status":  string(run.Status),
				"summary": run.Summary,
			}
			if strings.TrimSpace(run.Definition.Command) != "" {
				item["command"] = run.Definition.Command
			}
			results = append(results, item)
		}
		data["results"] = results
		data["counts"] = checklist.Counts()
	}
	return map[string]any{"event": "validation_summary", "data": data}
}

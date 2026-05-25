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
	ids := autoValidationIDs(metadata, s.autoRunHeavyValidation())
	if len(ids) == 0 {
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
	strategy, _ := metadata["validation_strategy"].(map[string]any)
	rawChecks, ok := strategy["checks"].([]map[string]any)
	if !ok {
		if raw, ok := strategy["checks"].([]any); ok {
			rawChecks = executionSummaryAnyChecks(raw)
		}
	}
	allowed := map[string]struct{}{
		"git-diff-check": {},
		"secret-scan":    {},
	}
	if includeHeavy {
		for _, id := range []string{"go-test-short", "frontend-lint", "frontend-build"} {
			allowed[id] = struct{}{}
		}
	}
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
			results = append(results, map[string]any{
				"id":      run.Definition.ID,
				"title":   run.Definition.Title,
				"status":  string(run.Status),
				"summary": run.Summary,
			})
		}
		data["results"] = results
		data["counts"] = checklist.Counts()
	}
	return map[string]any{"event": "validation_summary", "data": data}
}

package app

type webLocalRunnerGrayScenario struct {
	ID                 string
	Title              string
	RunnerEnabled      bool
	ExpectedStatus     string
	ExpectedEvidence   []string
	ExpectedNextAction string
	DefaultEnabled     bool
}

func webLocalRunnerGrayValidationMatrix() []webLocalRunnerGrayScenario {
	return []webLocalRunnerGrayScenario{
		{
			ID:                 "happy_path",
			Title:              "Local runner completes with timeline and final report evidence",
			RunnerEnabled:      true,
			ExpectedStatus:     "done",
			ExpectedEvidence:   []string{"runner_event.started", "runner_event.completed", "final_report", "timeline"},
			ExpectedNextAction: "review delivery evidence before release",
			DefaultEnabled:     true,
		},
		{
			ID:                 "validation_failed",
			Title:              "Validation failure blocks local runner completion",
			RunnerEnabled:      true,
			ExpectedStatus:     "failed",
			ExpectedEvidence:   []string{"validation_summary.failed", "validation_evidence.failed", "final_report.failed"},
			ExpectedNextAction: "fix failed validation before release review",
			DefaultEnabled:     true,
		},
		{
			ID:                 "retry_resolved",
			Title:              "Single validation retry resolves the failed run",
			RunnerEnabled:      true,
			ExpectedStatus:     "done",
			ExpectedEvidence:   []string{"execution_retry", "validation_summary.failed", "validation_summary.passed", "final_report.done"},
			ExpectedNextAction: "keep retry evidence for release review",
			DefaultEnabled:     true,
		},
		{
			ID:                 "retry_failed",
			Title:              "Validation retry fails and preserves failure evidence",
			RunnerEnabled:      true,
			ExpectedStatus:     "failed",
			ExpectedEvidence:   []string{"execution_retry", "validation_summary.failed", "final_report.failed"},
			ExpectedNextAction: "keep release under review until repeated failure is fixed",
			DefaultEnabled:     true,
		},
		{
			ID:                 "artifact_missing",
			Title:              "Runner finishes but expected artifact evidence is incomplete",
			RunnerEnabled:      true,
			ExpectedStatus:     "review",
			ExpectedEvidence:   []string{"final_report", "missing_artifact"},
			ExpectedNextAction: "review missing artifact evidence before relying on the run",
			DefaultEnabled:     true,
		},
		{
			ID:                 "runner_unavailable",
			Title:              "Local runner is explicitly disabled or unavailable and falls back to legacy harness",
			RunnerEnabled:      false,
			ExpectedStatus:     "skipped",
			ExpectedEvidence:   []string{"runner_plan.fallback_reason", "release_preflight.review_item"},
			ExpectedNextAction: "confirm explicit disable or restore the enabled default and rerun preflight",
		},
	}
}

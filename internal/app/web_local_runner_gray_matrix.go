package app

type webLocalRunnerGrayScenario struct {
	ID                  string
	Title               string
	RunnerEnabled       bool
	ExpectedStatus      string
	ExpectedEvidence    []string
	ExpectedNextAction  string
	AllowsDefaultEnable bool
}

func webLocalRunnerGrayValidationMatrix() []webLocalRunnerGrayScenario {
	return []webLocalRunnerGrayScenario{
		{
			ID:                 "happy_path",
			Title:              "Local runner completes with timeline and final report evidence",
			RunnerEnabled:      true,
			ExpectedStatus:     "done",
			ExpectedEvidence:   []string{"runner_event.started", "runner_event.completed", "final_report", "timeline"},
			ExpectedNextAction: "review delivery evidence before expanding gray usage",
		},
		{
			ID:                 "validation_failed",
			Title:              "Validation failure blocks local runner completion",
			RunnerEnabled:      true,
			ExpectedStatus:     "failed",
			ExpectedEvidence:   []string{"validation_summary.failed", "validation_evidence.failed", "final_report.failed"},
			ExpectedNextAction: "fix failed validation before expanding gray usage",
		},
		{
			ID:                 "retry_resolved",
			Title:              "Single validation retry resolves the failed run",
			RunnerEnabled:      true,
			ExpectedStatus:     "done",
			ExpectedEvidence:   []string{"execution_retry", "validation_summary.failed", "validation_summary.passed", "final_report.done"},
			ExpectedNextAction: "keep retry evidence and review before wider gray usage",
		},
		{
			ID:                 "retry_failed",
			Title:              "Validation retry fails and preserves failure evidence",
			RunnerEnabled:      true,
			ExpectedStatus:     "failed",
			ExpectedEvidence:   []string{"execution_retry", "validation_summary.failed", "final_report.failed"},
			ExpectedNextAction: "do not expand gray usage until repeated failure is fixed",
		},
		{
			ID:                 "artifact_missing",
			Title:              "Runner finishes but expected artifact evidence is incomplete",
			RunnerEnabled:      true,
			ExpectedStatus:     "review",
			ExpectedEvidence:   []string{"final_report", "missing_artifact"},
			ExpectedNextAction: "review missing artifact evidence before relying on the run",
		},
		{
			ID:                 "runner_unavailable",
			Title:              "Local runner remains unavailable or disabled and falls back to legacy harness",
			RunnerEnabled:      false,
			ExpectedStatus:     "skipped",
			ExpectedEvidence:   []string{"runner_plan.fallback_reason", "release_preflight.review_item"},
			ExpectedNextAction: "keep local runner disabled unless preflight and smoke pass",
		},
	}
}

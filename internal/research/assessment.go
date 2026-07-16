package research

type Status string

const (
	StatusPassed     Status = "passed"
	StatusIncomplete Status = "incomplete"
	StatusBlocked    Status = "blocked"
)

type CriterionAssessment struct {
	Passed  bool     `json:"passed"`
	Summary string   `json:"summary"`
	Gaps    []string `json:"gaps,omitempty"`
}

type Assessment struct {
	Profile             Profile                           `json:"profile"`
	Status              Status                            `json:"status"`
	Passed              bool                              `json:"passed"`
	SubmissionFound     bool                              `json:"submission_found"`
	SourceCount         int                               `json:"source_count"`
	EvidenceCount       int                               `json:"evidence_count"`
	SampleCount         int                               `json:"sample_count"`
	UniqueSampleCount   int                               `json:"unique_sample_count"`
	VerifiedSampleCount int                               `json:"verified_sample_count"`
	Criteria            map[Dimension]CriterionAssessment `json:"criteria"`
	Gaps                []string                          `json:"gaps,omitempty"`
	Blockers            []string                          `json:"blockers,omitempty"`
	Sources             []string                          `json:"sources,omitempty"`
}

func (assessment Assessment) Metadata() map[string]any {
	criteria := map[string]any{}
	for dimension, criterion := range assessment.Criteria {
		criteria[string(dimension)] = map[string]any{
			"passed":  criterion.Passed,
			"summary": criterion.Summary,
			"gaps":    append([]string(nil), criterion.Gaps...),
		}
	}
	return map[string]any{
		"profile":               string(assessment.Profile),
		"status":                string(assessment.Status),
		"passed":                assessment.Passed,
		"submission_found":      assessment.SubmissionFound,
		"source_count":          assessment.SourceCount,
		"evidence_count":        assessment.EvidenceCount,
		"sample_count":          assessment.SampleCount,
		"unique_sample_count":   assessment.UniqueSampleCount,
		"verified_sample_count": assessment.VerifiedSampleCount,
		"criteria":              criteria,
		"gaps":                  append([]string(nil), assessment.Gaps...),
		"blockers":              append([]string(nil), assessment.Blockers...),
	}
}

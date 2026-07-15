package research

import (
	"encoding/json"
	"fmt"
	"strings"
)

type CoverageItem struct {
	Area         string   `json:"area"`
	Summary      string   `json:"summary"`
	EvidenceRefs []string `json:"evidence_refs"`
}

type Claim struct {
	Statement    string   `json:"statement"`
	EvidenceRefs []string `json:"evidence_refs"`
}

type Sample struct {
	Title        string   `json:"title"`
	Observation  string   `json:"observation"`
	EvidenceRefs []string `json:"evidence_refs"`
}

type Recommendation struct {
	Type         string   `json:"type"`
	Action       string   `json:"action"`
	Rationale    string   `json:"rationale"`
	EvidenceRefs []string `json:"evidence_refs"`
}

type Submission struct {
	Coverage        []CoverageItem   `json:"coverage"`
	Facts           []Claim          `json:"facts"`
	Inferences      []Claim          `json:"inferences"`
	MissingData     []string         `json:"missing_data"`
	Samples         []Sample         `json:"samples,omitempty"`
	Synthesis       string           `json:"synthesis"`
	Recommendations []Recommendation `json:"recommendations"`
}

func ParseSubmissionInput(input map[string]any) (Submission, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return Submission{}, fmt.Errorf("encode research submission: %w", err)
	}
	var submission Submission
	if err := json.Unmarshal(raw, &submission); err != nil {
		return Submission{}, fmt.Errorf("decode research submission: %w", err)
	}
	if err := ValidateSubmissionShape(submission); err != nil {
		return Submission{}, err
	}
	return submission, nil
}

func ValidateSubmissionShape(submission Submission) error {
	var missing []string
	if len(submission.Coverage) == 0 {
		missing = append(missing, "coverage")
	}
	if len(submission.Facts) == 0 {
		missing = append(missing, "facts")
	}
	if len(submission.Inferences) == 0 {
		missing = append(missing, "inferences")
	}
	if len(submission.MissingData) == 0 {
		missing = append(missing, "missing_data")
	}
	if strings.TrimSpace(submission.Synthesis) == "" {
		missing = append(missing, "synthesis")
	}
	if len(submission.Recommendations) == 0 {
		missing = append(missing, "recommendations")
	}
	if len(missing) > 0 {
		return fmt.Errorf("research submission missing required content: %s", strings.Join(missing, ", "))
	}
	return nil
}

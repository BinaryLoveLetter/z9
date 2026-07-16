package research

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"unicode"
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
	Title           string   `json:"title"`
	Observation     string   `json:"observation"`
	StableID        string   `json:"stable_id,omitempty"`
	Permalink       string   `json:"permalink,omitempty"`
	EvidenceLocator string   `json:"evidence_locator,omitempty"`
	EvidenceRefs    []string `json:"evidence_refs"`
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
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&submission); err != nil {
		return Submission{}, fmt.Errorf("decode research submission: %w", err)
	}
	normalizeSubmissionCoverageAreas(&submission)
	if err := ValidateSubmissionShape(submission); err != nil {
		return Submission{}, err
	}
	return submission, nil
}

func normalizeSubmissionCoverageAreas(submission *Submission) {
	if submission == nil {
		return
	}
	for index := range submission.Coverage {
		submission.Coverage[index].Area = normalizeCoverageArea(submission.Coverage[index].Area)
	}
}

func normalizeCoverageArea(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "profile", "账号定位", "账号画像", "创作者定位", "账号基本信息", "账号信息":
		return entityCoverageAreaProfile
	case "content_samples", "作品样本", "内容样本", "代表作品", "作品样本采集":
		return entityCoverageAreaContentSamples
	case "performance_patterns", "表现规律", "表现模式", "数据表现规律":
		return entityCoverageAreaPerformancePatterns
	case "audience", "受众", "受众画像", "受众群体":
		return entityCoverageAreaAudience
	case "next_content", "下一条内容", "下一条视频", "下期选题":
		return entityCoverageAreaNextContent
	default:
		return value
	}
}

func ValidateSubmissionShape(submission Submission) error {
	var invalid []string
	if len(submission.Coverage) == 0 {
		invalid = append(invalid, "coverage")
	}
	if len(submission.Facts) == 0 {
		invalid = append(invalid, "facts")
	}
	if len(submission.Inferences) == 0 {
		invalid = append(invalid, "inferences")
	}
	if len(submission.MissingData) == 0 {
		invalid = append(invalid, "missing_data")
	}
	if strings.TrimSpace(submission.Synthesis) == "" {
		invalid = append(invalid, "synthesis")
	}
	if len(submission.Recommendations) == 0 {
		invalid = append(invalid, "recommendations")
	}
	if len(submission.Coverage) > 50 || len(submission.Facts) > 100 || len(submission.Inferences) > 100 || len(submission.MissingData) > 50 || len(submission.Samples) > 100 || len(submission.Recommendations) > 50 {
		invalid = append(invalid, "content exceeds safe item limits")
	}
	if len(submission.Synthesis) > 16*1024 {
		invalid = append(invalid, "synthesis exceeds safe size limit")
	}
	for index, item := range submission.Coverage {
		if !validResearchText(item.Area, 120) || !validResearchText(item.Summary, 2000) || !validResearchEvidenceRefs(item.EvidenceRefs) {
			invalid = append(invalid, fmt.Sprintf("coverage[%d]", index))
		}
	}
	for index, claim := range submission.Facts {
		if !validResearchText(claim.Statement, 2000) || !validResearchEvidenceRefs(claim.EvidenceRefs) {
			invalid = append(invalid, fmt.Sprintf("facts[%d]", index))
		}
	}
	for index, claim := range submission.Inferences {
		if !validResearchText(claim.Statement, 2000) || !validResearchEvidenceRefs(claim.EvidenceRefs) {
			invalid = append(invalid, fmt.Sprintf("inferences[%d]", index))
		}
	}
	for index, item := range submission.MissingData {
		if !validResearchText(item, 1000) {
			invalid = append(invalid, fmt.Sprintf("missing_data[%d]", index))
		}
	}
	for index, sample := range submission.Samples {
		if !validResearchText(sample.Title, 240) || !validResearchText(sample.Observation, 2000) || !validResearchEvidenceRefs(sample.EvidenceRefs) ||
			!validOptionalSampleStableID(sample.StableID) || !validOptionalSamplePermalink(sample.Permalink) ||
			!validOptionalSampleEvidenceLocator(sample.EvidenceLocator, sample.EvidenceRefs) {
			invalid = append(invalid, fmt.Sprintf("samples[%d]", index))
		}
	}
	for index, recommendation := range submission.Recommendations {
		if !validResearchText(recommendation.Type, 120) || !validResearchText(recommendation.Action, 2000) || !validResearchText(recommendation.Rationale, 2000) || !validResearchEvidenceRefs(recommendation.EvidenceRefs) {
			invalid = append(invalid, fmt.Sprintf("recommendations[%d]", index))
		}
	}
	if len(invalid) > 0 {
		return fmt.Errorf("research submission has invalid or missing content: %s", strings.Join(uniqueStrings(invalid), ", "))
	}
	return nil
}

func validResearchText(value string, maximum int) bool {
	value = strings.TrimSpace(value)
	return value != "" && len(value) <= maximum
}

func validResearchEvidenceRefs(refs []string) bool {
	if len(refs) == 0 || len(refs) > 20 {
		return false
	}
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		if ref == "" || len(ref) > 160 || strings.ContainsAny(ref, "\r\n\t ") || strings.Contains(ref, "://") {
			return false
		}
	}
	return true
}

func validOptionalSampleStableID(value string) bool {
	if value == "" {
		return true
	}
	normalized := normalizeSampleStableID(value)
	return normalized != "" && len(normalized) <= 512 && !strings.ContainsAny(normalized, "\r\n\t ")
}

func validOptionalSamplePermalink(value string) bool {
	if value == "" {
		return true
	}
	_, ok := normalizeSamplePermalink(value)
	return ok
}

func validOptionalSampleEvidenceLocator(value string, refs []string) bool {
	if value == "" {
		return true
	}
	_, _, ok := normalizeSampleEvidenceLocator(value, refs)
	return ok
}

func normalizeSampleStableID(value string) string {
	return strings.TrimSpace(withoutSampleFormatCharacters(value))
}

func normalizeSamplePermalink(value string) (string, bool) {
	value = strings.TrimSpace(withoutSampleFormatCharacters(value))
	if value == "" || len(value) > 2048 {
		return "", false
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil {
		return "", false
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""
	parsed.RawFragment = ""
	parsed.RawQuery = parsed.Query().Encode()
	if parsed.Path != "/" {
		parsed.Path = strings.TrimSuffix(parsed.Path, "/")
	}
	return parsed.String(), true
}

func normalizeSampleEvidenceLocator(value string, refs []string) (string, string, bool) {
	value = strings.TrimSpace(withoutSampleFormatCharacters(value))
	if value == "" || len(value) > 512 || strings.ContainsAny(value, "\r\n\t ") {
		return "", "", false
	}
	parts := strings.SplitN(value, "#", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || !validResearchEvidenceRefs([]string{parts[0]}) {
		return "", "", false
	}
	for _, ref := range refs {
		if strings.TrimSpace(ref) == parts[0] {
			return parts[0], parts[1], true
		}
	}
	return "", "", false
}

func normalizeLegacySampleTitle(value string) string {
	value = strings.ToLower(withoutSampleFormatCharacters(value))
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return r
	}, value)
}

func withoutSampleFormatCharacters(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, value)
}

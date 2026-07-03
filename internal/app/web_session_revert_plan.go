package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	sessionRevertPlanJSONPath     = ".alaric/snapshots/revert-plan.json"
	sessionRevertPlanMarkdownPath = ".alaric/snapshots/revert-plan.md"
	maxSessionRevertPlanBytes     = 1 << 20
)

type webSessionRevertPlanReport struct {
	SchemaVersion   int                            `json:"schema_version"`
	GeneratedAt     string                         `json:"generated_at"`
	Status          string                         `json:"status"`
	FailureCategory string                         `json:"failure_category"`
	OutputPath      string                         `json:"output_path"`
	MarkdownPath    string                         `json:"markdown_path"`
	Inputs          webSessionRevertPlanInputs     `json:"inputs"`
	Snapshot        webSessionRevertPlanSnapshot   `json:"snapshot"`
	Worktree        webSessionRevertPlanWorktree   `json:"worktree"`
	ReviewPlan      webSessionRevertPlanReviewPlan `json:"review_plan"`
	BlockedReasons  []webSessionRevertPlanReason   `json:"blocked_reasons"`
	RevertPlan      webSessionRevertPlanAction     `json:"revert_plan"`
	SensitivePolicy webSessionRevertPlanPolicy     `json:"sensitive_policy"`
}

type webSessionRevertPlanInputs struct {
	Snapshot              webSessionRevertPlanInput `json:"snapshot"`
	WorktreeSummary       webSessionRevertPlanInput `json:"worktree_summary"`
	ReviewPlan            webSessionRevertPlanInput `json:"review_plan"`
	ReviewDecisionSummary webSessionRevertPlanInput `json:"review_decision_summary"`
}

type webSessionRevertPlanInput struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	Status string `json:"status"`
}

type webSessionRevertPlanSnapshot struct {
	Available                    bool   `json:"available"`
	SessionID                    string `json:"session_id,omitempty"`
	GeneratedAt                  string `json:"generated_at,omitempty"`
	WorktreeFingerprint          string `json:"worktree_fingerprint,omitempty"`
	WorktreeFingerprintAlgorithm string `json:"worktree_fingerprint_algorithm,omitempty"`
	CurrentWorktreeFingerprint   string `json:"current_worktree_fingerprint,omitempty"`
	FingerprintMatch             bool   `json:"fingerprint_match"`
}

type webSessionRevertPlanWorktree struct {
	Available          bool                       `json:"available"`
	TotalCount         int                        `json:"total_count"`
	ReviewGroupCount   int                        `json:"review_group_count"`
	SensitivePathCount int                        `json:"sensitive_path_count"`
	UntrackedFileCount int                        `json:"untracked_file_count"`
	Files              []webSessionRevertPlanFile `json:"files"`
}

type webSessionRevertPlanFile struct {
	Status            string `json:"status"`
	Path              string `json:"path"`
	Source            string `json:"source,omitempty"`
	SensitivePath     bool   `json:"sensitive_path"`
	SensitiveCategory string `json:"sensitive_category,omitempty"`
	Untracked         bool   `json:"untracked"`
}

type webSessionRevertPlanReviewPlan struct {
	Available         bool                        `json:"available"`
	TotalCount        int                         `json:"total_count"`
	GroupCount        int                         `json:"group_count"`
	PendingGroupCount int                         `json:"pending_group_count"`
	Groups            []webSessionRevertPlanGroup `json:"groups"`
}

type webSessionRevertPlanGroup struct {
	ID                          string                       `json:"id"`
	Area                        string                       `json:"area"`
	Scope                       string                       `json:"scope,omitempty"`
	Count                       int                          `json:"count"`
	GroupFingerprint            string                       `json:"group_fingerprint,omitempty"`
	GroupFingerprintAlgorithm   string                       `json:"group_fingerprint_algorithm,omitempty"`
	ValidationCommand           string                       `json:"validation_command,omitempty"`
	SampleFiles                 []webSessionRevertPlanSample `json:"sample_files"`
	Decision                    webSessionRevertPlanDecision `json:"decision"`
	DestructiveCommandGenerated bool                         `json:"destructive_command_generated"`
}

type webSessionRevertPlanSample struct {
	Status string `json:"status"`
	Path   string `json:"path"`
}

type webSessionRevertPlanDecision struct {
	Available        bool   `json:"available"`
	Decision         string `json:"decision"`
	ValidationStatus string `json:"validation_status"`
	DecisionID       string `json:"decision_id,omitempty"`
}

type webSessionRevertPlanReason struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type webSessionRevertPlanAction struct {
	Available                   bool   `json:"available"`
	RequiresHumanReview         bool   `json:"requires_human_review"`
	NextAction                  string `json:"next_action"`
	ExecutesRevert              bool   `json:"executes_revert"`
	DestructiveCommandGenerated bool   `json:"destructive_command_generated"`
}

type webSessionRevertPlanPolicy struct {
	StoresSecretValue           bool `json:"stores_secret_value"`
	StoresDiffContent           bool `json:"stores_diff_content"`
	StoresFileContent           bool `json:"stores_file_content"`
	StoresFullOutput            bool `json:"stores_full_output"`
	StoresAuditInput            bool `json:"stores_audit_input"`
	StoresFilePaths             bool `json:"stores_file_paths"`
	OutputGitIgnored            bool `json:"output_git_ignored"`
	ReadOnly                    bool `json:"read_only"`
	ExecutesRevert              bool `json:"executes_revert"`
	DestructiveCommandGenerated bool `json:"destructive_command_generated"`
}

func (s *webServer) handleSessionRevertPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	workingDir := strings.TrimSpace(s.webWorkingDir())
	if workingDir == "" {
		webJSON(w, http.StatusOK, newUnavailableSessionRevertPlan("working_dir_missing", "working dir is not configured"))
		return
	}

	reportPath, err := sessionRevertPlanPath(workingDir)
	if err != nil {
		webJSON(w, http.StatusOK, newUnavailableSessionRevertPlan("path_invalid", err.Error()))
		return
	}

	report, err := readSessionRevertPlanReport(reportPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			webJSON(w, http.StatusOK, newUnavailableSessionRevertPlan("input_missing", "session revert plan report is missing"))
			return
		}
		webJSON(w, http.StatusOK, newUnavailableSessionRevertPlan("read_failed", err.Error()))
		return
	}
	normalizeSessionRevertPlanReport(&report)
	webJSON(w, http.StatusOK, report)
}

func sessionRevertPlanPath(workingDir string) (string, error) {
	root, err := filepath.Abs(workingDir)
	if err != nil {
		return "", err
	}
	target := filepath.Join(root, ".alaric", "snapshots", "revert-plan.json")
	full, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	rootWithSep := strings.TrimRight(root, string(filepath.Separator)) + string(filepath.Separator)
	if full != root && !strings.HasPrefix(full, rootWithSep) {
		return "", errors.New("session revert plan path escapes working dir")
	}
	return full, nil
}

func readSessionRevertPlanReport(path string) (webSessionRevertPlanReport, error) {
	info, err := os.Stat(path)
	if err != nil {
		return webSessionRevertPlanReport{}, err
	}
	if info.IsDir() {
		return webSessionRevertPlanReport{}, errors.New("session revert plan path is a directory")
	}
	if info.Size() > maxSessionRevertPlanBytes {
		return webSessionRevertPlanReport{}, errors.New("session revert plan report is too large")
	}
	data, err := os.ReadFile(path) // #nosec G304 -- path is fixed to .alaric/snapshots/revert-plan.json under configured working dir.
	if err != nil {
		return webSessionRevertPlanReport{}, err
	}
	var report webSessionRevertPlanReport
	if err := json.Unmarshal(data, &report); err != nil {
		return webSessionRevertPlanReport{}, err
	}
	return report, nil
}

func newUnavailableSessionRevertPlan(failureCategory, message string) webSessionRevertPlanReport {
	report := webSessionRevertPlanReport{
		SchemaVersion:   1,
		GeneratedAt:     time.Now().Format(time.RFC3339),
		Status:          "unavailable",
		FailureCategory: failureCategory,
		OutputPath:      sessionRevertPlanJSONPath,
		MarkdownPath:    sessionRevertPlanMarkdownPath,
		BlockedReasons: []webSessionRevertPlanReason{{
			Code:    failureCategory,
			Message: message,
		}},
		RevertPlan: webSessionRevertPlanAction{
			Available:           false,
			RequiresHumanReview: true,
			NextAction:          "run session-revert-plan workflow before reviewing restore options",
		},
		SensitivePolicy: sessionRevertPlanReadOnlyPolicy(),
	}
	normalizeSessionRevertPlanReport(&report)
	return report
}

func normalizeSessionRevertPlanReport(report *webSessionRevertPlanReport) {
	if report.SchemaVersion == 0 {
		report.SchemaVersion = 1
	}
	if strings.TrimSpace(report.GeneratedAt) == "" {
		report.GeneratedAt = time.Now().Format(time.RFC3339)
	}
	report.Status = webRuntimeLogMessage(defaultSessionRevertPlanString(report.Status, "unavailable"))
	report.FailureCategory = webRuntimeLogMessage(defaultSessionRevertPlanString(report.FailureCategory, "none"))
	report.OutputPath = sessionRevertPlanJSONPath
	report.MarkdownPath = sessionRevertPlanMarkdownPath
	report.Inputs.Snapshot = sanitizeSessionRevertPlanInput(report.Inputs.Snapshot)
	report.Inputs.WorktreeSummary = sanitizeSessionRevertPlanInput(report.Inputs.WorktreeSummary)
	report.Inputs.ReviewPlan = sanitizeSessionRevertPlanInput(report.Inputs.ReviewPlan)
	report.Inputs.ReviewDecisionSummary = sanitizeSessionRevertPlanInput(report.Inputs.ReviewDecisionSummary)
	report.Snapshot.SessionID = webRuntimeLogMessage(report.Snapshot.SessionID)
	report.Snapshot.GeneratedAt = webRuntimeLogMessage(report.Snapshot.GeneratedAt)
	report.Snapshot.WorktreeFingerprint = webRuntimeLogMessage(report.Snapshot.WorktreeFingerprint)
	report.Snapshot.WorktreeFingerprintAlgorithm = webRuntimeLogMessage(report.Snapshot.WorktreeFingerprintAlgorithm)
	report.Snapshot.CurrentWorktreeFingerprint = webRuntimeLogMessage(report.Snapshot.CurrentWorktreeFingerprint)
	report.Worktree.Files = sanitizeSessionRevertPlanFiles(report.Worktree.Files, 80)
	report.ReviewPlan.Groups = sanitizeSessionRevertPlanGroups(report.ReviewPlan.Groups, 20)
	report.BlockedReasons = sanitizeSessionRevertPlanReasons(report.BlockedReasons, 20)
	report.RevertPlan.NextAction = webRuntimeLogMessage(report.RevertPlan.NextAction)
	report.RevertPlan.ExecutesRevert = false
	report.RevertPlan.DestructiveCommandGenerated = false
	report.SensitivePolicy = sessionRevertPlanReadOnlyPolicy()
}

func sanitizeSessionRevertPlanInput(input webSessionRevertPlanInput) webSessionRevertPlanInput {
	return webSessionRevertPlanInput{
		Path:   webRuntimeLogMessage(input.Path),
		Exists: input.Exists,
		Status: webRuntimeLogMessage(input.Status),
	}
}

func sanitizeSessionRevertPlanFiles(files []webSessionRevertPlanFile, limit int) []webSessionRevertPlanFile {
	if len(files) > limit {
		files = files[:limit]
	}
	out := make([]webSessionRevertPlanFile, 0, len(files))
	for _, file := range files {
		out = append(out, webSessionRevertPlanFile{
			Status:            webRuntimeLogMessage(file.Status),
			Path:              webRuntimeLogMessage(file.Path),
			Source:            webRuntimeLogMessage(file.Source),
			SensitivePath:     file.SensitivePath,
			SensitiveCategory: webRuntimeLogMessage(file.SensitiveCategory),
			Untracked:         file.Untracked,
		})
	}
	return out
}

func sanitizeSessionRevertPlanGroups(groups []webSessionRevertPlanGroup, limit int) []webSessionRevertPlanGroup {
	if len(groups) > limit {
		groups = groups[:limit]
	}
	out := make([]webSessionRevertPlanGroup, 0, len(groups))
	for _, group := range groups {
		group.ID = webRuntimeLogMessage(group.ID)
		group.Area = webRuntimeLogMessage(group.Area)
		group.Scope = webRuntimeLogMessage(group.Scope)
		group.GroupFingerprint = webRuntimeLogMessage(group.GroupFingerprint)
		group.GroupFingerprintAlgorithm = webRuntimeLogMessage(group.GroupFingerprintAlgorithm)
		group.ValidationCommand = webRuntimeLogMessage(group.ValidationCommand)
		group.SampleFiles = sanitizeSessionRevertPlanSamples(group.SampleFiles, 8)
		group.Decision.Decision = webRuntimeLogMessage(group.Decision.Decision)
		group.Decision.ValidationStatus = webRuntimeLogMessage(group.Decision.ValidationStatus)
		group.Decision.DecisionID = webRuntimeLogMessage(group.Decision.DecisionID)
		group.DestructiveCommandGenerated = false
		out = append(out, group)
	}
	return out
}

func sanitizeSessionRevertPlanSamples(samples []webSessionRevertPlanSample, limit int) []webSessionRevertPlanSample {
	if len(samples) > limit {
		samples = samples[:limit]
	}
	out := make([]webSessionRevertPlanSample, 0, len(samples))
	for _, sample := range samples {
		out = append(out, webSessionRevertPlanSample{
			Status: webRuntimeLogMessage(sample.Status),
			Path:   webRuntimeLogMessage(sample.Path),
		})
	}
	return out
}

func sanitizeSessionRevertPlanReasons(reasons []webSessionRevertPlanReason, limit int) []webSessionRevertPlanReason {
	if len(reasons) > limit {
		reasons = reasons[:limit]
	}
	out := make([]webSessionRevertPlanReason, 0, len(reasons))
	for _, reason := range reasons {
		out = append(out, webSessionRevertPlanReason{
			Code:    webRuntimeLogMessage(reason.Code),
			Message: webRuntimeLogMessage(reason.Message),
		})
	}
	return out
}

func sessionRevertPlanReadOnlyPolicy() webSessionRevertPlanPolicy {
	return webSessionRevertPlanPolicy{
		StoresSecretValue:           false,
		StoresDiffContent:           false,
		StoresFileContent:           false,
		StoresFullOutput:            false,
		StoresAuditInput:            false,
		StoresFilePaths:             true,
		OutputGitIgnored:            true,
		ReadOnly:                    true,
		ExecutesRevert:              false,
		DestructiveCommandGenerated: false,
	}
}

func defaultSessionRevertPlanString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

package agent

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// RunArtifact represents the structured output of a single agent run.
// It is emitted as a session event after the agent completes and persisted
// to the session event log for frontend display and replay.
type RunArtifact struct {
	ThreadID              string            `json:"thread_id"`
	AgentName             string            `json:"agent_name"`
	AgentRole             string            `json:"agent_role"`
	Status                string            `json:"status"` // completed / failed / stopped
	DiffStat              string            `json:"diff_stat,omitempty"`
	DiffFiles             []string          `json:"diff_files,omitempty"`
	DiffCount             int               `json:"diff_count"`
	TestOutput            string            `json:"test_output,omitempty"`
	ErrorMessage          string            `json:"error_message,omitempty"`
	Summary               string            `json:"summary,omitempty"`
	FilesCreated          []string          `json:"files_created,omitempty"`
	FilesModified         []string          `json:"files_modified,omitempty"`
	FilesDeleted          []string          `json:"files_deleted,omitempty"`
	DurationMs            int64             `json:"duration_ms"`
	ToolCalls             int               `json:"tool_calls"`
	StartedAt             time.Time         `json:"started_at"`
	FinishedAt            time.Time         `json:"finished_at"`
	Worktree              string            `json:"worktree,omitempty"`
	WorktreeRetained      bool              `json:"worktree_retained,omitempty"`
	ReviewStatus          string            `json:"review_status,omitempty"` // none / ready / manual_review / unavailable / applied / discarded / manual_merged
	ReviewAction          string            `json:"review_action,omitempty"` // none / open_review / discard / manual_merge
	ReviewReason          string            `json:"review_reason,omitempty"`
	ReviewResolvedAt      *time.Time        `json:"review_resolved_at,omitempty"`
	ReviewRemovedWorktree string            `json:"review_removed_worktree,omitempty"`
	ReviewResolution      *ReviewResolution `json:"review_resolution,omitempty"`
}

type ReviewResolution struct {
	Status          string     `json:"status,omitempty"`
	Action          string     `json:"action,omitempty"`
	Reason          string     `json:"reason,omitempty"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
	RemovedWorktree string     `json:"removed_worktree,omitempty"`
	FileCount       int        `json:"file_count,omitempty"`
}

// ToJSON marshals the artifact to JSON bytes.
func (a *RunArtifact) ToJSON() []byte {
	b, _ := json.Marshal(a)
	return b
}

// FromJSON unmarshals a RunArtifact from a raw JSON value.
func RunArtifactFromJSON(raw any) (*RunArtifact, error) {
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var a RunArtifact
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	a.EnsureReviewMetadata()
	return &a, nil
}

// BuildRunArtifact constructs a RunArtifact from the outputs of an agent run.
// It extracts structured data: diff, test output, tool call count, and file changes.
func BuildRunArtifact(params ArtifactParams) *RunArtifact {
	artifact := &RunArtifact{
		ThreadID:   params.ThreadID,
		AgentName:  params.AgentName,
		AgentRole:  params.AgentRole,
		Status:     string(params.Status),
		DiffStat:   params.DiffStat,
		DiffFiles:  params.DiffFiles,
		DiffCount:  len(params.DiffFiles),
		DurationMs: params.DurationMs,
		StartedAt:  params.StartedAt,
		FinishedAt: params.FinishedAt,
		Worktree:   params.Worktree,
	}

	// Count tool calls and extract test output from messages
	toolCount := 0
	for _, msg := range params.FinalMessages {
		for _, part := range msg.Parts {
			if _, ok := part.(types.ToolCall); ok {
				toolCount++
			}
			// Detect test output from tool results
			if tr, ok := part.(types.ToolResult); ok {
				if isTestOutput(tr.Content) {
					artifact.TestOutput = truncateForArtifact(tr.Content, 5000)
				}
			}
		}
	}
	artifact.ToolCalls = toolCount

	// Use error message if failed
	if params.Error != "" {
		artifact.ErrorMessage = params.Error
	}

	// Use summary (without the embedded diff stat block)
	artifact.Summary = cleanSummary(params.Summary)

	// File change classification from diff files
	// Simple heuristic: files that exist in both worktree and the diff
	// are "modified", but we can't distinguish created from modified without
	// more git analysis. For now, classify all as modified.
	artifact.FilesModified = append(artifact.FilesModified, params.DiffFiles...)
	// Categorize by git status if available
	if len(params.DiffStat) > 0 {
		classifyFilesFromDiffStat(params.DiffStat, artifact)
	}
	artifact.EnsureReviewMetadata()

	return artifact
}

// ArtifactParams holds the inputs needed to build a RunArtifact.
type ArtifactParams struct {
	ThreadID      string
	AgentName     string
	AgentRole     string
	Status        types.AgentThreadStatus
	DiffStat      string
	DiffFiles     []string
	Worktree      string
	Summary       string
	Error         string
	FinalMessages []types.Message
	DurationMs    int64
	StartedAt     time.Time
	FinishedAt    time.Time
}

// EnsureReviewMetadata derives local review/apply/discard hints from the
// retained worktree and diff shape. Existing explicit metadata is preserved.
func (a *RunArtifact) EnsureReviewMetadata() {
	if a == nil {
		return
	}
	a.WorktreeRetained = strings.TrimSpace(a.Worktree) != ""
	status, action, reason := deriveReviewMetadata(a)
	if a.ReviewStatus == "" {
		a.ReviewStatus = status
	}
	if a.ReviewAction == "" {
		a.ReviewAction = action
	}
	if a.ReviewReason == "" {
		a.ReviewReason = reason
	}
	if a.ReviewResolution == nil {
		a.ReviewResolution = deriveReviewResolution(a)
	}
}

func deriveReviewMetadata(a *RunArtifact) (status, action, reason string) {
	diffCount := a.DiffCount
	if len(a.DiffFiles) > diffCount {
		diffCount = len(a.DiffFiles)
	}
	if !a.WorktreeRetained {
		if diffCount > 0 {
			return "unavailable", "none", "diff files exist but retained worktree is unavailable"
		}
		return "none", "none", "no retained worktree changes"
	}
	if diffCount == 0 {
		return "manual_review", "discard", "worktree retained but no reviewable file changes were captured"
	}
	if strings.TrimSpace(a.Status) != string(types.AgentThreadCompleted) {
		return "manual_review", "manual_merge", "agent did not complete cleanly; inspect retained worktree before applying"
	}
	return "ready", "open_review", "retained worktree changes are ready for local review, apply, or discard"
}

func NewReviewResolution(status, reason string, resolvedAt *time.Time, removedWorktree string, fileCount int) *ReviewResolution {
	action := reviewResolutionAction(status)
	if action == "" {
		return nil
	}
	if fileCount < 0 {
		fileCount = 0
	}
	return &ReviewResolution{
		Status:          status,
		Action:          action,
		Reason:          reason,
		ResolvedAt:      resolvedAt,
		RemovedWorktree: removedWorktree,
		FileCount:       fileCount,
	}
}

func deriveReviewResolution(a *RunArtifact) *ReviewResolution {
	if a == nil {
		return nil
	}
	return NewReviewResolution(a.ReviewStatus, a.ReviewReason, a.ReviewResolvedAt, a.ReviewRemovedWorktree, reviewFileCount(a))
}

func reviewResolutionAction(status string) string {
	switch strings.TrimSpace(status) {
	case "applied":
		return "apply"
	case "discarded":
		return "discard"
	case "manual_merged":
		return "manual_merge"
	default:
		return ""
	}
}

func reviewFileCount(a *RunArtifact) int {
	if a == nil {
		return 0
	}
	seen := map[string]bool{}
	for _, file := range a.DiffFiles {
		if strings.TrimSpace(file) != "" {
			seen[file] = true
		}
	}
	for _, file := range a.FilesCreated {
		if strings.TrimSpace(file) != "" {
			seen[file] = true
		}
	}
	for _, file := range a.FilesModified {
		if strings.TrimSpace(file) != "" {
			seen[file] = true
		}
	}
	for _, file := range a.FilesDeleted {
		if strings.TrimSpace(file) != "" {
			seen[file] = true
		}
	}
	if len(seen) > 0 {
		return len(seen)
	}
	if a.DiffCount > 0 {
		return a.DiffCount
	}
	return 0
}

// classifyFilesFromDiffStat parses git diff --stat output to categorize files
// as created (lines starting with "create"), deleted, or modified.
func classifyFilesFromDiffStat(stat string, a *RunArtifact) {
	if a == nil {
		return
	}
	lines := strings.Split(stat, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Example: "file.go | 10 +++++-----"
		before, _, _ := strings.Cut(line, "|")
		before = strings.TrimSpace(before)
		if before == "" {
			continue
		}
		// Check if this file is already in modified
		found := false
		for i, f := range a.FilesModified {
			if f == before {
				// Remove from modified, it's classified more precisely
				a.FilesModified = append(a.FilesModified[:i], a.FilesModified[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			// New file not in diff files list — classify by change type
			if strings.Contains(line, "Bin 0 ->") {
				a.FilesCreated = append(a.FilesCreated, before)
			} else {
				a.FilesModified = append(a.FilesModified, before)
			}
		}
	}
}

// isTestOutput detects whether a tool result content contains test runner output.
func isTestOutput(content string) bool {
	return strings.Contains(content, "--- FAIL") ||
		strings.Contains(content, "--- PASS") ||
		strings.Contains(content, "ok  \t") ||
		strings.Contains(content, "FAIL\t") ||
		strings.Contains(content, "PASS\t") ||
		strings.Contains(content, "Test Suites:") ||
		strings.Contains(content, "Tests:") ||
		strings.Contains(content, "Ran ") && strings.Contains(content, "test")
}

// truncateForArtifact caps multi-line content to maxLen characters.
func truncateForArtifact(content string, maxLen int) string {
	if len(content) <= maxLen {
		return content
	}
	return content[:maxLen] + "\n... [truncated]"
}

// cleanSummary removes embedded diff stat blocks from the summary text
// to avoid duplication in the artifact view.
func cleanSummary(summary string) string {
	// Remove "### 变更摘要" block if present
	idx := strings.Index(summary, "### 变更摘要")
	if idx >= 0 {
		summary = strings.TrimSpace(summary[:idx])
	}
	if len(summary) > 2000 {
		summary = summary[:2000] + "..."
	}
	return summary
}

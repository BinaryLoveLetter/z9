package agent

import (
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestToJSON(t *testing.T) {
	artifact := &RunArtifact{
		ThreadID:   "thread-0",
		AgentName:  "agent-0",
		AgentRole:  "developer",
		Status:     "completed",
		Summary:    "Fixed login bug",
		DiffFiles:  []string{"login.go"},
		DurationMs: 1000,
		StartedAt:  time.Now(),
		FinishedAt: time.Now(),
	}

	jsonBytes := artifact.ToJSON()
	if len(jsonBytes) == 0 {
		t.Error("expected non-empty JSON")
	}
}

func TestRunArtifactFromJSON(t *testing.T) {
	// Test with map input (as used in real code)
	raw := map[string]any{
		"thread_id":   "thread-0",
		"agent_name":  "agent-0",
		"agent_role":  "developer",
		"status":      "completed",
		"summary":     "Fixed login bug",
		"diff_files":  []any{"login.go"},
		"duration_ms": 1000,
	}

	artifact, err := RunArtifactFromJSON(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if artifact.ThreadID != "thread-0" {
		t.Errorf("expected thread-0, got %s", artifact.ThreadID)
	}
	if artifact.AgentName != "agent-0" {
		t.Errorf("expected agent-0, got %s", artifact.AgentName)
	}
	if artifact.ReviewStatus != "unavailable" || artifact.ReviewAction != "none" {
		t.Errorf("expected unavailable review metadata for legacy artifact without worktree, got %s/%s", artifact.ReviewStatus, artifact.ReviewAction)
	}
}

func TestRunArtifactFromJSON_Invalid(t *testing.T) {
	// Test with invalid input
	_, err := RunArtifactFromJSON(make(chan int))
	if err == nil {
		t.Error("expected error for invalid input")
	}
}

func TestBuildRunArtifactReviewMetadataReady(t *testing.T) {
	artifact := BuildRunArtifact(ArtifactParams{
		ThreadID:   "thread-1",
		AgentName:  "worker",
		AgentRole:  "worker",
		Status:     types.AgentThreadCompleted,
		DiffFiles:  []string{"login.go"},
		Worktree:   "/tmp/worktree/thread-1",
		StartedAt:  time.Now(),
		FinishedAt: time.Now(),
	})

	if !artifact.WorktreeRetained {
		t.Fatal("expected retained worktree metadata")
	}
	if artifact.ReviewStatus != "ready" || artifact.ReviewAction != "open_review" {
		t.Fatalf("expected ready/open_review, got %s/%s", artifact.ReviewStatus, artifact.ReviewAction)
	}
	if artifact.ReviewReason == "" {
		t.Fatal("expected review reason")
	}
}

func TestBuildRunArtifactReviewMetadataManualForFailedRun(t *testing.T) {
	artifact := BuildRunArtifact(ArtifactParams{
		ThreadID:   "thread-2",
		AgentName:  "worker",
		AgentRole:  "worker",
		Status:     types.AgentThreadFailed,
		DiffFiles:  []string{"login.go"},
		Worktree:   "/tmp/worktree/thread-2",
		StartedAt:  time.Now(),
		FinishedAt: time.Now(),
	})

	if artifact.ReviewStatus != "manual_review" || artifact.ReviewAction != "manual_merge" {
		t.Fatalf("expected manual_review/manual_merge, got %s/%s", artifact.ReviewStatus, artifact.ReviewAction)
	}
}

func TestBuildRunArtifactReviewMetadataDiscardForEmptyRetainedWorktree(t *testing.T) {
	artifact := BuildRunArtifact(ArtifactParams{
		ThreadID:   "thread-3",
		AgentName:  "worker",
		AgentRole:  "worker",
		Status:     types.AgentThreadCompleted,
		Worktree:   "/tmp/worktree/thread-3",
		StartedAt:  time.Now(),
		FinishedAt: time.Now(),
	})

	if artifact.ReviewStatus != "manual_review" || artifact.ReviewAction != "discard" {
		t.Fatalf("expected manual_review/discard, got %s/%s", artifact.ReviewStatus, artifact.ReviewAction)
	}
}

func TestRunArtifactFromJSONDerivesReviewResolutionForLegacyResolvedArtifact(t *testing.T) {
	now := time.Now().UTC()
	raw := map[string]any{
		"thread_id":               "thread-resolved",
		"agent_name":              "worker",
		"agent_role":              "worker",
		"status":                  "completed",
		"diff_files":              []any{"a.go", "b.go"},
		"diff_count":              2,
		"review_status":           "manual_merged",
		"review_action":           "none",
		"review_reason":           "review changes manually merged; retained worktree removed",
		"review_resolved_at":      now.Format(time.RFC3339Nano),
		"review_removed_worktree": "/tmp/worktree/thread-resolved",
	}

	artifact, err := RunArtifactFromJSON(raw)
	if err != nil {
		t.Fatalf("RunArtifactFromJSON failed: %v", err)
	}
	if artifact.ReviewResolution == nil {
		t.Fatal("expected derived review resolution")
	}
	if artifact.ReviewResolution.Action != "manual_merge" || artifact.ReviewResolution.Status != "manual_merged" {
		t.Fatalf("unexpected resolution action/status: %#v", artifact.ReviewResolution)
	}
	if artifact.ReviewResolution.FileCount != 2 || artifact.ReviewResolution.RemovedWorktree != "/tmp/worktree/thread-resolved" {
		t.Fatalf("unexpected resolution audit details: %#v", artifact.ReviewResolution)
	}
}

func TestClassifyFilesFromDiffStat(t *testing.T) {
	artifact := &RunArtifact{}
	diffStat := `
 login.go | 10 +++++-----
 user.go  |  5 +++++
 2 files changed, 10 insertions(+), 5 deletions(-)
`

	classifyFilesFromDiffStat(diffStat, artifact)
	// The function parses lines and adds files to FilesModified
	// It may include the summary line as well
	if len(artifact.FilesModified) < 2 {
		t.Errorf("expected at least 2 modified files, got %d", len(artifact.FilesModified))
	}
}

func TestIsTestOutput(t *testing.T) {
	tests := []struct {
		output   string
		expected bool
	}{
		{"--- PASS: TestLogin (0.00s)", true},
		{"--- FAIL: TestLogin (0.00s)", true},
		{"ok  \tgithub.com/user/repo\t0.123s", true},
		{"FAIL\tgithub.com/user/repo", true},
		{"PASS\tgithub.com/user/repo", true},
		{"Test Suites: 1 passed, 1 total", true},
		{"Tests:       5 passed, 5 total", true},
		{"Some random output", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isTestOutput(tt.output)
		if result != tt.expected {
			t.Errorf("isTestOutput(%q) = %v, want %v", tt.output, result, tt.expected)
		}
	}
}

func TestTruncateForArtifact(t *testing.T) {
	tests := []struct {
		input  string
		maxLen int
	}{
		{"short", 10},
		{"this is a long string", 10},
		{"", 10},
		{"exact", 5},
	}

	for _, tt := range tests {
		result := truncateForArtifact(tt.input, tt.maxLen)
		// Result should not exceed maxLen + truncation suffix
		if len(result) > tt.maxLen+20 { // 20 for "\n... [truncated]"
			t.Errorf("truncateForArtifact(%q, %d) returned length %d, too long", tt.input, tt.maxLen, len(result))
		}
	}
}

func TestCleanSummary(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"summary without block", "summary without block"},
		{"summary\n### 变更摘要\nmore content", "summary"},
		{"", ""},
	}

	for _, tt := range tests {
		result := cleanSummary(tt.input)
		if result != tt.expected {
			t.Errorf("cleanSummary(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

package agent

import (
	"testing"
	"time"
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
}

func TestRunArtifactFromJSON_Invalid(t *testing.T) {
	// Test with invalid input
	_, err := RunArtifactFromJSON(make(chan int))
	if err == nil {
		t.Error("expected error for invalid input")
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
		input    string
		maxLen   int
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

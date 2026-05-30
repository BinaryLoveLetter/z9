package agent

import (
	"testing"
)

func TestNewConflictDetector(t *testing.T) {
	detector := NewConflictDetector()
	if detector == nil {
		t.Fatal("expected non-nil detector")
	}
}

func TestDetect_NoConflicts(t *testing.T) {
	detector := NewConflictDetector()

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Files: []string{"a.go"}},
		{TaskID: "task-1", Files: []string{"b.go"}},
	}

	result := detector.Detect(analyses)
	if result.HasConflicts {
		t.Error("expected no conflicts")
	}
	if result.TotalFiles != 2 {
		t.Errorf("expected 2 total files, got %d", result.TotalFiles)
	}
	if result.ConflictedFiles != 0 {
		t.Errorf("expected 0 conflicted files, got %d", result.ConflictedFiles)
	}
}

func TestDetect_WithConflicts(t *testing.T) {
	detector := NewConflictDetector()

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Files: []string{"login.go", "auth.go"}},
		{TaskID: "task-1", Files: []string{"login.go", "user.go"}},
	}

	result := detector.Detect(analyses)
	if !result.HasConflicts {
		t.Error("expected conflicts")
	}
	if len(result.Conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(result.Conflicts))
	}

	conflict := result.Conflicts[0]
	if conflict.File != "login.go" {
		t.Errorf("expected login.go, got %s", conflict.File)
	}
	if len(conflict.TaskIDs) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(conflict.TaskIDs))
	}
}

func TestDetect_EmptyAnalyses(t *testing.T) {
	detector := NewConflictDetector()
	result := detector.Detect([]TaskAnalysis{})

	if result.HasConflicts {
		t.Error("expected no conflicts for empty analyses")
	}
}

func TestCalculateSeverity_CriticalFile(t *testing.T) {
	detector := NewConflictDetector()

	severity := detector.calculateSeverity("src/main.go", []string{"task-0", "task-1"})
	if severity != "high" {
		t.Errorf("expected high severity for main.go, got %s", severity)
	}
}

func TestCalculateSeverity_ConfigFile(t *testing.T) {
	detector := NewConflictDetector()

	severity := detector.calculateSeverity("config.json", []string{"task-0", "task-1"})
	if severity != "medium" {
		t.Errorf("expected medium severity for config.json, got %s", severity)
	}
}

func TestCalculateSeverity_NormalFile(t *testing.T) {
	detector := NewConflictDetector()

	severity := detector.calculateSeverity("utils.go", []string{"task-0", "task-1"})
	if severity != "low" {
		t.Errorf("expected low severity for utils.go, got %s", severity)
	}
}

func TestGetConflictsBySeverity(t *testing.T) {
	detector := NewConflictDetector()

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Files: []string{"main.go", "utils.go"}},
		{TaskID: "task-1", Files: []string{"main.go", "utils.go"}},
	}

	result := detector.Detect(analyses)

	highConflicts := detector.GetConflictsBySeverity(result, "high")
	if len(highConflicts) != 1 {
		t.Errorf("expected 1 high severity conflict, got %d", len(highConflicts))
	}

	lowConflicts := detector.GetConflictsBySeverity(result, "low")
	if len(lowConflicts) != 1 {
		t.Errorf("expected 1 low severity conflict, got %d", len(lowConflicts))
	}
}

func TestGetConflictsByTask(t *testing.T) {
	detector := NewConflictDetector()

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Files: []string{"a.go"}},
		{TaskID: "task-1", Files: []string{"a.go", "b.go"}},
		{TaskID: "task-2", Files: []string{"b.go"}},
	}

	result := detector.Detect(analyses)

	task0Conflicts := detector.GetConflictsByTask(result, "task-0")
	if len(task0Conflicts) != 1 {
		t.Errorf("expected 1 conflict for task-0, got %d", len(task0Conflicts))
	}

	task1Conflicts := detector.GetConflictsByTask(result, "task-1")
	if len(task1Conflicts) != 2 {
		t.Errorf("expected 2 conflicts for task-1, got %d", len(task1Conflicts))
	}
}

func TestGetAffectedTasks(t *testing.T) {
	detector := NewConflictDetector()

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Files: []string{"a.go"}},
		{TaskID: "task-1", Files: []string{"a.go"}},
		{TaskID: "task-2", Files: []string{"b.go"}},
	}

	result := detector.Detect(analyses)

	affectedTasks := detector.GetAffectedTasks(result)
	if len(affectedTasks) != 2 {
		t.Errorf("expected 2 affected tasks, got %d", len(affectedTasks))
	}
}

func TestString_NoConflicts(t *testing.T) {
	detector := NewConflictDetector()

	result := &ConflictDetectionResult{HasConflicts: false}
	str := detector.String(result)

	if str != "No conflicts detected" {
		t.Errorf("unexpected string: %s", str)
	}
}

func TestString_WithConflicts(t *testing.T) {
	detector := NewConflictDetector()

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Files: []string{"a.go"}},
		{TaskID: "task-1", Files: []string{"a.go"}},
	}

	result := detector.Detect(analyses)
	str := detector.String(result)

	if str == "" {
		t.Error("expected non-empty string")
	}
}

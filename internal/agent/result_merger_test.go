package agent

import (
	"testing"
)

func TestNewResultMerger(t *testing.T) {
	merger := NewResultMerger()
	if merger == nil {
		t.Fatal("expected non-nil merger")
	}
}

func TestMerge_Empty(t *testing.T) {
	merger := NewResultMerger()
	_, err := merger.Merge([]TaskResult{})
	if err == nil {
		t.Error("expected error for empty results")
	}
}

func TestMerge_SingleTask(t *testing.T) {
	merger := NewResultMerger()

	results := []TaskResult{
		{
			TaskID: "task-0",
			Status: "completed",
			Diff:   "diff --git a/file.go b/file.go\n...",
			Files:  []string{"file.go"},
		},
	}

	result, err := merger.Merge(results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Success {
		t.Error("expected success")
	}
	if result.TotalTasks != 1 {
		t.Errorf("expected 1 total task, got %d", result.TotalTasks)
	}
	if result.MergedTasks != 1 {
		t.Errorf("expected 1 merged task, got %d", result.MergedTasks)
	}
}

func TestMerge_MultipleTasksNoConflicts(t *testing.T) {
	merger := NewResultMerger()

	results := []TaskResult{
		{
			TaskID: "task-0",
			Status: "completed",
			Diff:   "diff --git a/a.go b/a.go\n...",
			Files:  []string{"a.go"},
		},
		{
			TaskID: "task-1",
			Status: "completed",
			Diff:   "diff --git a/b.go b/b.go\n...",
			Files:  []string{"b.go"},
		},
	}

	result, err := merger.Merge(results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Success {
		t.Error("expected success")
	}
	if len(result.Conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(result.Conflicts))
	}
}

func TestMerge_WithConflicts(t *testing.T) {
	merger := NewResultMerger()

	results := []TaskResult{
		{
			TaskID: "task-0",
			Status: "completed",
			Diff:   "diff --git a/login.go b/login.go\n...",
			Files:  []string{"login.go"},
		},
		{
			TaskID: "task-1",
			Status: "completed",
			Diff:   "diff --git a/login.go b/login.go\n...",
			Files:  []string{"login.go"},
		},
	}

	result, err := merger.Merge(results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Success {
		t.Error("expected failure due to conflicts")
	}
	if len(result.Conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(result.Conflicts))
	}
	if result.Strategy != MergeStrategyManual {
		t.Errorf("expected manual strategy, got %s", result.Strategy)
	}
}

func TestMerge_MixedStatuses(t *testing.T) {
	merger := NewResultMerger()

	results := []TaskResult{
		{TaskID: "task-0", Status: "completed", Files: []string{"a.go"}},
		{TaskID: "task-1", Status: "failed", Error: "timeout"},
		{TaskID: "task-2", Status: "skipped"},
	}

	result, err := merger.Merge(results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.MergedTasks != 1 {
		t.Errorf("expected 1 merged task, got %d", result.MergedTasks)
	}
	if result.FailedTasks != 1 {
		t.Errorf("expected 1 failed task, got %d", result.FailedTasks)
	}
	if result.SkippedTasks != 1 {
		t.Errorf("expected 1 skipped task, got %d", result.SkippedTasks)
	}
}

func TestDetectMergeConflicts(t *testing.T) {
	merger := NewResultMerger()

	results := []TaskResult{
		{TaskID: "task-0", Status: "completed", Files: []string{"a.go", "b.go"}},
		{TaskID: "task-1", Status: "completed", Files: []string{"b.go", "c.go"}},
	}

	conflicts := merger.detectMergeConflicts(results)
	if len(conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(conflicts))
	}
	if conflicts[0].File != "b.go" {
		t.Errorf("expected conflict on b.go, got %s", conflicts[0].File)
	}
}

func TestMergeDiffs(t *testing.T) {
	merger := NewResultMerger()

	results := []TaskResult{
		{TaskID: "task-0", Status: "completed", Diff: "diff1"},
		{TaskID: "task-1", Status: "completed", Diff: "diff2"},
		{TaskID: "task-2", Status: "failed"},
	}

	merged, err := merger.mergeDiffs(results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if merged == "" {
		t.Error("expected non-empty merged diff")
	}
}

func TestGetConflicts(t *testing.T) {
	merger := NewResultMerger()

	result := &MergeResult{
		Conflicts: []MergeConflict{
			{File: "a.go", TaskIDs: []string{"task-0", "task-1"}},
		},
	}

	conflicts := merger.GetConflicts(result)
	if len(conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(conflicts))
	}
}

func TestHasConflicts(t *testing.T) {
	merger := NewResultMerger()

	resultWithConflicts := &MergeResult{
		Conflicts: []MergeConflict{{File: "a.go"}},
	}
	if !merger.HasConflicts(resultWithConflicts) {
		t.Error("expected conflicts")
	}

	resultWithoutConflicts := &MergeResult{
		Conflicts: []MergeConflict{},
	}
	if merger.HasConflicts(resultWithoutConflicts) {
		t.Error("expected no conflicts")
	}
}

func TestResultMergerString(t *testing.T) {
	merger := NewResultMerger()

	result := &MergeResult{
		Success:      true,
		Strategy:     MergeStrategyAuto,
		TotalTasks:   3,
		MergedTasks:  2,
		FailedTasks:  1,
		SkippedTasks: 0,
	}

	str := merger.String(result)
	if str == "" {
		t.Error("expected non-empty string")
	}
}

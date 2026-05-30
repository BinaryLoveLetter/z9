// Package agent provides result merging for parallel task execution.
//
// ResultMerger combines results from multiple parallel tasks into a unified result.
// It supports:
// - Collecting diffs from all tasks
// - Detecting merge conflicts
// - Generating merge strategies
package agent

import (
	"fmt"
	"strings"
)

// MergeStrategy represents the strategy for merging results.
type MergeStrategy string

const (
	MergeStrategyAuto     MergeStrategy = "auto"     // Auto-merge when no conflicts
	MergeStrategyManual   MergeStrategy = "manual"   // Manual merge required
	MergeStrategyBranch   MergeStrategy = "branch"   // Create merge branch
)

// TaskResult represents the result of a single task execution.
type TaskResult struct {
	TaskID    string `json:"task_id"`
	Prompt    string `json:"prompt"`
	Status    string `json:"status"` // completed, failed, skipped
	Diff      string `json:"diff"`   // Unified diff
	Error     string `json:"error,omitempty"`
	Files     []string `json:"files"` // Modified files
}

// MergeResult represents the result of merging multiple task results.
type MergeResult struct {
	Success      bool          `json:"success"`
	Strategy     MergeStrategy `json:"strategy"`
	Conflicts    []MergeConflict `json:"conflicts,omitempty"`
	MergedDiff   string        `json:"merged_diff"`
	TotalTasks   int           `json:"total_tasks"`
	MergedTasks  int           `json:"merged_tasks"`
	FailedTasks  int           `json:"failed_tasks"`
	SkippedTasks int           `json:"skipped_tasks"`
}

// MergeConflict represents a conflict during merge.
type MergeConflict struct {
	File      string   `json:"file"`
	TaskIDs   []string `json:"task_ids"`
	Reason    string   `json:"reason"`
}

// ResultMerger merges results from multiple parallel tasks.
type ResultMerger struct{}

// NewResultMerger creates a new result merger.
func NewResultMerger() *ResultMerger {
	return &ResultMerger{}
}

// Merge combines multiple task results into a single result.
func (m *ResultMerger) Merge(results []TaskResult) (*MergeResult, error) {
	if len(results) == 0 {
		return nil, fmt.Errorf("no results to merge")
	}

	mergeResult := &MergeResult{
		TotalTasks: len(results),
		Strategy:   MergeStrategyAuto,
	}

	// Count task statuses
	for _, result := range results {
		switch result.Status {
		case "completed":
			mergeResult.MergedTasks++
		case "failed":
			mergeResult.FailedTasks++
		case "skipped":
			mergeResult.SkippedTasks++
		}
	}

	// Check for conflicts
	conflicts := m.detectMergeConflicts(results)
	if len(conflicts) > 0 {
		mergeResult.Conflicts = conflicts
		mergeResult.Strategy = MergeStrategyManual
		mergeResult.Success = false
		return mergeResult, nil
	}

	// Merge diffs
	mergedDiff, err := m.mergeDiffs(results)
	if err != nil {
		return nil, fmt.Errorf("merge diffs: %w", err)
	}

	mergeResult.MergedDiff = mergedDiff
	mergeResult.Success = true
	return mergeResult, nil
}

// detectMergeConflicts detects conflicts between task results.
func (m *ResultMerger) detectMergeConflicts(results []TaskResult) []MergeConflict {
	var conflicts []MergeConflict

	// Build file -> tasks map
	fileToTasks := make(map[string][]string)
	for _, result := range results {
		if result.Status != "completed" {
			continue
		}
		for _, file := range result.Files {
			fileToTasks[file] = append(fileToTasks[file], result.TaskID)
		}
	}

	// Detect conflicts
	for file, taskIDs := range fileToTasks {
		if len(taskIDs) > 1 {
			conflicts = append(conflicts, MergeConflict{
				File:    file,
				TaskIDs: taskIDs,
				Reason:  fmt.Sprintf("Multiple tasks modified %s", file),
			})
		}
	}

	return conflicts
}

// mergeDiffs combines diffs from multiple tasks.
func (m *ResultMerger) mergeDiffs(results []TaskResult) (string, error) {
	var merged strings.Builder

	for _, result := range results {
		if result.Status != "completed" || result.Diff == "" {
			continue
		}

		if merged.Len() > 0 {
			merged.WriteString("\n")
		}
		merged.WriteString(fmt.Sprintf("# Task: %s\n", result.TaskID))
		merged.WriteString(result.Diff)
	}

	return merged.String(), nil
}

// GetConflicts returns the list of merge conflicts.
func (m *ResultMerger) GetConflicts(result *MergeResult) []MergeConflict {
	return result.Conflicts
}

// HasConflicts checks if the merge result has conflicts.
func (m *ResultMerger) HasConflicts(result *MergeResult) bool {
	return len(result.Conflicts) > 0
}

// String returns a human-readable representation of the merge result.
func (m *ResultMerger) String(result *MergeResult) string {
	if result == nil {
		return "No merge result"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Merge Result: %s\n\n", map[bool]string{true: "Success", false: "Failed"}[result.Success]))
	sb.WriteString(fmt.Sprintf("Strategy: %s\n", result.Strategy))
	sb.WriteString(fmt.Sprintf("Total tasks: %d\n", result.TotalTasks))
	sb.WriteString(fmt.Sprintf("Merged: %d\n", result.MergedTasks))
	sb.WriteString(fmt.Sprintf("Failed: %d\n", result.FailedTasks))
	sb.WriteString(fmt.Sprintf("Skipped: %d\n", result.SkippedTasks))

	if len(result.Conflicts) > 0 {
		sb.WriteString(fmt.Sprintf("\nConflicts: %d\n", len(result.Conflicts)))
		for _, conflict := range result.Conflicts {
			sb.WriteString(fmt.Sprintf("  - %s: %s\n", conflict.File, conflict.Reason))
		}
	}

	return sb.String()
}

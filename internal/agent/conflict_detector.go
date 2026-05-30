// Package agent provides conflict detection for parallel task execution.
//
// ConflictDetector analyzes task analyses to detect potential file conflicts
// when multiple tasks modify the same files.
package agent

import (
	"fmt"
	"strings"
)

// ConflictType represents the type of file conflict.
type ConflictType string

const (
	ConflictTypeModifyModify ConflictType = "modify-modify" // Both tasks modify the same file
	ConflictTypeModifyDelete ConflictType = "modify-delete" // One modifies, another deletes
	ConflictTypeDeleteDelete ConflictType = "delete-delete" // Both delete the same file
)

// FileConflict represents a conflict between two tasks on a specific file.
type FileConflict struct {
	File      string       `json:"file"`
	TaskIDs   []string     `json:"task_ids"`   // Tasks involved in the conflict
	ConflictType ConflictType `json:"conflict_type"`
	Severity  string       `json:"severity"`   // low, medium, high
}

// ConflictDetectionResult contains all detected conflicts.
type ConflictDetectionResult struct {
	Conflicts    []FileConflict `json:"conflicts"`
	HasConflicts bool           `json:"has_conflicts"`
	TotalFiles   int            `json:"total_files"`
	ConflictedFiles int         `json:"conflicted_files"`
}

// ConflictDetector detects file conflicts between tasks.
type ConflictDetector struct{}

// NewConflictDetector creates a new conflict detector.
func NewConflictDetector() *ConflictDetector {
	return &ConflictDetector{}
}

// Detect analyzes task analyses and returns detected conflicts.
func (d *ConflictDetector) Detect(analyses []TaskAnalysis) *ConflictDetectionResult {
	result := &ConflictDetectionResult{
		Conflicts: []FileConflict{},
	}

	if len(analyses) == 0 {
		return result
	}

	// Build file -> tasks map
	fileToTasks := make(map[string][]string)
	for _, analysis := range analyses {
		for _, file := range analysis.Files {
			fileToTasks[file] = append(fileToTasks[file], analysis.TaskID)
		}
	}

	result.TotalFiles = len(fileToTasks)

	// Detect conflicts
	for file, taskIDs := range fileToTasks {
		if len(taskIDs) > 1 {
			conflict := FileConflict{
				File:         file,
				TaskIDs:      taskIDs,
				ConflictType: ConflictTypeModifyModify,
				Severity:     d.calculateSeverity(file, taskIDs),
			}
			result.Conflicts = append(result.Conflicts, conflict)
			result.ConflictedFiles++
		}
	}

	result.HasConflicts = len(result.Conflicts) > 0
	return result
}

// calculateSeverity determines the severity of a conflict.
func (d *ConflictDetector) calculateSeverity(file string, taskIDs []string) string {
	// High severity for critical files
	criticalFiles := []string{"main.go", "app.go", "index.tsx", "App.tsx", "package.json", "go.mod"}
	for _, critical := range criticalFiles {
		if strings.HasSuffix(file, critical) {
			return "high"
		}
	}

	// Medium severity for config files
	configExtensions := []string{".json", ".yaml", ".yml", ".toml", ".env", ".config"}
	for _, ext := range configExtensions {
		if strings.HasSuffix(strings.ToLower(file), ext) {
			return "medium"
		}
	}

	// Low severity for everything else
	return "low"
}

// GetConflictsBySeverity returns conflicts filtered by severity.
func (d *ConflictDetector) GetConflictsBySeverity(result *ConflictDetectionResult, severity string) []FileConflict {
	var filtered []FileConflict
	for _, conflict := range result.Conflicts {
		if conflict.Severity == severity {
			filtered = append(filtered, conflict)
		}
	}
	return filtered
}

// GetConflictsByTask returns all conflicts involving a specific task.
func (d *ConflictDetector) GetConflictsByTask(result *ConflictDetectionResult, taskID string) []FileConflict {
	var filtered []FileConflict
	for _, conflict := range result.Conflicts {
		for _, id := range conflict.TaskIDs {
			if id == taskID {
				filtered = append(filtered, conflict)
				break
			}
		}
	}
	return filtered
}

// GetAffectedTasks returns all task IDs that have conflicts.
func (d *ConflictDetector) GetAffectedTasks(result *ConflictDetectionResult) []string {
	taskSet := make(map[string]bool)
	for _, conflict := range result.Conflicts {
		for _, taskID := range conflict.TaskIDs {
			taskSet[taskID] = true
		}
	}

	var tasks []string
	for taskID := range taskSet {
		tasks = append(tasks, taskID)
	}
	return tasks
}

// String returns a human-readable representation of the conflicts.
func (d *ConflictDetector) String(result *ConflictDetectionResult) string {
	if !result.HasConflicts {
		return "No conflicts detected"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Conflicts detected: %d files affected\n\n", result.ConflictedFiles))

	for _, conflict := range result.Conflicts {
		sb.WriteString(fmt.Sprintf("File: %s\n", conflict.File))
		sb.WriteString(fmt.Sprintf("  Type: %s\n", conflict.ConflictType))
		sb.WriteString(fmt.Sprintf("  Severity: %s\n", conflict.Severity))
		sb.WriteString(fmt.Sprintf("  Tasks: %s\n", strings.Join(conflict.TaskIDs, ", ")))
		sb.WriteString("\n")
	}

	return sb.String()
}

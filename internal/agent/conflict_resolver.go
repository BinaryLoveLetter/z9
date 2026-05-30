// Package agent provides conflict resolution strategies for parallel task execution.
//
// ConflictResolver offers multiple strategies for handling file conflicts:
// - Skip: Skip the conflicting task
// - Serial: Execute conflicting tasks serially
// - Manual: Let user decide
package agent

import (
	"fmt"
	"strings"
)

// ResolutionStrategy represents the strategy for resolving conflicts.
type ResolutionStrategy string

const (
	StrategySkip   ResolutionStrategy = "skip"   // Skip the conflicting task
	StrategySerial ResolutionStrategy = "serial" // Execute conflicting tasks serially
	StrategyManual ResolutionStrategy = "manual" // Let user decide
)

// Resolution represents the resolution for a specific conflict.
type Resolution struct {
	Conflict FileConflict     `json:"conflict"`
	Strategy ResolutionStrategy `json:"strategy"`
	TaskID   string           `json:"task_id,omitempty"` // Task to skip (for skip strategy)
	Reason   string           `json:"reason"`
}

// ResolutionResult contains all resolutions for conflicts.
type ResolutionResult struct {
	Resolutions []Resolution     `json:"resolutions"`
	Strategy    ResolutionStrategy `json:"strategy"`
	SkippedTasks []string         `json:"skipped_tasks"`
	SerialTasks  []string         `json:"serial_tasks"` // Tasks that should run serially
}

// ConflictResolver resolves conflicts between tasks.
type ConflictResolver struct{}

// NewConflictResolver creates a new conflict resolver.
func NewConflictResolver() *ConflictResolver {
	return &ConflictResolver{}
}

// Resolve resolves conflicts using the specified strategy.
func (r *ConflictResolver) Resolve(detectionResult *ConflictDetectionResult, strategy ResolutionStrategy) *ResolutionResult {
	result := &ResolutionResult{
		Resolutions: []Resolution{},
		Strategy:    strategy,
	}

	if !detectionResult.HasConflicts {
		return result
	}

	switch strategy {
	case StrategySkip:
		r.resolveBySkip(detectionResult, result)
	case StrategySerial:
		r.resolveBySerial(detectionResult, result)
	case StrategyManual:
		r.resolveByManual(detectionResult, result)
	}

	return result
}

// resolveBySkip resolves conflicts by skipping one of the conflicting tasks.
func (r *ConflictResolver) resolveBySkip(detectionResult *ConflictDetectionResult, result *ResolutionResult) {
	// Keep track of tasks to skip
	skipSet := make(map[string]bool)

	for _, conflict := range detectionResult.Conflicts {
		// Skip the last task in the conflict (arbitrary choice)
		if len(conflict.TaskIDs) >= 2 {
			taskToSkip := conflict.TaskIDs[len(conflict.TaskIDs)-1]
			if !skipSet[taskToSkip] {
				skipSet[taskToSkip] = true
				result.SkippedTasks = append(result.SkippedTasks, taskToSkip)
				result.Resolutions = append(result.Resolutions, Resolution{
					Conflict: conflict,
					Strategy: StrategySkip,
					TaskID:   taskToSkip,
					Reason:   fmt.Sprintf("Skipping %s to avoid conflict on %s", taskToSkip, conflict.File),
				})
			}
		}
	}
}

// resolveBySerial resolves conflicts by making conflicting tasks run serially.
func (r *ConflictResolver) resolveBySerial(detectionResult *ConflictDetectionResult, result *ResolutionResult) {
	// Collect all tasks that have conflicts
	taskSet := make(map[string]bool)
	for _, conflict := range detectionResult.Conflicts {
		for _, taskID := range conflict.TaskIDs {
			taskSet[taskID] = true
		}
	}

	// Convert to slice
	for taskID := range taskSet {
		result.SerialTasks = append(result.SerialTasks, taskID)
	}

	result.Resolutions = append(result.Resolutions, Resolution{
		Conflict: FileConflict{},
		Strategy: StrategySerial,
		Reason:   fmt.Sprintf("Tasks %s will run serially due to conflicts", strings.Join(result.SerialTasks, ", ")),
	})
}

// resolveByManual marks conflicts for manual resolution.
func (r *ConflictResolver) resolveByManual(detectionResult *ConflictDetectionResult, result *ResolutionResult) {
	for _, conflict := range detectionResult.Conflicts {
		result.Resolutions = append(result.Resolutions, Resolution{
			Conflict: conflict,
			Strategy: StrategyManual,
			Reason:   fmt.Sprintf("Manual resolution required for conflict on %s", conflict.File),
		})
	}
}

// GetSkippedTasks returns the list of tasks to skip.
func (r *ConflictResolver) GetSkippedTasks(result *ResolutionResult) []string {
	return result.SkippedTasks
}

// GetSerialTasks returns the list of tasks that should run serially.
func (r *ConflictResolver) GetSerialTasks(result *ResolutionResult) []string {
	return result.SerialTasks
}

// String returns a human-readable representation of the resolutions.
func (r *ConflictResolver) String(result *ResolutionResult) string {
	if len(result.Resolutions) == 0 {
		return "No resolutions needed"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Resolution strategy: %s\n\n", result.Strategy))

	for _, resolution := range result.Resolutions {
		sb.WriteString(fmt.Sprintf("Conflict: %s\n", resolution.Conflict.File))
		sb.WriteString(fmt.Sprintf("  Strategy: %s\n", resolution.Strategy))
		sb.WriteString(fmt.Sprintf("  Reason: %s\n", resolution.Reason))
		if resolution.TaskID != "" {
			sb.WriteString(fmt.Sprintf("  Task: %s\n", resolution.TaskID))
		}
		sb.WriteString("\n")
	}

	if len(result.SkippedTasks) > 0 {
		sb.WriteString(fmt.Sprintf("Skipped tasks: %s\n", strings.Join(result.SkippedTasks, ", ")))
	}
	if len(result.SerialTasks) > 0 {
		sb.WriteString(fmt.Sprintf("Serial tasks: %s\n", strings.Join(result.SerialTasks, ", ")))
	}

	return sb.String()
}

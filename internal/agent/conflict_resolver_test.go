package agent

import (
	"testing"
)

func TestNewConflictResolver(t *testing.T) {
	resolver := NewConflictResolver()
	if resolver == nil {
		t.Fatal("expected non-nil resolver")
	}
}

func TestResolve_NoConflicts(t *testing.T) {
	resolver := NewConflictResolver()

	detectionResult := &ConflictDetectionResult{
		HasConflicts: false,
		Conflicts:    []FileConflict{},
	}

	result := resolver.Resolve(detectionResult, StrategySkip)
	if len(result.Resolutions) != 0 {
		t.Errorf("expected 0 resolutions, got %d", len(result.Resolutions))
	}
}

func TestResolve_SkipStrategy(t *testing.T) {
	resolver := NewConflictResolver()

	detectionResult := &ConflictDetectionResult{
		HasConflicts: true,
		Conflicts: []FileConflict{
			{
				File:    "login.go",
				TaskIDs: []string{"task-0", "task-1"},
			},
		},
	}

	result := resolver.Resolve(detectionResult, StrategySkip)
	if len(result.SkippedTasks) != 1 {
		t.Errorf("expected 1 skipped task, got %d", len(result.SkippedTasks))
	}
	if result.SkippedTasks[0] != "task-1" {
		t.Errorf("expected task-1 to be skipped, got %s", result.SkippedTasks[0])
	}
}

func TestResolve_SerialStrategy(t *testing.T) {
	resolver := NewConflictResolver()

	detectionResult := &ConflictDetectionResult{
		HasConflicts: true,
		Conflicts: []FileConflict{
			{
				File:    "login.go",
				TaskIDs: []string{"task-0", "task-1"},
			},
			{
				File:    "auth.go",
				TaskIDs: []string{"task-0", "task-2"},
			},
		},
	}

	result := resolver.Resolve(detectionResult, StrategySerial)
	if len(result.SerialTasks) != 3 {
		t.Errorf("expected 3 serial tasks, got %d", len(result.SerialTasks))
	}
}

func TestResolve_ManualStrategy(t *testing.T) {
	resolver := NewConflictResolver()

	detectionResult := &ConflictDetectionResult{
		HasConflicts: true,
		Conflicts: []FileConflict{
			{
				File:    "login.go",
				TaskIDs: []string{"task-0", "task-1"},
			},
		},
	}

	result := resolver.Resolve(detectionResult, StrategyManual)
	if len(result.Resolutions) != 1 {
		t.Errorf("expected 1 resolution, got %d", len(result.Resolutions))
	}
	if result.Resolutions[0].Strategy != StrategyManual {
		t.Errorf("expected manual strategy, got %s", result.Resolutions[0].Strategy)
	}
}

func TestGetSkippedTasks(t *testing.T) {
	resolver := NewConflictResolver()

	result := &ResolutionResult{
		SkippedTasks: []string{"task-1", "task-2"},
	}

	skipped := resolver.GetSkippedTasks(result)
	if len(skipped) != 2 {
		t.Errorf("expected 2 skipped tasks, got %d", len(skipped))
	}
}

func TestGetSerialTasks(t *testing.T) {
	resolver := NewConflictResolver()

	result := &ResolutionResult{
		SerialTasks: []string{"task-0", "task-1", "task-2"},
	}

	serial := resolver.GetSerialTasks(result)
	if len(serial) != 3 {
		t.Errorf("expected 3 serial tasks, got %d", len(serial))
	}
}

func TestString_NoResolutions(t *testing.T) {
	resolver := NewConflictResolver()

	result := &ResolutionResult{
		Resolutions: []Resolution{},
	}

	str := resolver.String(result)
	if str != "No resolutions needed" {
		t.Errorf("unexpected string: %s", str)
	}
}

func TestString_WithResolutions(t *testing.T) {
	resolver := NewConflictResolver()

	result := &ResolutionResult{
		Resolutions: []Resolution{
			{
				Conflict: FileConflict{File: "login.go"},
				Strategy: StrategySkip,
				TaskID:   "task-1",
				Reason:   "Skip to avoid conflict",
			},
		},
		SkippedTasks: []string{"task-1"},
	}

	str := resolver.String(result)
	if str == "" {
		t.Error("expected non-empty string")
	}
}

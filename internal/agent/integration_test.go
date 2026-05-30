package agent

import (
	"testing"
)

// TestIntegration_ParallelTaskFlow tests the complete parallel task flow.
func TestIntegration_ParallelTaskFlow(t *testing.T) {
	// Step 1: Analyze tasks
	analyzer := NewTaskAnalyzer([]string{"login.go", "user.go", "db.go"})
	prompts := []string{
		"修复登录页面 bug",
		"添加用户头像上传",
		"优化数据库查询",
	}

	analyses, err := analyzer.AnalyzeTasks(prompts)
	if err != nil {
		t.Fatalf("failed to analyze tasks: %v", err)
	}
	if len(analyses) != 3 {
		t.Fatalf("expected 3 analyses, got %d", len(analyses))
	}

	// Step 2: Build dependency graph
	graph := NewDependencyGraph()
	for _, analysis := range analyses {
		graph.AddNode(analysis.TaskID)
	}
	for _, analysis := range analyses {
		for _, depID := range analysis.Dependencies {
			graph.AddEdge(analysis.TaskID, depID)
		}
	}

	// Step 3: Get execution batches
	batches, err := graph.GetExecutionBatches()
	if err != nil {
		t.Fatalf("failed to get execution batches: %v", err)
	}
	if len(batches) == 0 {
		t.Fatal("expected at least 1 batch")
	}

	// Step 4: Detect conflicts
	detector := NewConflictDetector()
	conflictResult := detector.Detect(analyses)

	// Step 5: Resolve conflicts if any
	resolver := NewConflictResolver()
	var resolutionResult *ResolutionResult
	if conflictResult.HasConflicts {
		resolutionResult = resolver.Resolve(conflictResult, StrategySerial)
		if resolutionResult == nil {
			t.Fatal("expected resolution result")
		}
	}

	// Step 6: Merge results
	merger := NewResultMerger()
	taskResults := []TaskResult{
		{TaskID: "task-0", Status: "completed", Diff: "diff1", Files: []string{"login.go"}},
		{TaskID: "task-1", Status: "completed", Diff: "diff2", Files: []string{"user.go"}},
		{TaskID: "task-2", Status: "completed", Diff: "diff3", Files: []string{"db.go"}},
	}

	mergeResult, err := merger.Merge(taskResults)
	if err != nil {
		t.Fatalf("failed to merge results: %v", err)
	}

	// Verify merge result
	if !mergeResult.Success {
		t.Error("expected successful merge")
	}
	if mergeResult.TotalTasks != 3 {
		t.Errorf("expected 3 total tasks, got %d", mergeResult.TotalTasks)
	}
	if mergeResult.MergedTasks != 3 {
		t.Errorf("expected 3 merged tasks, got %d", mergeResult.MergedTasks)
	}
}

// TestIntegration_ConflictDetectionAndResolution tests conflict detection and resolution.
func TestIntegration_ConflictDetectionAndResolution(t *testing.T) {
	// Create analyses with conflicts
	analyses := []TaskAnalysis{
		{TaskID: "task-0", Prompt: "fix login", Files: []string{"login.go", "auth.go"}},
		{TaskID: "task-1", Prompt: "update login", Files: []string{"login.go", "user.go"}},
		{TaskID: "task-2", Prompt: "fix db", Files: []string{"db.go"}},
	}

	// Detect conflicts
	detector := NewConflictDetector()
	conflictResult := detector.Detect(analyses)

	if !conflictResult.HasConflicts {
		t.Fatal("expected conflicts")
	}
	if len(conflictResult.Conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflictResult.Conflicts))
	}

	// Resolve with skip strategy
	resolver := NewConflictResolver()
	resolutionResult := resolver.Resolve(conflictResult, StrategySkip)

	if len(resolutionResult.SkippedTasks) == 0 {
		t.Error("expected at least 1 skipped task")
	}

	// Resolve with serial strategy
	resolutionResult = resolver.Resolve(conflictResult, StrategySerial)
	if len(resolutionResult.SerialTasks) == 0 {
		t.Error("expected serial tasks")
	}
}

// TestIntegration_ParallelMergeWithConflicts tests merging results with conflicts.
func TestIntegration_ParallelMergeWithConflicts(t *testing.T) {
	merger := NewResultMerger()

	// Create results with file conflicts
	results := []TaskResult{
		{TaskID: "task-0", Status: "completed", Diff: "diff1", Files: []string{"login.go"}},
		{TaskID: "task-1", Status: "completed", Diff: "diff2", Files: []string{"login.go"}},
		{TaskID: "task-2", Status: "completed", Diff: "diff3", Files: []string{"db.go"}},
	}

	mergeResult, err := merger.Merge(results)
	if err != nil {
		t.Fatalf("failed to merge results: %v", err)
	}

	// Should detect conflict
	if mergeResult.Success {
		t.Error("expected merge failure due to conflicts")
	}
	if len(mergeResult.Conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(mergeResult.Conflicts))
	}
	if mergeResult.Strategy != MergeStrategyManual {
		t.Errorf("expected manual strategy, got %s", mergeResult.Strategy)
	}
}

// TestIntegration_ExecutionPlanner tests the execution planner.
func TestIntegration_ExecutionPlanner(t *testing.T) {
	planner := NewExecutionPlanner([]string{"login.go", "user.go", "db.go"})

	prompts := []string{
		"修复登录页面 bug",
		"添加用户头像上传",
		"优化数据库查询",
	}

	plan, err := planner.Plan(prompts)
	if err != nil {
		t.Fatalf("failed to plan: %v", err)
	}

	if plan.TotalTasks != 3 {
		t.Errorf("expected 3 tasks, got %d", plan.TotalTasks)
	}
	if len(plan.Batches) == 0 {
		t.Error("expected at least 1 batch")
	}
	if plan.GetParallelCount() == 0 {
		t.Error("expected parallel count > 0")
	}
}

// TestIntegration_DiffMerger tests the diff merger.
func TestIntegration_DiffMerger(t *testing.T) {
	merger := NewDiffMerger()

	diffs := []string{
		"diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,3 +1,4 @@\n package main\n+import \"fmt\"\n func main() {\n }",
		"diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -1,3 +1,4 @@\n package utils\n+import \"log\"\n func helper() {\n }",
	}

	result, err := merger.Merge(diffs)
	if err != nil {
		t.Fatalf("failed to merge diffs: %v", err)
	}

	if !result.Success {
		t.Error("expected successful merge")
	}
	if result.FileCount != 2 {
		t.Errorf("expected 2 files, got %d", result.FileCount)
	}
}

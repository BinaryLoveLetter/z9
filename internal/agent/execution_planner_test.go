package agent

import (
	"testing"
)

func TestNewExecutionPlanner(t *testing.T) {
	files := []string{"main.go", "handler.go"}
	planner := NewExecutionPlanner(files)
	if planner == nil {
		t.Fatal("expected non-nil planner")
	}
}

func TestPlan_Empty(t *testing.T) {
	planner := NewExecutionPlanner(nil)
	_, err := planner.Plan([]string{})
	if err == nil {
		t.Error("expected error for empty tasks")
	}
}

func TestPlan_SingleTask(t *testing.T) {
	planner := NewExecutionPlanner(nil)

	plan, err := planner.Plan([]string{"修复登录 bug"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if plan.TotalTasks != 1 {
		t.Errorf("expected 1 task, got %d", plan.TotalTasks)
	}
	if len(plan.Batches) != 1 {
		t.Errorf("expected 1 batch, got %d", len(plan.Batches))
	}
	if len(plan.Batches[0]) != 1 {
		t.Errorf("expected 1 task in batch, got %d", len(plan.Batches[0]))
	}
}

func TestPlan_MultipleTasksNoDeps(t *testing.T) {
	planner := NewExecutionPlanner(nil)

	prompts := []string{
		"修复登录 bug",
		"添加用户头像",
		"优化数据库查询",
	}

	plan, err := planner.Plan(prompts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if plan.TotalTasks != 3 {
		t.Errorf("expected 3 tasks, got %d", plan.TotalTasks)
	}

	// All tasks should be in one batch (no dependencies)
	if len(plan.Batches) != 1 {
		t.Errorf("expected 1 batch, got %d", len(plan.Batches))
	}
	if len(plan.Batches[0]) != 3 {
		t.Errorf("expected 3 tasks in batch, got %d", len(plan.Batches[0]))
	}
}

func TestPlanFromAnalyses(t *testing.T) {
	planner := NewExecutionPlanner(nil)

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Prompt: "A", Files: []string{"a.go"}},
		{TaskID: "task-1", Prompt: "B", Files: []string{"b.go"}, Dependencies: []string{"task-0"}},
		{TaskID: "task-2", Prompt: "C", Files: []string{"c.go"}},
	}

	plan, err := planner.PlanFromAnalyses(analyses)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if plan.TotalTasks != 3 {
		t.Errorf("expected 3 tasks, got %d", plan.TotalTasks)
	}

	// Should have 2 batches: [task-0, task-2], [task-1]
	if len(plan.Batches) != 2 {
		t.Errorf("expected 2 batches, got %d", len(plan.Batches))
	}
}

func TestGetParallelCount(t *testing.T) {
	planner := NewExecutionPlanner(nil)

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Prompt: "A"},
		{TaskID: "task-1", Prompt: "B"},
		{TaskID: "task-2", Prompt: "C", Dependencies: []string{"task-0"}},
	}

	plan, _ := planner.PlanFromAnalyses(analyses)

	// Max parallel should be 2 (task-0 and task-1 can run in parallel)
	if plan.GetParallelCount() != 2 {
		t.Errorf("expected max parallel 2, got %d", plan.GetParallelCount())
	}
}

func TestGetTotalBatches(t *testing.T) {
	planner := NewExecutionPlanner(nil)

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Prompt: "A"},
		{TaskID: "task-1", Prompt: "B", Dependencies: []string{"task-0"}},
	}

	plan, _ := planner.PlanFromAnalyses(analyses)

	if plan.GetTotalBatches() != 2 {
		t.Errorf("expected 2 batches, got %d", plan.GetTotalBatches())
	}
}

func TestGetTaskAnalysis(t *testing.T) {
	planner := NewExecutionPlanner(nil)

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Prompt: "fix login", Complexity: "high"},
	}

	plan, _ := planner.PlanFromAnalyses(analyses)

	analysis := plan.GetTaskAnalysis("task-0")
	if analysis == nil {
		t.Fatal("expected non-nil analysis")
	}
	if analysis.Prompt != "fix login" {
		t.Errorf("expected 'fix login', got %s", analysis.Prompt)
	}
	if analysis.Complexity != "high" {
		t.Errorf("expected 'high', got %s", analysis.Complexity)
	}
}

func TestString(t *testing.T) {
	planner := NewExecutionPlanner(nil)

	analyses := []TaskAnalysis{
		{TaskID: "task-0", Prompt: "fix login", Complexity: "high", Files: []string{"login.go"}},
		{TaskID: "task-1", Prompt: "add avatar", Complexity: "medium"},
	}

	plan, _ := planner.PlanFromAnalyses(analyses)

	str := plan.String()
	if str == "" {
		t.Error("expected non-empty string")
	}
}

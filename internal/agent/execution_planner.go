// Package agent provides execution planning for parallel task scheduling.
//
// ExecutionPlanner takes task analyses and generates an optimal execution plan
// that maximizes parallelism while respecting dependencies.
package agent

import (
	"fmt"
)

// ExecutionPlan represents the optimized execution plan.
type ExecutionPlan struct {
	Batches    [][]string          `json:"batches"`     // Batches of tasks that can run in parallel
	TaskMap    map[string]*TaskAnalysis `json:"task_map"` // Task ID -> analysis
	TotalTasks int                 `json:"total_tasks"`
}

// ExecutionPlanner generates execution plans from task analyses.
type ExecutionPlanner struct {
	analyzer *TaskAnalyzer
}

// NewExecutionPlanner creates a new execution planner.
func NewExecutionPlanner(projectFiles []string) *ExecutionPlanner {
	return &ExecutionPlanner{
		analyzer: NewTaskAnalyzer(projectFiles),
	}
}

// Plan generates an execution plan from task prompts.
func (p *ExecutionPlanner) Plan(prompts []string) (*ExecutionPlan, error) {
	if len(prompts) == 0 {
		return nil, fmt.Errorf("no tasks to plan")
	}

	// Analyze tasks
	analyses, err := p.analyzer.AnalyzeTasks(prompts)
	if err != nil {
		return nil, fmt.Errorf("analyze tasks: %w", err)
	}

	// Build dependency graph
	graph := NewDependencyGraph()
	for _, analysis := range analyses {
		graph.AddNode(analysis.TaskID)
	}

	// Add edges based on dependencies
	for _, analysis := range analyses {
		for _, depID := range analysis.Dependencies {
			if err := graph.AddEdge(analysis.TaskID, depID); err != nil {
				return nil, fmt.Errorf("add dependency %s -> %s: %w", analysis.TaskID, depID, err)
			}
		}
	}

	// Get execution batches
	batches, err := graph.GetExecutionBatches()
	if err != nil {
		return nil, fmt.Errorf("get execution batches: %w", err)
	}

	// Build task map
	taskMap := make(map[string]*TaskAnalysis)
	for i := range analyses {
		taskMap[analyses[i].TaskID] = &analyses[i]
	}

	return &ExecutionPlan{
		Batches:    batches,
		TaskMap:    taskMap,
		TotalTasks: len(analyses),
	}, nil
}

// PlanFromAnalyses generates an execution plan from existing analyses.
func (p *ExecutionPlanner) PlanFromAnalyses(analyses []TaskAnalysis) (*ExecutionPlan, error) {
	if len(analyses) == 0 {
		return nil, fmt.Errorf("no analyses to plan")
	}

	// Build dependency graph
	graph := NewDependencyGraph()
	for _, analysis := range analyses {
		graph.AddNode(analysis.TaskID)
	}

	// Add edges based on dependencies
	for _, analysis := range analyses {
		for _, depID := range analysis.Dependencies {
			if err := graph.AddEdge(analysis.TaskID, depID); err != nil {
				return nil, fmt.Errorf("add dependency %s -> %s: %w", analysis.TaskID, depID, err)
			}
		}
	}

	// Get execution batches
	batches, err := graph.GetExecutionBatches()
	if err != nil {
		return nil, fmt.Errorf("get execution batches: %w", err)
	}

	// Build task map
	taskMap := make(map[string]*TaskAnalysis)
	for i := range analyses {
		taskMap[analyses[i].TaskID] = &analyses[i]
	}

	return &ExecutionPlan{
		Batches:    batches,
		TaskMap:    taskMap,
		TotalTasks: len(analyses),
	}, nil
}

// GetParallelCount returns the maximum number of tasks that can run in parallel.
func (p *ExecutionPlan) GetParallelCount() int {
	maxParallel := 0
	for _, batch := range p.Batches {
		if len(batch) > maxParallel {
			maxParallel = len(batch)
		}
	}
	return maxParallel
}

// GetTotalBatches returns the total number of execution batches.
func (p *ExecutionPlan) GetTotalBatches() int {
	return len(p.Batches)
}

// GetTaskAnalysis returns the analysis for a specific task.
func (p *ExecutionPlan) GetTaskAnalysis(taskID string) *TaskAnalysis {
	return p.TaskMap[taskID]
}

// String returns a human-readable representation of the plan.
func (p *ExecutionPlan) String() string {
	result := fmt.Sprintf("Execution Plan: %d tasks in %d batches\n", p.TotalTasks, len(p.Batches))
	result += fmt.Sprintf("Max parallel: %d\n\n", p.GetParallelCount())

	for i, batch := range p.Batches {
		result += fmt.Sprintf("Batch %d (%d tasks):\n", i+1, len(batch))
		for _, taskID := range batch {
			analysis := p.TaskMap[taskID]
			if analysis != nil {
				result += fmt.Sprintf("  - %s: %s (complexity: %s, files: %d)\n",
					taskID, analysis.Prompt, analysis.Complexity, len(analysis.Files))
			}
		}
	}

	return result
}

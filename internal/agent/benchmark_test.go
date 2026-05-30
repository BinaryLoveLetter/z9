package agent

import (
	"fmt"
	"testing"
)

// BenchmarkTaskAnalyzer benchmarks the task analyzer.
func BenchmarkTaskAnalyzer(b *testing.B) {
	files := make([]string, 100)
	for i := 0; i < 100; i++ {
		files[i] = fmt.Sprintf("file_%d.go", i)
	}
	analyzer := NewTaskAnalyzer(files)

	prompts := []string{
		"修复登录页面 bug",
		"添加用户头像上传",
		"优化数据库查询",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = analyzer.AnalyzeTasks(prompts)
	}
}

// BenchmarkDependencyGraph benchmarks the dependency graph.
func BenchmarkDependencyGraph(b *testing.B) {
	graph := NewDependencyGraph()

	// Add 100 nodes
	for i := 0; i < 100; i++ {
		graph.AddNode(fmt.Sprintf("task-%d", i))
	}

	// Add edges
	for i := 1; i < 100; i++ {
		graph.AddEdge(fmt.Sprintf("task-%d", i), fmt.Sprintf("task-%d", i-1))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = graph.GetExecutionBatches()
	}
}

// BenchmarkConflictDetector benchmarks the conflict detector.
func BenchmarkConflictDetector(b *testing.B) {
	detector := NewConflictDetector()

	analyses := make([]TaskAnalysis, 50)
	for i := 0; i < 50; i++ {
		analyses[i] = TaskAnalysis{
			TaskID: fmt.Sprintf("task-%d", i),
			Files:  []string{fmt.Sprintf("file_%d.go", i%10)}, // Some conflicts
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = detector.Detect(analyses)
	}
}

// BenchmarkResultMerger benchmarks the result merger.
func BenchmarkResultMerger(b *testing.B) {
	merger := NewResultMerger()

	results := make([]TaskResult, 20)
	for i := 0; i < 20; i++ {
		results[i] = TaskResult{
			TaskID: fmt.Sprintf("task-%d", i),
			Status: "completed",
			Diff:   fmt.Sprintf("diff %d", i),
			Files:  []string{fmt.Sprintf("file_%d.go", i)},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = merger.Merge(results)
	}
}

// BenchmarkDiffMerger benchmarks the diff merger.
func BenchmarkDiffMerger(b *testing.B) {
	merger := NewDiffMerger()

	diffs := make([]string, 10)
	for i := 0; i < 10; i++ {
		diffs[i] = fmt.Sprintf("diff --git a/file_%d.go b/file_%d.go\n--- a/file_%d.go\n+++ b/file_%d.go\n@@ -1,3 +1,4 @@\n package main\n+import \"fmt\"\n func main() {\n }", i, i, i, i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = merger.Merge(diffs)
	}
}

// BenchmarkExecutionPlanner benchmarks the execution planner.
func BenchmarkExecutionPlanner(b *testing.B) {
	files := make([]string, 50)
	for i := 0; i < 50; i++ {
		files[i] = fmt.Sprintf("file_%d.go", i)
	}
	planner := NewExecutionPlanner(files)

	prompts := []string{
		"修复登录页面 bug",
		"添加用户头像上传",
		"优化数据库查询",
		"更新文档",
		"编写测试用例",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = planner.Plan(prompts)
	}
}

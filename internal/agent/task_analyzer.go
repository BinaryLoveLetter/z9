// Package agent provides task analysis for parallel execution.
//
// TaskAnalyzer uses LLM to analyze task prompts and extract:
// - Files that will be modified
// - Dependencies between tasks
// - Estimated complexity
package agent

import (
	"encoding/json"
	"fmt"
	"strings"
)

// TaskAnalysis represents the analysis result of a single task.
type TaskAnalysis struct {
	TaskID       string   `json:"task_id"`
	Prompt       string   `json:"prompt"`
	Files        []string `json:"files"`        // Files that will be modified
	Dependencies []string `json:"dependencies"` // Task IDs this task depends on
	Complexity   string   `json:"complexity"`   // low, medium, high
	Reasoning    string   `json:"reasoning"`    // Why these files/dependencies
}

// TaskAnalyzer analyzes task prompts to extract dependencies.
type TaskAnalyzer struct {
	// projectFiles is the list of files in the project (for context)
	projectFiles []string
}

// NewTaskAnalyzer creates a new task analyzer.
func NewTaskAnalyzer(projectFiles []string) *TaskAnalyzer {
	return &TaskAnalyzer{
		projectFiles: projectFiles,
	}
}

// AnalyzeTasks analyzes multiple task prompts and returns their analysis.
// This is a simplified version that uses keyword matching.
// For production, this should use LLM to analyze tasks.
func (a *TaskAnalyzer) AnalyzeTasks(prompts []string) ([]TaskAnalysis, error) {
	if len(prompts) == 0 {
		return nil, fmt.Errorf("no tasks to analyze")
	}

	analyses := make([]TaskAnalysis, len(prompts))
	for i, prompt := range prompts {
		analysis := TaskAnalysis{
			TaskID: fmt.Sprintf("task-%d", i),
			Prompt: prompt,
		}

		// Simple keyword-based file detection
		analysis.Files = a.detectFilesFromPrompt(prompt)
		analysis.Complexity = a.estimateComplexity(prompt)
		analysis.Reasoning = fmt.Sprintf("Detected %d files from prompt keywords", len(analysis.Files))

		analyses[i] = analysis
	}

	// Detect dependencies between tasks
	a.detectDependencies(analyses)

	return analyses, nil
}

// detectFilesFromPrompt extracts potential file paths from the prompt.
func (a *TaskAnalyzer) detectFilesFromPrompt(prompt string) []string {
	var files []string
	lowerPrompt := strings.ToLower(prompt)

	// Common file patterns
	patterns := []struct {
		keywords []string
		extensions []string
	}{
		{[]string{"登录", "login", "auth"}, []string{".tsx", ".ts", ".jsx", ".js"}},
		{[]string{"注册", "register", "signup"}, []string{".tsx", ".ts", ".jsx", ".js"}},
		{[]string{"用户", "user", "profile"}, []string{".tsx", ".ts", ".jsx", ".js"}},
		{[]string{"数据库", "database", "db", "model"}, []string{".go", ".py", ".ts", ".sql"}},
		{[]string{"api", "接口", "endpoint", "handler"}, []string{".go", ".py", ".ts"}},
		{[]string{"测试", "test", "spec"}, []string{"_test.go", ".test.ts", ".spec.ts"}},
		{[]string{"样式", "style", "css", "ui"}, []string{".css", ".scss", ".less", ".tsx"}},
		{[]string{"配置", "config", "setting"}, []string{".json", ".yaml", ".yml", ".toml", ".env"}},
		{[]string{"文档", "readme", "doc"}, []string{".md", ".txt"}},
	}

	for _, p := range patterns {
		for _, keyword := range p.keywords {
			if strings.Contains(lowerPrompt, strings.ToLower(keyword)) {
				// Find matching files from project
				for _, ext := range p.extensions {
					for _, file := range a.projectFiles {
						if strings.HasSuffix(strings.ToLower(file), ext) {
							files = append(files, file)
						}
					}
				}
				break
			}
		}
	}

	// Deduplicate
	return deduplicateFiles(files)
}

// estimateComplexity estimates task complexity based on prompt.
func (a *TaskAnalyzer) estimateComplexity(prompt string) string {
	lowerPrompt := strings.ToLower(prompt)

	// High complexity indicators
	highComplexity := []string{"重构", "refactor", "迁移", "migrate", "架构", "architecture", "优化", "optimize"}
	for _, keyword := range highComplexity {
		if strings.Contains(lowerPrompt, keyword) {
			return "high"
		}
	}

	// Medium complexity indicators
	mediumComplexity := []string{"添加", "add", "实现", "implement", "修改", "modify", "更新", "update"}
	for _, keyword := range mediumComplexity {
		if strings.Contains(lowerPrompt, keyword) {
			return "medium"
		}
	}

	return "low"
}

// detectDependencies detects dependencies between tasks.
func (a *TaskAnalyzer) detectDependencies(analyses []TaskAnalysis) {
	// Build file -> tasks map
	fileToTasks := make(map[string][]string)
	for _, analysis := range analyses {
		for _, file := range analysis.Files {
			fileToTasks[file] = append(fileToTasks[file], analysis.TaskID)
		}
	}

	// Tasks that modify the same file have dependencies
	for _, taskIDs := range fileToTasks {
		if len(taskIDs) > 1 {
			// Make later tasks depend on earlier tasks
			for i := 1; i < len(taskIDs); i++ {
				for j := 0; j < i; j++ {
					analyses[i].Dependencies = append(analyses[i].Dependencies, taskIDs[j])
				}
			}
		}
	}
}

// deduplicateFiles removes duplicate file paths.
func deduplicateFiles(files []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, file := range files {
		if !seen[file] {
			seen[file] = true
			result = append(result, file)
		}
	}
	return result
}

// TaskAnalysisToJSON converts task analysis to JSON string.
func TaskAnalysisToJSON(analyses []TaskAnalysis) (string, error) {
	data, err := json.MarshalIndent(analyses, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

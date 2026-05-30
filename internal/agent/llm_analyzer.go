// Package agent provides LLM-based task analysis for parallel execution.
//
// LLMAnalyzer uses a language model to analyze task prompts and extract:
// - Files that will be modified
// - Dependencies between tasks
// - Estimated complexity
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

// LLMAnalyzer analyzes task prompts using a language model.
type LLMAnalyzer struct {
	provider    provider.Provider
	projectFiles []string
}

// NewLLMAnalyzer creates a new LLM-based task analyzer.
func NewLLMAnalyzer(p provider.Provider, projectFiles []string) *LLMAnalyzer {
	return &LLMAnalyzer{
		provider:    p,
		projectFiles: projectFiles,
	}
}

// AnalyzeTasks analyzes multiple task prompts using LLM.
func (a *LLMAnalyzer) AnalyzeTasks(ctx context.Context, prompts []string) ([]TaskAnalysis, error) {
	if len(prompts) == 0 {
		return nil, fmt.Errorf("no tasks to analyze")
	}

	// Build file list for context
	fileList := strings.Join(a.projectFiles, "\n")
	if len(fileList) > 2000 {
		fileList = fileList[:2000] + "\n... (truncated)"
	}

	// Build prompt for LLM
	systemPrompt := `You are a task analyzer for a Go + React project called Alaric.

Project Structure:
- cmd/ - Go entry points (main.go)
- internal/ - Go backend code
  - internal/app/ - Web handlers
  - internal/agent/ - Agent system
  - internal/config/ - Configuration
  - internal/db/ - Database
  - internal/git/ - Git operations
  - internal/harness/ - Conversation harness
  - internal/mcp/ - MCP protocol
  - internal/provider/ - LLM providers
  - internal/worktree/ - Git worktrees
- frontend/src/ - React frontend
  - frontend/src/components/ - React components
    - frontend/src/components/chat/ - Chat UI
    - frontend/src/components/inspector/ - Inspector panels
    - frontend/src/components/layout/ - Layout components
  - frontend/src/store/ - State management
  - frontend/src/services/ - API services

Your job is to analyze task prompts and determine:
1. Which files each task will likely modify
2. Dependencies between tasks (if task B depends on task A's output)
3. Complexity level (low/medium/high)

You must respond with valid JSON in this exact format:
{
  "analyses": [
    {
      "task_id": "task-0",
      "files": ["file1.go", "file2.tsx"],
      "dependencies": [],
      "complexity": "medium",
      "reasoning": "This task modifies login-related files"
    }
  ]
}

Rules:
- task_id should be "task-0", "task-1", etc. matching the input order
- files should be actual file paths from the project (use the project structure above)
- dependencies should reference other task_ids if output depends on them
- complexity: "low" (simple fix, <10 lines), "medium" (new feature, 10-100 lines), "high" (refactor/architecture, >100 lines)
- Be conservative: only list files you're confident about
- If unsure about a file, don't include it
- Look for keywords in the task prompt to identify relevant files:
  - "login", "auth" → frontend/src/components/auth/, internal/auth/
  - "user", "profile" → frontend/src/components/user/, internal/user/
  - "database", "db" → internal/db/, internal/models/
  - "api", "handler" → internal/app/
  - "test" → *_test.go, *.test.ts
  - "ui", "style" → frontend/src/components/, *.css
  - "config", "settings" → internal/config/, .alaric.toml`

	userPrompt := fmt.Sprintf(`Project files:
%s

Tasks to analyze:
%s

Example analysis:
Task: "修复登录页面 bug"
Response: {"task_id": "task-0", "files": ["frontend/src/components/auth/Login.tsx", "internal/app/web_auth.go"], "dependencies": [], "complexity": "medium", "reasoning": "Login bug likely involves frontend component and backend handler"}

Task: "添加用户头像上传"
Response: {"task_id": "task-1", "files": ["frontend/src/components/user/Profile.tsx", "internal/app/web_user.go", "internal/storage/uploads.go"], "dependencies": [], "complexity": "medium", "reasoning": "Avatar upload requires frontend UI, backend handler, and storage logic"}

Analyze these tasks and return the JSON response.`, fileList, formatTasks(prompts))

	// Call LLM using provider interface
	messages := []types.Message{
		{Role: types.RoleSystem, Parts: []types.ContentPart{types.TextContent{Text: systemPrompt}}},
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: userPrompt}}},
	}

	response, err := a.provider.SendMessages(ctx, messages, "", nil)
	if err != nil {
		return nil, fmt.Errorf("LLM analysis failed: %w", err)
	}

	// Extract content from response
	content := ""
	if response != nil && len(response.Content) > 0 {
		if textPart, ok := response.Content[0].(types.TextContent); ok {
			content = textPart.Text
		}
	}

	// Parse response
	analyses, err := parseAnalysisResponse(content)
	if err != nil {
		return nil, fmt.Errorf("parse LLM response: %w", err)
	}

	// Validate and fill in task IDs
	for i := range analyses {
		if analyses[i].TaskID == "" {
			analyses[i].TaskID = fmt.Sprintf("task-%d", i)
		}
		if analyses[i].Prompt == "" && i < len(prompts) {
			analyses[i].Prompt = prompts[i]
		}
	}

	return analyses, nil
}

// formatTasks formats task prompts for the LLM.
func formatTasks(prompts []string) string {
	var sb strings.Builder
	for i, prompt := range prompts {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, prompt))
	}
	return sb.String()
}

// parseAnalysisResponse parses the LLM's JSON response.
func parseAnalysisResponse(content string) ([]TaskAnalysis, error) {
	// Try to extract JSON from response
	jsonStr := extractJSON(content)
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON found in response")
	}

	var result struct {
		Analyses []TaskAnalysis `json:"analyses"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("unmarshal JSON: %w", err)
	}

	if len(result.Analyses) == 0 {
		return nil, fmt.Errorf("no analyses in response")
	}

	return result.Analyses, nil
}

// extractJSON extracts JSON from a string that may contain other text.
func extractJSON(content string) string {
	// Find JSON object boundaries
	start := strings.Index(content, "{")
	if start == -1 {
		return ""
	}

	// Find matching closing brace
	depth := 0
	for i := start; i < len(content); i++ {
		if content[i] == '{' {
			depth++
		} else if content[i] == '}' {
			depth--
			if depth == 0 {
				return content[start : i+1]
			}
		}
	}

	return ""
}

// FallbackAnalyzer is a fallback that uses keyword matching when LLM is unavailable.
type FallbackAnalyzer struct {
	keywordAnalyzer *TaskAnalyzer
}

// NewFallbackAnalyzer creates a fallback analyzer.
func NewFallbackAnalyzer(projectFiles []string) *FallbackAnalyzer {
	return &FallbackAnalyzer{
		keywordAnalyzer: NewTaskAnalyzer(projectFiles),
	}
}

// AnalyzeTasks uses keyword matching as fallback.
func (a *FallbackAnalyzer) AnalyzeTasks(ctx context.Context, prompts []string) ([]TaskAnalysis, error) {
	return a.keywordAnalyzer.AnalyzeTasks(prompts)
}

// AnalyzerWithFallback wraps an LLM analyzer with a fallback.
type AnalyzerWithFallback struct {
	primary   *LLMAnalyzer
	fallback  *FallbackAnalyzer
	timeout   time.Duration
}

// NewAnalyzerWithFallback creates an analyzer with fallback.
func NewAnalyzerWithFallback(primary *LLMAnalyzer, fallback *FallbackAnalyzer, timeout time.Duration) *AnalyzerWithFallback {
	return &AnalyzerWithFallback{
		primary:  primary,
		fallback: fallback,
		timeout:  timeout,
	}
}

// AnalyzeTasks tries LLM first, falls back to keyword matching on error/timeout.
func (a *AnalyzerWithFallback) AnalyzeTasks(ctx context.Context, prompts []string) ([]TaskAnalysis, error) {
	// Try LLM with timeout
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	analyses, err := a.primary.AnalyzeTasks(ctx, prompts)
	if err == nil {
		return analyses, nil
	}

	// Log fallback
	fmt.Printf("LLM analysis failed (%v), falling back to keyword matching\n", err)

	// Fallback to keyword matching
	return a.fallback.AnalyzeTasks(ctx, prompts)
}

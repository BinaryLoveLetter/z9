package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 自动 Git 工作流工具
// ============================================================================

// GitAutoCommitTool 自动提交工具
type GitAutoCommitTool struct {
	BaseTool
	workingDir string
}

func NewGitAutoCommitTool(workingDir string) *GitAutoCommitTool {
	return &GitAutoCommitTool{
		BaseTool: NewBaseTool("git_auto_commit", GetToolDescription("git_auto_commit"), false, false, []schema.Field{
			{Name: "message", Type: schema.TypeString, Description: "提交消息（可选，自动生成）"},
			{Name: "files", Type: schema.TypeArray, Description: "要提交的文件列表（可选，提交所有变更）"},
			{Name: "auto_push", Type: schema.TypeBoolean, Description: "是否自动推送"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitAutoCommitTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	message := getString(input, "message")
	files, _ := input["files"].([]any)
	autoPush := getBool(input, "auto_push")

	// 构建提交请求
	safeFiles := any(files)
	if files != nil {
		safeFiles = redactedRuntimeValueSummary(files)
	}
	request := map[string]any{
		"message":   redactedRuntimeValueSummary(message),
		"files":     safeFiles,
		"auto_push": autoPush,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("自动提交请求: %s", string(requestJSON)),
	}, nil
}

func (t *GitAutoCommitTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	operation := "commit"
	if getBool(input, "auto_push") {
		operation = "commit and push"
	}
	return checkGitSideEffectPermission("git_auto_commit", operation, ctx)
}

// GitAnalyzeChangeTool 分析变更工具
type GitAnalyzeChangeTool struct {
	BaseTool
	workingDir string
}

func NewGitAnalyzeChangeTool(workingDir string) *GitAnalyzeChangeTool {
	return &GitAnalyzeChangeTool{
		BaseTool: NewBaseTool("git_analyze_change", GetToolDescription("git_analyze_change"), true, true, []schema.Field{
			{Name: "files", Type: schema.TypeArray, Description: "要分析的文件列表（可选）"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitAnalyzeChangeTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	files, _ := input["files"].([]any)

	// 构建分析请求
	request := map[string]any{
		"files": redactGitFileList(files),
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("变更分析请求: %s", string(requestJSON)),
	}, nil
}

// GitSmartPushTool 智能推送工具
type GitSmartPushTool struct {
	BaseTool
	workingDir string
}

func NewGitSmartPushTool(workingDir string) *GitSmartPushTool {
	return &GitSmartPushTool{
		BaseTool: NewBaseTool("git_smart_push", GetToolDescription("git_smart_push"), false, false, []schema.Field{
			{Name: "remote", Type: schema.TypeString, Description: "远程仓库（默认 origin）"},
			{Name: "branch", Type: schema.TypeString, Description: "分支（默认当前分支）"},
			{Name: "force", Type: schema.TypeBoolean, Description: "强制推送"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitSmartPushTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	remote := getString(input, "remote")
	branch := getString(input, "branch")
	force := getBool(input, "force")

	if remote == "" {
		remote = "origin"
	}

	// 构建推送请求
	request := map[string]any{
		"remote": redactCommandOutput(remote),
		"branch": redactCommandOutput(branch),
		"force":  force,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("智能推送请求: %s", string(requestJSON)),
	}, nil
}

func (t *GitSmartPushTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	remote := getString(input, "remote")
	branch := getString(input, "branch")
	if remote == "" {
		remote = "origin"
	}
	operation := remote
	if branch != "" {
		operation += " " + branch
	}
	if getBool(input, "force") {
		operation += " --force"
	}
	return checkGitSideEffectPermission("git_smart_push", operation, ctx)
}

// GitSmartPullTool 智能拉取工具
type GitSmartPullTool struct {
	BaseTool
	workingDir string
}

func NewGitSmartPullTool(workingDir string) *GitSmartPullTool {
	return &GitSmartPullTool{
		BaseTool: NewBaseTool("git_smart_pull", GetToolDescription("git_smart_pull"), false, false, []schema.Field{
			{Name: "remote", Type: schema.TypeString, Description: "远程仓库（默认 origin）"},
			{Name: "branch", Type: schema.TypeString, Description: "分支（默认当前分支）"},
			{Name: "rebase", Type: schema.TypeBoolean, Description: "使用 rebase"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitSmartPullTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	remote := getString(input, "remote")
	branch := getString(input, "branch")
	rebase := getBool(input, "rebase")

	if remote == "" {
		remote = "origin"
	}

	// 构建拉取请求
	request := map[string]any{
		"remote": redactCommandOutput(remote),
		"branch": redactCommandOutput(branch),
		"rebase": rebase,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("智能拉取请求: %s", string(requestJSON)),
	}, nil
}

func (t *GitSmartPullTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	remote := getString(input, "remote")
	branch := getString(input, "branch")
	if remote == "" {
		remote = "origin"
	}
	operation := remote
	if branch != "" {
		operation += " " + branch
	}
	if getBool(input, "rebase") {
		operation += " --rebase"
	}
	return checkGitSideEffectPermission("git_smart_pull", operation, ctx)
}

// GitConflictResolverTool 冲突解决工具
type GitConflictResolverTool struct {
	BaseTool
	workingDir string
}

func NewGitConflictResolverTool(workingDir string) *GitConflictResolverTool {
	return &GitConflictResolverTool{
		BaseTool: NewBaseTool("git_conflict_resolver", GetToolDescription("git_conflict_resolver"), false, false, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "冲突文件路径", Required: true},
			{Name: "strategy", Type: schema.TypeString, Description: "解决策略：ours, theirs, manual"},
		}),
		workingDir: workingDir,
	}
}

func (t *GitConflictResolverTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	strategy := getString(input, "strategy")

	if filePath == "" {
		return types.ToolResult{Error: "file_path is required", IsError: true}, nil
	}

	// 构建冲突解决请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"strategy":  redactCommandOutput(strategy),
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("冲突解决请求: %s", string(requestJSON)),
	}, nil
}

func (t *GitConflictResolverTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	filePath := getString(input, "file_path")
	strategy := getString(input, "strategy")
	operation := filePath
	if strategy != "" {
		operation += " " + strategy
	}
	return checkGitSideEffectPermission("git_conflict_resolver", operation, ctx)
}

// GitChangeAnalysis 变更分析结果
type GitChangeAnalysis struct {
	Files       []FileChange  `json:"files"`
	Summary     ChangeSummary `json:"summary"`
	Suggestions []string      `json:"suggestions"`
}

// FileChange 文件变更
type FileChange struct {
	Path      string `json:"path"`
	Status    string `json:"status"` // added, modified, deleted
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

// ChangeSummary 变更摘要
type ChangeSummary struct {
	TotalFiles int `json:"total_files"`
	Additions  int `json:"additions"`
	Deletions  int `json:"deletions"`
}

// FormatChangeAnalysis 格式化变更分析
func FormatChangeAnalysis(analysis *GitChangeAnalysis) string {
	var sb strings.Builder

	sb.WriteString("变更分析:\n\n")

	sb.WriteString("文件变更:\n")
	for _, file := range analysis.Files {
		sb.WriteString(fmt.Sprintf("  %s: %s (+%d, -%d)\n", redactCommandOutput(file.Path), file.Status, file.Additions, file.Deletions))
	}

	sb.WriteString("\n摘要:\n")
	sb.WriteString(fmt.Sprintf("  文件数: %d\n", analysis.Summary.TotalFiles))
	sb.WriteString(fmt.Sprintf("  新增: %d\n", analysis.Summary.Additions))
	sb.WriteString(fmt.Sprintf("  删除: %d\n", analysis.Summary.Deletions))

	if len(analysis.Suggestions) > 0 {
		sb.WriteString("\n建议:\n")
		for _, suggestion := range analysis.Suggestions {
			sb.WriteString(fmt.Sprintf("  - %s\n", redactCommandOutput(suggestion)))
		}
	}

	return sb.String()
}

// ChangeAnalysisToJSON 将变更分析转换为 JSON
func ChangeAnalysisToJSON(analysis *GitChangeAnalysis) string {
	data, _ := json.MarshalIndent(redactGitChangeAnalysis(analysis), "", "  ")
	return string(data)
}

func redactGitFileList(files []any) []any {
	if files == nil {
		return nil
	}
	safe := make([]any, 0, len(files))
	for _, file := range files {
		safe = append(safe, redactCommandOutput(fmt.Sprintf("%v", file)))
	}
	return safe
}

func redactGitChangeAnalysis(analysis *GitChangeAnalysis) *GitChangeAnalysis {
	if analysis == nil {
		return nil
	}
	safe := *analysis
	safe.Files = append([]FileChange(nil), analysis.Files...)
	for i := range safe.Files {
		safe.Files[i].Path = redactCommandOutput(safe.Files[i].Path)
	}
	safe.Suggestions = append([]string(nil), analysis.Suggestions...)
	for i := range safe.Suggestions {
		safe.Suggestions[i] = redactCommandOutput(safe.Suggestions[i])
	}
	return &safe
}

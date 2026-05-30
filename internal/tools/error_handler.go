package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alaric-ai/alaric/internal/errors"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 错误处理工具
// ============================================================================

// ErrorHandlerTool 错误处理工具
type ErrorHandlerTool struct {
	BaseTool
	workingDir string
}

func NewErrorHandlerTool(workingDir string) *ErrorHandlerTool {
	return &ErrorHandlerTool{
		BaseTool: NewBaseTool("error_handler", GetToolDescription("error_handler"), true, true, []schema.Field{
			{Name: "error", Type: schema.TypeString, Description: "错误信息", Required: true},
			{Name: "context", Type: schema.TypeString, Description: "错误上下文"},
		}),
		workingDir: workingDir,
	}
}

func (t *ErrorHandlerTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	errMsg := getString(input, "error")
	if errMsg == "" {
		return types.ToolResult{Error: "error is required", IsError: true}, nil
	}

	contextStr := getString(input, "context")

	// 创建用户友好错误
	err := fmt.Errorf("%s", errMsg)
	friendlyErr := errors.WrapError(err, contextStr)

	// 格式化错误
	result := errors.FormatError(friendlyErr)

	return types.ToolResult{
		Content: result,
	}, nil
}

// ErrorListTool 错误列表工具
type ErrorListTool struct {
	BaseTool
	workingDir string
}

func NewErrorListTool(workingDir string) *ErrorListTool {
	return &ErrorListTool{
		BaseTool: NewBaseTool("error_list", GetToolDescription("error_list"), true, true, []schema.Field{}),
		workingDir: workingDir,
	}
}

func (t *ErrorListTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	// 获取所有错误代码
	errorCodes := []map[string]any{
		{"code": "F001", "category": "文件操作", "title": "文件不存在"},
		{"code": "F002", "category": "文件操作", "title": "文件已存在"},
		{"code": "F003", "category": "文件操作", "title": "文件权限不足"},
		{"code": "P001", "category": "权限", "title": "权限被拒绝"},
		{"code": "A001", "category": "参数", "title": "缺少必需参数"},
		{"code": "N001", "category": "网络", "title": "网络超时"},
		{"code": "U001", "category": "认证", "title": "需要认证"},
		{"code": "S001", "category": "系统", "title": "内存不足"},
		{"code": "T001", "category": "工具", "title": "工具不存在"},
	}

	result, _ := json.MarshalIndent(errorCodes, "", "  ")
	return types.ToolResult{
		Content: string(result),
	}, nil
}

// ErrorSearchTool 错误搜索工具
type ErrorSearchTool struct {
	BaseTool
	workingDir string
}

func NewErrorSearchTool(workingDir string) *ErrorSearchTool {
	return &ErrorSearchTool{
		BaseTool: NewBaseTool("error_search", GetToolDescription("error_search"), true, true, []schema.Field{
			{Name: "keyword", Type: schema.TypeString, Description: "搜索关键词", Required: true},
		}),
		workingDir: workingDir,
	}
}

func (t *ErrorSearchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	keyword := getString(input, "keyword")
	if keyword == "" {
		return types.ToolResult{Error: "keyword is required", IsError: true}, nil
	}

	// 搜索错误
	var results []map[string]any
	for code, info := range errors.ErrorMessages {
		if contains(string(code), keyword) || contains(info.Title, keyword) || contains(info.Message, keyword) {
			results = append(results, map[string]any{
				"code":       code,
				"title":      info.Title,
				"message":    info.Message,
				"suggestion": info.Suggestion,
			})
		}
	}

	if len(results) == 0 {
		return types.ToolResult{
			Content: "未找到相关错误",
		}, nil
	}

	result, _ := json.MarshalIndent(results, "", "  ")
	return types.ToolResult{
		Content: string(result),
	}, nil
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && len(substr) > 0 && findSubstring(s, substr))
}

// findSubstring 查找子串
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// CreateFriendlyError 创建友好的工具错误结果
func CreateFriendlyError(code errors.ErrorCode, context string, originalErr error) types.ToolResult {
	friendlyErr := errors.NewUserFriendlyError(code, context, originalErr)
	return types.ToolResult{
		Error:   errors.FormatError(friendlyErr),
		IsError: true,
	}
}

// WrapToolError 包装工具错误
func WrapToolError(err error, context string) types.ToolResult {
	if err == nil {
		return types.ToolResult{}
	}

	friendlyErr := errors.WrapError(err, context)
	return types.ToolResult{
		Error:   errors.FormatError(friendlyErr),
		IsError: true,
	}
}

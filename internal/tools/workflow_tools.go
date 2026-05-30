package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/workflow"
)

// ============================================================================
// 工作流工具
// ============================================================================

// WorkflowRunTool 运行工作流工具
type WorkflowRunTool struct {
	BaseTool
	workingDir string
	manager    *workflow.WorkflowTemplateManager
}

func NewWorkflowRunTool(workingDir string) *WorkflowRunTool {
	return &WorkflowRunTool{
		BaseTool: NewBaseTool("workflow_run", GetToolDescription("workflow_run"), false, false, []schema.Field{
			{Name: "template", Type: schema.TypeString, Description: "工作流模板名称", Required: true},
			{Name: "args", Type: schema.TypeObject, Description: "工作流参数"},
		}),
		workingDir: workingDir,
		manager:    workflow.NewWorkflowTemplateManager(),
	}
}

func (t *WorkflowRunTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	templateName := getString(input, "template")
	if templateName == "" {
		return types.ToolResult{Error: "template is required", IsError: true}, nil
	}

	template, err := t.manager.GetTemplate(templateName)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	// 构建执行请求
	request := map[string]any{
		"template": templateName,
		"steps":    template.Steps,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("工作流执行请求: %s", string(requestJSON)),
	}, nil
}

// WorkflowListTool 列出工作流工具
type WorkflowListTool struct {
	BaseTool
	workingDir string
	manager    *workflow.WorkflowTemplateManager
}

func NewWorkflowListTool(workingDir string) *WorkflowListTool {
	return &WorkflowListTool{
		BaseTool: NewBaseTool("workflow_list", GetToolDescription("workflow_list"), true, true, []schema.Field{}),
		workingDir: workingDir,
		manager:    workflow.NewWorkflowTemplateManager(),
	}
}

func (t *WorkflowListTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	templates := t.manager.ListTemplates()

	var result []map[string]any
	for name, template := range templates {
		result = append(result, map[string]any{
			"name":        name,
			"description": template.Description,
			"steps":       len(template.Steps),
			"tags":        template.Tags,
		})
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// WorkflowSearchTool 搜索工作流工具
type WorkflowSearchTool struct {
	BaseTool
	workingDir string
	manager    *workflow.WorkflowTemplateManager
}

func NewWorkflowSearchTool(workingDir string) *WorkflowSearchTool {
	return &WorkflowSearchTool{
		BaseTool: NewBaseTool("workflow_search", GetToolDescription("workflow_search"), true, true, []schema.Field{
			{Name: "keyword", Type: schema.TypeString, Description: "搜索关键词", Required: true},
		}),
		workingDir: workingDir,
		manager:    workflow.NewWorkflowTemplateManager(),
	}
}

func (t *WorkflowSearchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	keyword := getString(input, "keyword")
	if keyword == "" {
		return types.ToolResult{Error: "keyword is required", IsError: true}, nil
	}

	templates := t.manager.SearchTemplates(keyword)

	if len(templates) == 0 {
		return types.ToolResult{
			Content: "未找到匹配的工作流模板",
		}, nil
	}

	var result []map[string]any
	for _, template := range templates {
		result = append(result, map[string]any{
			"name":        template.Name,
			"description": template.Description,
			"steps":       len(template.Steps),
			"tags":        template.Tags,
		})
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

// WorkflowInfoTool 工作流信息工具
type WorkflowInfoTool struct {
	BaseTool
	workingDir string
	manager    *workflow.WorkflowTemplateManager
}

func NewWorkflowInfoTool(workingDir string) *WorkflowInfoTool {
	return &WorkflowInfoTool{
		BaseTool: NewBaseTool("workflow_info", GetToolDescription("workflow_info"), true, true, []schema.Field{
			{Name: "template", Type: schema.TypeString, Description: "工作流模板名称", Required: true},
		}),
		workingDir: workingDir,
		manager:    workflow.NewWorkflowTemplateManager(),
	}
}

func (t *WorkflowInfoTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	templateName := getString(input, "template")
	if templateName == "" {
		return types.ToolResult{Error: "template is required", IsError: true}, nil
	}

	template, err := t.manager.GetTemplate(templateName)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}

	result := map[string]any{
		"name":        template.Name,
		"description": template.Description,
		"steps":       template.Steps,
		"tags":        template.Tags,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return types.ToolResult{
		Content: string(resultJSON),
	}, nil
}

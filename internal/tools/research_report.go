package tools

import (
	"context"
	"encoding/json"

	"github.com/alaric-ai/alaric/internal/research"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

type ResearchReportSubmitTool struct {
	BaseTool
}

func NewResearchReportSubmitTool() *ResearchReportSubmitTool {
	return &ResearchReportSubmitTool{BaseTool: NewBaseTool(
		"research_report_submit",
		"提交结构化研究结果供 Alaric 独立校验。只提交合成结论和真实 tool call ID，不得放入页面原文、Cookie、Token 或完整私有 URL。",
		true,
		false,
		[]schema.Field{
			{Name: "coverage", Type: schema.TypeArray, Required: true, Description: "覆盖项，含 area、summary、evidence_refs"},
			{Name: "facts", Type: schema.TypeArray, Required: true, Description: "可观察事实，含 statement、evidence_refs"},
			{Name: "inferences", Type: schema.TypeArray, Required: true, Description: "基于事实的推断，含 statement、evidence_refs"},
			{Name: "missing_data", Type: schema.TypeArray, Required: true, Description: "缺失数据、权限阻断和限制"},
			{Name: "samples", Type: schema.TypeArray, Description: "实体或账号作品样本"},
			{Name: "synthesis", Type: schema.TypeString, Required: true, Description: "交叉综合、规律、分歧和限制"},
			{Name: "recommendations", Type: schema.TypeArray, Required: true, Description: "可执行建议，含 type、action、rationale、evidence_refs"},
		},
	)}
}

func (tool *ResearchReportSubmitTool) ValidateInput(input map[string]any) error {
	if err := tool.BaseTool.ValidateInput(input); err != nil {
		return err
	}
	_, err := research.ParseSubmissionInput(input)
	return err
}

func (tool *ResearchReportSubmitTool) Execute(_ context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	submission, err := research.ParseSubmissionInput(input)
	if err != nil {
		return types.ToolResult{ToolCallID: toolCtx.CallID, Error: err.Error(), IsError: true}, nil
	}
	acknowledgement, _ := json.Marshal(map[string]any{
		"accepted":             true,
		"coverage_count":       len(submission.Coverage),
		"fact_count":           len(submission.Facts),
		"inference_count":      len(submission.Inferences),
		"missing_data_count":   len(submission.MissingData),
		"sample_count":         len(submission.Samples),
		"recommendation_count": len(submission.Recommendations),
		"synthesis_bytes":      len(submission.Synthesis),
	})
	return types.ToolResult{ToolCallID: toolCtx.CallID, Content: string(acknowledgement)}, nil
}

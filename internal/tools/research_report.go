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
		GetToolDescription("research_report_submit"),
		true,
		false,
		[]schema.Field{
			{Name: "coverage", Type: schema.TypeArray, Required: true, Description: "覆盖项数组；每项完整对象为 {area, summary, evidence_refs}。账号或创作者分析必须分别使用 5 个 canonical area：profile、content_samples、performance_patterns、audience、next_content"},
			{Name: "facts", Type: schema.TypeArray, Required: true, Description: "可观察事实数组；每项完整对象为 {statement, evidence_refs}"},
			{Name: "inferences", Type: schema.TypeArray, Required: true, Description: "基于事实的推断数组；每项完整对象为 {statement, evidence_refs}"},
			{Name: "missing_data", Type: schema.TypeArray, Required: true, Description: "字符串数组；逐项说明缺失数据、权限阻断和限制"},
			{Name: "samples", Type: schema.TypeArray, Description: "实体或账号作品样本数组；每项完整对象为 {title, observation, stable_id, permalink, evidence_locator, evidence_refs}，并至少提供 stable_id、permalink、evidence_locator 之一；evidence_locator 使用 <evidence_ref>#<locator> 格式并引用同项 evidence_refs。账号或创作者分析默认至少 5 个不同作品；若用户或当前完成契约要求更高数量，遵从更高要求"},
			{Name: "synthesis", Type: schema.TypeString, Required: true, Description: "交叉综合、规律、分歧和限制"},
			{Name: "recommendations", Type: schema.TypeArray, Required: true, Description: "可执行建议数组；每项完整对象为 {type, action, rationale, evidence_refs}"},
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
		"completion_validated": false,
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

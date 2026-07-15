package research

import (
	"fmt"
	"strings"
)

type Profile string

const (
	ProfileGeneralResearch Profile = "general_research"
	ProfileEntityAnalysis  Profile = "entity_analysis"
)

type Dimension string

const (
	DimensionCoverage        Dimension = "coverage"
	DimensionEvidence        Dimension = "evidence"
	DimensionSynthesis       Dimension = "synthesis"
	DimensionRecommendations Dimension = "recommendations"
)

type Contract struct {
	Profile            Profile     `json:"profile"`
	RequiredDimensions []Dimension `json:"required_dimensions"`
	MinSources         int         `json:"min_sources"`
	MinEvidence        int         `json:"min_evidence"`
	MinCoverage        int         `json:"min_coverage"`
	MinSamples         int         `json:"min_samples"`
	MinRecommendations int         `json:"min_recommendations"`
	MaxAttempts        int         `json:"max_attempts"`
}

func InferContract(prompt string) Contract {
	lower := strings.ToLower(strings.TrimSpace(prompt))
	profile := ProfileGeneralResearch
	entityTerms := []string{
		"账号", "博主", "创作者", "达人", "受众", "用户画像", "整体作品", "下一条视频",
		"内容选题", "内容策略", "抖音", "douyin", "tiktok", "小红书", "b站", "bilibili", "youtube", "视频号",
	}
	for _, term := range entityTerms {
		if strings.Contains(lower, term) {
			profile = ProfileEntityAnalysis
			break
		}
	}
	contract := Contract{
		Profile: profile,
		RequiredDimensions: []Dimension{
			DimensionCoverage,
			DimensionEvidence,
			DimensionSynthesis,
			DimensionRecommendations,
		},
		MinSources:         2,
		MinEvidence:        2,
		MinCoverage:        3,
		MinRecommendations: 2,
		MaxAttempts:        2,
	}
	if profile == ProfileEntityAnalysis {
		contract.MinSources = 1
		contract.MinCoverage = 5
		contract.MinSamples = 5
	}
	return contract
}

func (contract Contract) Requires(dimension Dimension) bool {
	for _, required := range contract.RequiredDimensions {
		if required == dimension {
			return true
		}
	}
	return false
}

func (contract Contract) Metadata() map[string]any {
	dimensions := make([]string, 0, len(contract.RequiredDimensions))
	for _, dimension := range contract.RequiredDimensions {
		dimensions = append(dimensions, string(dimension))
	}
	return map[string]any{
		"profile":             string(contract.Profile),
		"required_dimensions": dimensions,
		"min_sources":         contract.MinSources,
		"min_evidence":        contract.MinEvidence,
		"min_coverage":        contract.MinCoverage,
		"min_samples":         contract.MinSamples,
		"min_recommendations": contract.MinRecommendations,
		"max_attempts":        contract.MaxAttempts,
	}
}

func Prompt(contract Contract) string {
	profileRequirement := fmt.Sprintf("至少读取 %d 个有效来源并形成 %d 条覆盖项。", contract.MinSources, contract.MinCoverage)
	if contract.Profile == ProfileEntityAnalysis {
		profileRequirement = fmt.Sprintf("允许只分析一个主平台，但必须有至少 %d 次有效页面观察，并覆盖至少 %d 个作品样本。", contract.MinEvidence, contract.MinSamples)
	}
	return fmt.Sprintf(`[Alaric research completion contract]
这是研究/实体分析任务。模型负责自主研究与推理，但只有 coverage、evidence、synthesis、recommendations 四项全部通过才能宣布完成。
%s

在给用户最终回答前，必须调用 research_report_submit，字段要求：
- coverage: 覆盖面；每项包含 area、summary、evidence_refs。
- facts: 可观察事实；每项包含 statement、evidence_refs。
- inferences: 基于事实的推断；必须与 facts 分开并包含 evidence_refs。
- missing_data: 无法观察、权限受限或仍不确定的数据。
- samples: 实体/账号分析的作品样本；每项包含 title、observation、evidence_refs。
- synthesis: 交叉综合、规律、分歧和限制，不能只是资料堆砌。
- recommendations: 可执行建议；每项包含 type、action、rationale、evidence_refs。账号分析至少一项 type=next_content。

evidence_refs 必须引用本轮真实成功读取页面的 tool call ID。web_search 占位结果、失败工具、登录/滑块验证页不算证据。若被权限或验证阻断，应如实提交 missing_data，不能伪装完成。`, profileRequirement)
}

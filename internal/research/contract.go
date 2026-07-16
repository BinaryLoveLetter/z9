package research

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var explicitEntitySampleMinimumPatterns = []*regexp.Regexp{
	regexp.MustCompile(`至少[[:space:]]*([0-9]+)[[:space:]]*(个|条)[[:space:]]*((不同的?|可见)[[:space:]]*)*(作品|视频|样本)`),
	regexp.MustCompile(`at[[:space:]]+least[[:space:]]+([0-9]+)[[:space:]]+((distinct|different|visible)[[:space:]]+)*(videos?|samples?|posts?|works?)\b`),
}

var (
	englishEntityContextPattern = regexp.MustCompile(`\b(account|creator|channel|douyin|tiktok|xiaohongshu|rednote|bilibili|youtube)\b`)
	englishEntityGoalPattern    = regexp.MustCompile(`\b(audience|followers?|engagement|posts?|videos?|works?|profile)\b|\b(content[[:space:]]+(strategy|performance|themes?))\b|\bnext[[:space:]]+content\b`)
)

const (
	entityCoverageAreaProfile             = "profile"
	entityCoverageAreaContentSamples      = "content_samples"
	entityCoverageAreaPerformancePatterns = "performance_patterns"
	entityCoverageAreaAudience            = "audience"
	entityCoverageAreaNextContent         = "next_content"
)

var entityCoverageAreas = []string{
	entityCoverageAreaProfile,
	entityCoverageAreaContentSamples,
	entityCoverageAreaPerformancePatterns,
	entityCoverageAreaAudience,
	entityCoverageAreaNextContent,
}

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
	MaxObservations    int         `json:"max_observations"`
	MaxAttempts        int         `json:"max_attempts"`
}

func InferContract(prompt string) Contract {
	lower := strings.ToLower(strings.TrimSpace(prompt))
	profile := ProfileGeneralResearch
	chineseEntityTerms := []string{
		"账号", "博主", "创作者", "达人", "受众", "用户画像", "整体作品", "下一条视频",
		"内容选题", "内容策略", "抖音", "小红书", "b站", "视频号",
	}
	for _, term := range chineseEntityTerms {
		if strings.Contains(lower, term) {
			profile = ProfileEntityAnalysis
			break
		}
	}
	if profile == ProfileGeneralResearch {
		explicitAccountTarget := strings.Contains(lower, "analyze this account") || strings.Contains(lower, "analyse this account")
		contextualEntityIntent := englishEntityContextPattern.MatchString(lower) && englishEntityGoalPattern.MatchString(lower)
		if explicitAccountTarget || contextualEntityIntent {
			profile = ProfileEntityAnalysis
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
		MaxObservations:    12,
		MaxAttempts:        2,
	}
	if profile == ProfileEntityAnalysis {
		contract.MinSources = 1
		contract.MinCoverage = 5
		contract.MinSamples = 5
		for _, pattern := range explicitEntitySampleMinimumPatterns {
			for _, match := range pattern.FindAllStringSubmatch(lower, -1) {
				minimum, err := strconv.ParseUint(match[1], 10, 64)
				if err != nil || minimum > 100 {
					minimum = 100
				}
				if int(minimum) > contract.MinSamples {
					contract.MinSamples = int(minimum)
				}
			}
		}
		contract.MaxObservations = contract.MinSamples*2 + 4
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
		"max_observations":    contract.MaxObservations,
		"max_attempts":        contract.MaxAttempts,
	}
}

func Prompt(contract Contract) string {
	profileRequirement := fmt.Sprintf("至少读取 %d 个有效来源并形成 %d 条覆盖项。", contract.MinSources, contract.MinCoverage)
	if contract.Profile == ProfileEntityAnalysis {
		profileRequirement = fmt.Sprintf("允许只分析一个主平台，但必须有至少 %d 次有效页面观察，并覆盖至少 %d 个可验证稳定标识不同的作品样本。每个样本必须提供 stable_id、permalink 或 <evidence_ref>#<locator> 格式的 evidence_locator，并通过 evidence_refs 绑定成功页面观察。coverage.area 必须逐字使用这些 canonical 值：%s。", contract.MinEvidence, contract.MinSamples, strings.Join(entityCoverageAreas, ", "))
	}
	return fmt.Sprintf(`[Alaric research completion contract]
这是研究/实体分析任务。模型负责自主研究与推理，但只有 coverage、evidence、synthesis、recommendations 四项全部通过才能宣布完成。
%s
研究探索预算：最多进行 %d 次研究探索。达到预算后停止继续读取，使用已有成功证据立即调用 research_report_submit；不要用重复快照消耗预算。

在给用户最终回答前，必须调用 research_report_submit，字段要求：
- coverage: 覆盖面；每项包含 area、summary、evidence_refs。
- facts: 可观察事实；每项包含 statement、evidence_refs。
- inferences: 基于事实的推断；必须与 facts 分开并包含 evidence_refs。
- missing_data: 无法观察、权限受限或仍不确定的数据。
- samples: 实体/账号分析的作品样本；每项包含 title、observation、evidence_refs，并提供 stable_id、permalink、evidence_locator 三者之一；evidence_locator 使用 <evidence_ref>#<locator> 格式。
- synthesis: 交叉综合、规律、分歧和限制，不能只是资料堆砌。
- recommendations: 可执行建议；每项包含 type、action、rationale、evidence_refs。账号分析至少一项 type=next_content。

evidence_refs 必须引用当前任务历史中的真实成功读取页面的 tool call ID。同一 Run 的续跑可复用这些证据，但不能跨任务复用。web_search 占位结果、失败工具、登录/滑块验证页不算证据。若被权限或验证阻断，应如实提交 missing_data，不能伪装完成。`, profileRequirement, contract.MaxObservations)
}

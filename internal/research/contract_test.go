package research_test

import (
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/research"
)

func TestResearchContractAlwaysRequiresFourDimensions(t *testing.T) {
	for _, prompt := range []string{
		"调研本地 AI coding agent 的市场趋势",
		"分析这个抖音账号的作品、受众和下一条视频选题",
	} {
		contract := research.InferContract(prompt)
		want := []research.Dimension{
			research.DimensionCoverage,
			research.DimensionEvidence,
			research.DimensionSynthesis,
			research.DimensionRecommendations,
		}
		if len(contract.RequiredDimensions) != len(want) {
			t.Fatalf("required dimensions = %#v", contract.RequiredDimensions)
		}
		for _, dimension := range want {
			if !contract.Requires(dimension) {
				t.Fatalf("contract for %q does not require %s: %#v", prompt, dimension, contract)
			}
		}
		if strings.Contains(prompt, "抖音") && contract.Profile != research.ProfileEntityAnalysis {
			t.Fatalf("entity prompt profile = %s", contract.Profile)
		}
	}
}

func TestResearchContractPromptSeparatesFactsInferencesAndMissingData(t *testing.T) {
	prompt := research.Prompt(research.InferContract("分析这个博主的整体作品和受众"))
	for _, required := range []string{"research_report_submit", "facts", "inferences", "missing_data", "evidence_refs"} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("contract prompt missing %q: %s", required, prompt)
		}
	}
}

func TestEntityResearchContractRaisesSampleMinimumFromExplicitAtLeastRequirement(t *testing.T) {
	contract := research.InferContract("分析这个账号，至少 8 条视频并总结受众")
	if contract.Profile != research.ProfileEntityAnalysis {
		t.Fatalf("profile = %s, want entity analysis", contract.Profile)
	}
	if contract.MinSamples != 8 {
		t.Fatalf("min samples = %d, want 8", contract.MinSamples)
	}
	if contract.MaxObservations != 20 {
		t.Fatalf("max observations = %d, want 20 for eight requested samples", contract.MaxObservations)
	}
}

func TestEntityResearchContractReadsRealVisibleDistinctWorksWording(t *testing.T) {
	contract := research.InferContract("分析这个账号，至少 8 个不同的可见作品，再总结受众和下一条内容")
	if contract.MinSamples != 8 {
		t.Fatalf("min samples = %d, want 8 for the real account-analysis wording", contract.MinSamples)
	}
}

func TestEntityResearchContractReadsEnglishAtLeastVideoRequirement(t *testing.T) {
	contract := research.InferContract("Analyze this TikTok account using at least 8 distinct visible videos and recommend the next post")
	if contract.MinSamples != 8 {
		t.Fatalf("min samples = %d, want 8 for explicit English video requirement", contract.MinSamples)
	}
}

func TestEntityResearchContractRecognizesEnglishAccountPostsRequirement(t *testing.T) {
	contract := research.InferContract("Analyze this account using at least 9 distinct visible posts, describe its audience, and recommend the next post")
	if contract.Profile != research.ProfileEntityAnalysis {
		t.Fatalf("profile = %s, want entity analysis", contract.Profile)
	}
	if contract.MinSamples != 9 {
		t.Fatalf("min samples = %d, want 9 for explicit English post requirement", contract.MinSamples)
	}
}

func TestEntityResearchContractDoesNotTreatFollowerCountsAsSampleRequirements(t *testing.T) {
	for _, prompt := range []string{
		"分析这个账号，它至少有 1000 个粉丝",
		"Analyze this TikTok account with at least 1000 followers",
	} {
		contract := research.InferContract(prompt)
		if contract.MinSamples != 5 {
			t.Fatalf("prompt %q produced min samples %d, want conservative default 5", prompt, contract.MinSamples)
		}
	}
}

func TestGeneralResearchAccountWordingDoesNotEnableEntitySampleContract(t *testing.T) {
	contract := research.InferContract("Research account security controls using at least 20 samples")
	if contract.Profile != research.ProfileGeneralResearch || contract.MinSamples != 0 {
		t.Fatalf("ordinary account research was misclassified: %#v", contract)
	}
}

func TestEnglishAudienceOrNextContentWithoutEntityContextStaysGeneral(t *testing.T) {
	for _, prompt := range []string{
		"Research audience segmentation methods for an enterprise product launch",
		"Draft the next video for our onboarding tutorial",
		"Compare next post scheduling approaches across marketing teams",
		"Summarize audience measurement methodology",
	} {
		contract := research.InferContract(prompt)
		if contract.Profile != research.ProfileGeneralResearch || contract.MinSamples != 0 {
			t.Fatalf("ordinary research prompt %q was misclassified: %#v", prompt, contract)
		}
	}
}

func TestEnglishEntityIntentCombinesCreatorOrPlatformContextWithContentGoal(t *testing.T) {
	for _, prompt := range []string{
		"Analyze this creator's audience and recommend the next video",
		"Review the TikTok audience and recommend the next post",
		"Compare this YouTube channel's visible videos and audience",
		"Analyze this account",
	} {
		contract := research.InferContract(prompt)
		if contract.Profile != research.ProfileEntityAnalysis {
			t.Fatalf("entity prompt %q produced profile %s", prompt, contract.Profile)
		}
	}
}

func TestEntityResearchContractCapsExplicitSampleMinimumAtOneHundred(t *testing.T) {
	contract := research.InferContract("分析这个账号，至少 120 个作品样本")
	if contract.MinSamples != 100 {
		t.Fatalf("min samples = %d, want capped value 100", contract.MinSamples)
	}
}

func TestEntityResearchContractCapsLargeExplicitSampleMinimumAtOneHundred(t *testing.T) {
	contract := research.InferContract("分析这个账号，至少 1000 个作品")
	if contract.MinSamples != 100 {
		t.Fatalf("min samples = %d, want capped value 100", contract.MinSamples)
	}
}

func TestEntityResearchContractPromptNamesCanonicalCoverageAreas(t *testing.T) {
	prompt := research.Prompt(research.InferContract("分析这个博主的作品和受众"))
	for _, area := range []string{"profile", "content_samples", "performance_patterns", "audience", "next_content"} {
		if !strings.Contains(prompt, area) {
			t.Fatalf("entity contract prompt missing canonical coverage area %q: %s", area, prompt)
		}
	}
}

func TestEntityResearchContractPromptRequiresDistinctSampleIdentity(t *testing.T) {
	prompt := research.Prompt(research.InferContract("分析这个账号的作品和受众"))
	for _, required := range []string{"stable_id", "permalink", "evidence_locator", "<evidence_ref>#<locator>"} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("entity contract prompt does not explain sample identity %q: %s", required, prompt)
		}
	}
}

func TestEntityResearchContractPromptDeclaresBoundedExploration(t *testing.T) {
	contract := research.InferContract("分析这个账号，至少 8 个不同作品")
	prompt := research.Prompt(contract)
	for _, required := range []string{"最多进行 20 次研究探索", "达到预算后停止继续读取", "research_report_submit"} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("research prompt missing bounded exploration guidance %q: %s", required, prompt)
		}
	}
	metadata := contract.Metadata()
	if got, ok := metadata["max_observations"].(int); !ok || got != 20 {
		t.Fatalf("max_observations metadata = %#v, want 20", metadata["max_observations"])
	}
}

func TestResearchContractPromptScopesReusableEvidenceToCurrentRun(t *testing.T) {
	prompt := research.Prompt(research.InferContract("分析这个账号的作品和受众"))
	for _, required := range []string{
		"当前任务历史中的真实成功读取页面",
		"同一 Run 的续跑可复用",
		"不能跨任务复用",
	} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("contract prompt missing evidence scope %q: %s", required, prompt)
		}
	}
	if strings.Contains(prompt, "本轮真实成功读取页面") {
		t.Fatalf("contract prompt retained conflicting per-turn evidence wording: %s", prompt)
	}
}

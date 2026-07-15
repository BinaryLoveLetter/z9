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

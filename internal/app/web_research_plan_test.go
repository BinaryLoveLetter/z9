package app

import (
	"context"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/research"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestInferWebTaskIntentRecognizesResearchAndAccountAnalysis(t *testing.T) {
	for _, input := range []string{
		"调研最近本地 AI 智能体的发展和主要产品",
		"分析这个抖音账号的整体作品、受众群体和下一条视频做什么",
		"研究三个竞品的定位差异并给建议",
	} {
		intent := inferWebTaskIntent(input, 0)
		if intent.Kind != taskIntentResearch {
			t.Fatalf("intent for %q = %s, want research", input, intent.Kind)
		}
	}
	if intent := inferWebTaskIntent("分析这段 Go 代码并修复 bug", 0); intent.Kind == taskIntentResearch {
		t.Fatalf("code analysis was misclassified as research: %#v", intent)
	}
}

func TestResearchIntentDoesNotScheduleCodeValidation(t *testing.T) {
	strategy := inferValidationStrategy(taskIntent{Kind: taskIntentResearch}, []string{"internal/app/web_start.go", "frontend/src/App.tsx"})
	if len(strategy.Checks) != 0 {
		t.Fatalf("research should not schedule code validation: %#v", strategy.Checks)
	}
}

func TestPlanWebStartInjectsResearchCompletionContract(t *testing.T) {
	srv := &webServer{}
	plan := srv.planWebStart(context.Background(), "session-research", &webSession{}, webStartRequest{
		Message: "分析这个抖音博主的整体作品、受众群体和下一条视频选题",
	})
	contract, ok := plan.metadata["research_contract"].(map[string]any)
	if !ok || contract["profile"] != string(research.ProfileEntityAnalysis) {
		t.Fatalf("research contract metadata missing: %#v", plan.metadata)
	}
	loop, _ := plan.metadata["execution_loop"].(map[string]any)
	if loop["mode"] != "deep_research" || loop["max_retries"] != 1 {
		t.Fatalf("research execution loop missing: %#v", loop)
	}
	var systemText string
	for _, message := range plan.messages {
		if message.Role != types.RoleSystem {
			continue
		}
		for _, part := range message.Parts {
			if text, ok := part.(types.TextContent); ok {
				systemText += text.Text
			}
		}
	}
	for _, required := range []string{"research_report_submit", "evidence_refs", "missing_data"} {
		if !strings.Contains(systemText, required) {
			t.Fatalf("research system prompt missing %q: %s", required, systemText)
		}
	}
}

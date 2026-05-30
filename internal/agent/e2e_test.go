package agent

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func apiKey(t *testing.T) string {
	t.Helper()
	if os.Getenv("ALARIC_RUN_REAL_PROVIDER_E2E") != "1" {
		t.Skip("set ALARIC_RUN_REAL_PROVIDER_E2E=1 to run real provider e2e test")
	}
	k := os.Getenv("ANTHROPIC_API_KEY")
	if k == "" {
		k = os.Getenv("DEEPSEEK_API_KEY")
	}
	if k == "" {
		t.Skip("set ANTHROPIC_API_KEY or DEEPSEEK_API_KEY env to run e2e test")
	}
	return k
}

func realProvider(t *testing.T) provider.Provider {
	t.Helper()
	p, err := provider.NewProvider(types.ProviderAnthropic, provider.ProviderConfig{
		APIKey:  apiKey(t),
		BaseURL: "https://api.deepseek.com/anthropic",
		Model: types.Model{
			ID:               "deepseek-v4-pro",
			APIModel:         "deepseek-v4-pro",
			Name:             "DeepSeek V4 Pro",
			ContextWindow:    128000,
			DefaultMaxTokens: 4096,
		},
	})
	if err != nil {
		t.Fatalf("init provider: %v", err)
	}
	return p
}

// TestE2E_SimpleTask 用真实 API 执行单 Agent 简单任务
func TestE2E_SimpleTask(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real provider e2e test in short mode")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer database.Close()

	session, _ := database.CreateSession(nil, "e2e-simple", "")
	reg := NewRegistry()
	orc := NewOrchestrator(reg, database)

	_, thread, msgs, runErr := orc.SpawnSync(
		realProvider(t),
		tools.BuiltinTools(t.TempDir()),
		session.ID, "e2e-parent",
		"用中文回答：1+1等于几？只回答数字。",
		"worker",
		1, 2,
		types.ModeDefault, nil,
	)

	if runErr != nil {
		t.Fatalf("SpawnSync: %v", runErr)
	}
	t.Logf("status=%s summary=%s", thread.Status, trunc(thread.ResultSummary, 150))

	var resp string
	for _, m := range msgs {
		for _, p := range m.Parts {
			if tc, ok := p.(types.TextContent); ok {
				resp += tc.Text
			}
		}
	}
	t.Logf("response: %s", trunc(resp, 200))

	if !strings.Contains(resp, "2") && !strings.Contains(resp, "二") {
		t.Errorf("want '2', got: %s", trunc(resp, 100))
	}
	if thread.Status != types.AgentThreadCompleted {
		t.Errorf("want completed, got %s", thread.Status)
	}
}

// TestE2E_MultiAgent 用真实 API 跑完整多 Agent 编排
func TestE2E_MultiAgent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real provider multi-agent e2e test in short mode")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer database.Close()

	session, _ := database.CreateSession(nil, "e2e-multi", "")
	reg := NewRegistry()
	orc := NewOrchestrator(reg, database)
	orc.SetGovernancePolicy(GovernancePolicy{
		MaxAgents: 3, MaxDurationSeconds: 300, MaxToolCallsPerAgent: 4,
	}.Normalize())

	prov := realProvider(t)
	start := time.Now()
	result := orc.RunSequential(
		prov,
		tools.BuiltinTools(t.TempDir()),
		session.ID,
		"分析Go项目代码质量的3个关键维度，给出简短建议",
		2, 3,
		types.ModeDefault, nil,
	)
	elapsed := time.Since(start)

	t.Logf("completed in %s", elapsed.Round(time.Millisecond))
	if result.Coordinator != nil {
		t.Logf("coordinator: %s | %s", result.Coordinator.Status, trunc(result.Coordinator.Summary, 120))
	}
	for i, w := range result.Workers {
		t.Logf("worker %d: %s | %s", i+1, w.Status, trunc(w.Summary, 120))
	}
	if result.Reviewer != nil {
		t.Logf("reviewer: %s | %s", result.Reviewer.Status, trunc(result.Reviewer.Summary, 120))
	}

	if result.Coordinator == nil || len(result.Workers) == 0 || result.Reviewer == nil {
		t.Error("orchestration pipeline incomplete")
	}

	threads, _ := database.ListAgentThreads(session.ID)
	events, _ := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 100})
	t.Logf("threads=%d events=%d", len(threads), len(events))
	if len(threads) < 3 {
		t.Errorf("want >= 3 threads, got %d", len(threads))
	}
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

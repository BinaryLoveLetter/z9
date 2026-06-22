package agent

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Orchestrator 编排路径 benchmark
// 填补 SpawnParallel / Registry CAS / Unregister O(N*M) 的 benchmark 空白
// 参考: docs/PERFORMANCE_NEXT_ROUND_PLAN.md 方向四
// ============================================================================

type benchLLMProvider struct {
	name     string
	response string
	calls    atomic.Int64
}

func (p *benchLLMProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 16)
	p.calls.Add(1)
	go func() {
		defer close(ch)
		for _, r := range p.response {
			select {
			case <-ctx.Done():
				return
			case ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: string(r)}:
			}
		}
		ch <- types.ProviderEvent{Type: types.EventContentStop}
		ch <- types.ProviderEvent{Type: types.EventComplete}
	}()
	return ch
}

func (p *benchLLMProvider) Model() types.Model {
	return types.Model{ID: "bench", Name: p.name, ContextWindow: 128000}
}

func (p *benchLLMProvider) SetMaxTokens(n int64) {}

// BenchmarkOrchestratorSpawnParallel 测量 SpawnParallel 端到端开销
// 覆盖路径：governance 校验 → Registry CAS → goroutine 启动 → agent 执行。
// 该 benchmark 刻意不绑定 DB，避免 SQLite 并发写锁把纯 fan-out 成本淹没。
// SpawnParallel 的 wg.Wait 只等 spawn 注册完成，agent 执行异步进行
// benchmark 每轮后轮询 Registry.Count() 归零，确保 agent 完成避免 goroutine 累积
func BenchmarkOrchestratorSpawnParallel(b *testing.B) {
	for _, n := range []int{2, 4, 8, 16} {
		b.Run(fmt.Sprintf("tasks=%d", n), func(b *testing.B) {
			reg := NewRegistry()
			orc := NewOrchestrator(reg, nil)
			policy := DefaultGovernancePolicy(4)
			policy.MaxAgents = n
			orc.SetGovernancePolicy(policy)
			provider := &benchLLMProvider{name: "bench", response: "ok"}
			allTools := tools.BuiltinTools(b.TempDir())

			tasks := make([]string, n)
			profiles := make([]string, n)
			for i := range tasks {
				tasks[i] = fmt.Sprintf("bench task %d", i)
				profiles[i] = "worker"
			}

			b.ResetTimer()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_, _, err := orc.SpawnParallel(
					provider, allTools,
					"bench-session", "",
					tasks, profiles,
					1, 4,
					types.ModeDefault, nil,
				)
				if err != nil {
					b.Fatalf("SpawnParallel: %v", err)
				}
				// 等所有 agent 完成（registry 清空），避免 goroutine 累积
				waitBenchmarkRegistryDrained(b, reg)
			}
		})
	}
}

// BenchmarkOrchestratorRunSequential 测量 coordinator -> workers -> reviewer 串行编排开销。
// 该路径覆盖 SpawnSync、任务拆解、DB 写入 agent_threads/session_events 和结果聚合。
func BenchmarkOrchestratorRunSequential(b *testing.B) {
	database, err := db.Connect(b.TempDir())
	if err != nil {
		b.Fatalf("db connect: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "bench-sequential-session", "")
	if err != nil {
		b.Fatalf("create session: %v", err)
	}

	reg := NewRegistry()
	orc := NewOrchestrator(reg, database)
	provider := &benchLLMProvider{
		name: "bench-sequential",
		response: "- [worker] 实现最小功能\n" +
			"- [tester] 补充回归测试\n" +
			"- [reviewer] 审查结果",
	}
	allTools := tools.BuiltinTools(b.TempDir())

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		result := orc.RunSequential(
			provider, allTools,
			session.ID,
			"补齐多 Agent 编排 benchmark",
			1, 4,
			types.ModeDefault, nil,
		)
		if result == nil || result.Coordinator == nil || result.Reviewer == nil {
			b.Fatalf("RunSequential returned incomplete result: %#v", result)
		}
		if got := reg.Count(); got != 0 {
			b.Fatalf("registry should be drained, got %d active agents", got)
		}
	}
}

func waitBenchmarkRegistryDrained(b *testing.B, reg *Registry) {
	b.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for reg.Count() > 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := reg.Count(); got != 0 {
		b.Fatalf("registry should be drained, got %d active agents", got)
	}
}

// ============================================================================
// Registry 并发控制 benchmark
// ============================================================================

// BenchmarkRegistryAttemptEntryParallel 测量 Registry CAS 入口控制的并发吞吐
// AttemptEntry 用 atomic.Int32 CAS 循环，上限 MaxAgents=128，无退避
// 用 b.RunParallel 测多 goroutine 并发下的 CAS 争用
func BenchmarkRegistryAttemptEntryParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			reg := NewRegistry()
			guard, err := reg.AttemptEntry()
			if err != nil {
				b.Fatalf("AttemptEntry: %v", err)
			}
			// Release 回退计数（不 Commit），模拟 spawn 失败回滚
			guard.Release()
		}
	})
}

// BenchmarkRegistryUnregister 测量 Unregister 耗时随已注册 Agent 数增长的趋势
// Unregister 内部遍历 children map（O(N*M)），Agent 数量多时是性能热点
// 维度：agents = 10/50/100，验证 O(N*M) 假设
func BenchmarkRegistryUnregister(b *testing.B) {
	for _, n := range []int{10, 50, 100} {
		b.Run(fmt.Sprintf("agents=%d", n), func(b *testing.B) {
			b.ResetTimer()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				reg := NewRegistry()
				// 预注册 n 个 agent
				for j := 0; j < n; j++ {
					state := &State{
						ID:       fmt.Sprintf("agent-%d", j),
						Name:     fmt.Sprintf("agent-%d", j),
						ThreadID: fmt.Sprintf("thread-%d", j),
					}
					if err := reg.Register(state, ""); err != nil {
						b.Fatalf("Register: %v", err)
					}
				}
				b.StartTimer()
				// Unregister 所有 agent
				for j := 0; j < n; j++ {
					reg.Unregister(fmt.Sprintf("agent-%d", j))
				}
			}
		})
	}
}

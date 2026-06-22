package agent

import (
	"fmt"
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

// BenchmarkOrchestratorSpawnParallel 测量 SpawnParallel 端到端开销
// 覆盖路径：governance 校验 → Registry CAS → DB 写入 agent_threads → goroutine 启动 → agent 执行
// SpawnParallel 的 wg.Wait 只等 spawn 注册完成，agent 执行异步进行
// benchmark 每轮后轮询 Registry.Count() 归零，确保 agent 完成避免 goroutine 累积
func BenchmarkOrchestratorSpawnParallel(b *testing.B) {
	for _, n := range []int{2, 4, 8} {
		b.Run(fmt.Sprintf("tasks=%d", n), func(b *testing.B) {
			database, err := db.Connect(b.TempDir())
			if err != nil {
				b.Fatalf("db connect: %v", err)
			}
			defer database.Close()

			session, err := database.CreateSession(nil, "bench-session", "")
			if err != nil {
				b.Fatalf("create session: %v", err)
			}

			reg := NewRegistry()
			orc := NewOrchestrator(reg, database)
			// mockLLMProvider 在 agent_test.go 同包定义，response="ok" 让 agent 快速完成
			provider := &mockLLMProvider{name: "bench", response: "ok"}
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
					session.ID, "",
					tasks, profiles,
					1, 4,
					types.ModeDefault, nil,
				)
				if err != nil {
					b.Fatalf("SpawnParallel: %v", err)
				}
				// 等所有 agent 完成（registry 清空），避免 goroutine 累积
				deadline := time.Now().Add(10 * time.Second)
				for reg.Count() > 0 && time.Now().Before(deadline) {
					time.Sleep(time.Millisecond)
				}
			}
		})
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

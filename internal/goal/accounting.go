package goal

import (
	"math"
	"time"
)

// ============================================================================
// Accounting — 双重计费系统
// 参考: Codex goals.rs GoalAccountingSnapshot
// ============================================================================

// Accounting 计费快照
type Accounting struct {
	TurnCount     uint32        `json:"turn_count"`
	ToolCallCount uint32        `json:"tool_call_count"`
	TokenCount    uint32        `json:"token_count"`
	TokenBudget   uint32        `json:"token_budget"`
	WallClock     time.Duration `json:"wall_clock"`
	TimeBudget    time.Duration `json:"time_budget"`
	StartedAt     time.Time     `json:"started_at"`
	LastActiveAt  time.Time     `json:"last_active_at"`
}

// IsTokenExhausted Token 预算是否耗尽
func (a *Accounting) IsTokenExhausted() bool {
	if a.TokenBudget == 0 {
		return false
	}
	return a.TokenCount >= a.TokenBudget
}

// IsTimeExhausted 时间预算是否耗尽
func (a *Accounting) IsTimeExhausted() bool {
	if a.TimeBudget == 0 {
		return false
	}
	return a.WallClock >= a.TimeBudget
}

// IsBudgetExhausted 任一预算耗尽
func (a *Accounting) IsBudgetExhausted() bool {
	return a.IsTokenExhausted() || a.IsTimeExhausted()
}

// ProgressPercent Token 预算进度百分比
func (a *Accounting) ProgressPercent() float64 {
	if a.TokenBudget == 0 {
		return 0
	}
	return float64(a.TokenCount) / float64(a.TokenBudget) * 100
}

// Account 记录一次工具调用的消耗
func (a *Accounting) Account(tokens uint32, elapsed time.Duration) {
	a.TokenCount = saturatingAddUint32(a.TokenCount, tokens)
	a.WallClock += elapsed
	a.LastActiveAt = time.Now()
}

// AccountRun 原子累计一次 Harness Run 的权威用量快照。
func (a *Accounting) AccountRun(turns, toolCalls, tokens uint32, elapsed time.Duration) {
	a.TurnCount = saturatingAddUint32(a.TurnCount, turns)
	a.ToolCallCount = saturatingAddUint32(a.ToolCallCount, toolCalls)
	a.Account(tokens, elapsed)
}

// Account 记录消耗
func (g *Goal) Account(tokens uint32, elapsed time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Accounting.Account(tokens, elapsed)

	// 自动检测预算耗尽
	if g.Status == StatusActive && g.Accounting.IsBudgetExhausted() {
		g.Status = StatusBudgetLimited
	}
}

// AddTokenBudget 追加 Token 预算
func (g *Goal) AddTokenBudget(amount uint32) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Accounting.TokenBudget += amount
	if g.Status == StatusBudgetLimited {
		g.Status = StatusActive
	}
}

func saturatingAddUint32(current, delta uint32) uint32 {
	if delta > math.MaxUint32-current {
		return math.MaxUint32
	}
	return current + delta
}

// AddTimeBudget 追加时间预算
func (g *Goal) AddTimeBudget(d time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Accounting.TimeBudget += d
	if g.Status == StatusBudgetLimited {
		g.Status = StatusActive
	}
}

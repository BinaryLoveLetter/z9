package goal

// ============================================================================
// Goal System — 目标驱动的自主编程循环
// 参考: Codex goals.rs ThreadGoalStatus 四级状态机
// ============================================================================

// Status 目标状态（四级状态机）
type Status string

const (
	StatusActive        Status = "active"         // 活跃：Agent 正在执行
	StatusPaused        Status = "paused"         // 暂停：被中断或手动暂停
	StatusBudgetLimited Status = "budget_limited" // 预算受限：Token/时间预算耗尽
	StatusComplete      Status = "complete"       // 完成：目标已达成
	StatusIncomplete    Status = "incomplete"     // 未完成：执行已停止但验收未通过
	StatusFailed        Status = "failed"         // 失败
)

// IsTerminal 判断是否是终态
func (s Status) IsTerminal() bool {
	return s == StatusComplete || s == StatusIncomplete || s == StatusFailed
}

// CanResume 判断是否可以恢复
func (s Status) CanResume() bool {
	return s == StatusPaused || s == StatusBudgetLimited
}

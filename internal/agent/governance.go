package agent

import "fmt"

const (
	defaultRunMaxAgents            = 4
	defaultRunMaxEvents            = 500
	defaultRunMaxDurationSeconds   = 15 * 60
	defaultRunMaxToolCallsPerAgent = 8
	governanceModeConservative     = "conservative"
)

// GovernancePolicy defines conservative run-level limits for managed agents.
type GovernancePolicy struct {
	Mode                 string `json:"mode"`
	MaxAgents            int    `json:"max_agents"`
	MaxEvents            int    `json:"max_events"`
	MaxDurationSeconds   int    `json:"max_duration_seconds"`
	MaxToolCallsPerAgent int    `json:"max_tool_calls_per_agent"`
}

// GovernanceRequest is the candidate run shape checked against a policy.
type GovernanceRequest struct {
	AgentCount        int
	EventCount        int
	DurationSeconds   int
	ToolCallsPerAgent int
}

// GovernanceError describes a policy violation before a managed run starts.
type GovernanceError struct {
	Kind   string
	Limit  int
	Actual int
}

func (e *GovernanceError) Error() string {
	if e == nil {
		return "agent governance rejected run"
	}
	return fmt.Sprintf("agent governance rejected %s: actual %d exceeds limit %d", e.Kind, e.Actual, e.Limit)
}

// DefaultGovernancePolicy returns the baseline conservative managed-agent policy.
func DefaultGovernancePolicy(maxToolCallsPerAgent int) GovernancePolicy {
	if maxToolCallsPerAgent <= 0 {
		maxToolCallsPerAgent = defaultRunMaxToolCallsPerAgent
	}
	return GovernancePolicy{
		Mode:                 governanceModeConservative,
		MaxAgents:            defaultRunMaxAgents,
		MaxEvents:            defaultRunMaxEvents,
		MaxDurationSeconds:   defaultRunMaxDurationSeconds,
		MaxToolCallsPerAgent: maxToolCallsPerAgent,
	}
}

// Normalize fills unset or invalid limits with conservative defaults.
func (p GovernancePolicy) Normalize() GovernancePolicy {
	if p.Mode == "" {
		p.Mode = governanceModeConservative
	}
	if p.MaxAgents <= 0 {
		p.MaxAgents = defaultRunMaxAgents
	}
	if p.MaxEvents <= 0 {
		p.MaxEvents = defaultRunMaxEvents
	}
	if p.MaxDurationSeconds <= 0 {
		p.MaxDurationSeconds = defaultRunMaxDurationSeconds
	}
	if p.MaxToolCallsPerAgent <= 0 {
		p.MaxToolCallsPerAgent = defaultRunMaxToolCallsPerAgent
	}
	return p
}

// Validate rejects candidate runs that exceed the configured policy.
func (p GovernancePolicy) Validate(req GovernanceRequest) error {
	p = p.Normalize()
	// 防御性校验：负值是异常数据，直接拒绝而非静默归零
	if req.AgentCount < 0 || req.EventCount < 0 || req.DurationSeconds < 0 || req.ToolCallsPerAgent < 0 {
		return &GovernanceError{Kind: "invalid_request", Limit: 0, Actual: -1}
	}
	if req.AgentCount > p.MaxAgents {
		return &GovernanceError{Kind: "agents", Limit: p.MaxAgents, Actual: req.AgentCount}
	}
	if req.EventCount > p.MaxEvents {
		return &GovernanceError{Kind: "events", Limit: p.MaxEvents, Actual: req.EventCount}
	}
	if req.DurationSeconds > p.MaxDurationSeconds {
		return &GovernanceError{Kind: "duration_seconds", Limit: p.MaxDurationSeconds, Actual: req.DurationSeconds}
	}
	if req.ToolCallsPerAgent > p.MaxToolCallsPerAgent {
		return &GovernanceError{Kind: "tool_calls_per_agent", Limit: p.MaxToolCallsPerAgent, Actual: req.ToolCallsPerAgent}
	}
	return nil
}

// LimitText is a compact user-facing summary of the policy limits.
func (p GovernancePolicy) LimitText() string {
	p = p.Normalize()
	return fmt.Sprintf("最多 %d 个 Agent / %d 条事件 / %d 分钟 / 每 Agent %d 次工具调用",
		p.MaxAgents, p.MaxEvents, p.MaxDurationSeconds/60, p.MaxToolCallsPerAgent)
}

// FailureSummary returns a short Chinese failure summary suitable for event logs.
func (p GovernancePolicy) FailureSummary(reason string) string {
	p = p.Normalize()
	if reason == "" {
		reason = "运行被治理策略停止"
	}
	return fmt.Sprintf("%s。运行边界：%s。可减少并发 Agent、缩小任务范围，或分批继续。", reason, p.LimitText())
}

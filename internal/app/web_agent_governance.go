package app

import (
	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/types"
)

type webAgentGovernance struct {
	Mode                 string `json:"mode"`
	MaxAgents            int    `json:"max_agents"`
	MaxEvents            int    `json:"max_events"`
	MaxDurationSeconds   int    `json:"max_duration_seconds"`
	MaxToolCallsPerAgent int    `json:"max_tool_calls_per_agent"`
	ActiveAgents         int    `json:"active_agents"`
	SessionThreads       int    `json:"session_threads,omitempty"`
	RunningThreads       int    `json:"running_threads,omitempty"`
	PendingThreads       int    `json:"pending_threads,omitempty"`
	CurrentEvents        int    `json:"current_events,omitempty"`
	RemainingAgents      int    `json:"remaining_agents"`
	RemainingEvents      int    `json:"remaining_events"`
	Summary              string `json:"summary"`
	StopReason           string `json:"stop_reason,omitempty"`
}

func (s *webServer) maxToolCallsPerTurn() int {
	if s == nil {
		return 0
	}
	if cfg := s.effectiveConfig(); cfg != nil && cfg.MaxToolCallsPerTurn > 0 {
		return cfg.MaxToolCallsPerTurn
	}
	return 0
}

func (s *webServer) agentGovernanceForSession(sessionID string) webAgentGovernance {
	var policy agent.GovernancePolicy
	if s != nil && s.app != nil && s.app.AgentOrchestrator != nil {
		policy = s.app.AgentOrchestrator.GovernancePolicy()
	} else {
		policy = agent.DefaultGovernancePolicy(s.maxToolCallsPerTurn()).Normalize()
	}
	out := webAgentGovernance{
		Mode:                 policy.Mode,
		MaxAgents:            policy.MaxAgents,
		MaxEvents:            policy.MaxEvents,
		MaxDurationSeconds:   policy.MaxDurationSeconds,
		MaxToolCallsPerAgent: policy.MaxToolCallsPerAgent,
		RemainingAgents:      policy.MaxAgents,
		RemainingEvents:      policy.MaxEvents,
		Summary:              policy.LimitText(),
	}
	if s == nil || s.app == nil {
		return out
	}
	if s.app.AgentRegistry != nil {
		out.ActiveAgents = s.app.AgentRegistry.Count()
		out.RemainingAgents = clampNonNegative(policy.MaxAgents - out.ActiveAgents)
		if out.ActiveAgents >= policy.MaxAgents {
			out.StopReason = "已达到 Agent 上限"
		}
	}
	if sessionID != "" && s.app.DB != nil {
		if threads, err := s.app.DB.ListAgentThreads(sessionID); err == nil {
			out.SessionThreads = len(threads)
			for _, thread := range threads {
				switch thread.Status {
				case types.AgentThreadRunning:
					out.RunningThreads++
				case types.AgentThreadPending:
					out.PendingThreads++
				}
			}
		}
		if latest, err := s.app.DB.LatestSessionEvent(sessionID); err == nil && latest != nil {
			out.CurrentEvents = clampNonNegative(int(latest.Position))
			out.RemainingEvents = clampNonNegative(policy.MaxEvents - out.CurrentEvents)
			if out.CurrentEvents >= policy.MaxEvents && out.StopReason == "" {
				out.StopReason = "已达到事件上限"
			}
		}
	}
	return out
}

func clampNonNegative(v int) int {
	if v < 0 {
		return 0
	}
	return v
}

func countResultsByStatus(results []agent.AgentResult, status types.AgentThreadStatus) int {
	n := 0
	for _, r := range results {
		if r.Status == status {
			n++
		}
	}
	return n
}

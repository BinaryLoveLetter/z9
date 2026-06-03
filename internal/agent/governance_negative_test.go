package agent

import "testing"

func TestGovernanceValidateRejectsNegativeValues(t *testing.T) {
	p := DefaultGovernancePolicy(100)

	tests := []struct {
		name string
		req  GovernanceRequest
	}{
		{"negative_agent_count", GovernanceRequest{AgentCount: -1, ToolCallsPerAgent: 10}},
		{"negative_event_count", GovernanceRequest{EventCount: -1, ToolCallsPerAgent: 10}},
		{"negative_duration", GovernanceRequest{DurationSeconds: -1, ToolCallsPerAgent: 10}},
		{"negative_tool_calls", GovernanceRequest{ToolCallsPerAgent: -1}},
		{"all_negative", GovernanceRequest{AgentCount: -1, EventCount: -1, DurationSeconds: -1, ToolCallsPerAgent: -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := p.Validate(tt.req)
			if err == nil {
				t.Error("expected error for negative values, got nil")
			}
			govErr, ok := err.(*GovernanceError)
			if !ok {
				t.Fatalf("expected *GovernanceError, got %T", err)
			}
			if govErr.Kind != "invalid_request" {
				t.Errorf("expected Kind 'invalid_request', got %q", govErr.Kind)
			}
		})
	}
}

func TestGovernanceValidateAllowsZeroValues(t *testing.T) {
	p := DefaultGovernancePolicy(100)
	err := p.Validate(GovernanceRequest{AgentCount: 0, EventCount: 0, DurationSeconds: 0, ToolCallsPerAgent: 0})
	if err != nil {
		t.Errorf("zero values should pass validation, got %v", err)
	}
}

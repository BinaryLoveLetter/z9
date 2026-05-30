package harness

import (
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Context Layers Tests
// ============================================================================

func makeMsgs(n int, role types.MessageRole) []types.Message {
	msgs := make([]types.Message, n)
	for i := range msgs {
		msgs[i] = types.Message{
			Role:  role,
			Parts: []types.ContentPart{types.TextContent{Text: "message content"}},
		}
	}
	return msgs
}

func makeMsgsWithRole(n int) []types.Message {
	msgs := make([]types.Message, n)
	for i := range msgs {
		role := types.RoleUser
		if i%2 == 1 {
			role = types.RoleAssistant
		}
		msgs[i] = types.Message{
			Role:  role,
			Parts: []types.ContentPart{types.TextContent{Text: "content"}},
		}
	}
	return msgs
}

// ============================================================================
// applySnip Tests
// ============================================================================

func TestApplySnip_Disabled(t *testing.T) {
	h := &Harness{}
	cfg := config.CompactionConfig{
		Snip: config.SnipConfig{Enabled: false, MaxMessages: 5, MinKeepTurns: 2},
	}
	msgs := makeMsgs(10, types.RoleUser)
	result := h.applySnip(msgs, cfg)
	if len(result) != 10 {
		t.Errorf("disabled snip should return all messages, got %d", len(result))
	}
}

func TestApplySnip_UnderLimit(t *testing.T) {
	h := &Harness{}
	cfg := config.CompactionConfig{
		Snip: config.SnipConfig{Enabled: true, MaxMessages: 20, MinKeepTurns: 2},
	}
	msgs := makeMsgs(5, types.RoleUser)
	result := h.applySnip(msgs, cfg)
	if len(result) != 5 {
		t.Errorf("under limit should return all messages, got %d", len(result))
	}
}

func TestApplySnip_OverLimit(t *testing.T) {
	h := &Harness{}
	cfg := config.CompactionConfig{
		Snip: config.SnipConfig{Enabled: true, MaxMessages: 5, MinKeepTurns: 2},
	}
	msgs := makeMsgs(20, types.RoleUser)
	result := h.applySnip(msgs, cfg)
	// Should snip older messages and add a note
	if len(result) >= 20 {
		t.Errorf("expected fewer messages after snip, got %d", len(result))
	}
	// First message should be the snip note
	if len(result) > 0 {
		first := result[0]
		found := false
		for _, part := range first.Parts {
			if text, ok := part.(types.TextContent); ok && strings.Contains(text.Text, "snipped") {
				found = true
			}
		}
		if !found {
			t.Error("expected snip note as first message")
		}
	}
}

func TestApplySnip_PreservesMinKeepTurns(t *testing.T) {
	h := &Harness{}
	cfg := config.CompactionConfig{
		Snip: config.SnipConfig{Enabled: true, MaxMessages: 3, MinKeepTurns: 4},
	}
	msgs := makeMsgsWithRole(20)
	result := h.applySnip(msgs, cfg)
	// Should keep at least MinKeepTurns user messages
	userCount := 0
	for _, m := range result {
		if m.Role == types.RoleUser {
			userCount++
		}
	}
	if userCount < 4 {
		t.Errorf("expected at least 4 user messages, got %d", userCount)
	}
}

// ============================================================================
// applyMicrocompact Tests
// ============================================================================

func TestApplyMicrocompact_Disabled(t *testing.T) {
	h := &Harness{state: &State{TurnCount: 10}}
	cfg := config.CompactionConfig{
		Microcompact: config.MicrocompactConfig{Enabled: false, MaxConsecutiveTools: 3, IntervalTurns: 5},
	}
	msgs := makeMsgsWithRole(10)
	result := h.applyMicrocompact(msgs, cfg)
	if len(result) != 10 {
		t.Errorf("disabled microcompact should return all messages, got %d", len(result))
	}
}

func TestApplyMicrocompact_WrongInterval(t *testing.T) {
	h := &Harness{state: &State{TurnCount: 7}} // not divisible by 5
	cfg := config.CompactionConfig{
		Microcompact: config.MicrocompactConfig{Enabled: true, MaxConsecutiveTools: 3, IntervalTurns: 5},
	}
	msgs := makeMsgsWithRole(10)
	result := h.applyMicrocompact(msgs, cfg)
	if len(result) != 10 {
		t.Errorf("wrong interval should return all messages, got %d", len(result))
	}
}

func TestApplyMicrocompact_CondensesTools(t *testing.T) {
	h := &Harness{state: &State{TurnCount: 10}}
	cfg := config.CompactionConfig{
		Microcompact: config.MicrocompactConfig{Enabled: true, MaxConsecutiveTools: 3, IntervalTurns: 5},
	}

	// Build messages with 5 consecutive tool results
	msgs := []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "hello"}}},
	}
	for i := 0; i < 5; i++ {
		msgs = append(msgs, types.Message{
			Role:  types.RoleTool,
			Parts: []types.ContentPart{types.TextContent{Text: "tool result"}},
		})
	}
	msgs = append(msgs, types.Message{
		Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "done"}},
	})

	result := h.applyMicrocompact(msgs, cfg)
	// Should condense 5 tool messages into fewer
	if len(result) >= len(msgs) {
		t.Errorf("expected condensed messages, got %d vs %d", len(result), len(msgs))
	}
}

func TestApplyMicrocompact_BelowThreshold(t *testing.T) {
	h := &Harness{state: &State{TurnCount: 10}}
	cfg := config.CompactionConfig{
		Microcompact: config.MicrocompactConfig{Enabled: true, MaxConsecutiveTools: 5, IntervalTurns: 5},
	}

	// Only 2 tool messages (below threshold of 5)
	msgs := []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "hello"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{types.TextContent{Text: "tool1"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{types.TextContent{Text: "tool2"}}},
	}

	result := h.applyMicrocompact(msgs, cfg)
	if len(result) != 3 {
		t.Errorf("below threshold should not condense, got %d", len(result))
	}
}

func TestApplyMicrocompact_MixedRoles(t *testing.T) {
	h := &Harness{state: &State{TurnCount: 5}}
	cfg := config.CompactionConfig{
		Microcompact: config.MicrocompactConfig{Enabled: true, MaxConsecutiveTools: 2, IntervalTurns: 5},
	}

	msgs := []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "q1"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{types.TextContent{Text: "r1"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{types.TextContent{Text: "r2"}}},
		{Role: types.RoleTool, Parts: []types.ContentPart{types.TextContent{Text: "r3"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "ok"}}},
	}

	result := h.applyMicrocompact(msgs, cfg)
	// 3 consecutive tools >= threshold of 2, should be condensed
	if len(result) >= 5 {
		t.Errorf("expected condensation, got %d", len(result))
	}
}

// ============================================================================
// applyContextCollapse Tests
// ============================================================================

func TestApplyContextCollapse_Disabled(t *testing.T) {
	h := &Harness{state: &State{}}
	cfg := config.CompactionConfig{
		ContextCollapse: config.ContextCollapseConfig{Enabled: false, MaxTokens: 100, CollapseTo: 50},
	}
	msgs := makeMsgs(5, types.RoleUser)
	result := h.applyContextCollapse(msgs, cfg)
	if len(result) != 5 {
		t.Errorf("disabled collapse should return all messages, got %d", len(result))
	}
}

func TestApplyContextCollapse_UnderLimit(t *testing.T) {
	h := &Harness{state: &State{}}
	cfg := config.CompactionConfig{
		ContextCollapse: config.ContextCollapseConfig{Enabled: true, MaxTokens: 999999, CollapseTo: 100},
	}
	msgs := makeMsgs(5, types.RoleUser)
	result := h.applyContextCollapse(msgs, cfg)
	if len(result) != 5 {
		t.Errorf("under limit should return all messages, got %d", len(result))
	}
}

func TestApplyContextCollapse_OverLimit(t *testing.T) {
	h := &Harness{state: &State{}}
	// Set MaxTokens very low so any messages trigger collapse
	cfg := config.CompactionConfig{
		ContextCollapse: config.ContextCollapseConfig{Enabled: true, MaxTokens: 10, CollapseTo: 10},
	}

	// Create many messages that exceed token limit
	var msgs []types.Message
	for i := 0; i < 20; i++ {
		msgs = append(msgs, types.Message{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: "this is a long message that should consume many tokens in the estimate"}},
		})
	}

	result := h.applyContextCollapse(msgs, cfg)
	if len(result) >= len(msgs) {
		t.Errorf("expected collapse to reduce messages, got %d vs %d", len(result), len(msgs))
	}
	// Should have a collapse note as first message
	found := false
	for _, part := range result[0].Parts {
		if text, ok := part.(types.TextContent); ok && strings.Contains(text.Text, "Context Collapse") {
			found = true
		}
	}
	if !found {
		t.Error("expected context collapse note as first message")
	}
}

// ============================================================================
// estimateTokenCount / estimateMessageTokens Tests
// ============================================================================

func TestEstimateTokenCount(t *testing.T) {
	msgs := []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "hello world"}}},
		{Role: types.RoleAssistant, Parts: []types.ContentPart{types.TextContent{Text: "response"}}},
	}
	total := estimateTokenCount(msgs)
	if total <= 0 {
		t.Errorf("expected positive token count, got %d", total)
	}
}

func TestEstimateTokenCount_Empty(t *testing.T) {
	total := estimateTokenCount(nil)
	if total != 0 {
		t.Errorf("expected 0 for nil messages, got %d", total)
	}
}

func TestEstimateMessageTokens_NonTextPart(t *testing.T) {
	msg := types.Message{
		Role: types.RoleUser,
		Parts: []types.ContentPart{
			types.ToolResult{ToolCallID: "tool1", Content: "result"}, // non-text part gets 50 tokens
		},
	}
	tokens := estimateMessageTokens(msg)
	if tokens != 50 {
		t.Errorf("expected 50 for non-text part, got %d", tokens)
	}
}

// ============================================================================
// isToolResultMsg Tests
// ============================================================================

func TestIsToolResultMsg_True(t *testing.T) {
	msg := types.Message{
		Role:  types.RoleTool,
		Parts: []types.ContentPart{types.ToolResult{ToolCallID: "t1", Content: "result"}},
	}
	if !isToolResultMsg(msg) {
		t.Error("expected true for tool result message")
	}
}

func TestIsToolResultMsg_False(t *testing.T) {
	msg := types.Message{
		Role:  types.RoleUser,
		Parts: []types.ContentPart{types.TextContent{Text: "hello"}},
	}
	if isToolResultMsg(msg) {
		t.Error("expected false for non-tool message")
	}
}

// ============================================================================
// applyBudgetReduction Tests
// ============================================================================

func TestApplyBudgetReduction_Disabled(t *testing.T) {
	h := &Harness{}
	cfg := config.CompactionConfig{
		BudgetReduction: config.BudgetReductionConfig{Enabled: false},
	}
	msgs := makeMsgs(5, types.RoleUser)
	result := h.applyBudgetReduction(msgs, cfg)
	if len(result) != 5 {
		t.Errorf("disabled should return all messages, got %d", len(result))
	}
}

func TestApplyBudgetReduction_TruncatesLongUserMsg(t *testing.T) {
	h := &Harness{}
	cfg := config.CompactionConfig{
		BudgetReduction: config.BudgetReductionConfig{
			Enabled:            true,
			MaxUserMsgChars:    10,
			MaxAssistantChars:  20,
			MaxToolResultChars: 5,
		},
	}
	msgs := []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: strings.Repeat("a", 100)}}},
	}
	result := h.applyBudgetReduction(msgs, cfg)
	for _, part := range result[0].Parts {
		if text, ok := part.(types.TextContent); ok {
			if len(text.Text) > 50 { // 10 chars + truncation marker
				t.Errorf("expected truncated text, got length %d", len(text.Text))
			}
			if !strings.Contains(text.Text, "truncated") {
				t.Error("expected truncation marker")
			}
		}
	}
}

func TestApplyBudgetReduction_TruncatesToolResult(t *testing.T) {
	h := &Harness{}
	cfg := config.CompactionConfig{
		BudgetReduction: config.BudgetReductionConfig{
			Enabled:            true,
			MaxUserMsgChars:    4000,
			MaxAssistantChars:  8000,
			MaxToolResultChars: 10,
		},
	}
	msgs := []types.Message{
		{Role: types.RoleTool, Parts: []types.ContentPart{types.ToolResult{ToolCallID: "t1", Content: strings.Repeat("x", 100)}}},
	}
	result := h.applyBudgetReduction(msgs, cfg)
	for _, part := range result[0].Parts {
		if tr, ok := part.(types.ToolResult); ok {
			if len(tr.Content) > 30 {
				t.Errorf("expected truncated tool result, got length %d", len(tr.Content))
			}
		}
	}
}

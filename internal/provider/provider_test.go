package provider

import (
	"context"
	"testing"

	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// MultiProvider Tests
// ============================================================================

func TestNewMultiProvider(t *testing.T) {
	mp := NewMultiProvider()
	if mp == nil {
		t.Fatal("expected non-nil MultiProvider")
	}
	if mp.Count() != 0 {
		t.Errorf("expected 0 providers, got %d", mp.Count())
	}
}

func TestMultiProvider_Register(t *testing.T) {
	mp := NewMultiProvider()

	// Create a mock provider
	mock := &mockProvider{
		model: types.Model{
			ID:       "test-model",
			Provider: types.ProviderOpenAI,
		},
	}

	mp.Register(mock)

	if mp.Count() != 1 {
		t.Errorf("expected 1 provider, got %d", mp.Count())
	}
}

func TestMultiProvider_Get(t *testing.T) {
	mp := NewMultiProvider()

	mock := &mockProvider{
		model: types.Model{
			ID:       "test-model",
			Provider: types.ProviderOpenAI,
		},
	}

	mp.Register(mock)

	// Test Get existing provider
	p, ok := mp.Get(types.ProviderOpenAI)
	if !ok {
		t.Error("expected to find OpenAI provider")
	}
	if p == nil {
		t.Error("expected non-nil provider")
	}

	// Test Get non-existing provider
	_, ok = mp.Get(types.ProviderAnthropic)
	if ok {
		t.Error("expected not to find Anthropic provider")
	}
}

func TestMultiProvider_SetDefault(t *testing.T) {
	mp := NewMultiProvider()

	mock := &mockProvider{
		model: types.Model{
			ID:       "test-model",
			Provider: types.ProviderOpenAI,
		},
	}

	mp.Register(mock)
	mp.SetDefault(types.ProviderOpenAI)

	p, err := mp.Default()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p == nil {
		t.Error("expected non-nil provider")
	}
}

func TestMultiProvider_Default_NoDefault(t *testing.T) {
	mp := NewMultiProvider()

	_, err := mp.Default()
	if err == nil {
		t.Error("expected error when no default provider")
	}
}

func TestMultiProvider_List(t *testing.T) {
	mp := NewMultiProvider()

	mock1 := &mockProvider{
		model: types.Model{ID: "m1", Provider: types.ProviderOpenAI},
	}
	mock2 := &mockProvider{
		model: types.Model{ID: "m2", Provider: types.ProviderAnthropic},
	}

	mp.Register(mock1)
	mp.Register(mock2)

	list := mp.List()
	if len(list) != 2 {
		t.Errorf("expected 2 providers, got %d", len(list))
	}
}

// ============================================================================
// Helper Functions Tests
// ============================================================================

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		text        string
		minExpected int
	}{
		{"", 0},
		{"hello", 1},
		{"hello world", 1},
		{"这是一段中文文本", 1}, // CJK characters
		{"mixed text 混合文本", 1},
	}

	for _, tt := range tests {
		result := estimateTokens(tt.text)
		if result < tt.minExpected {
			t.Errorf("estimateTokens(%q) = %d, want >= %d", tt.text, result, tt.minExpected)
		}
	}
}

// ============================================================================
// Mock Provider
// ============================================================================

type mockProvider struct {
	model types.Model
}

func (m *mockProvider) SendMessages(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) (*types.ProviderResponse, error) {
	return &types.ProviderResponse{
		Content: []types.ContentPart{types.TextContent{Text: "mock response"}},
	}, nil
}

func (m *mockProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tools []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 1)
	ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: "mock"}
	close(ch)
	return ch
}

func (m *mockProvider) Model() types.Model {
	return m.model
}

func (m *mockProvider) SetMaxTokens(n int64) {
	// No-op
}

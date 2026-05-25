package provider

import (
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestAnthropicParseResponseMapsCacheTokens(t *testing.T) {
	p := &anthropicProvider{}
	resp := p.parseResponse(&anthropicResponse{
		Content: []anthropicContentBlock{{Type: "text", Text: "final answer"}},
		Usage: struct {
			InputTokens              int `json:"input_tokens"`
			OutputTokens             int `json:"output_tokens"`
			CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
			CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
		}{
			InputTokens:              60,
			OutputTokens:             20,
			CacheCreationInputTokens: 15,
			CacheReadInputTokens:     25,
		},
	})

	if resp.Usage.InputTokens != 100 ||
		resp.Usage.OutputTokens != 20 ||
		resp.Usage.CacheCreationTokens != 15 ||
		resp.Usage.CacheReadTokens != 25 ||
		resp.Usage.TotalInputTokens() != 100 {
		t.Fatalf("usage = %#v", resp.Usage)
	}
}

func TestAnthropicProcessStreamMapsCacheTokens(t *testing.T) {
	p := &anthropicProvider{}
	ch := make(chan types.ProviderEvent, 10)
	stream := strings.NewReader(strings.Join([]string{
		`data: {"type":"message_start","message":{"usage":{"input_tokens":60,"cache_creation_input_tokens":15,"cache_read_input_tokens":25}}}`,
		`data: {"type":"message_delta","usage":{"output_tokens":20}}`,
		`data: {"type":"message_stop"}`,
		"",
	}, "\n"))

	go func() {
		defer close(ch)
		p.processStream(stream, ch)
	}()

	var usage *types.TokenUsage
	for ev := range ch {
		if ev.Type == types.EventComplete && ev.Usage != nil {
			usage = ev.Usage
		}
	}
	if usage == nil {
		t.Fatal("expected usage event")
	}
	if usage.InputTokens != 100 ||
		usage.OutputTokens != 20 ||
		usage.CacheCreationTokens != 15 ||
		usage.CacheReadTokens != 25 ||
		usage.TotalInputTokens() != 100 {
		t.Fatalf("usage = %#v", usage)
	}
}

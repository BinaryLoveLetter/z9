package provider

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// shouldRetry Tests
// ============================================================================

func TestShouldRetry_MaxRetriesExceeded(t *testing.T) {
	retry, _, err := shouldRetry(maxRetries+1, errors.New("rate limit"))
	if retry {
		t.Error("should not retry after max retries")
	}
	if err == nil {
		t.Error("expected error")
	}
}

func TestShouldRetry_EOF(t *testing.T) {
	retry, _, err := shouldRetry(1, io.EOF)
	if retry {
		t.Error("should not retry on EOF")
	}
	if !errors.Is(err, io.EOF) {
		t.Errorf("expected EOF, got %v", err)
	}
}

func TestShouldRetry_ContextCanceled(t *testing.T) {
	retry, _, err := shouldRetry(1, context.Canceled)
	if retry {
		t.Error("should not retry on context.Canceled")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestShouldRetry_NonRetryableError(t *testing.T) {
	retry, _, err := shouldRetry(1, errors.New("invalid api key"))
	if retry {
		t.Error("should not retry non-retryable error")
	}
	if err == nil {
		t.Error("expected error")
	}
}

func TestShouldRetry_RateLimit(t *testing.T) {
	retry, delayMs, err := shouldRetry(1, errors.New("rate limit exceeded"))
	if !retry {
		t.Error("should retry on rate limit")
	}
	if delayMs <= 0 {
		t.Errorf("expected positive delay, got %d", delayMs)
	}
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestShouldRetry_RetryIndicators(t *testing.T) {
	indicators := []string{
		"quota exceeded",
		"too many requests",
		"429 status",
		"529 error",
		"500 internal server error",
		"503 service unavailable",
		"resource exhausted",
		"server error",
		"request timed out",
		"connection reset",
	}
	for _, indicator := range indicators {
		retry, _, _ := shouldRetry(1, errors.New(indicator))
		if !retry {
			t.Errorf("should retry on %q", indicator)
		}
	}
}

func TestShouldRetry_BackoffIncreases(t *testing.T) {
	_, delay1, _ := shouldRetry(1, errors.New("rate limit"))
	_, delay2, _ := shouldRetry(2, errors.New("rate limit"))
	_, delay3, _ := shouldRetry(3, errors.New("rate limit"))
	if delay2 <= delay1 || delay3 <= delay2 {
		t.Errorf("backoff should increase: %d, %d, %d", delay1, delay2, delay3)
	}
}

func TestShouldRetry_MaxDelay60s(t *testing.T) {
	_, delayMs, _ := shouldRetry(20, errors.New("rate limit"))
	if delayMs > 60000 {
		t.Errorf("delay should be capped at 60s, got %d", delayMs)
	}
}

// ============================================================================
// parseJSONToMap Tests
// ============================================================================

func TestParseJSONToMap_Valid(t *testing.T) {
	result, err := parseJSONToMap(`{"key": "value", "num": 42}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["key"] != "value" {
		t.Errorf("expected 'value', got %v", result["key"])
	}
}

func TestParseJSONToMap_Invalid(t *testing.T) {
	result, err := parseJSONToMap("not json at all")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Invalid JSON returns {"result": original_string}
	if result["result"] != "not json at all" {
		t.Errorf("expected fallback, got %v", result)
	}
}

func TestParseJSONToMap_Empty(t *testing.T) {
	result, err := parseJSONToMap("{}")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty map, got %v", result)
	}
}

// ============================================================================
// findToolName Tests
// ============================================================================

func TestFindToolName_Found(t *testing.T) {
	messages := []types.Message{
		{
			Role:  types.RoleAssistant,
			Parts: []types.ContentPart{types.ToolCall{ID: "call_1", Name: "bash"}},
		},
	}
	name := findToolName(messages, "call_1")
	if name != "bash" {
		t.Errorf("expected 'bash', got %q", name)
	}
}

func TestFindToolName_NotFound(t *testing.T) {
	messages := []types.Message{
		{
			Role:  types.RoleAssistant,
			Parts: []types.ContentPart{types.ToolCall{ID: "call_1", Name: "bash"}},
		},
	}
	name := findToolName(messages, "call_999")
	if name != "unknown" {
		t.Errorf("expected 'unknown', got %q", name)
	}
}

func TestFindToolName_EmptyMessages(t *testing.T) {
	name := findToolName(nil, "call_1")
	if name != "unknown" {
		t.Errorf("expected 'unknown', got %q", name)
	}
}

func TestFindToolName_SkipsNonAssistant(t *testing.T) {
	messages := []types.Message{
		{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.ToolCall{ID: "call_1", Name: "bash"}},
		},
	}
	name := findToolName(messages, "call_1")
	if name != "unknown" {
		t.Errorf("expected 'unknown' for non-assistant message, got %q", name)
	}
}

func TestFindToolName_MultipleParts(t *testing.T) {
	messages := []types.Message{
		{
			Role: types.RoleAssistant,
			Parts: []types.ContentPart{
				types.TextContent{Text: "let me help"},
				types.ToolCall{ID: "call_1", Name: "read_file"},
				types.ToolCall{ID: "call_2", Name: "bash"},
			},
		},
	}
	name := findToolName(messages, "call_2")
	if name != "bash" {
		t.Errorf("expected 'bash', got %q", name)
	}
}

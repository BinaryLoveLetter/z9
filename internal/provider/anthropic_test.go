package provider

import (
	"io"
	"net/http"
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

// ============================================================================
// mustParseJSON 测试
// ============================================================================

func TestMustParseJSON_Valid(t *testing.T) {
	result := mustParseJSON(`{"key": "value"}`)
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("期望 map 类型，得到 %T", result)
	}
	if m["key"] != "value" {
		t.Errorf("期望 'value'，得到 %v", m["key"])
	}
}

func TestMustParseJSON_Invalid(t *testing.T) {
	result := mustParseJSON("not json")
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("无效 JSON 应返回空 map，得到 %T", result)
	}
	if len(m) != 0 {
		t.Errorf("空 map 期望长度 0，得到 %d", len(m))
	}
}

func TestMustParseJSON_Array(t *testing.T) {
	result := mustParseJSON(`[1, 2, 3]`)
	arr, ok := result.([]any)
	if !ok {
		t.Fatalf("期望数组类型，得到 %T", result)
	}
	if len(arr) != 3 {
		t.Errorf("期望长度 3，得到 %d", len(arr))
	}
}

// ============================================================================
// handleError 测试
// ============================================================================

func TestHandleError_WithErrorMessage(t *testing.T) {
	p := &anthropicProvider{}
	body := `{"error": {"type": "invalid_request_error", "message": "Invalid API key"}}`
	resp := &http.Response{
		StatusCode: 401,
		Body:       io.NopCloser(strings.NewReader(body)),
	}

	err := p.handleError(resp)
	if err == nil {
		t.Fatal("期望错误")
	}
	if !strings.Contains(err.Error(), "401") {
		t.Errorf("错误应包含状态码 401，得到: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "Invalid API key") {
		t.Errorf("错误应包含消息，得到: %s", err.Error())
	}
}

func TestHandleError_WithoutErrorField(t *testing.T) {
	p := &anthropicProvider{}
	body := `{"message": "something went wrong"}`
	resp := &http.Response{
		StatusCode: 500,
		Body:       io.NopCloser(strings.NewReader(body)),
	}

	err := p.handleError(resp)
	if err == nil {
		t.Fatal("期望错误")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("错误应包含状态码 500，得到: %s", err.Error())
	}
}

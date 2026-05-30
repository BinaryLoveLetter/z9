package benchmark

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// N.1: 大仓库性能
// ============================================================================

func BenchmarkWorkspaceTree(b *testing.B) {
	dir := b.TempDir()
	for i := 0; i < 1000; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("file_%04d.go", i)), []byte("package main\nfunc x() {}\n"), 0644)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		entries, _ := os.ReadDir(dir)
		_ = len(entries)
	}
}

func BenchmarkGrepSearch(b *testing.B) {
	dir := b.TempDir()
	content := strings.Repeat("func example() { return nil }\n", 50000)
	os.WriteFile(filepath.Join(dir, "large.go"), []byte(content), 0644)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data, _ := os.ReadFile(filepath.Join(dir, "large.go"))
		_ = strings.Contains(string(data), "example")
	}
}

func BenchmarkSessionCreate(b *testing.B) {
	database, err := db.Connect(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer database.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = database.CreateSession(nil, fmt.Sprintf("bench-%d", i), "")
	}
}

func BenchmarkMessagePersist(b *testing.B) {
	database, err := db.Connect(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer database.Close()
	session, _ := database.CreateSession(nil, "bench-session", "")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		msg := &types.Message{
			Role: types.RoleUser,
			Parts: []types.ContentPart{
				types.TextContent{Text: fmt.Sprintf("message %d", i)},
			},
		}
		msg.SessionID = session.ID
		_ = database.SaveMessage(msg)
	}
}

// ============================================================================
// N.2: Token 估算 + 内存
// ============================================================================

func BenchmarkTokenEstimation(b *testing.B) {
	text := strings.Repeat("Hello, this is a test message with English text. ", 500) +
		strings.Repeat("这是一段中文测试文本用于验证分词准确性。", 500)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var tokens float64
		for _, r := range text {
			if r <= 127 {
				tokens += 0.25
			} else if r >= 0x4E00 && r <= 0x9FFF {
				tokens += 1.0
			} else {
				tokens += 0.5
			}
		}
		_ = int(tokens)
	}
}

func BenchmarkMessageCopy(b *testing.B) {
	msgs := make([]types.Message, 500)
	for i := range msgs {
		msgs[i] = types.Message{
			Role: types.RoleUser,
			Parts: []types.ContentPart{
				types.TextContent{Text: fmt.Sprintf("message %d", i)},
			},
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copied := make([]types.Message, len(msgs))
		copy(copied, msgs)
	}
}

func BenchmarkCompactionSummary(b *testing.B) {
	// Simulate building compaction summary for 500 messages
	msgs := make([]types.Message, 500)
	for j := 0; j < 250; j++ {
		msgs[j*2] = types.Message{
			Role: types.RoleUser,
			Parts: []types.ContentPart{
				types.TextContent{Text: fmt.Sprintf("Please fix the bug in file handler_%d.go related to error handling", j)},
			},
		}
		msgs[j*2+1] = types.Message{
			Role: types.RoleAssistant,
			Parts: []types.ContentPart{
				types.TextContent{Text: fmt.Sprintf("I will analyze handler_%d.go and fix the error handling issue. The problem is in the defer block.", j)},
			},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var summary strings.Builder
		mid := len(msgs) / 2
		for k := 0; k < mid; k++ {
			for _, p := range msgs[k].Parts {
				if tc, ok := p.(types.TextContent); ok {
					t := tc.Text
					if len(t) > 100 {
						t = t[:100]
					}
					summary.WriteString(t)
					summary.WriteByte('\n')
				}
			}
		}
		_ = summary.String()
	}
}

// ============================================================================
// N.3: Harness 层真实路径基准
// ============================================================================

type benchProvider struct {
	response string
}

func (p *benchProvider) StreamResponse(_ context.Context, _ []types.Message, _ string, _ []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 4)
	go func() {
		defer close(ch)
		ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: p.response}
		ch <- types.ProviderEvent{Type: types.EventContentStop}
		ch <- types.ProviderEvent{Type: types.EventComplete}
	}()
	return ch
}

func (p *benchProvider) Model() types.Model {
	return types.Model{ID: "bench", Name: "Bench", APIModel: "bench", ContextWindow: 128000, DefaultMaxTokens: 4096}
}

func (p *benchProvider) SetMaxTokens(int64) {}

func BenchmarkHarnessSingleTurn(b *testing.B) {
	provider := &benchProvider{response: "benchmark response"}
	msgs := []types.Message{
		{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "benchmark input"}}},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := harness.New(provider, "system", nil, nil, "", 1, 8, types.ModeAcceptEdits, nil)
		_, _ = h.Run(context.Background(), msgs)
	}
}

func BenchmarkHarness100Messages(b *testing.B) {
	provider := &benchProvider{response: "ok"}
	msgs := make([]types.Message, 100)
	for i := range msgs {
		role := types.RoleUser
		if i%2 == 1 {
			role = types.RoleAssistant
		}
		msgs[i] = types.Message{Role: role, Parts: []types.ContentPart{types.TextContent{Text: fmt.Sprintf("message %d with some content to estimate tokens", i)}}}
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		h := harness.New(provider, "system", nil, nil, "", 1, 8, types.ModeAcceptEdits, nil)
		h.SetMessages(msgs)
		_, _ = h.Run(context.Background(), []types.Message{
			{Role: types.RoleUser, Parts: []types.ContentPart{types.TextContent{Text: "final"}}},
		})
	}
}

func BenchmarkHarnessCopy1000Messages(b *testing.B) {
	provider := &benchProvider{response: ""}
	msgs := make([]types.Message, 1000)
	for i := range msgs {
		role := types.RoleUser
		if i%2 == 1 {
			role = types.RoleAssistant
		}
		msgs[i] = types.Message{Role: role, Parts: []types.ContentPart{types.TextContent{Text: fmt.Sprintf("message %d", i)}}}
	}
	h := harness.New(provider, "system", nil, nil, "", 1, 8, types.ModeAcceptEdits, nil)
	h.SetMessages(msgs)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = h.Messages()
	}
}

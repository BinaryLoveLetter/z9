package benchmark

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/db"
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
		_, _ = database.CreateSession(nil, fmt.Sprintf("bench-%d", i))
	}
}

func BenchmarkMessagePersist(b *testing.B) {
	database, err := db.Connect(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer database.Close()
	session, _ := database.CreateSession(nil, "bench-session")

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

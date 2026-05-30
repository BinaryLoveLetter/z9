package db

import (
	"fmt"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func BenchmarkSaveMessageLongSession(b *testing.B) {
	database, err := Connect(b.TempDir())
	if err != nil {
		b.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "long-session", "")
	if err != nil {
		b.Fatalf("CreateSession failed: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := database.SaveMessage(&types.Message{
			Role:      types.RoleUser,
			SessionID: session.ID,
			Parts:     []types.ContentPart{types.TextContent{Text: fmt.Sprintf("message %d", i)}},
		}); err != nil {
			b.Fatalf("SaveMessage failed: %v", err)
		}
	}
}

func BenchmarkListSessionEventsLargeLog(b *testing.B) {
	database, err := Connect(b.TempDir())
	if err != nil {
		b.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "large-event-log", "")
	if err != nil {
		b.Fatalf("CreateSession failed: %v", err)
	}
	for i := 0; i < 1000; i++ {
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  "worker",
			Type:      types.SessionEventAgentToolResult,
			Data:      map[string]any{"idx": i, "summary": "benchmark event"},
		}); err != nil {
			b.Fatalf("AppendSessionEvent seed failed: %v", err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{From: 900, Limit: 100})
		if err != nil {
			b.Fatalf("ListSessionEvents failed: %v", err)
		}
		if len(events) != 100 {
			b.Fatalf("expected 100 events, got %d", len(events))
		}
	}
}

package db

import (
	"github.com/alaric-ai/alaric/internal/types"
	"sync"
	"testing"
)

func TestSessionEventsAppendAndReadInOrder(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "events", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	pos1, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "main",
		Type:      types.SessionEventUserMessage,
		Data:      map[string]any{"summary": "hello"},
	})
	if err != nil {
		t.Fatalf("AppendSessionEvent 1 failed: %v", err)
	}
	pos2, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "worker",
		Type:      types.SessionEventAgentToolResult,
		Data:      map[string]any{"call_id": "call-1", "is_error": false},
	})
	if err != nil {
		t.Fatalf("AppendSessionEvent 2 failed: %v", err)
	}
	if pos1 != 1 || pos2 != 2 {
		t.Fatalf("unexpected positions: %d %d", pos1, pos2)
	}

	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{From: 1, Limit: 10})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	if len(events) != 2 || events[0].Position != 1 || events[1].Position != 2 {
		t.Fatalf("unexpected events: %#v", events)
	}
	if events[0].Type != types.SessionEventUserMessage {
		t.Fatalf("unexpected first event type: %s", events[0].Type)
	}

	workerEvents, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{ThreadID: "worker", Limit: 10})
	if err != nil {
		t.Fatalf("ListSessionEvents thread failed: %v", err)
	}
	if len(workerEvents) != 1 || workerEvents[0].ThreadID != "worker" {
		t.Fatalf("unexpected worker events: %#v", workerEvents)
	}

	latest, err := database.LatestSessionEvent(session.ID)
	if err != nil {
		t.Fatalf("LatestSessionEvent failed: %v", err)
	}
	if latest.Position != 2 || latest.Type != types.SessionEventAgentToolResult {
		t.Fatalf("unexpected latest event: %#v", latest)
	}
}

func TestSessionEventPositionMonotonic(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "position-monotonic", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	const N = 50
	var lastPos int64
	for i := 0; i < N; i++ {
		pos, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  "main",
			Type:      types.SessionEventUserMessage,
			Data:      map[string]any{"idx": i},
		})
		if err != nil {
			t.Fatalf("AppendSessionEvent %d failed: %v", i, err)
		}
		if pos != lastPos+1 {
			t.Fatalf("position not monotonic: expected %d, got %d at index %d", lastPos+1, pos, i)
		}
		lastPos = pos
	}
}

func TestSessionEventConcurrentAppendPositions(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "concurrent-events", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	const writers = 8
	const perWriter = 15
	var wg sync.WaitGroup
	errCh := make(chan error, writers*perWriter)
	for w := 0; w < writers; w++ {
		w := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				if _, err := database.AppendSessionEvent(&types.SessionEvent{
					SessionID: session.ID,
					ThreadID:  "worker",
					Type:      types.SessionEventAgentToolResult,
					Data:      map[string]any{"writer": w, "idx": i},
				}); err != nil {
					errCh <- err
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("AppendSessionEvent failed under concurrency: %v", err)
	}

	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: writers * perWriter})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	if len(events) != writers*perWriter {
		t.Fatalf("expected %d events, got %d", writers*perWriter, len(events))
	}
	for i, event := range events {
		want := int64(i + 1)
		if event.Position != want {
			t.Fatalf("position %d = %d, want %d", i, event.Position, want)
		}
	}
}

func TestReadEventsFromIncremental(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "incremental", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	const N = 30
	for i := 0; i < N; i++ {
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			Type:      types.SessionEventAgentMessage,
			Data:      map[string]any{"seq": i},
		}); err != nil {
			t.Fatalf("AppendSessionEvent %d failed: %v", i, err)
		}
	}

	var after int64
	var seen int
	for round := 0; round < 3; round++ {
		events, err := database.ReadEventsFrom(session.ID, after, 12)
		if err != nil {
			t.Fatalf("ReadEventsFrom round %d failed: %v", round, err)
		}
		expectedInRound := 12
		if round == 2 {
			expectedInRound = N - 24
		}
		if len(events) != expectedInRound {
			t.Fatalf("round %d: expected %d events, got %d", round, expectedInRound, len(events))
		}
		for _, e := range events {
			if e.Position <= after {
				t.Fatalf("round %d: event position %d <= after %d", round, e.Position, after)
			}
			seen++
			after = e.Position
		}
	}
	if seen != N {
		t.Fatalf("incremental read missed events: expected %d, got %d", N, seen)
	}
}

func TestSessionEventThreadIsolation(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "thread-isolation", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	threads := []string{"coordinator", "reviewer", "tester"}
	for _, tid := range threads {
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  tid,
			Type:      types.SessionEventUserMessage,
			Data:      map[string]any{"thread": tid},
		}); err != nil {
			t.Fatalf("AppendSessionEvent thread %s failed: %v", tid, err)
		}
	}

	for _, tid := range threads {
		evts, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{ThreadID: tid, Limit: 10})
		if err != nil {
			t.Fatalf("ListSessionEvents thread %s failed: %v", tid, err)
		}
		if len(evts) != 1 || evts[0].ThreadID != tid {
			t.Fatalf("thread %s isolation failed: %#v", tid, evts)
		}
	}

	all, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListSessionEvents all failed: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 total events, got %d", len(all))
	}
	positions := map[int64]bool{}
	for _, e := range all {
		if positions[e.Position] {
			t.Fatalf("duplicate position %d across threads", e.Position)
		}
		positions[e.Position] = true
	}
}

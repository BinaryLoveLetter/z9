package db

import (
	"github.com/alaric-ai/alaric/internal/types"
	"testing"
)

func TestAgentThreadCreateUpdateList(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent-thread-test", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	thread1 := &types.AgentThread{
		SessionID:      session.ID,
		ThreadID:       "thread-reviewer-1",
		AgentName:      "reviewer",
		AgentRole:      "reviewer",
		ParentThreadID: "main",
		Status:         types.AgentThreadPending,
	}
	if err := database.CreateAgentThread(thread1); err != nil {
		t.Fatalf("CreateAgentThread 1 failed: %v", err)
	}
	if thread1.ID == "" {
		t.Fatal("expected thread ID to be assigned")
	}

	thread2 := &types.AgentThread{
		SessionID: session.ID,
		ThreadID:  "thread-tester-1",
		AgentName: "tester",
		AgentRole: "tester",
		Status:    types.AgentThreadPending,
	}
	if err := database.CreateAgentThread(thread2); err != nil {
		t.Fatalf("CreateAgentThread 2 failed: %v", err)
	}

	if err := database.UpdateAgentThreadStatus(thread1.ID, types.AgentThreadRunning, "", ""); err != nil {
		t.Fatalf("UpdateAgentThreadStatus to running failed: %v", err)
	}
	if err := database.UpdateAgentThreadStatus(thread1.ID, types.AgentThreadCompleted, "审查通过", ""); err != nil {
		t.Fatalf("UpdateAgentThreadStatus to completed failed: %v", err)
	}
	if err := database.UpdateAgentThreadStatus(thread2.ID, types.AgentThreadFailed, "", "connection timeout"); err != nil {
		t.Fatalf("UpdateAgentThreadStatus to failed failed: %v", err)
	}

	threads, err := database.ListAgentThreads(session.ID)
	if err != nil {
		t.Fatalf("ListAgentThreads failed: %v", err)
	}
	if len(threads) != 2 {
		t.Fatalf("expected 2 threads, got %d", len(threads))
	}

	var found1, found2 bool
	for _, th := range threads {
		switch th.ID {
		case thread1.ID:
			found1 = true
			if th.Status != types.AgentThreadCompleted {
				t.Fatalf("thread1 status expected completed, got %s", th.Status)
			}
			if th.ResultSummary != "审查通过" {
				t.Fatalf("thread1 summary mismatch: %s", th.ResultSummary)
			}
		case thread2.ID:
			found2 = true
			if th.Status != types.AgentThreadFailed {
				t.Fatalf("thread2 status expected failed, got %s", th.Status)
			}
			if th.ErrorMessage != "connection timeout" {
				t.Fatalf("thread2 error mismatch: %s", th.ErrorMessage)
			}
		}
	}
	if !found1 || !found2 {
		t.Fatal("not all threads returned by ListAgentThreads")
	}

	threads, err = database.ListAgentThreads("nonexistent-session")
	if err != nil {
		t.Fatalf("ListAgentThreads for nonexistent session failed: %v", err)
	}
	if len(threads) != 0 {
		t.Fatalf("expected 0 threads for nonexistent session, got %d", len(threads))
	}

	gotThread, err := database.GetAgentThread(thread1.ID)
	if err != nil {
		t.Fatalf("GetAgentThread failed: %v", err)
	}
	if gotThread.ThreadID != thread1.ThreadID || gotThread.SessionID != session.ID {
		t.Fatalf("GetAgentThread mismatch: %#v", gotThread)
	}
}

func TestListAgentThreadsByRunIDUsesExactParentAndSafePrefix(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent-thread-run-test", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	threads := []*types.AgentThread{
		{SessionID: session.ID, ThreadID: "worker-1", ParentThreadID: "run-123", AgentName: "worker", AgentRole: "实现"},
		{SessionID: session.ID, ThreadID: "run-123-coordinator", AgentName: "coordinator", AgentRole: "协调"},
		{SessionID: session.ID, ThreadID: "run-1234-worker", AgentName: "worker", AgentRole: "实现"},
		{SessionID: session.ID, ThreadID: "run-%-worker", ParentThreadID: "other", AgentName: "worker", AgentRole: "实现"},
		{SessionID: session.ID, ThreadID: "-orphan", AgentName: "worker", AgentRole: "实现"},
	}
	for _, thread := range threads {
		if err := database.CreateAgentThread(thread); err != nil {
			t.Fatalf("CreateAgentThread failed: %v", err)
		}
	}

	matched, err := database.ListAgentThreadsByRunID(" run-123 ")
	if err != nil {
		t.Fatalf("ListAgentThreadsByRunID failed: %v", err)
	}
	if len(matched) != 2 {
		t.Fatalf("expected 2 run-123 threads, got %#v", matched)
	}
	for _, thread := range matched {
		if thread.ParentThreadID != "run-123" && thread.ThreadID != "run-123-coordinator" {
			t.Fatalf("unexpected matched thread: %#v", thread)
		}
	}

	wildcardMatched, err := database.ListAgentThreadsByRunID("run-%")
	if err != nil {
		t.Fatalf("ListAgentThreadsByRunID wildcard failed: %v", err)
	}
	if len(wildcardMatched) != 1 || wildcardMatched[0].ThreadID != "run-%-worker" {
		t.Fatalf("LIKE wildcard should be escaped, got %#v", wildcardMatched)
	}

	blankMatched, err := database.ListAgentThreadsByRunID("   ")
	if err != nil {
		t.Fatalf("ListAgentThreadsByRunID blank failed: %v", err)
	}
	if len(blankMatched) != 0 {
		t.Fatalf("blank run id should not match threads, got %#v", blankMatched)
	}
	if blankMatched == nil {
		t.Fatal("blank run id should return an empty slice, not nil")
	}

	missingMatched, err := database.ListAgentThreadsByRunID("missing-run")
	if err != nil {
		t.Fatalf("ListAgentThreadsByRunID missing run failed: %v", err)
	}
	if len(missingMatched) != 0 {
		t.Fatalf("missing run id should not match threads, got %#v", missingMatched)
	}
	if missingMatched == nil {
		t.Fatal("missing run id should return an empty slice, not nil")
	}
}

func TestAgentThreadRunLookupIndexesExist(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	rows, err := database.conn.Query(`PRAGMA index_list(agent_threads)`)
	if err != nil {
		t.Fatalf("index_list failed: %v", err)
	}
	defer rows.Close()
	indexes := map[string]bool{}
	for rows.Next() {
		var seq int
		var name string
		var unique int
		var origin string
		var partial int
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			t.Fatalf("scan index row failed: %v", err)
		}
		indexes[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("index rows failed: %v", err)
	}
	for _, name := range []string{"idx_agent_threads_parent_thread", "idx_agent_threads_thread_id"} {
		if !indexes[name] {
			t.Fatalf("expected index %s to exist; got %#v", name, indexes)
		}
	}
}

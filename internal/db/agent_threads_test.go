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

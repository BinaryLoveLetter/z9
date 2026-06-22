package harness

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

// setupGitRepoForTransaction 创建一个真实 git 仓库，包含一个已提交的文件，
// 并在工作区制造改动，使 git stash push 能成功创建 stash。
func setupGitRepoForTransaction(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init")
	run("config", "user.email", "test@example.invalid")
	run("config", "user.name", "Test User")
	target := filepath.Join(dir, "tracked.txt")
	if err := os.WriteFile(target, []byte("base\n"), 0600); err != nil {
		t.Fatalf("write base: %v", err)
	}
	run("add", "tracked.txt")
	run("commit", "-m", "base")
	// 制造工作区改动，使 stash 有内容
	if err := os.WriteFile(target, []byte("base\nmodified\n"), 0600); err != nil {
		t.Fatalf("modify tracked: %v", err)
	}
	return dir
}

// drainEvents 读取 channel 中所有当前可用的事件，带超时保护。
func drainEvents(ch <-chan Event, timeout time.Duration) []Event {
	var events []Event
	deadline := time.After(timeout)
	for {
		select {
		case evt, ok := <-ch:
			if !ok {
				return events
			}
			events = append(events, evt)
		case <-deadline:
			return events
		}
	}
}

// findTransactionEvent 在事件列表中查找指定类型的 transaction 事件。
func findTransactionEvent(events []Event, want EventType) (TransactionData, bool) {
	for _, evt := range events {
		if evt.Type == want {
			if td, ok := evt.Data.(TransactionData); ok {
				return td, true
			}
		}
	}
	return TransactionData{}, false
}

func TestTransactionLifecycleEventsAreEmitted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real git integration in short mode")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "transaction-lifecycle", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	h := New(&mockProvider{}, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	defer h.CloseEvents()
	dir := setupGitRepoForTransaction(t)
	h.state.WorkingDir = dir

	// startTransaction 成功路径应触发 EventTransactionStart
	h.startTransaction()
	if !h.state.Transaction.Active {
		t.Fatalf("expected transaction active after startTransaction")
	}
	events := drainEvents(h.Events(), 200*time.Millisecond)
	td, ok := findTransactionEvent(events, EventTransactionStart)
	if !ok {
		t.Fatalf("expected EventTransactionStart, got events: %+v", events)
	}
	if td.Operation != "start" {
		t.Errorf("Operation = %q, want %q", td.Operation, "start")
	}
	if td.StashRef == "" {
		t.Errorf("StashRef should not be empty on start")
	}
	if td.WorkingDir != dir {
		t.Errorf("WorkingDir = %q, want %q", td.WorkingDir, dir)
	}

	// commitTransaction 成功路径应触发 EventTransactionCommit
	h.commitTransaction()
	events = drainEvents(h.Events(), 200*time.Millisecond)
	td, ok = findTransactionEvent(events, EventTransactionCommit)
	if !ok {
		t.Fatalf("expected EventTransactionCommit, got events: %+v", events)
	}
	if td.Operation != "commit" {
		t.Errorf("Operation = %q, want %q", td.Operation, "commit")
	}
	if h.state.Transaction.Active {
		t.Fatalf("expected transaction inactive after commitTransaction")
	}
}

func TestTransactionRollbackEventIsEmitted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real git integration in short mode")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "transaction-rollback", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	h := New(&mockProvider{}, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	defer h.CloseEvents()
	dir := setupGitRepoForTransaction(t)
	h.state.WorkingDir = dir

	// startTransaction 成功
	h.startTransaction()
	if !h.state.Transaction.Active {
		t.Fatalf("expected transaction active after startTransaction")
	}
	// 清空 start 事件
	_ = drainEvents(h.Events(), 200*time.Millisecond)

	// rollbackTransaction 成功路径应触发 EventTransactionRollback
	h.rollbackTransaction()
	events := drainEvents(h.Events(), 200*time.Millisecond)
	td, ok := findTransactionEvent(events, EventTransactionRollback)
	if !ok {
		t.Fatalf("expected EventTransactionRollback, got events: %+v", events)
	}
	if td.Operation != "rollback" {
		t.Errorf("Operation = %q, want %q", td.Operation, "rollback")
	}
	if h.state.Transaction.Active {
		t.Fatalf("expected transaction inactive after rollbackTransaction")
	}
}

func TestTransactionEventsNotEmittedWhenInactive(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real git integration in short mode")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "transaction-inactive", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	h := New(&mockProvider{}, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	defer h.CloseEvents()
	// 不设置 WorkingDir，startTransaction 应直接 return，不触发事件
	h.startTransaction()
	events := drainEvents(h.Events(), 100*time.Millisecond)
	for _, evt := range events {
		if evt.Type == EventTransactionStart || evt.Type == EventTransactionCommit || evt.Type == EventTransactionRollback {
			t.Fatalf("unexpected transaction event when inactive: %+v", evt)
		}
	}
	// rollbackTransaction/commitTransaction 在 !Active 时也应直接 return
	h.rollbackTransaction()
	h.commitTransaction()
	events = drainEvents(h.Events(), 100*time.Millisecond)
	for _, evt := range events {
		if evt.Type == EventTransactionStart || evt.Type == EventTransactionCommit || evt.Type == EventTransactionRollback {
			t.Fatalf("unexpected transaction event when inactive: %+v", evt)
		}
	}
}

// TestTransactionEventsArePersisted 验证 transaction 生命周期事件被持久化到 session_events 表，
// 便于前端 Changes 面板展示 transaction 生命周期时间线。
func TestTransactionEventsArePersisted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real git integration in short mode")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "transaction-persist", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	h := New(&mockProvider{}, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	defer h.CloseEvents()
	dir := setupGitRepoForTransaction(t)
	h.state.WorkingDir = dir

	// 完整生命周期：start -> commit
	h.startTransaction()
	h.commitTransaction()

	// 查询 session_events，验证有 type="transaction" 的事件
	persisted, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 100})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	var txEvents []types.SessionEvent
	for _, evt := range persisted {
		if evt.Type == types.SessionEventTransaction {
			txEvents = append(txEvents, evt)
		}
	}
	if len(txEvents) < 2 {
		t.Fatalf("expected at least 2 persisted transaction events (start+commit), got %d", len(txEvents))
	}
	// 验证第一个事件是 start
	first := txEvents[0]
	firstData, _ := first.Data.(map[string]any); op, _ := firstData["operation"].(string)
	if op != "start" {
		t.Errorf("first transaction event operation = %q, want %q", op, "start")
	}
	// 验证第二个事件是 commit
	second := txEvents[1]
	secondData, _ := second.Data.(map[string]any); op, _ = secondData["operation"].(string)
	if op != "commit" {
		t.Errorf("second transaction event operation = %q, want %q", op, "commit")
	}
	// 验证 stash_ref 字段存在
	if _, ok := firstData["stash_ref"]; !ok {
		t.Errorf("first transaction event missing stash_ref field")
	}
}

// TestTransactionRollbackEventIsPersisted 验证 rollback 事件被持久化。
func TestTransactionRollbackEventIsPersisted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real git integration in short mode")
	}
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "transaction-rollback-persist", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	h := New(&mockProvider{}, "system", nil, database, session.ID, 10, 8, types.ModeAcceptEdits, nil)
	defer h.CloseEvents()
	dir := setupGitRepoForTransaction(t)
	h.state.WorkingDir = dir

	// 完整生命周期：start -> rollback
	h.startTransaction()
	h.rollbackTransaction()

	// 查询 session_events，验证有 rollback 事件
	persisted, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 100})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	var rollbackFound bool
	for _, evt := range persisted {
		if evt.Type == types.SessionEventTransaction {
			evtData, _ := evt.Data.(map[string]any); op, _ := evtData["operation"].(string)
			if op == "rollback" {
				rollbackFound = true
				break
			}
		}
	}
	if !rollbackFound {
		t.Fatalf("expected persisted rollback transaction event, got events: %+v", persisted)
	}
}

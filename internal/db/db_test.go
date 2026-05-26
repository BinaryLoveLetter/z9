package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"

	"encoding/json"
)

func TestConnectAndCreateSession(t *testing.T) {
	tmpDir := t.TempDir()
	db, err := Connect(tmpDir)
	if err != nil {
		t.Fatalf("连接失败: %v", err)
	}
	defer db.Close()

	s, err := db.CreateSession(nil, "测试会话")
	if err != nil {
		t.Fatalf("创建会话失败: %v", err)
	}
	if s.ID == "" {
		t.Error("ID 不应为空")
	}
	if s.Title != "测试会话" {
		t.Errorf("标题不匹配: %s", s.Title)
	}
}

func TestEnsureColumnRejectsUnsafeMigrationInput(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	if err := database.ensureColumn("goals; DROP TABLE sessions", "safe_column", "TEXT"); err == nil {
		t.Fatalf("expected unsafe table name to be rejected")
	}
	if err := database.ensureColumn("goals", "bad_column; DROP TABLE sessions", "TEXT"); err == nil {
		t.Fatalf("expected unsafe column name to be rejected")
	}
	if err := database.ensureColumn("goals", "safe_column", "TEXT; DROP TABLE sessions"); err == nil {
		t.Fatalf("expected unsafe definition to be rejected")
	}
}

func TestGetSession(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "test")
	s2, err := db.GetSession(s.ID)
	if err != nil {
		t.Fatalf("获取会话失败: %v", err)
	}
	if s2.ID != s.ID {
		t.Error("会话 ID 不匹配")
	}
}

func TestGetSession_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	_, err := db.GetSession("不存在的ID")
	if err == nil {
		t.Error("不存在的会话应返回错误")
	}
}

func TestListSessions(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	db.CreateSession(nil, "会话1")
	db.CreateSession(nil, "会话2")

	sessions, err := db.ListSessions()
	if err != nil {
		t.Fatalf("列出会话失败: %v", err)
	}
	if len(sessions) != 2 {
		t.Errorf("期待 2 个会话，得到 %d", len(sessions))
	}
}

func TestUpdateSession(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "原标题")
	s.Title = "新标题"
	s.PromptTokens = 100
	s.CompletionTokens = 50
	s.Cost = 0.01

	err := db.UpdateSession(s)
	if err != nil {
		t.Fatalf("更新会话失败: %v", err)
	}

	s2, _ := db.GetSession(s.ID)
	if s2.Title != "新标题" {
		t.Errorf("标题未更新: %s", s2.Title)
	}
	if s2.PromptTokens != 100 {
		t.Errorf("PromptTokens 未更新: %d", s2.PromptTokens)
	}
}

func TestDeleteSession(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "删除测试")
	db.DeleteSession(s.ID)

	_, err := db.GetSession(s.ID)
	if err == nil {
		t.Error("已删除的会话应返回错误")
	}
}

func TestSaveAndGetMessages(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "消息测试")

	msg := &types.Message{
		Role:      types.RoleUser,
		SessionID: s.ID,
		Parts: []types.ContentPart{
			types.TextContent{Text: "你好"},
		},
	}
	err := db.SaveMessage(msg)
	if err != nil {
		t.Fatalf("保存消息失败: %v", err)
	}
	if msg.ID == "" {
		t.Error("消息 ID 应自动生成")
	}

	msg2 := &types.Message{
		Role:      types.RoleAssistant,
		SessionID: s.ID,
		Parts: []types.ContentPart{
			types.TextContent{Text: "你好！有什么可以帮你的？"},
		},
	}
	db.SaveMessage(msg2)

	messages, err := db.GetMessages(s.ID)
	if err != nil {
		t.Fatalf("获取消息失败: %v", err)
	}
	if len(messages) != 2 {
		t.Errorf("期待 2 条消息，得到 %d", len(messages))
	}
	if messages[0].Role != types.RoleUser {
		t.Errorf("第 1 条应是 User，得到 %s", messages[0].Role)
	}
	if messages[1].Role != types.RoleAssistant {
		t.Errorf("第 2 条应是 Assistant，得到 %s", messages[1].Role)
	}
}

func TestSaveMessage_WithToolCalls(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "工具调用测试")

	msg := &types.Message{
		Role:      types.RoleAssistant,
		SessionID: s.ID,
		Parts: []types.ContentPart{
			types.TextContent{Text: "我来读一下文件"},
			types.ToolCall{ID: "call_1", Name: "read", Input: json.RawMessage(`{"file_path":"main.go"}`)},
		},
	}
	err := db.SaveMessage(msg)
	if err != nil {
		t.Fatalf("保存工具调用消息失败: %v", err)
	}

	messages, _ := db.GetMessages(s.ID)
	found := false
	for _, part := range messages[0].Parts {
		if tc, ok := part.(types.ToolCall); ok && tc.Name == "read" {
			found = true
		}
	}
	if !found {
		t.Error("未找到工具调用")
	}
}

func TestMessageCountIncrement(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "计数测试")
	if s.MessageCount != 0 {
		t.Errorf("初始计数应为 0，得到 %d", s.MessageCount)
	}

	db.SaveMessage(&types.Message{Role: types.RoleUser, SessionID: s.ID,
		Parts: []types.ContentPart{types.TextContent{Text: "msg1"}}})

	s2, _ := db.GetSession(s.ID)
	if s2.MessageCount != 1 {
		t.Errorf("保存 1 条后计数应为 1，得到 %d", s2.MessageCount)
	}
}

func TestSaveMessage_UpsertDoesNotDuplicate(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "去重测试")
	msg := &types.Message{
		ID:        "fixed-id",
		Role:      types.RoleUser,
		SessionID: s.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "old"}},
	}
	if err := db.SaveMessage(msg); err != nil {
		t.Fatalf("第一次保存失败: %v", err)
	}
	msg.Parts = []types.ContentPart{types.TextContent{Text: "new"}}
	if err := db.SaveMessage(msg); err != nil {
		t.Fatalf("第二次保存失败: %v", err)
	}

	messages, err := db.GetMessages(s.ID)
	if err != nil {
		t.Fatalf("获取消息失败: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("同 ID 消息应 upsert，不应重复；得到 %d 条", len(messages))
	}
	text, ok := messages[0].Parts[0].(types.TextContent)
	if !ok || text.Text != "new" {
		t.Fatalf("消息内容应更新为 new，得到 %#v", messages[0].Parts)
	}

	s2, _ := db.GetSession(s.ID)
	if s2.MessageCount != 1 {
		t.Fatalf("message_count 应为真实消息数 1，得到 %d", s2.MessageCount)
	}
}

func TestSearchMessagesCJKTrigramReturnsSessionAndMessageIDs(t *testing.T) {
	tmpDir := t.TempDir()
	db, err := Connect(tmpDir)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer db.Close()

	session, err := db.CreateSession(nil, "中文搜索")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	msg := &types.Message{
		Role:      types.RoleUser,
		SessionID: session.ID,
		Parts: []types.ContentPart{
			types.TextContent{Text: "需要排查模型路由诊断和中文召回问题"},
		},
	}
	if err := db.SaveMessage(msg); err != nil {
		t.Fatalf("save message: %v", err)
	}

	results, err := db.SearchMessages("中文召回", 10)
	if err != nil {
		t.Fatalf("search messages: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected CJK trigram search result")
	}
	found := false
	for _, result := range results {
		if result.SessionID == session.ID && result.MessageID == msg.ID {
			found = true
			if result.Role != string(types.RoleUser) {
				t.Fatalf("unexpected role: %#v", result)
			}
			if result.Snippet == "" {
				t.Fatalf("expected snippet: %#v", result)
			}
			if result.Source == "" || result.Reason == "" {
				t.Fatalf("expected source and reason: %#v", result)
			}
		}
	}
	if !found {
		t.Fatalf("search results should include session/message ids, got %#v", results)
	}
}

func TestMigrateRebuildsLegacyTrigramFTSWithMessageIDs(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "alaric.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open raw sqlite: %v", err)
	}
	_, err = raw.Exec(`
		CREATE TABLE sessions (
			id TEXT PRIMARY KEY,
			parent_session_id TEXT,
			title TEXT,
			message_count INTEGER DEFAULT 0,
			prompt_tokens INTEGER DEFAULT 0,
			completion_tokens INTEGER DEFAULT 0,
			cost REAL DEFAULT 0.0,
			summary_message_id TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);
		CREATE TABLE messages (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			role TEXT NOT NULL,
			parts TEXT NOT NULL,
			model TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);
		CREATE VIRTUAL TABLE messages_fts_trigram USING fts5(
			content, role UNINDEXED,
			tokenize='trigram'
		);
	`)
	if err != nil {
		raw.Close()
		t.Fatalf("create legacy schema: %v", err)
	}
	parts, err := marshalParts([]types.ContentPart{types.TextContent{Text: "迁移后中文召回应保留消息定位"}})
	if err != nil {
		raw.Close()
		t.Fatalf("marshal parts: %v", err)
	}
	now := time.Now().Unix()
	if _, err := raw.Exec(`INSERT INTO sessions (id, title, created_at, updated_at) VALUES (?, ?, ?, ?)`, "session-legacy", "legacy", now, now); err != nil {
		raw.Close()
		t.Fatalf("insert legacy session: %v", err)
	}
	if _, err := raw.Exec(`INSERT INTO messages (id, session_id, role, parts, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`, "message-legacy", "session-legacy", string(types.RoleUser), parts, now, now); err != nil {
		raw.Close()
		t.Fatalf("insert legacy message: %v", err)
	}
	if _, err := raw.Exec(`INSERT INTO messages_fts_trigram (content, role) VALUES (?, ?)`, "迁移后中文召回应保留消息定位", string(types.RoleUser)); err != nil {
		raw.Close()
		t.Fatalf("insert legacy fts: %v", err)
	}
	raw.Close()

	database, err := Connect(tmpDir)
	if err != nil {
		t.Fatalf("connect migrated db: %v", err)
	}
	defer database.Close()

	results, err := database.SearchMessages("中文召回", 10)
	if err != nil {
		t.Fatalf("search migrated db: %v", err)
	}
	for _, result := range results {
		if result.SessionID == "session-legacy" && result.MessageID == "message-legacy" {
			if result.Source == "" || result.Reason == "" {
				t.Fatalf("expected migrated source and reason: %#v", result)
			}
			return
		}
	}
	t.Fatalf("migrated trigram results should include session/message ids, got %#v", results)
}

func TestSaveAndLoadMessagePreservesImageParts(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "image message")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: session.ID,
		Parts: []types.ContentPart{
			types.TextContent{Text: "inspect"},
			types.ImageURLContent{URL: "data:image/png;base64,QUJD", Detail: "high"},
		},
	}); err != nil {
		t.Fatalf("SaveMessage failed: %v", err)
	}

	messages, err := database.GetMessages(session.ID)
	if err != nil {
		t.Fatalf("GetMessages failed: %v", err)
	}
	if len(messages) != 1 || len(messages[0].Parts) != 2 {
		t.Fatalf("messages = %#v", messages)
	}
	image, ok := messages[0].Parts[1].(types.ImageURLContent)
	if !ok {
		t.Fatalf("second part = %#v, want image", messages[0].Parts[1])
	}
	if image.URL != "data:image/png;base64,QUJD" || image.Detail != "high" {
		t.Fatalf("image = %#v", image)
	}
}

func TestSessionEventsAppendAndReadInOrder(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "events")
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

	session, err := database.CreateSession(nil, "position-monotonic")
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

	session, err := database.CreateSession(nil, "concurrent-events")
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

	session, err := database.CreateSession(nil, "incremental")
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

	session, err := database.CreateSession(nil, "thread-isolation")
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

func TestAgentThreadCreateUpdateList(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent-thread-test")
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

func TestEnvironmentProfileCRUD(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	p1 := &types.EnvironmentProfile{
		Name:            "严格沙箱",
		Description:     "无网络，只读工作目录",
		WorkingDir:      "/workspace",
		SandboxLevel:    types.SandboxLevelPlatform,
		NetworkAllowed:  false,
		ReadablePaths:   []string{"/workspace", "/tmp"},
		WritablePaths:   []string{"/workspace/out"},
		DeniedPaths:     []string{"/etc", "/var"},
		AllowedCommands: []string{"go", "npm", "git"},
		DeniedCommands:  []string{"sudo", "rm"},
		MaxFileSize:     50 * 1024 * 1024,
		Timeout:         15000,
		PackageManagers: []types.PackageManager{types.PackageManagerGo},
		Commands: []types.EnvironmentCommand{{
			Category:   "test",
			Label:      "Go test",
			Command:    "go test -count=1 ./...",
			Source:     "go.mod",
			Confidence: "high",
		}},
		IsActive: true,
	}
	if err := database.SaveEnvironmentProfile(p1); err != nil {
		t.Fatalf("SaveEnvironmentProfile 1 failed: %v", err)
	}
	if p1.ID == "" {
		t.Fatal("expected ID to be assigned")
	}

	p2 := &types.EnvironmentProfile{
		Name:            "宽松环境",
		WorkingDir:      ".",
		SandboxLevel:    types.SandboxLevelPolicy,
		NetworkAllowed:  true,
		AllowedCommands: []string{"go", "npm", "python", "docker"},
		Timeout:         60000,
		PackageManagers: []types.PackageManager{types.PackageManagerGo, types.PackageManagerNpm},
	}
	if err := database.SaveEnvironmentProfile(p2); err != nil {
		t.Fatalf("SaveEnvironmentProfile 2 failed: %v", err)
	}

	got, err := database.GetEnvironmentProfile(p1.ID)
	if err != nil {
		t.Fatalf("GetEnvironmentProfile failed: %v", err)
	}
	if got.Name != "严格沙箱" {
		t.Fatalf("name mismatch: %s", got.Name)
	}
	if got.NetworkAllowed {
		t.Fatal("expected network_allowed=false")
	}
	if len(got.ReadablePaths) != 2 {
		t.Fatalf("expected 2 readable paths, got %d", len(got.ReadablePaths))
	}
	if got.MaxFileSize != 50*1024*1024 {
		t.Fatalf("max_file_size mismatch: %d", got.MaxFileSize)
	}
	if len(got.Commands) != 1 || got.Commands[0].Category != "test" || got.Commands[0].Command != "go test -count=1 ./..." {
		t.Fatalf("commands mismatch: %#v", got.Commands)
	}

	active, err := database.GetActiveEnvironmentProfile()
	if err != nil {
		t.Fatalf("GetActiveEnvironmentProfile failed: %v", err)
	}
	if active.ID != p1.ID {
		t.Fatalf("expected active profile %s, got %s", p1.ID, active.ID)
	}

	if err := database.ActivateEnvironmentProfile(p2.ID); err != nil {
		t.Fatalf("ActivateEnvironmentProfile failed: %v", err)
	}
	active2, err := database.GetActiveEnvironmentProfile()
	if err != nil {
		t.Fatalf("GetActiveEnvironmentProfile 2 failed: %v", err)
	}
	if active2.ID != p2.ID {
		t.Fatalf("expected active profile %s, got %s", p2.ID, active2.ID)
	}

	profiles, err := database.ListEnvironmentProfiles()
	if err != nil {
		t.Fatalf("ListEnvironmentProfiles failed: %v", err)
	}
	if len(profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(profiles))
	}

	if err := database.DeleteEnvironmentProfile(p1.ID); err != nil {
		t.Fatalf("DeleteEnvironmentProfile failed: %v", err)
	}
	profiles, _ = database.ListEnvironmentProfiles()
	if len(profiles) != 1 {
		t.Fatalf("expected 1 profile after delete, got %d", len(profiles))
	}
}

func TestVaultEntryCRUD(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	e1 := &vault.CredentialEntry{
		Provider:    "openai",
		EnvVarName:  "OPENAI_API_KEY",
		Scope:       vault.ScopeProvider,
		Source:      vault.SourceEnvironment,
		Status:      vault.StatusLoaded,
		Description: "OpenAI GPT Provider",
	}
	if err := database.SaveVaultEntry(e1); err != nil {
		t.Fatalf("SaveVaultEntry 1 failed: %v", err)
	}
	if e1.ID == "" {
		t.Fatal("expected ID to be set after save")
	}

	got, err := database.GetVaultEntry(e1.ID)
	if err != nil {
		t.Fatalf("GetVaultEntry failed: %v", err)
	}
	if got.Provider != "openai" {
		t.Errorf("Provider = %q, want %q", got.Provider, "openai")
	}
	if got.EnvVarName != "OPENAI_API_KEY" {
		t.Errorf("EnvVarName = %q, want %q", got.EnvVarName, "OPENAI_API_KEY")
	}
	if got.Scope != vault.ScopeProvider {
		t.Errorf("Scope = %q, want %q", got.Scope, vault.ScopeProvider)
	}
	if got.Source != vault.SourceEnvironment {
		t.Errorf("Source = %q, want %q", got.Source, vault.SourceEnvironment)
	}
	if got.Status != vault.StatusLoaded {
		t.Errorf("Status = %q, want %q", got.Status, vault.StatusLoaded)
	}

	e2 := &vault.CredentialEntry{
		Provider: "ollama",
		Scope:    vault.ScopeProvider,
		Source:   vault.SourceNotRequired,
		Status:   vault.StatusLoaded,
	}
	if err := database.SaveVaultEntry(e2); err != nil {
		t.Fatalf("SaveVaultEntry 2 failed: %v", err)
	}

	entries, err := database.ListVaultEntries()
	if err != nil {
		t.Fatalf("ListVaultEntries failed: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("ListVaultEntries returned %d, want 2", len(entries))
	}

	providerEntries, err := database.ListVaultEntriesByScope(vault.ScopeProvider)
	if err != nil {
		t.Fatalf("ListVaultEntriesByScope failed: %v", err)
	}
	if len(providerEntries) != 2 {
		t.Errorf("ListVaultEntriesByScope returned %d, want 2", len(providerEntries))
	}

	if err := database.DeleteVaultEntry(e1.ID); err != nil {
		t.Fatalf("DeleteVaultEntry failed: %v", err)
	}
	_, err = database.GetVaultEntry(e1.ID)
	if err == nil {
		t.Error("expected error after delete, got nil")
	}
}

func TestGoalScanAllowsLegacyNullOutcomeCounters(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	now := time.Now().Unix()
	_, err = database.Conn().Exec(
		`INSERT INTO goals (
			id, description, status, turn_count, token_count, token_budget,
			wall_clock_ms, time_budget_ms, started_at, last_active_at,
			checkpoint_token, max_iterations, iteration_count, created_at, updated_at
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, ?, ?)`,
		"legacy-null-goal", "legacy goal", string(goal.StatusActive),
		0, 0, 0, 0, 0, now, now, 0, now, now,
	)
	if err != nil {
		t.Fatalf("insert legacy goal failed: %v", err)
	}

	rec, err := database.GetGoal("legacy-null-goal")
	if err != nil {
		t.Fatalf("GetGoal failed for legacy NULL counters: %v", err)
	}
	snap := rec.Goal.Snapshot()
	if snap.MaxIterations != 0 || snap.IterationCount != 0 {
		t.Fatalf("legacy NULL counters should default to zero, got max=%d iteration=%d", snap.MaxIterations, snap.IterationCount)
	}
}

func TestClearMessages(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	s, _ := database.CreateSession(nil, "清空消息")
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: s.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "hello"}},
	}); err != nil {
		t.Fatalf("SaveMessage failed: %v", err)
	}

	if err := database.ClearMessages(s.ID); err != nil {
		t.Fatalf("ClearMessages failed: %v", err)
	}

	messages, err := database.GetMessages(s.ID)
	if err != nil {
		t.Fatalf("GetMessages failed: %v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("expected 0 messages, got %d", len(messages))
	}

	updated, err := database.GetSession(s.ID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if updated.MessageCount != 0 {
		t.Fatalf("message_count should be 0, got %d", updated.MessageCount)
	}
}

func TestSessionPermissionsPersistAndCascade(t *testing.T) {
	dataDir := t.TempDir()
	database, err := Connect(dataDir)
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	session, err := database.CreateSession(nil, "permissions")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	key := `{"input":{"command":"npm install"},"tool":"bash"}`

	allowed, err := database.HasSessionPermission(session.ID, key)
	if err != nil {
		t.Fatalf("HasSessionPermission failed: %v", err)
	}
	if allowed {
		t.Fatal("permission should not exist before save")
	}

	if err := database.SaveSessionPermission(session.ID, key); err != nil {
		t.Fatalf("SaveSessionPermission failed: %v", err)
	}
	if err := database.SaveSessionPermission(session.ID, key); err != nil {
		t.Fatalf("duplicate SaveSessionPermission failed: %v", err)
	}
	database.Close()

	database, err = Connect(dataDir)
	if err != nil {
		t.Fatalf("reconnect failed: %v", err)
	}
	defer database.Close()

	allowed, err = database.HasSessionPermission(session.ID, key)
	if err != nil {
		t.Fatalf("HasSessionPermission after reconnect failed: %v", err)
	}
	if !allowed {
		t.Fatal("permission should persist after reconnect")
	}

	if err := database.DeleteSession(session.ID); err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}
	allowed, err = database.HasSessionPermission(session.ID, key)
	if err != nil {
		t.Fatalf("HasSessionPermission after delete failed: %v", err)
	}
	if allowed {
		t.Fatal("session permission should cascade delete with session")
	}
}

func TestSaveAndGetGoal(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal session")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	g := goal.NewGoal("persist goal", 1234, 2*time.Minute)
	g.Account(42, 3*time.Second)
	g.SaveCheckpoint("checkpoint", 21)
	step, err := g.AddStep("persist step")
	if err != nil {
		t.Fatalf("AddStep failed: %v", err)
	}
	if err := g.StartStep(step.ID); err != nil {
		t.Fatalf("StartStep failed: %v", err)
	}
	g.Pause()

	if err := database.SaveGoal(g, session.ID); err != nil {
		t.Fatalf("SaveGoal failed: %v", err)
	}

	rec, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("GetGoal failed: %v", err)
	}
	if rec.SessionID != session.ID {
		t.Fatalf("sessionID = %q, want %q", rec.SessionID, session.ID)
	}
	if rec.Goal == nil {
		t.Fatal("goal record missing goal")
	}
	if rec.Goal.Description != "persist goal" || rec.Goal.Status != goal.StatusPaused {
		t.Fatalf("unexpected goal snapshot: %#v", rec.Goal)
	}
	if rec.Goal.Accounting.TokenCount != 42 || rec.Goal.Accounting.TokenBudget != 1234 {
		t.Fatalf("unexpected accounting: %#v", rec.Goal.Accounting)
	}
	steps := rec.Goal.Steps()
	if len(steps) != 1 || steps[0].Title != "persist step" || steps[0].Status != goal.GoalStepRunning {
		t.Fatalf("unexpected persisted steps: %#v", steps)
	}

	g.Complete()
	if err := g.CompleteStep(step.ID); err != nil {
		t.Fatalf("CompleteStep failed: %v", err)
	}
	if err := database.SaveGoal(g, ""); err != nil {
		t.Fatalf("SaveGoal update failed: %v", err)
	}

	updated, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("GetGoal after update failed: %v", err)
	}
	if updated.SessionID != session.ID {
		t.Fatalf("session association should persist, got %q", updated.SessionID)
	}
	if updated.Goal.Status != goal.StatusComplete {
		t.Fatalf("goal status should be complete, got %s", updated.Goal.Status)
	}
	if steps := updated.Goal.Steps(); len(steps) != 1 || steps[0].Status != goal.GoalStepComplete {
		t.Fatalf("goal steps should be complete, got %#v", steps)
	}

	goals, err := database.ListGoals()
	if err != nil {
		t.Fatalf("ListGoals failed: %v", err)
	}
	if len(goals) != 1 || goals[0].Goal == nil || goals[0].Goal.ID != g.ID {
		t.Fatalf("unexpected goal list: %#v", goals)
	}
}

func TestGoalSessionCascadeOnDelete(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "goal cascade")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	g := goal.NewGoal("cascade goal", 100, time.Minute)
	if err := database.SaveGoal(g, session.ID); err != nil {
		t.Fatalf("SaveGoal failed: %v", err)
	}
	if err := database.DeleteSession(session.ID); err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	rec, err := database.GetGoal(g.ID)
	if err != nil {
		t.Fatalf("GetGoal after delete failed: %v", err)
	}
	if rec.SessionID != "" {
		t.Fatalf("session should be cleared after delete, got %q", rec.SessionID)
	}
}

func TestDataDirCreation(t *testing.T) {
	baseDir := t.TempDir()
	dataDir := baseDir + "/.alaric/data"

	db, err := Connect(dataDir)
	if err != nil {
		t.Fatalf("应自动创建数据目录: %v", err)
	}
	defer db.Close()

	// 检查目录存在
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		t.Error("数据目录未创建")
	}
}

func TestChroniclePersistsMemoryEntries(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	if err := database.WriteChronicle("style: keep concise", "memory", "manual", 3); err != nil {
		t.Fatalf("WriteChronicle failed: %v", err)
	}
	if err := database.WriteChronicle("workflow: run focused tests", "memory", "manual", 5); err != nil {
		t.Fatalf("WriteChronicle failed: %v", err)
	}

	got, err := database.GetChronicle("memory", 10)
	if err != nil {
		t.Fatalf("GetChronicle failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 chronicle entries, got %#v", got)
	}
	if got[0]["content"] != "workflow: run focused tests" {
		t.Fatalf("entries should be sorted by importance first, got %#v", got)
	}
	if got[0]["category"] != "memory" || got[0]["source_session"] != "manual" {
		t.Fatalf("unexpected chronicle metadata: %#v", got[0])
	}
}

func TestDBClose(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)

	err := db.Close()
	if err != nil {
		t.Errorf("关闭失败: %v", err)
	}
}

func TestUsageSummaryCalculatesCacheRates(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "S1")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if err := database.RecordUsage(session.ID, "m1", 100, 20, 40, 10, 0.12); err != nil {
		t.Fatalf("RecordUsage m1 failed: %v", err)
	}
	if err := database.RecordUsage(session.ID, "m2", 50, 10, 0, 0, 0.03); err != nil {
		t.Fatalf("RecordUsage m2 failed: %v", err)
	}

	sessionUsage, _, month := database.GetUsageSummary(session.ID)
	if sessionUsage.Calls != 2 || sessionUsage.InputTokens != 150 || sessionUsage.CacheReadTokens != 40 || sessionUsage.CacheCreationTokens != 10 {
		t.Fatalf("session usage = %#v", sessionUsage)
	}
	if sessionUsage.CacheHitRate != 40.0/150.0 {
		t.Fatalf("cache hit rate = %v", sessionUsage.CacheHitRate)
	}
	if sessionUsage.CacheReusableRate != 50.0/150.0 {
		t.Fatalf("cache reusable rate = %v", sessionUsage.CacheReusableRate)
	}
	if month.ByModel["m1"] != 0.12 || month.ByModel["m2"] != 0.03 {
		t.Fatalf("by model = %#v", month.ByModel)
	}
}

package db

import (
	"database/sql"
	"encoding/json"
	"github.com/alaric-ai/alaric/internal/types"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveAndGetMessages(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "消息测试", "")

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

	s, _ := db.CreateSession(nil, "工具调用测试", "")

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

	s, _ := db.CreateSession(nil, "计数测试", "")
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

	s, _ := db.CreateSession(nil, "去重测试", "")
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

func TestSaveMessage_UpsertAcrossSessionsMovesMessageCount(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	first, _ := db.CreateSession(nil, "first", "")
	second, _ := db.CreateSession(nil, "second", "")
	msg := &types.Message{
		ID:        "move-id",
		Role:      types.RoleUser,
		SessionID: first.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "first"}},
	}
	if err := db.SaveMessage(msg); err != nil {
		t.Fatalf("save first failed: %v", err)
	}
	msg.SessionID = second.ID
	msg.Parts = []types.ContentPart{types.TextContent{Text: "second"}}
	if err := db.SaveMessage(msg); err != nil {
		t.Fatalf("move message failed: %v", err)
	}

	firstGot, _ := db.GetSession(first.ID)
	secondGot, _ := db.GetSession(second.ID)
	if firstGot.MessageCount != 0 || secondGot.MessageCount != 1 {
		t.Fatalf("message_count should move with upsert: first=%d second=%d", firstGot.MessageCount, secondGot.MessageCount)
	}
	messages, err := db.GetMessages(second.ID)
	if err != nil {
		t.Fatalf("get second messages failed: %v", err)
	}
	if len(messages) != 1 || messages[0].ID != "move-id" {
		t.Fatalf("expected moved message in second session, got %#v", messages)
	}
}

func TestSearchMessagesCJKTrigramReturnsSessionAndMessageIDs(t *testing.T) {
	tmpDir := t.TempDir()
	db, err := Connect(tmpDir)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer db.Close()

	session, err := db.CreateSession(nil, "中文搜索", "")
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

	session, err := database.CreateSession(nil, "image message", "")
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

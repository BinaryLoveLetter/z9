package db

import (
	"github.com/alaric-ai/alaric/internal/types"
	"testing"
	"time"
)

func TestGetSession(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "test", "")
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

	db.CreateSession(nil, "会话1", "")
	db.CreateSession(nil, "会话2", "")

	sessions, err := db.ListSessions()
	if err != nil {
		t.Fatalf("列出会话失败: %v", err)
	}
	if len(sessions) != 2 {
		t.Errorf("期待 2 个会话，得到 %d", len(sessions))
	}
}

func TestListSessionsPageFiltersWorkspaceArchivePinAndSearch(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	alphaOld, err := database.CreateSessionInWorkingDir(nil, "alpha old", "", "D:/alpha")
	if err != nil {
		t.Fatalf("CreateSessionInWorkingDir alphaOld failed: %v", err)
	}
	alphaPinned, err := database.CreateSessionInWorkingDir(nil, "alpha pinned", "", "D:/alpha")
	if err != nil {
		t.Fatalf("CreateSessionInWorkingDir alphaPinned failed: %v", err)
	}
	beta, err := database.CreateSessionInWorkingDir(nil, "beta", "", "D:/beta")
	if err != nil {
		t.Fatalf("CreateSessionInWorkingDir beta failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		Role:      types.RoleUser,
		SessionID: alphaOld.ID,
		Parts:     []types.ContentPart{types.TextContent{Text: "needle from message body"}},
	}); err != nil {
		t.Fatalf("SaveMessage failed: %v", err)
	}
	opened := time.Now().Add(time.Hour)
	if err := database.UpdateSessionMeta(alphaPinned.ID, SessionUpdatePatch{Pinned: boolPtr(true), LastOpenedAt: &opened}); err != nil {
		t.Fatalf("UpdateSessionMeta pinned failed: %v", err)
	}
	if err := database.UpdateSessionMeta(beta.ID, SessionUpdatePatch{Archived: boolPtr(true)}); err != nil {
		t.Fatalf("UpdateSessionMeta archived failed: %v", err)
	}

	page, hasMore, err := database.ListSessionsPage(SessionListOptions{WorkingDir: "D:/alpha", Limit: 1})
	if err != nil {
		t.Fatalf("ListSessionsPage active failed: %v", err)
	}
	if !hasMore || len(page) != 1 || page[0].ID != alphaPinned.ID || !page[0].Pinned {
		t.Fatalf("unexpected alpha page: hasMore=%t page=%#v", hasMore, page)
	}

	search, _, err := database.ListSessionsPage(SessionListOptions{WorkingDir: "D:/alpha", Query: "needle", Limit: 10})
	if err != nil {
		t.Fatalf("ListSessionsPage search failed: %v", err)
	}
	if len(search) != 1 || search[0].ID != alphaOld.ID {
		t.Fatalf("message search did not find alphaOld: %#v", search)
	}

	archived, _, err := database.ListSessionsPage(SessionListOptions{WorkingDir: "D:/beta", ArchivedOnly: true, Limit: 10})
	if err != nil {
		t.Fatalf("ListSessionsPage archived failed: %v", err)
	}
	if len(archived) != 1 || archived[0].ID != beta.ID || !archived[0].Archived {
		t.Fatalf("unexpected archived page: %#v", archived)
	}
}

func TestLatestOpenedSessionPrefersWorkspaceRecentActiveSession(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	legacy, err := database.CreateSession(nil, "legacy", "")
	if err != nil {
		t.Fatalf("CreateSession legacy failed: %v", err)
	}
	olderPinned, err := database.CreateSessionInWorkingDir(nil, "older pinned", "", "D:/alpha")
	if err != nil {
		t.Fatalf("CreateSession older pinned failed: %v", err)
	}
	recent, err := database.CreateSessionInWorkingDir(nil, "recent", "", "D:/alpha")
	if err != nil {
		t.Fatalf("CreateSession recent failed: %v", err)
	}
	archived, err := database.CreateSessionInWorkingDir(nil, "archived recent", "", "D:/alpha")
	if err != nil {
		t.Fatalf("CreateSession archived failed: %v", err)
	}
	if err := database.UpdateSessionMeta(legacy.ID, SessionUpdatePatch{LastOpenedAt: timePtr(time.Now().Add(3 * time.Hour))}); err != nil {
		t.Fatalf("UpdateSessionMeta legacy failed: %v", err)
	}
	if err := database.UpdateSessionMeta(olderPinned.ID, SessionUpdatePatch{Pinned: boolPtr(true), LastOpenedAt: timePtr(time.Now().Add(time.Hour))}); err != nil {
		t.Fatalf("UpdateSessionMeta older pinned failed: %v", err)
	}
	if err := database.UpdateSessionMeta(recent.ID, SessionUpdatePatch{LastOpenedAt: timePtr(time.Now().Add(2 * time.Hour))}); err != nil {
		t.Fatalf("UpdateSessionMeta recent failed: %v", err)
	}
	if err := database.UpdateSessionMeta(archived.ID, SessionUpdatePatch{Archived: boolPtr(true), LastOpenedAt: timePtr(time.Now().Add(4 * time.Hour))}); err != nil {
		t.Fatalf("UpdateSessionMeta archived failed: %v", err)
	}

	got, err := database.LatestOpenedSession(SessionListOptions{WorkingDir: "D:/alpha"})
	if err != nil {
		t.Fatalf("LatestOpenedSession failed: %v", err)
	}
	if got == nil || got.ID != recent.ID {
		t.Fatalf("latest session = %#v, want recent exact workspace", got)
	}
}

func boolPtr(v bool) *bool {
	return &v
}

func timePtr(v time.Time) *time.Time {
	return &v
}

func TestUpdateSession(t *testing.T) {
	tmpDir := t.TempDir()
	db, _ := Connect(tmpDir)
	defer db.Close()

	s, _ := db.CreateSession(nil, "原标题", "")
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

	s, _ := db.CreateSession(nil, "删除测试", "")
	db.DeleteSession(s.ID)

	_, err := db.GetSession(s.ID)
	if err == nil {
		t.Error("已删除的会话应返回错误")
	}
}

func TestClearMessages(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	s, _ := database.CreateSession(nil, "清空消息", "")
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

	session, err := database.CreateSession(nil, "permissions", "")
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

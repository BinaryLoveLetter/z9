package app

import (
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
	"testing"
)

func TestSessionRecommendUsesRecentMessages(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	related, err := database.CreateSession(nil, "old bug", "")
	if err != nil {
		t.Fatalf("CreateSession related failed: %v", err)
	}
	other, err := database.CreateSession(nil, "frontend layout", "")
	if err != nil {
		t.Fatalf("CreateSession other failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: related.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "payment webhook retry fails"}},
	}); err != nil {
		t.Fatalf("SaveMessage related failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: other.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "adjust sidebar spacing"}},
	}); err != nil {
		t.Fatalf("SaveMessage other failed: %v", err)
	}
	application := testCommandAppWithDB(t, database)

	recs, err := application.CommandServices.SessionRecommend("webhook retry", "", 3)
	if err != nil {
		t.Fatalf("SessionRecommend failed: %v", err)
	}
	if len(recs) == 0 {
		t.Fatal("expected recommendations")
	}
	if recs[0].Session.ID != related.ID {
		t.Fatalf("top recommendation = %q, want %q: %#v", recs[0].Session.ID, related.ID, recs)
	}
}

func TestSessionRecommendMatchesCJKQueryWithoutSpaces(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	related, err := database.CreateSession(nil, "中文召回", "")
	if err != nil {
		t.Fatalf("CreateSession related failed: %v", err)
	}
	other, err := database.CreateSession(nil, "前端布局", "")
	if err != nil {
		t.Fatalf("CreateSession other failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: related.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "排查模型路由诊断和中文召回问题"}},
	}); err != nil {
		t.Fatalf("SaveMessage related failed: %v", err)
	}
	if err := database.SaveMessage(&types.Message{
		SessionID: other.ID,
		Role:      types.RoleUser,
		Parts:     []types.ContentPart{types.TextContent{Text: "调整侧边栏间距和按钮状态"}},
	}); err != nil {
		t.Fatalf("SaveMessage other failed: %v", err)
	}
	application := testCommandAppWithDB(t, database)

	recs, err := application.CommandServices.SessionRecommend("中文召回", "", 3)
	if err != nil {
		t.Fatalf("SessionRecommend failed: %v", err)
	}
	if len(recs) == 0 {
		t.Fatal("expected CJK recommendations")
	}
	if recs[0].Session.ID != related.ID {
		t.Fatalf("top CJK recommendation = %q, want %q: %#v", recs[0].Session.ID, related.ID, recs)
	}
	if recs[0].Reason == "" {
		t.Fatalf("recommendation should include reason: %#v", recs[0])
	}
}

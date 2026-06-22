package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

// TestRecordRunSessionEventHandlesErrorEvents 覆盖 B3 修复：
// 1. error 事件 + 字符串 data → 转为 {message: data} 并持久化
// 2. error 事件 + 空白 data → 跳过
// 3. error 事件 + map data → 直接持久化
// 4. 未知事件 → 跳过
// 5. 顶层 session_id/run_id 回退（模拟 withRunMetadata 已填充）
func TestRecordRunSessionEventHandlesErrorEvents(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "error events", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	srv := &webServer{app: &App{DB: database}}

	readEvents := func() []types.SessionEvent {
		req := httptest.NewRequest(http.MethodGet, "/api/session/events?session_id="+session.ID+"&limit=80", nil)
		rr := httptest.NewRecorder()
		srv.handleSessionEvents(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
		}
		var got struct {
			Events []types.SessionEvent `json:"events"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode events: %v", err)
		}
		return got.Events
	}

	// 1. error 事件 + 字符串 data，顶层带 session_id/run_id（模拟 withRunMetadata 已填充）
	srv.recordRunSessionEvent(map[string]any{
		"event":      "error",
		"data":       "build failed: syntax error",
		"session_id": session.ID,
		"run_id":     "run-err-1",
	})
	// 2. error 事件 + 空白 data → 跳过
	srv.recordRunSessionEvent(map[string]any{
		"event": "error",
		"data":  "   ",
	})
	// 3. error 事件 + map data（带 session_id/run_id）
	srv.recordRunSessionEvent(map[string]any{
		"event": "error",
		"data": map[string]any{
			"session_id": session.ID,
			"run_id":     "run-err-2",
			"code":       "E_TIMEOUT",
		},
	})
	// 4. 未知事件 → 跳过
	srv.recordRunSessionEvent(map[string]any{
		"event": "unknown_type",
		"data":  map[string]any{"session_id": session.ID, "run_id": "run-x"},
	})
	// 5. 缺少 session_id/run_id → 跳过
	srv.recordRunSessionEvent(map[string]any{
		"event": "error",
		"data":  "orphan error without ids",
	})

	got := readEvents()
	if len(got) != 2 {
		t.Fatalf("expected 2 events (empty+unknown+orphan skipped), got %d: %#v", len(got), got)
	}

	// 第一个：error 字符串 data → 转为 {message: data}
	first := got[0]
	if first.Type != types.SessionEventError {
		t.Errorf("event[0] type: got %v, want %v", first.Type, types.SessionEventError)
	}
	if first.ThreadID != "run-err-1" {
		t.Errorf("event[0] thread_id: got %q, want %q", first.ThreadID, "run-err-1")
	}
	firstData, _ := first.Data.(map[string]any)
	if firstData["message"] != "build failed: syntax error" {
		t.Errorf("event[0] message: got %v, want %q", firstData["message"], "build failed: syntax error")
	}
	if firstData["session_id"] != session.ID {
		t.Errorf("event[0] session_id: got %v, want %q", firstData["session_id"], session.ID)
	}
	if firstData["run_id"] != "run-err-1" {
		t.Errorf("event[0] run_id: got %v, want %q", firstData["run_id"], "run-err-1")
	}

	// 第二个：error map data
	second := got[1]
	if second.Type != types.SessionEventError {
		t.Errorf("event[1] type: got %v, want %v", second.Type, types.SessionEventError)
	}
	if second.ThreadID != "run-err-2" {
		t.Errorf("event[1] thread_id: got %q, want %q", second.ThreadID, "run-err-2")
	}
	secondData, _ := second.Data.(map[string]any)
	if secondData["code"] != "E_TIMEOUT" {
		t.Errorf("event[1] code: got %v, want %q", secondData["code"], "E_TIMEOUT")
	}
	if secondData["session_id"] != session.ID {
		t.Errorf("event[1] session_id: got %v, want %q", secondData["session_id"], session.ID)
	}
	if secondData["run_id"] != "run-err-2" {
		t.Errorf("event[1] run_id: got %v, want %q", secondData["run_id"], "run-err-2")
	}
}

// TestRecordRunSessionEventNilSafety 覆盖 nil 安全边界
func TestRecordRunSessionEventNilSafety(t *testing.T) {
	// 不应 panic
	(*webServer)(nil).recordRunSessionEvent(nil)
	(&webServer{}).recordRunSessionEvent(map[string]any{"event": "error", "data": "x"})
	(&webServer{app: &App{}}).recordRunSessionEvent(map[string]any{"event": "error", "data": "x"})
}

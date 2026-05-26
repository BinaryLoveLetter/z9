package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleTriggerHistoryReturnsRecentEventsAndSummary(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	pending := &types.TriggerEvent{Source: "webhook", EventType: "ping"}
	failed := &types.TriggerEvent{Source: "github", EventType: "issues.opened"}
	if err := database.SaveTriggerEvent(pending); err != nil {
		t.Fatalf("SaveTriggerEvent pending failed: %v", err)
	}
	if err := database.SaveTriggerEvent(failed); err != nil {
		t.Fatalf("SaveTriggerEvent failed failed: %v", err)
	}
	if err := database.UpdateTriggerEventStatusReason(failed.ID, types.TriggerEventFailed, "dry-run failed"); err != nil {
		t.Fatalf("UpdateTriggerEventStatusReason failed: %v", err)
	}

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/triggers/history?limit=10", nil)
	rr := httptest.NewRecorder()

	srv.handleTriggerHistory(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK      bool                  `json:"ok"`
		Summary triggerHistorySummary `json:"summary"`
		Events  []types.TriggerEvent  `json:"events"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || len(got.Events) != 2 {
		t.Fatalf("unexpected history response: %#v", got)
	}
	if got.Summary.Total != 2 || got.Summary.Received != 1 || got.Summary.Failed != 1 {
		t.Fatalf("unexpected summary: %#v", got.Summary)
	}
	if got.Summary.NextAction != "review_failed_triggers" {
		t.Fatalf("next action = %q, want review_failed_triggers", got.Summary.NextAction)
	}
	if got.Events[0].StatusReason != "dry-run failed" && got.Events[1].StatusReason != "dry-run failed" {
		t.Fatalf("status reason missing from events: %#v", got.Events)
	}
}

func TestBuildTriggerHistorySummaryNextActions(t *testing.T) {
	pending := buildTriggerHistorySummary(map[types.TriggerEventStatus]int{
		types.TriggerEventReceived: 2,
	})
	if pending.NextAction != "review_pending_triggers" {
		t.Fatalf("pending next action = %q", pending.NextAction)
	}
	idle := buildTriggerHistorySummary(map[types.TriggerEventStatus]int{
		types.TriggerEventConverted: 1,
	})
	if idle.NextAction != "wait_for_next_trigger" {
		t.Fatalf("idle next action = %q", idle.NextAction)
	}
}

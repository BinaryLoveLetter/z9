package db

import (
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestTriggerEventSaveListAndGet(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	first := &types.TriggerEvent{
		Source:         "webhook",
		EventType:      "ping",
		PayloadSummary: map[string]any{"title": "first"},
		ReceivedAt:     time.Unix(100, 0),
	}
	second := &types.TriggerEvent{
		Source:         "github",
		EventType:      "issues.opened",
		DedupeKey:      "issue-1",
		PayloadSummary: map[string]any{"title": "second"},
		ReceivedAt:     time.Unix(200, 0),
		Status:         types.TriggerEventReady,
	}

	if err := database.SaveTriggerEvent(first); err != nil {
		t.Fatalf("SaveTriggerEvent first failed: %v", err)
	}
	if err := database.SaveTriggerEvent(second); err != nil {
		t.Fatalf("SaveTriggerEvent second failed: %v", err)
	}

	events, err := database.ListTriggerEvents(10)
	if err != nil {
		t.Fatalf("ListTriggerEvents failed: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 trigger events, got %d", len(events))
	}
	if events[0].ID != second.ID || events[1].ID != first.ID {
		t.Fatalf("unexpected event order: %#v", events)
	}
	if events[1].Status != types.TriggerEventReceived {
		t.Fatalf("default status = %s, want received", events[1].Status)
	}

	got, err := database.GetTriggerEvent(second.ID)
	if err != nil {
		t.Fatalf("GetTriggerEvent failed: %v", err)
	}
	if got.Source != "github" || got.EventType != "issues.opened" || got.DedupeKey != "issue-1" {
		t.Fatalf("unexpected trigger event: %#v", got)
	}
}

func TestTriggerEventPayloadSummaryScrubbed(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	event := &types.TriggerEvent{
		Source:    "webhook",
		EventType: "push",
		PayloadSummary: map[string]any{
			"title":  "deploy",
			"secret": "SECRET_VALUE_FOR_TEST",
			"nested": map[string]any{
				"token": "TOKEN_VALUE_FOR_TEST_1234567890",
			},
		},
	}
	if err := database.SaveTriggerEvent(event); err != nil {
		t.Fatalf("SaveTriggerEvent failed: %v", err)
	}

	got, err := database.GetTriggerEvent(event.ID)
	if err != nil {
		t.Fatalf("GetTriggerEvent failed: %v", err)
	}
	if got.PayloadSummary["secret"] != "<redacted>" {
		t.Fatalf("secret was not redacted: %#v", got.PayloadSummary)
	}
	nested, ok := got.PayloadSummary["nested"].(map[string]any)
	if !ok {
		t.Fatalf("nested summary missing: %#v", got.PayloadSummary)
	}
	if nested["token"] != "<redacted>" {
		t.Fatalf("nested token was not redacted: %#v", nested)
	}
}

func TestTriggerEventDedupeKeyUpsertsExistingEvent(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	first := &types.TriggerEvent{
		Source:         "github",
		EventType:      "issues.opened",
		DedupeKey:      "issue-42",
		PayloadSummary: map[string]any{"title": "old"},
		ReceivedAt:     time.Unix(100, 0),
	}
	if err := database.SaveTriggerEvent(first); err != nil {
		t.Fatalf("SaveTriggerEvent first failed: %v", err)
	}
	createdAt := first.CreatedAt

	duplicate := &types.TriggerEvent{
		Source:         "github",
		EventType:      "issues.edited",
		DedupeKey:      "issue-42",
		PayloadSummary: map[string]any{"title": "new"},
		ReceivedAt:     time.Unix(200, 0),
		Status:         types.TriggerEventSkipped,
	}
	if err := database.SaveTriggerEvent(duplicate); err != nil {
		t.Fatalf("SaveTriggerEvent duplicate failed: %v", err)
	}
	if duplicate.ID != first.ID {
		t.Fatalf("dedupe did not preserve id: got %s want %s", duplicate.ID, first.ID)
	}
	if !duplicate.CreatedAt.Equal(createdAt) {
		t.Fatalf("dedupe did not preserve created_at: got %s want %s", duplicate.CreatedAt, createdAt)
	}

	events, err := database.ListTriggerEvents(10)
	if err != nil {
		t.Fatalf("ListTriggerEvents failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 deduped event, got %d", len(events))
	}
	if events[0].EventType != "issues.edited" || events[0].PayloadSummary["title"] != "new" || events[0].Status != types.TriggerEventSkipped {
		t.Fatalf("dedupe update not applied: %#v", events[0])
	}
}

func TestTriggerEventEmptyPayloadAndEmptyDedupeDoNotMerge(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	first := &types.TriggerEvent{Source: "webhook", EventType: "ping"}
	second := &types.TriggerEvent{Source: "webhook", EventType: "ping"}
	if err := database.SaveTriggerEvent(first); err != nil {
		t.Fatalf("SaveTriggerEvent first failed: %v", err)
	}
	if err := database.SaveTriggerEvent(second); err != nil {
		t.Fatalf("SaveTriggerEvent second failed: %v", err)
	}

	events, err := database.ListTriggerEvents(10)
	if err != nil {
		t.Fatalf("ListTriggerEvents failed: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("empty dedupe key should not merge events, got %d events", len(events))
	}
	for _, event := range events {
		if len(event.PayloadSummary) != 0 {
			t.Fatalf("empty payload summary should round-trip as empty map: %#v", event.PayloadSummary)
		}
	}
}

func TestUpdateTriggerEventStatus(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	event := &types.TriggerEvent{Source: "webhook", EventType: "ping"}
	if err := database.SaveTriggerEvent(event); err != nil {
		t.Fatalf("SaveTriggerEvent failed: %v", err)
	}
	if err := database.UpdateTriggerEventStatus(event.ID, types.TriggerEventConverted); err != nil {
		t.Fatalf("UpdateTriggerEventStatus failed: %v", err)
	}
	got, err := database.GetTriggerEvent(event.ID)
	if err != nil {
		t.Fatalf("GetTriggerEvent failed: %v", err)
	}
	if got.Status != types.TriggerEventConverted {
		t.Fatalf("status = %s, want converted", got.Status)
	}
}

func TestUpdateTriggerEventStatusReasonAndCounts(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	failed := &types.TriggerEvent{Source: "webhook", EventType: "failed"}
	skipped := &types.TriggerEvent{Source: "webhook", EventType: "skipped"}
	if err := database.SaveTriggerEvent(failed); err != nil {
		t.Fatalf("SaveTriggerEvent failed event: %v", err)
	}
	if err := database.SaveTriggerEvent(skipped); err != nil {
		t.Fatalf("SaveTriggerEvent skipped event: %v", err)
	}
	if err := database.UpdateTriggerEventStatusReason(failed.ID, types.TriggerEventFailed, "validation failed"); err != nil {
		t.Fatalf("UpdateTriggerEventStatusReason failed: %v", err)
	}
	if err := database.UpdateTriggerEventStatus(skipped.ID, types.TriggerEventSkipped); err != nil {
		t.Fatalf("UpdateTriggerEventStatus failed: %v", err)
	}

	got, err := database.GetTriggerEvent(failed.ID)
	if err != nil {
		t.Fatalf("GetTriggerEvent failed: %v", err)
	}
	if got.Status != types.TriggerEventFailed || got.StatusReason != "validation failed" {
		t.Fatalf("unexpected failed event: %#v", got)
	}
	counts, err := database.CountTriggerEventsByStatus()
	if err != nil {
		t.Fatalf("CountTriggerEventsByStatus failed: %v", err)
	}
	if counts[types.TriggerEventFailed] != 1 || counts[types.TriggerEventSkipped] != 1 {
		t.Fatalf("unexpected counts: %#v", counts)
	}
}

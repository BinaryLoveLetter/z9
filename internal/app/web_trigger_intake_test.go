package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/db"
)

func TestHandleTriggerWebhookRequiresToken(t *testing.T) {
	t.Setenv("ALARIC_TRIGGER_TOKEN", "trigger-token")
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/webhook", strings.NewReader(`{"event_type":"ping"}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerWebhook(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleTriggerWebhookRejectsMissingTokenConfig(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/webhook", strings.NewReader(`{"event_type":"ping"}`))
	rr := httptest.NewRecorder()

	srv.handleTriggerWebhook(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
}

func TestHandleTriggerWebhookStoresRedactedEventWithoutExecution(t *testing.T) {
	t.Setenv("ALARIC_TRIGGER_TOKEN", "trigger-token")
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	body := `{
		"source":"github",
		"event_type":"issues.opened",
		"dedupe_key":"issue-7",
		"payload_summary":{
			"title":"broken build",
			"token":"TOKEN_VALUE_FOR_TEST_1234567890"
		}
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/webhook", strings.NewReader(body))
	req.Header.Set("X-Alaric-Trigger-Token", "trigger-token")
	rr := httptest.NewRecorder()

	srv.handleTriggerWebhook(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got["executed"] != false {
		t.Fatalf("trigger intake should not execute tasks: %#v", got)
	}
	events, err := database.ListTriggerEvents(10)
	if err != nil {
		t.Fatalf("ListTriggerEvents failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected one trigger event, got %d", len(events))
	}
	if events[0].Source != "github" || events[0].EventType != "issues.opened" || events[0].DedupeKey != "issue-7" {
		t.Fatalf("unexpected event: %#v", events[0])
	}
	if events[0].PayloadSummary["token"] != "<redacted>" {
		t.Fatalf("payload summary not redacted: %#v", events[0].PayloadSummary)
	}
}

func TestHandleTriggerWebhookSupportsHeaderEventTypeAndBearerToken(t *testing.T) {
	t.Setenv("ALARIC_TRIGGER_TOKEN", "trigger-token")
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/webhook", strings.NewReader(`{"payload_summary":{"title":"from header"}}`))
	req.Header.Set("Authorization", "Bearer trigger-token")
	req.Header.Set("X-Alaric-Event-Type", "ping")
	rr := httptest.NewRecorder()

	srv.handleTriggerWebhook(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	events, err := database.ListTriggerEvents(10)
	if err != nil {
		t.Fatalf("ListTriggerEvents failed: %v", err)
	}
	if len(events) != 1 || events[0].Source != "webhook" || events[0].EventType != "ping" {
		t.Fatalf("unexpected event: %#v", events)
	}
}

func TestHandleTriggerWebhookRejectsOversizedBody(t *testing.T) {
	t.Setenv("ALARIC_TRIGGER_TOKEN", "trigger-token")
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	body := `{"event_type":"ping","payload_summary":{"blob":"` + strings.Repeat("x", int(triggerWebhookMaxBodyBytes)) + `"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/triggers/webhook", strings.NewReader(body))
	req.Header.Set("X-Alaric-Trigger-Token", "trigger-token")
	rr := httptest.NewRecorder()

	srv.handleTriggerWebhook(rr, req)

	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected payload too large, got %d body=%s", rr.Code, rr.Body.String())
	}
}

package tui

import (
	"context"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestPermissionRequestKeyIncludesApprovalScope(t *testing.T) {
	base := types.PermissionRequestData{
		ToolName: "bash",
		Input:    map[string]any{"command": "go test ./..."},
		Reason:   "tool permission: command requires confirmation",
		Rule:     "bash:go test *",
	}
	hookAsk := base
	hookAsk.Reason += "; pre-tool hook: repository policy requires approval"
	differentRule := base
	differentRule.Rule = "bash:go *"

	baseKey := permissionRequestKey(base)
	if baseKey == permissionRequestKey(hookAsk) {
		t.Fatal("a newly added hook ask must not reuse an earlier session approval")
	}
	if baseKey == permissionRequestKey(differentRule) {
		t.Fatal("a different permission rule must not reuse an earlier session approval")
	}
	if baseKey != permissionRequestKey(base) {
		t.Fatal("the same approval scope should produce a stable key")
	}
}

func TestPermissionBroker_RequestPermissionReturnsUserDecision(t *testing.T) {
	broker := NewPermissionBroker()
	notifyCh := make(chan struct{}, 1)
	broker.SetNotify(func() {
		notifyCh <- struct{}{}
	})

	done := make(chan types.PermissionDecision, 1)
	go func() {
		done <- broker.RequestPermission(context.Background(), types.PermissionRequestData{
			ToolName: "bash",
			Input:    map[string]any{"command": "npm install"},
		})
	}()

	select {
	case <-notifyCh:
	case <-time.After(time.Second):
		t.Fatal("expected permission notification")
	}

	req, ok := broker.NextRequest()
	if !ok {
		t.Fatal("expected queued permission request")
	}
	req.respond(types.PermissionDecision{Behavior: "allow", Reason: "approved"})

	select {
	case decision := <-done:
		if decision.Behavior != "allow" {
			t.Fatalf("expected allow decision, got %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission request did not resolve")
	}
}

func TestPermissionBroker_AllowSessionSkipsNextPrompt(t *testing.T) {
	broker := NewPermissionBroker()

	done := make(chan types.PermissionDecision, 1)
	data := types.PermissionRequestData{
		ToolName: "bash",
		Input:    map[string]any{"command": "go test ./..."},
	}
	go func() {
		done <- broker.RequestPermission(context.Background(), data)
	}()

	req, ok := waitPermissionRequest(t, broker)
	if !ok {
		t.Fatal("expected queued permission request")
	}
	broker.AllowSession(req)

	select {
	case decision := <-done:
		if decision.Behavior != "allow" {
			t.Fatalf("expected first allow decision, got %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("first permission request did not resolve")
	}

	decision := broker.RequestPermission(context.Background(), data)
	if decision.Behavior != "allow" || decision.Reason != "allowed for session" {
		t.Fatalf("expected session allow decision, got %#v", decision)
	}
	if req, ok := broker.NextRequest(); ok {
		t.Fatalf("expected no second queued request, got %#v", req)
	}
}

func TestPermissionBroker_AllowSessionPersistsAndReloads(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "tui permissions", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	broker := NewPermissionBroker()
	broker.SetPermissionStore(database, session.ID)
	data := types.PermissionRequestData{
		ToolName: "bash",
		Input:    map[string]any{"command": "npm install"},
	}

	done := make(chan types.PermissionDecision, 1)
	go func() {
		done <- broker.RequestPermission(context.Background(), data)
	}()

	req, ok := waitPermissionRequest(t, broker)
	if !ok {
		t.Fatal("expected queued permission request")
	}
	broker.AllowSession(req)
	select {
	case decision := <-done:
		if decision.Behavior != "allow" {
			t.Fatalf("expected allow decision, got %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission request did not resolve")
	}

	allowed, err := database.HasSessionPermission(session.ID, permissionRequestKey(data))
	if err != nil {
		t.Fatalf("HasSessionPermission failed: %v", err)
	}
	if !allowed {
		t.Fatal("session permission should be persisted")
	}

	reloaded := NewPermissionBroker()
	reloaded.SetPermissionStore(database, session.ID)
	decision := reloaded.RequestPermission(context.Background(), data)
	if decision.Behavior != "allow" || decision.Reason != "allowed for session" {
		t.Fatalf("expected persisted allow decision, got %#v", decision)
	}
	if req, ok := reloaded.NextRequest(); ok {
		t.Fatalf("expected no queued request after persisted allow, got %#v", req)
	}
}

func TestPermissionBroker_ContextCancelDenies(t *testing.T) {
	broker := NewPermissionBroker()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	decision := broker.RequestPermission(ctx, types.PermissionRequestData{
		ToolName: "write",
		Input:    map[string]any{"file_path": "x.txt"},
	})
	if decision.Behavior != "deny" {
		t.Fatalf("expected canceled request to deny, got %#v", decision)
	}
}

func waitPermissionRequest(t *testing.T, broker *PermissionBroker) (*permissionRequest, bool) {
	t.Helper()
	deadline := time.After(time.Second)
	for {
		req, ok := broker.NextRequest()
		if ok {
			return req, true
		}
		select {
		case <-deadline:
			return nil, false
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

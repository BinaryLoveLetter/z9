package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestWebPermissionKeyIncludesApprovalScope(t *testing.T) {
	base := types.PermissionRequestData{
		ToolName: "write",
		Input:    map[string]any{"file_path": "main.go", "content": "<redacted>"},
		Reason:   "tool permission: write requires confirmation",
		Rule:     "write:*",
	}
	hookAsk := base
	hookAsk.Reason += "; pre-tool hook: workspace policy requires approval"
	differentRule := base
	differentRule.Rule = "write:protected/**"

	baseKey := webPermissionKey(base)
	if baseKey == webPermissionKey(hookAsk) {
		t.Fatal("a newly added hook ask must not reuse an earlier session approval")
	}
	if baseKey == webPermissionKey(differentRule) {
		t.Fatal("a different permission rule must not reuse an earlier session approval")
	}
	if baseKey != webPermissionKey(base) {
		t.Fatal("the same approval scope should produce a stable key")
	}
}

func TestWebPermissionBroker_AllowsSessionAndSkipsSecondPrompt(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "web permission", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	ws := &webSession{permissionAllows: make(map[string]struct{})}
	pr := &pollRequest{}
	broker := newWebPermissionBroker("req_1", session.ID, pr, ws, database)

	resultCh := make(chan types.PermissionDecision, 1)
	data := types.PermissionRequestData{
		ToolName: "write",
		Input: map[string]any{
			"file_path": "hello.txt",
			"content":   "hello",
		},
		Reason: "write requires confirmation",
	}

	go func() {
		resultCh <- broker.RequestPermission(t.Context(), data)
	}()

	permEvent := waitPermissionEvent(t, pr)
	permData := permEvent["data"].(map[string]any)
	permID, _ := permData["id"].(string)
	if permID == "" {
		t.Fatal("expected permission id")
	}
	if got := permData["request_id"]; got != "req_1" {
		t.Fatalf("unexpected request id: %#v", got)
	}
	diff, ok := permData["diff"].(*webPermissionDiff)
	if !ok || diff.Kind != "write" || diff.File != "hello.txt" {
		t.Fatalf("expected write diff in permission event, got %#v", permData["diff"])
	}

	if !pr.resolvePermission(permID, types.PermissionDecision{Behavior: "allow", Reason: "approved for session"}, true) {
		t.Fatal("permission request should resolve")
	}
	resolved := waitEventType(t, pr, "permission_resolved")
	resolvedData := resolved["data"].(map[string]any)
	if resolvedData["id"] != permID || resolvedData["action"] != "allow_session" || resolvedData["status"] != "resolved" || resolvedData["allowed"] != true {
		t.Fatalf("unexpected permission resolution event: %#v", resolvedData)
	}

	select {
	case decision := <-resultCh:
		if decision.Behavior != "allow" {
			t.Fatalf("unexpected decision: %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission request did not resolve")
	}

	if !ws.hasPermission(webPermissionKey(data)) {
		t.Fatal("session permission should be cached")
	}
	allowed, err := database.HasSessionPermission(session.ID, webPermissionKey(data))
	if err != nil {
		t.Fatalf("HasSessionPermission failed: %v", err)
	}
	if !allowed {
		t.Fatal("session permission should be persisted")
	}

	decision := broker.RequestPermission(t.Context(), data)
	if decision.Behavior != "allow" || decision.Reason != "allowed for session" {
		t.Fatalf("expected cached session allow, got %#v", decision)
	}
}

func TestWebPermissionBrokerRedactsSensitiveEvidence(t *testing.T) {
	rawAPIKey := "sk" + "-1234567890abcdef"
	ws := &webSession{permissionAllows: make(map[string]struct{})}
	pr := &pollRequest{}
	broker := newWebPermissionBroker("req_secret", "session-1", pr, ws, nil)
	data := types.PermissionRequestData{
		ToolName: "write",
		Input: map[string]any{
			"file_path": "secret.txt",
			"content":   "api_key=" + rawAPIKey + "\nAuthorization: Bearer " + "abc" + ".def.ghi",
		},
		Reason: "write includes token=" + rawAPIKey,
		Rule:   "rule token=" + rawAPIKey,
	}

	done := make(chan types.PermissionDecision, 1)
	go func() {
		done <- broker.RequestPermission(t.Context(), data)
	}()

	permEvent := waitPermissionEvent(t, pr)
	permText := fmt.Sprintf("%#v", permEvent)
	for _, forbidden := range []string{rawAPIKey, "abc.def.ghi"} {
		if strings.Contains(permText, forbidden) {
			t.Fatalf("permission event leaked credential %q in %#v", forbidden, permEvent)
		}
	}
	if !strings.Contains(permText, "<redacted>") {
		t.Fatalf("permission event should contain redacted marker: %#v", permEvent)
	}
	permData := permEvent["data"].(map[string]any)
	permID := permData["id"].(string)
	if !pr.resolvePermission(permID, types.PermissionDecision{Behavior: "deny", Reason: "token=" + rawAPIKey}, false) {
		t.Fatal("permission request should resolve")
	}
	resolved := waitEventType(t, pr, "permission_resolved")
	resolvedText := fmt.Sprintf("%#v", resolved)
	if strings.Contains(resolvedText, rawAPIKey) {
		t.Fatalf("permission resolution leaked credential in %#v", resolved)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("permission request did not resolve")
	}
}

func TestWebPermissionBroker_LoadsPersistedSessionPermission(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "persisted permission", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	data := types.PermissionRequestData{
		ToolName: "bash",
		Input:    map[string]any{"command": "npm install"},
	}
	key := webPermissionKey(data)
	if err := database.SaveSessionPermission(session.ID, key); err != nil {
		t.Fatalf("SaveSessionPermission failed: %v", err)
	}

	ws := &webSession{permissionAllows: make(map[string]struct{})}
	pr := &pollRequest{}
	broker := newWebPermissionBroker("req_2", session.ID, pr, ws, database)

	decision := broker.RequestPermission(t.Context(), data)
	if decision.Behavior != "allow" || decision.Reason != "allowed for session" {
		t.Fatalf("expected persisted session allow, got %#v", decision)
	}
	if !ws.hasPermission(key) {
		t.Fatal("persisted permission should be warmed into memory cache")
	}
	pr.mu.Lock()
	eventCount := len(pr.events)
	pr.mu.Unlock()
	if eventCount != 0 {
		t.Fatalf("persisted permission should not prompt, got events: %d", eventCount)
	}
}

func TestWebPermissionDiffForEditAndPatch(t *testing.T) {
	editDiff := webPermissionDiffFor(types.PermissionRequestData{
		ToolName: "edit",
		Input: map[string]any{
			"file_path":  "main.go",
			"old_string": "old\nline",
			"new_string": "new\nline",
		},
	})
	if editDiff == nil || editDiff.Kind != "edit" || editDiff.File != "main.go" {
		t.Fatalf("unexpected edit diff: %#v", editDiff)
	}
	if len(editDiff.Lines) != 4 {
		t.Fatalf("expected 4 diff lines, got %#v", editDiff.Lines)
	}
	if editDiff.Lines[0].Type != "remove" || editDiff.Lines[0].Text != "old" {
		t.Fatalf("unexpected first edit diff line: %#v", editDiff.Lines[0])
	}
	if editDiff.Lines[2].Type != "add" || editDiff.Lines[2].Text != "new" {
		t.Fatalf("unexpected added edit diff line: %#v", editDiff.Lines[2])
	}

	patchDiff := webPermissionDiffFor(types.PermissionRequestData{
		ToolName: "patch",
		Input: map[string]any{
			"file_path":      "main.go",
			"change_context": "func main()",
			"old_lines":      []any{"fmt.Println(\"old\")"},
			"new_lines":      []any{"fmt.Println(\"new\")"},
		},
	})
	if patchDiff == nil || patchDiff.Kind != "patch" || patchDiff.File != "main.go" {
		t.Fatalf("unexpected patch diff: %#v", patchDiff)
	}
	if len(patchDiff.Lines) != 3 {
		t.Fatalf("expected context, remove, add lines, got %#v", patchDiff.Lines)
	}
	if patchDiff.Lines[0].Type != "context" || !strings.Contains(patchDiff.Lines[0].Text, "func main") {
		t.Fatalf("unexpected patch context line: %#v", patchDiff.Lines[0])
	}
}

func TestHandlePermissionEndpoint(t *testing.T) {
	srv := &webServer{}
	pr := &pollRequest{}
	reqID := "req_42"
	srv.requests.Store(reqID, pr)

	decisionCh := make(chan types.PermissionDecision, 1)
	perm := &webPermissionRequest{
		id:       "perm_1",
		response: decisionCh,
	}
	pr.registerPermission(perm)

	body, _ := json.Marshal(map[string]string{
		"request_id":    reqID,
		"permission_id": "perm_1",
		"action":        "allow",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/permission", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	srv.handlePermission(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	select {
	case decision := <-decisionCh:
		if decision.Behavior != "allow" {
			t.Fatalf("unexpected decision: %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission decision was not delivered")
	}
}

func TestHandlePermissionAllowOnceDoesNotCacheSession(t *testing.T) {
	srv := &webServer{}
	pr := &pollRequest{}
	reqID := "req_43"
	srv.requests.Store(reqID, pr)

	ws := &webSession{permissionAllows: make(map[string]struct{})}
	decisionCh := make(chan types.PermissionDecision, 1)
	perm := &webPermissionRequest{
		id:         "perm_2",
		sessionKey: "session-key",
		response:   decisionCh,
		allowSession: func(key string) error {
			ws.allowPermission(key)
			return nil
		},
	}
	pr.registerPermission(perm)

	body, _ := json.Marshal(map[string]string{
		"request_id":    reqID,
		"permission_id": "perm_2",
		"action":        "allow",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/permission", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	srv.handlePermission(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	if ws.hasPermission("session-key") {
		t.Fatal("allow once should not cache a session permission")
	}
}

func TestPollRequestDenyPendingPermissionsEmitsCanceledEvent(t *testing.T) {
	pr := &pollRequest{}
	decisionCh := make(chan types.PermissionDecision, 1)
	pr.registerPermission(&webPermissionRequest{
		id:       "perm_cancel",
		response: decisionCh,
	})

	pr.denyPendingPermissions("request aborted")

	resolved := waitEventType(t, pr, "permission_resolved")
	data := resolved["data"].(map[string]any)
	if data["id"] != "perm_cancel" || data["status"] != "canceled" || data["allowed"] != false {
		t.Fatalf("unexpected canceled permission event: %#v", data)
	}
	select {
	case decision := <-decisionCh:
		if decision.Behavior != "deny" || decision.Reason != "request aborted" {
			t.Fatalf("unexpected decision: %#v", decision)
		}
	case <-time.After(time.Second):
		t.Fatal("permission cancel decision was not delivered")
	}
}

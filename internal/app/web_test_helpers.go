package app

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/release"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func sameStringSet(got []string, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	counts := make(map[string]int, len(want))
	for _, v := range got {
		counts[v]++
	}
	for _, v := range want {
		if counts[v] == 0 {
			return false
		}
		counts[v]--
	}
	return true
}

func indexOf(items []string, want string) int {
	for i, item := range items {
		if item == want {
			return i
		}
	}
	return -1
}

func validationContains(strategy validationStrategy, id string) bool {
	for _, check := range strategy.Checks {
		if check.ID == id {
			return true
		}
	}
	return false
}

func textFromMessage(msg types.Message) string {
	for _, part := range msg.Parts {
		if text, ok := part.(types.TextContent); ok {
			return text.Text
		}
	}
	return ""
}

func imageFromMessage(msg types.Message) (types.ImageURLContent, bool) {
	for _, part := range msg.Parts {
		if image, ok := part.(types.ImageURLContent); ok {
			return image, true
		}
	}
	return types.ImageURLContent{}, false
}

type optionalInterfaceResponseRecorder struct {
	*httptest.ResponseRecorder
	flushed bool
	pushed  string
}

func (r *optionalInterfaceResponseRecorder) Flush() {
	r.flushed = true
}

func (r *optionalInterfaceResponseRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, errors.New("test hijack")
}

func (r *optionalInterfaceResponseRecorder) Push(target string, opts *http.PushOptions) error {
	r.pushed = target
	return nil
}

func hmacSHA256Hex(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func workspaceEntryExists(entries []webWorkspaceEntry, path string) bool {
	for _, entry := range entries {
		if entry.Path == path {
			return true
		}
		if workspaceEntryExists(entry.Children, path) {
			return true
		}
	}
	return false
}

func runWebGitTestCommand(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...) // #nosec G204 -- test helper uses fixed git executable and test-controlled args.
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func skipRealGitIntegrationInShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping real git integration test in short mode")
	}
}

type fakeWebHarness struct {
	events    chan harness.Event
	database  *db.DB
	sessionID string
	threadID  string
	runErr    error
	runCount  int
	stats     harness.RunStats
	done      chan struct{}
}

func newFakeWebHarness() *fakeWebHarness {
	return &fakeWebHarness{
		events: make(chan harness.Event, 8),
		stats: harness.RunStats{
			Transition:    harness.TransitionComplete,
			TurnCount:     1,
			ToolCallCount: 1,
			InputTokens:   12,
			OutputTokens:  4,
			Elapsed:       time.Millisecond,
		},
	}
}

func (f *fakeWebHarness) Run(ctx context.Context, messages []types.Message) ([]types.Message, error) {
	defer func() {
		if f.done != nil {
			select {
			case f.done <- struct{}{}:
			default:
			}
		}
	}()
	f.runCount++
	f.events <- harness.Event{Type: harness.EventToolCall, Data: harness.ToolCallData{
		ID:     "call-1",
		Name:   "bash",
		Input:  map[string]any{"command": "go test ./internal/app"},
		Status: "running",
	}}
	f.events <- harness.Event{Type: harness.EventToolResult, Data: harness.ToolResultData{
		CallID:  "call-1",
		Name:    "bash",
		Content: "ok github.com/alaric-ai/alaric/internal/app 0.01s",
	}}
	if f.runErr != nil {
		f.events <- harness.Event{Type: harness.EventError, Data: map[string]any{"message": f.runErr.Error()}}
		return nil, f.runErr
	}
	f.events <- harness.Event{Type: harness.EventTurnComplete}
	out := append(messages, types.Message{
		Role:  types.RoleAssistant,
		Parts: []types.ContentPart{types.TextContent{Text: "tool flow complete"}},
	})
	if f.database != nil && f.sessionID != "" {
		for i := range out {
			if out[i].ID != "" {
				continue
			}
			out[i].SessionID = f.sessionID
			if err := f.database.SaveMessage(&out[i]); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func (f *fakeWebHarness) Events() <-chan harness.Event {
	return f.events
}

func (f *fakeWebHarness) CloseEvents() {
	close(f.events)
}

func (f *fakeWebHarness) RunStats() harness.RunStats {
	return f.stats
}

func (f *fakeWebHarness) SetPermissionRequester(types.PermissionRequester) {}

func (f *fakeWebHarness) SetResearchObservationBudget(int) {}

type fakeValidationRunner struct {
	ids       chan []string
	status    release.Status
	beforeRun func()
}

func (f fakeValidationRunner) Run(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
	if f.beforeRun != nil {
		f.beforeRun()
	}
	if f.ids != nil {
		cp := append([]string(nil), ids...)
		select {
		case f.ids <- cp:
		case <-ctx.Done():
		}
	}
	status := f.status
	if status == "" {
		status = release.StatusPassed
	}
	checklist := release.NewChecklist(defs)
	for _, id := range ids {
		checklist.SetResult(id, status, "ok", time.Millisecond, time.Now(), time.Now())
	}
	return checklist
}

func waitValidationIDsForTest(t *testing.T, ids <-chan []string, timeout time.Duration, reason string) []string {
	t.Helper()
	if timeout < 30*time.Second {
		timeout = 30 * time.Second
	}
	select {
	case got := <-ids:
		return got
	case <-time.After(timeout):
		if reason == "" {
			reason = "expected validation runner to be called"
		}
		t.Fatal(reason)
	}
	return nil
}

type sequentialValidationRunner struct {
	ids      chan []string
	statuses []release.Status
	calls    int
}

func (f *sequentialValidationRunner) Run(ctx context.Context, defs []release.Definition, ids ...string) release.Checklist {
	if f.ids != nil {
		cp := append([]string(nil), ids...)
		select {
		case f.ids <- cp:
		case <-ctx.Done():
		}
	}
	status := release.StatusPassed
	if f.calls < len(f.statuses) && f.statuses[f.calls] != "" {
		status = f.statuses[f.calls]
	}
	f.calls++
	checklist := release.NewChecklist(defs)
	for _, id := range ids {
		checklist.SetResult(id, status, "ok", time.Millisecond, time.Now(), time.Now())
	}
	return checklist
}

func countEvents(events []map[string]any, eventType string) int {
	count := 0
	for _, evt := range events {
		if evt["event"] == eventType {
			count++
		}
	}
	return count
}

func pollRunEventsForTest(t *testing.T, srv *webServer, requestID string, timeout time.Duration) ([]map[string]any, bool) {
	t.Helper()
	if timeout < 30*time.Second {
		timeout = 30 * time.Second
	}
	var polled struct {
		Events []map[string]any `json:"events"`
		Done   bool             `json:"done"`
		Next   int              `json:"next"`
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		pollReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/poll?request_id=%s&after=%d", requestID, polled.Next), nil)
		pollRR := httptest.NewRecorder()
		srv.handlePoll(pollRR, pollReq)
		if pollRR.Code != http.StatusOK {
			t.Fatalf("poll status: %d body=%s", pollRR.Code, pollRR.Body.String())
		}
		var next struct {
			Events []map[string]any `json:"events"`
			Done   bool             `json:"done"`
			Next   int              `json:"next"`
		}
		if err := json.NewDecoder(pollRR.Body).Decode(&next); err != nil {
			t.Fatalf("decode poll response: %v", err)
		}
		polled.Events = append(polled.Events, next.Events...)
		polled.Done = next.Done
		polled.Next = next.Next
		if next.Done {
			return polled.Events, true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return polled.Events, false
}

func assertEventsRunMetadata(t *testing.T, events []map[string]any, runID, requestID string) {
	t.Helper()
	if runID == "" {
		t.Fatal("expected run id")
	}
	if len(events) == 0 {
		t.Fatal("expected events")
	}
	for _, evt := range events {
		if evt["run_id"] != runID {
			t.Fatalf("event missing run_id %q: %#v", runID, evt)
		}
		if requestID != "" && evt["request_id"] != requestID {
			t.Fatalf("event missing request_id %q: %#v", requestID, evt)
		}
		if data, ok := evt["data"].(map[string]any); ok {
			if data["run_id"] != runID {
				t.Fatalf("event data missing run_id %q: %#v", runID, evt)
			}
			if requestID != "" && data["request_id"] != requestID {
				t.Fatalf("event data missing request_id %q: %#v", requestID, evt)
			}
		}
	}
}

func taskRunStatuses(events []map[string]any) []string {
	statuses := make([]string, 0, len(events))
	for _, evt := range events {
		if evt["event"] != "task_run" {
			continue
		}
		data, _ := evt["data"].(map[string]any)
		if status, _ := data["status"].(string); status != "" {
			statuses = append(statuses, status)
		}
	}
	return statuses
}

func taskRunStatusesFromSessionEvents(events []types.SessionEvent) []string {
	statuses := make([]string, 0, len(events))
	for _, evt := range events {
		if evt.Type != types.SessionEventTaskRun {
			continue
		}
		data, _ := evt.Data.(map[string]any)
		if status, _ := data["status"].(string); status != "" {
			statuses = append(statuses, status)
		}
	}
	return statuses
}

func hasTaskRunRunnerEvent(events []map[string]any, runnerEvent string) bool {
	for _, evt := range events {
		if evt["event"] != "task_run" {
			continue
		}
		data, _ := evt["data"].(map[string]any)
		if data["runner_event"] == runnerEvent {
			return true
		}
	}
	return false
}

func finalReportData(events []map[string]any) map[string]any {
	for _, evt := range events {
		if evt["event"] != "final_report" {
			continue
		}
		data, _ := evt["data"].(map[string]any)
		if len(data) > 0 {
			return data
		}
	}
	return nil
}

func finalReportDataFromSessionEvents(events []types.SessionEvent) map[string]any {
	for _, evt := range events {
		if evt.Type != types.SessionEventRunReport {
			continue
		}
		data, _ := evt.Data.(map[string]any)
		if len(data) > 0 {
			return data
		}
	}
	return nil
}

func eventNames(events []map[string]any) []string {
	names := make([]string, 0, len(events))
	for _, evt := range events {
		if name, _ := evt["event"].(string); name != "" {
			names = append(names, name)
		}
	}
	return names
}

type webAgentRunTestProvider struct{}

func (webAgentRunTestProvider) SendMessages(context.Context, []types.Message, string, []tools.ToolDef) (*types.ProviderResponse, error) {
	return nil, nil
}

func (webAgentRunTestProvider) StreamResponse(ctx context.Context, _ []types.Message, _ string, _ []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 4)
	go func() {
		defer close(ch)
		select {
		case ch <- types.ProviderEvent{Type: types.EventContentDelta, Delta: "agent run complete"}:
		case <-ctx.Done():
			return
		}
		select {
		case ch <- types.ProviderEvent{Type: types.EventContentStop}:
		case <-ctx.Done():
			return
		}
		select {
		case ch <- types.ProviderEvent{Type: types.EventComplete}:
		case <-ctx.Done():
			return
		}
	}()
	return ch
}

func (webAgentRunTestProvider) Model() types.Model {
	return types.Model{
		ID:               types.ModelID("web-agent-run-test"),
		Name:             "Web Agent Run Test",
		Provider:         types.ProviderLocal,
		APIModel:         "web-agent-run-test",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	}
}

func (webAgentRunTestProvider) SetMaxTokens(int64) {}

func waitPermissionEvent(t *testing.T, pr *pollRequest) map[string]any {
	t.Helper()
	return waitEventType(t, pr, "permission")
}

func waitEventType(t *testing.T, pr *pollRequest, eventType string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		pr.mu.Lock()
		for _, evt := range pr.events {
			if evt["event"] == eventType {
				pr.mu.Unlock()
				return evt
			}
		}
		pr.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s event not emitted", eventType)
	return nil
}

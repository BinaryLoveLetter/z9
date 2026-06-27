package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type webAbortBlockingProvider struct {
	started  chan struct{}
	canceled chan struct{}
}

func newWebAbortBlockingProvider() *webAbortBlockingProvider {
	return &webAbortBlockingProvider{
		started:  make(chan struct{}),
		canceled: make(chan struct{}),
	}
}

func (p *webAbortBlockingProvider) StreamResponse(ctx context.Context, messages []types.Message, systemPrompt string, tls []tools.ToolDef) <-chan types.ProviderEvent {
	ch := make(chan types.ProviderEvent, 1)
	go func() {
		close(p.started)
		<-ctx.Done()
		close(p.canceled)
		ch <- types.ProviderEvent{Type: types.EventError, Error: ctx.Err()}
		close(ch)
	}()
	return ch
}

func (p *webAbortBlockingProvider) Model() types.Model {
	return types.Model{ID: "web-abort-blocking", Name: "web-abort-blocking", ContextWindow: 128000}
}

func (p *webAbortBlockingProvider) SetMaxTokens(n int64) {}

func TestHandleAgentThreadsIncludesGovernance(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent governance", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "agent-worker-1",
		Type:      types.SessionEventSessionStatus,
		Data:      map[string]any{"status": "running"},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	thread := &types.AgentThread{
		SessionID: session.ID,
		ThreadID:  "agent-worker-1",
		AgentName: "worker",
		AgentRole: "实现",
		Status:    types.AgentThreadRunning,
	}
	if err := database.CreateAgentThread(thread); err != nil {
		t.Fatalf("create thread: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: agent.NewRegistry(), Config: &config.Config{MaxToolCallsPerTurn: 6}},
		cfg: &config.Config{MaxToolCallsPerTurn: 6},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/agent/threads?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleAgentThreads(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var got struct {
		OK         bool                `json:"ok"`
		Threads    []types.AgentThread `json:"threads"`
		Governance webAgentGovernance  `json:"governance"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode threads: %v", err)
	}
	if !got.OK || len(got.Threads) != 1 {
		t.Fatalf("unexpected threads payload: %#v", got)
	}
	if got.Governance.MaxAgents != 4 || got.Governance.MaxToolCallsPerAgent != 6 {
		t.Fatalf("unexpected governance policy: %#v", got.Governance)
	}
	if got.Governance.SessionThreads != 1 || got.Governance.RunningThreads != 1 || got.Governance.CurrentEvents != 1 {
		t.Fatalf("unexpected governance counts: %#v", got.Governance)
	}
}

func TestMaxToolCallsPerTurnUsesEffectiveConfig(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{MaxToolCallsPerTurn: 7}}}

	if got := srv.maxToolCallsPerTurn(); got != 7 {
		t.Fatalf("max tool calls = %d, want app config value", got)
	}
}

func TestAgentGovernanceForSessionUsesEffectiveConfigToolLimit(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{MaxToolCallsPerTurn: 6}}}

	got := srv.agentGovernanceForSession("")

	if got.MaxToolCallsPerAgent != 6 {
		t.Fatalf("max tool calls per agent = %d, want app config value", got.MaxToolCallsPerAgent)
	}
}

func TestHandleAgentAbortWritesGovernanceEvent(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent abort", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	thread := &types.AgentThread{
		SessionID: session.ID,
		ThreadID:  "agent-reviewer-1",
		AgentName: "reviewer",
		AgentRole: "审查",
		Status:    types.AgentThreadRunning,
	}
	if err := database.CreateAgentThread(thread); err != nil {
		t.Fatalf("create thread: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: agent.NewRegistry(), Config: &config.Config{MaxToolCallsPerTurn: 5}},
		cfg: &config.Config{MaxToolCallsPerTurn: 5},
	}

	body := fmt.Sprintf(`{"thread_id":"%s","session_id":"%s","agent_thread_id":"%s"}`, thread.ID, session.ID, thread.ThreadID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/abort", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentAbort(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	updated, err := database.GetAgentThread(thread.ID)
	if err != nil {
		t.Fatalf("get updated thread: %v", err)
	}
	if updated.Status != types.AgentThreadAborted {
		t.Fatalf("expected aborted thread, got %s", updated.Status)
	}
	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 10})
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(events) != 1 || events[0].ThreadID != thread.ThreadID || events[0].Type != types.SessionEventSessionStatus {
		t.Fatalf("expected abort governance event, got %#v", events)
	}
	data, ok := events[0].Data.(map[string]any)
	if !ok {
		t.Fatalf("expected map data, got %T", events[0].Data)
	}
	if data["status"] != string(types.AgentThreadAborted) ||
		data["reason"] != "user aborted" ||
		!strings.Contains(fmt.Sprint(data["failure_summary"]), "user aborted") {
		t.Fatalf("unexpected abort event data: %#v", data)
	}
}

func TestHandleAgentAbortCancelsRunningRuntime(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "agent runtime abort", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	reg := agent.NewRegistry()
	orch := agent.NewOrchestrator(reg, database)
	provider := newWebAbortBlockingProvider()
	_, thread, err := orch.SpawnContext(context.Background(), provider, nil, session.ID, "", "long running task", "worker", 2, 4, types.ModeDefault, nil)
	if err != nil {
		t.Fatalf("spawn agent: %v", err)
	}
	if thread == nil {
		t.Fatal("expected agent thread")
	}
	waitForWebAgentTestSignal(t, provider.started, "provider start")

	srv := &webServer{
		app: &App{DB: database, AgentRegistry: reg, AgentOrchestrator: orch, Config: &config.Config{MaxToolCallsPerTurn: 5}},
		cfg: &config.Config{MaxToolCallsPerTurn: 5},
	}
	body := fmt.Sprintf(`{"thread_id":"%s","session_id":"%s","agent_thread_id":"%s"}`, thread.ID, session.ID, thread.ThreadID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/abort", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentAbort(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var resp struct {
		RuntimeCanceled bool `json:"runtime_canceled"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode abort response: %v", err)
	}
	if !resp.RuntimeCanceled {
		t.Fatalf("expected runtime_canceled=true")
	}
	waitForWebAgentTestSignal(t, provider.canceled, "provider cancel")

	var updated *types.AgentThread
	waitForWebAgentTestCondition(t, "thread status aborted", func() bool {
		var getErr error
		updated, getErr = database.GetAgentThread(thread.ID)
		return getErr == nil && updated.Status == types.AgentThreadAborted
	})
	if updated.ErrorMessage != "user aborted" {
		t.Fatalf("expected user aborted error message, got %q", updated.ErrorMessage)
	}
}

func waitForWebAgentTestSignal(t *testing.T, ch <-chan struct{}, label string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", label)
	}
}

func waitForWebAgentTestCondition(t *testing.T, label string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", label)
}

func TestHandleAgentRunMethodNotAllowed(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/run", nil)
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}

func TestHandleAgentRunMissingTask(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := `{"session_id":"s1","task":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	var resp map[string]any
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp["ok"] != false {
		t.Fatalf("expected ok=false, got %#v", resp)
	}
	if resp["error"] != "task required" {
		t.Fatalf("unexpected error: %v", resp["error"])
	}
}

func TestNormalizeParallelTaskPrompts(t *testing.T) {
	got := normalizeParallelTaskPrompts([]string{" 修复构建 ", "", "\t", "补测试"})
	want := []string{"修复构建", "补测试"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected normalized tasks: got %#v want %#v", got, want)
	}
}

func TestHandleAgentRunParallelRejectsBlankTasks(t *testing.T) {
	srv := &webServer{app: &App{}}
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run-parallel", strings.NewReader(`{"tasks":["   ","\t"]}`))
	rr := httptest.NewRecorder()
	srv.handleAgentRunParallel(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["ok"] != false || resp["error"] != "tasks required" {
		t.Fatalf("unexpected response: %#v", resp)
	}
}

func TestAggregateParallelThreadStatus(t *testing.T) {
	tests := []struct {
		name    string
		threads []map[string]any
		want    string
	}{
		{name: "empty", threads: nil, want: "not_found"},
		{name: "running wins", threads: []map[string]any{{"status": "completed"}, {"status": "running"}}, want: "running"},
		{name: "pending wins", threads: []map[string]any{{"status": "failed"}, {"status": "pending"}}, want: "running"},
		{name: "failed after terminal", threads: []map[string]any{{"status": "completed"}, {"status": "failed"}}, want: "failed"},
		{name: "aborted is failed", threads: []map[string]any{{"status": "aborted"}}, want: "failed"},
		{name: "stopped is failed", threads: []map[string]any{{"status": "stopped"}}, want: "failed"},
		{name: "all completed", threads: []map[string]any{{"status": "completed"}, {"status": "completed"}}, want: "completed"},
		{name: "unknown terminal", threads: []map[string]any{{"status": "mystery"}}, want: "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := aggregateParallelThreadStatus(tt.threads); got != tt.want {
				t.Fatalf("aggregateParallelThreadStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHandleAgentParallelStatusReadsRunThreads(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "parallel status", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	threads := []*types.AgentThread{
		{
			SessionID:      session.ID,
			ThreadID:       "worker-1",
			AgentName:      "worker",
			AgentRole:      "实现",
			ParentThreadID: "run-123",
			Status:         types.AgentThreadCompleted,
			ResultSummary:  "ok",
			ErrorMessage:   "",
		},
		{
			SessionID:      session.ID,
			ThreadID:       "reviewer-1",
			AgentName:      "reviewer",
			AgentRole:      "审查",
			ParentThreadID: "run-123",
			Status:         types.AgentThreadFailed,
			ErrorMessage:   "failed",
		},
		{
			SessionID:      session.ID,
			ThreadID:       "other-run-worker",
			AgentName:      "worker",
			AgentRole:      "实现",
			ParentThreadID: "run-other",
			Status:         types.AgentThreadRunning,
		},
	}
	for _, thread := range threads {
		if err := database.CreateAgentThread(thread); err != nil {
			t.Fatalf("create agent thread: %v", err)
		}
	}
	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/parallel/status?run_id=run-123", nil)
	rr := httptest.NewRecorder()
	srv.handleAgentParallelStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK   bool `json:"ok"`
		Data struct {
			RunID   string `json:"run_id"`
			Status  string `json:"status"`
			Threads []struct {
				ThreadID string `json:"thread_id"`
				Status   string `json:"status"`
			} `json:"threads"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Data.RunID != "run-123" || got.Data.Status != "failed" {
		t.Fatalf("unexpected response: %#v", got)
	}
	if len(got.Data.Threads) != 2 {
		t.Fatalf("expected 2 matched threads, got %#v", got.Data.Threads)
	}
}

func TestHandleAgentParallelStatusRejectsBlankRunID(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/parallel/status?run_id=%20%20", nil)
	rr := httptest.NewRecorder()
	srv.handleAgentParallelStatus(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
	if contentType := rr.Header().Get("Content-Type"); !strings.Contains(contentType, "application/json") {
		t.Fatalf("expected json error response, got Content-Type %q", contentType)
	}
	var resp map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["ok"] != false || resp["error"] != "run_id required" {
		t.Fatalf("unexpected response: %#v", resp)
	}
}

func TestHandleAgentParallelStatusReturnsEmptyThreadsArray(t *testing.T) {
	tests := []struct {
		name       string
		server     *webServer
		wantStatus string
	}{
		{
			name:       "db unavailable",
			server:     &webServer{app: &App{}},
			wantStatus: "unknown",
		},
		{
			name:       "app unavailable",
			server:     &webServer{},
			wantStatus: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/agent/parallel/status?run_id=run-123", nil)
			rr := httptest.NewRecorder()
			tt.server.handleAgentParallelStatus(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
			}
			var got struct {
				OK   bool `json:"ok"`
				Data struct {
					RunID   string          `json:"run_id"`
					Status  string          `json:"status"`
					Threads json.RawMessage `json:"threads"`
				} `json:"data"`
			}
			if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if !got.OK || got.Data.RunID != "run-123" || got.Data.Status != tt.wantStatus {
				t.Fatalf("unexpected response: %#v", got)
			}
			if string(got.Data.Threads) != "[]" {
				t.Fatalf("expected empty threads array, got %s", string(got.Data.Threads))
			}
		})
	}
}

func TestHandleAgentParallelStatusReturnsEmptyThreadsArrayForMissingRun(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	srv := &webServer{app: &App{DB: database}}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/parallel/status?run_id=missing-run", nil)
	rr := httptest.NewRecorder()
	srv.handleAgentParallelStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		OK   bool `json:"ok"`
		Data struct {
			RunID   string          `json:"run_id"`
			Status  string          `json:"status"`
			Threads json.RawMessage `json:"threads"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.OK || got.Data.RunID != "missing-run" || got.Data.Status != "not_found" {
		t.Fatalf("unexpected response: %#v", got)
	}
	if string(got.Data.Threads) != "[]" {
		t.Fatalf("expected empty threads array, got %s", string(got.Data.Threads))
	}
}

func TestHandleAgentParallelStreamRejectsBlankRunID(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/parallel/stream?run_id=%20%20", nil)
	rr := httptest.NewRecorder()
	srv.handleAgentParallelStream(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
	if contentType := rr.Header().Get("Content-Type"); !strings.Contains(contentType, "application/json") {
		t.Fatalf("expected json error response, got Content-Type %q", contentType)
	}
	var resp map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["ok"] != false || resp["error"] != "run_id required" {
		t.Fatalf("unexpected response: %#v", resp)
	}
}

func TestHandleAgentParallelStreamStopsWhenRequestCanceled(t *testing.T) {
	srv := &webServer{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/agent/parallel/stream?run_id=run-123", nil).WithContext(ctx)
	rr := httptest.NewRecorder()
	srv.handleAgentParallelStream(rr, req)

	if contentType := rr.Header().Get("Content-Type"); !strings.Contains(contentType, "text/event-stream") {
		t.Fatalf("expected SSE content type before cancellation, got %q", contentType)
	}
	if rr.Body.Len() != 0 {
		t.Fatalf("expected no SSE events after request cancellation, got %q", rr.Body.String())
	}
}

func TestHandleAgentParallelStreamSendsHundredOnlyOnCompletion(t *testing.T) {
	srv := &webServer{}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/parallel/stream?run_id=run-123", nil)
	rr := httptest.NewRecorder()
	srv.handleAgentParallelStream(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}

	var completedHundred int
	for _, block := range strings.Split(rr.Body.String(), "\n\n") {
		line := strings.TrimSpace(block)
		if line == "" {
			continue
		}
		raw, ok := strings.CutPrefix(line, "data: ")
		if !ok {
			t.Fatalf("unexpected SSE block %q", block)
		}
		var event struct {
			Status   string `json:"status"`
			Progress int    `json:"progress"`
		}
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatalf("decode SSE event %q: %v", raw, err)
		}
		if event.Status == "analyzing" && event.Progress == 100 {
			t.Fatalf("progress=100 should only be emitted with completed status")
		}
		if event.Status == "completed" && event.Progress == 100 {
			completedHundred++
		}
	}
	if completedHundred != 1 {
		t.Fatalf("expected one completed progress=100 event, got %d", completedHundred)
	}
}

func TestHandleAgentRunNoApp(t *testing.T) {
	srv := &webServer{}
	body := `{"session_id":"s1","task":"build a web server"}`
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rr.Code)
	}
	var resp map[string]any
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp["ok"] != false || resp["error"] != "agent runtime is not available" {
		t.Fatalf("expected agent runtime unavailable, got %#v", resp)
	}
}

func TestAgentRunRuntimeDefaultsUseEffectiveConfig(t *testing.T) {
	srv := &webServer{app: &App{Config: &config.Config{
		MaxTurns:       7,
		PermissionMode: types.ModeAcceptEdits,
	}}}

	maxTurns, permMode := srv.agentRunRuntimeDefaults()

	if maxTurns != 7 || permMode != types.ModeAcceptEdits {
		t.Fatalf("defaults = %d/%q, want app config values", maxTurns, permMode)
	}
}

func TestAgentRunRuntimeDefaultsFallback(t *testing.T) {
	srv := &webServer{}

	maxTurns, permMode := srv.agentRunRuntimeDefaults()

	if maxTurns != 2 || permMode != types.ModeDefault {
		t.Fatalf("defaults = %d/%q, want fallback values", maxTurns, permMode)
	}
}

func TestHandleAgentRunDryRun(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "dry run", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: agent.NewRegistry(), Config: &config.Config{MaxToolCallsPerTurn: 4}},
		cfg: &config.Config{MaxToolCallsPerTurn: 4},
	}
	body := fmt.Sprintf(`{"session_id":"%s","task":"test task","roles":["worker"],"dry_run":true}`, session.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var resp struct {
		OK         bool               `json:"ok"`
		DryRun     bool               `json:"dry_run"`
		Governance webAgentGovernance `json:"governance"`
	}
	json.NewDecoder(rr.Body).Decode(&resp)
	if !resp.OK || !resp.DryRun {
		t.Fatalf("expected dry run response, got %#v", resp)
	}
	if resp.Governance.MaxAgents != 4 {
		t.Fatalf("unexpected max agents: %d", resp.Governance.MaxAgents)
	}
	if resp.Governance.MaxToolCallsPerAgent != 4 {
		t.Fatalf("unexpected max tool calls: %d", resp.Governance.MaxToolCallsPerAgent)
	}
}

func TestHandleAgentRunCreatesThreadsAndThreadsAPIReadsBack(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "agent run flow", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	mp := provider.NewMultiProvider()
	mp.Register(webAgentRunTestProvider{})
	mp.SetDefault(types.ProviderLocal)
	reg := agent.NewRegistry()
	srv := &webServer{
		app: &App{
			DB:                database,
			Config:            &config.Config{WorkingDir: t.TempDir(), MaxTurns: 1, MaxToolCallsPerTurn: 3},
			MultiProvider:     mp,
			AgentRegistry:     reg,
			AgentOrchestrator: agent.NewOrchestrator(reg, database),
		},
		cfg: &config.Config{MaxTurns: 1, MaxToolCallsPerTurn: 3},
	}

	body := fmt.Sprintf(`{"session_id":"%s","task":"smoke agent run","roles":["worker"]}`, session.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var resp struct {
		OK         bool   `json:"ok"`
		SessionID  string `json:"session_id"`
		ThreadID   string `json:"thread_id"`
		AgentCount int    `json:"agent_count"`
		Threads    []struct {
			ThreadID string `json:"thread_id"`
			Status   string `json:"status"`
		} `json:"threads"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode run response: %v", err)
	}
	if !resp.OK || resp.SessionID != session.ID || resp.ThreadID == "" || resp.AgentCount != 1 || len(resp.Threads) != 1 {
		t.Fatalf("unexpected agent run response: %#v", resp)
	}

	deadline := time.Now().Add(2 * time.Second)
	var threads []types.AgentThread
	for time.Now().Before(deadline) {
		threads, err = database.ListAgentThreads(session.ID)
		if err != nil {
			t.Fatalf("list agent threads: %v", err)
		}
		if len(threads) == 1 && threads[0].Status == types.AgentThreadCompleted {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(threads) != 1 {
		t.Fatalf("expected one thread, got %#v", threads)
	}
	if threads[0].ParentThreadID != resp.ThreadID || threads[0].Status != types.AgentThreadCompleted {
		t.Fatalf("unexpected completed thread: %#v", threads[0])
	}
	if !strings.Contains(threads[0].ResultSummary, "agent run complete") {
		t.Fatalf("thread summary missing provider output: %q", threads[0].ResultSummary)
	}

	threadsReq := httptest.NewRequest(http.MethodGet, "/api/agent/threads?session_id="+session.ID, nil)
	threadsRR := httptest.NewRecorder()
	srv.handleAgentThreads(threadsRR, threadsReq)
	if threadsRR.Code != http.StatusOK {
		t.Fatalf("threads status: %d body=%s", threadsRR.Code, threadsRR.Body.String())
	}
	var listed struct {
		OK         bool                `json:"ok"`
		Threads    []types.AgentThread `json:"threads"`
		Governance webAgentGovernance  `json:"governance"`
	}
	if err := json.NewDecoder(threadsRR.Body).Decode(&listed); err != nil {
		t.Fatalf("decode threads response: %v", err)
	}
	if !listed.OK || len(listed.Threads) != 1 || listed.Threads[0].ThreadID != threads[0].ThreadID {
		t.Fatalf("unexpected threads response: %#v", listed)
	}
	if listed.Governance.SessionThreads != 1 || listed.Governance.RunningThreads != 0 {
		t.Fatalf("unexpected governance after completion: %#v", listed.Governance)
	}
}

func TestHandleAgentRunGovernanceRejection(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "governance reject", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	reg := agent.NewRegistry()
	agentIDs := make([]string, 0, 4)
	for i := 0; i < 4; i++ {
		st := &agent.State{
			ID:   fmt.Sprintf("agent-%d", i),
			Name: "worker",
			Role: "实现",
		}
		st.SetStatus(agent.StatusRunning)
		if err := reg.Register(st, ""); err != nil {
			t.Fatalf("register agent: %v", err)
		}
		agentIDs = append(agentIDs, st.ID)
		thread := &types.AgentThread{
			SessionID: session.ID,
			ThreadID:  st.ID,
			AgentName: "worker",
			AgentRole: "实现",
			Status:    types.AgentThreadRunning,
		}
		database.CreateAgentThread(thread)
	}
	t.Cleanup(func() {
		for _, id := range agentIDs {
			reg.Unregister(id)
		}
	})
	srv := &webServer{
		app: &App{DB: database, AgentRegistry: reg, Config: &config.Config{MaxToolCallsPerTurn: 3}},
		cfg: &config.Config{MaxToolCallsPerTurn: 3},
	}
	body := fmt.Sprintf(`{"session_id":"%s","task":"new task","roles":["worker","reviewer"]}`, session.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/agent/run", strings.NewReader(body))
	rr := httptest.NewRecorder()
	srv.handleAgentRun(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d body=%s", rr.Code, rr.Body.String())
	}

	var resp struct {
		OK         bool               `json:"ok"`
		Error      string             `json:"error"`
		Governance webAgentGovernance `json:"governance"`
	}
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp.OK {
		t.Fatalf("expected ok=false for rejection, got %#v", resp)
	}
	if resp.Error != "agent governance limit reached" {
		t.Fatalf("expected generic governance error, got: %s", resp.Error)
	}
	if resp.Governance.ActiveAgents != 4 || resp.Governance.RunningThreads != 4 {
		t.Fatalf("unexpected governance counts: active=%d running=%d", resp.Governance.ActiveAgents, resp.Governance.RunningThreads)
	}
}

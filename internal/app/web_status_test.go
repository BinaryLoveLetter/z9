package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/desktop"
	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestHandleStatus(t *testing.T) {
	workingDir := t.TempDir()
	svc := &commands.ServiceContext{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("demo-model"),
		DefaultProvider: types.ModelProvider("local"),
		PermissionMode:  types.ModePlan,
		SandboxLevel:    "restricted",
		MaxTurns:        12,
		ModelRuntime: func() commands.ModelRuntimeSummary {
			return commands.ModelRuntimeSummary{
				RoutingEnabled:            true,
				Route:                     "default",
				ModelID:                   "o3",
				Provider:                  "openai",
				Source:                    "default",
				ReasoningEffortConfigured: "high",
				ReasoningEffortEffective:  "high",
				UsesMaxCompletionTokens:   true,
				SupportsReasoningEffort:   true,
			}
		},
		SandboxSummary: func() commands.SandboxSummary {
			return commands.SandboxSummary{
				Enabled:         true,
				Level:           "platform",
				Driver:          "bubblewrap",
				NativeAvailable: false,
				FallbackReason:  "bwrap not found",
			}
		},
		HookSummary: func() commands.HookSummary {
			return commands.HookSummary{
				TotalHandlers: 1,
				ByEvent:       map[string]int{"PreToolUse": 1},
				Handlers: []commands.HookHandlerInfo{{
					EventName: "PreToolUse",
					Command:   "hook",
					Timeout:   "1s",
				}},
				Recent: []commands.HookDiagnostic{{
					EventName:  "PreToolUse",
					Outcome:    "allow",
					DurationMS: 9,
				}},
			}
		},
		SkillSummary: func() commands.SkillSummary {
			return commands.SkillSummary{
				TotalSkills: 1,
				ByScope:     map[string]int{"project": 1},
				Skills: []commands.SkillInfo{{
					Name:        "project-rule",
					Path:        workingDir + "/.z9/skills/project-rule",
					Scope:       "project",
					Description: "项目规则",
					WhenToUse:   "处理本项目任务时",
				}},
			}
		},
		GoalScheduler: func() commands.GoalSchedulerSummary {
			return commands.GoalSchedulerSummary{
				State:  "running",
				Queued: 2,
				QueuedGoals: []commands.GoalScheduledInfo{{
					ID:          "queued-goal",
					Description: "queued task",
					Status:      "paused",
					QueuedAt:    time.Now(),
				}},
			}
		},
		GoalList: func() []commands.GoalInfo {
			return []commands.GoalInfo{{
				ID:            "goal-active",
				SessionID:     "session-1",
				Description:   "active web goal",
				Status:        "active",
				TokenProgress: 12.5,
				TokenCount:    125,
				TokenBudget:   1000,
				Checkpoint:    100,
				HasCheckpoint: true,
				LastActiveAt:  time.Now(),
				Steps: []commands.GoalStepInfo{{
					ID:     "step-active",
					Title:  "inspect web",
					Status: "running",
				}},
			}}
		},
		LSPSummary: func() commands.LSPSummary {
			return commands.LSPSummary{
				ActiveServers: 1,
				OpenFiles:     []string{workingDir + "/main.go"},
				ErrorCount:    2,
				WarningCount:  1,
				Servers: []commands.LSPServerInfo{{
					Name:         "gopls",
					LanguageID:   "go",
					Command:      "custom-gopls",
					Enabled:      true,
					Source:       "project",
					FilePatterns: []string{"*.go"},
				}},
				Diagnostics: []commands.LSPDiagnostic{{
					File:     workingDir + "/main.go",
					Line:     10,
					Column:   2,
					Severity: "error",
					Message:  "undefined: thing",
				}},
			}
		},
		MCPSummary: func() commands.MCPSummary {
			return commands.MCPSummary{
				Configured:    1,
				Connected:     1,
				ToolCount:     2,
				ResourceCount: 1,
				PromptCount:   1,
				Servers: []commands.MCPServerInfo{{
					Name:          "filesystem",
					Command:       "mcp-server",
					Enabled:       true,
					Connected:     true,
					ToolCount:     2,
					ResourceCount: 1,
					PromptCount:   1,
					ServerName:    "fs",
					Version:       "1.0",
				}},
			}
		},
	}
	srv := &webServer{app: &App{
		Config:          &config.Config{WorkingDir: workingDir},
		CommandRegistry: commands.NewRegistry(),
		CommandServices: svc,
	}}
	srv.app.CommandRegistry.RegisterAll(commands.BuiltinCommands(srv.app.CommandServices))

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()

	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var got struct {
		Model          string `json:"model"`
		Provider       string `json:"provider"`
		WorkingDir     string `json:"working_dir"`
		PermissionMode string `json:"permission_mode"`
		SandboxLevel   string `json:"sandbox_level"`
		MaxTurns       int    `json:"max_turns"`
		ModelRuntime   struct {
			RoutingEnabled            bool   `json:"routing_enabled"`
			Route                     string `json:"route"`
			ModelID                   string `json:"model_id"`
			Provider                  string `json:"provider"`
			Source                    string `json:"source"`
			ReasoningEffortConfigured string `json:"reasoning_effort_configured"`
			ReasoningEffortEffective  string `json:"reasoning_effort_effective"`
			UsesMaxCompletionTokens   bool   `json:"uses_max_completion_tokens"`
			SupportsReasoningEffort   bool   `json:"supports_reasoning_effort"`
			Routes                    []struct {
				Route                   string `json:"route"`
				ModelID                 string `json:"model_id"`
				Provider                string `json:"provider"`
				Source                  string `json:"source"`
				UsesMaxCompletionTokens bool   `json:"uses_max_completion_tokens"`
				SupportsReasoningEffort bool   `json:"supports_reasoning_effort"`
			} `json:"routes"`
		} `json:"model_runtime"`
		Commands []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Type        string `json:"type"`
			Category    string `json:"category"`
		} `json:"commands"`
		Hooks           commands.HookSummary          `json:"hooks"`
		Skills          commands.SkillSummary         `json:"skills"`
		Sandbox         commands.SandboxSummary       `json:"sandbox"`
		LSP             commands.LSPSummary           `json:"lsp"`
		MCP             commands.MCPSummary           `json:"mcp"`
		GoalScheduler   commands.GoalSchedulerSummary `json:"goal_scheduler"`
		Goals           []commands.GoalInfo           `json:"goals"`
		Git             webGitSummary                 `json:"git"`
		Logs            webLogSummary                 `json:"logs"`
		AgentGovernance webAgentGovernance            `json:"agent_governance"`
		Credentials     webCredentialSummary          `json:"credentials"`
		LocalEnv        webLocalEnvironmentSummary    `json:"local_environment"`
		ProcessHealth   webProcessHealthSummary       `json:"process_health"`
		History         webHistorySummary             `json:"history"`
		Vision          types.VisionCapabilities      `json:"vision"`
		Desktop         desktop.Capabilities          `json:"desktop"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}

	if got.Model != string(svc.DefaultModel) {
		t.Fatalf("unexpected model: %q", got.Model)
	}
	if got.Provider != string(svc.DefaultProvider) {
		t.Fatalf("unexpected provider: %q", got.Provider)
	}
	if got.WorkingDir != workingDir {
		t.Fatalf("unexpected working dir: %q", got.WorkingDir)
	}
	if got.PermissionMode != string(svc.PermissionMode) {
		t.Fatalf("unexpected permission mode: %q", got.PermissionMode)
	}
	if got.SandboxLevel != svc.SandboxLevel {
		t.Fatalf("unexpected sandbox level: %q", got.SandboxLevel)
	}
	if got.Sandbox.Driver != "bubblewrap" || got.Sandbox.FallbackReason != "bwrap not found" {
		t.Fatalf("unexpected sandbox summary: %#v", got.Sandbox)
	}
	if got.MaxTurns != svc.MaxTurns {
		t.Fatalf("unexpected max turns: %d", got.MaxTurns)
	}
	if got.ModelRuntime.ModelID != "o3" || got.ModelRuntime.ReasoningEffortEffective != "high" {
		t.Fatalf("unexpected model runtime summary: %+v", got.ModelRuntime)
	}
	if !got.ModelRuntime.UsesMaxCompletionTokens || !got.ModelRuntime.SupportsReasoningEffort {
		t.Fatalf("unexpected model runtime capabilities: %+v", got.ModelRuntime)
	}
	if len(got.ModelRuntime.Routes) != 0 {
		t.Fatalf("service-provided model runtime should be passed through unchanged, got routes: %+v", got.ModelRuntime.Routes)
	}
	if got.Hooks.TotalHandlers != 1 {
		t.Fatalf("unexpected hook count: %d", got.Hooks.TotalHandlers)
	}
	if got.Hooks.ByEvent["PreToolUse"] != 1 {
		t.Fatalf("unexpected hook event counts: %#v", got.Hooks.ByEvent)
	}
	if len(got.Hooks.Recent) != 1 || got.Hooks.Recent[0].Outcome != "allow" {
		t.Fatalf("unexpected hook diagnostics: %#v", got.Hooks.Recent)
	}
	if got.Skills.TotalSkills != 1 {
		t.Fatalf("unexpected skill count: %d", got.Skills.TotalSkills)
	}
	if got.Skills.ByScope["project"] != 1 {
		t.Fatalf("unexpected skill scopes: %#v", got.Skills.ByScope)
	}
	if len(got.Skills.Skills) != 1 || got.Skills.Skills[0].Name != "project-rule" {
		t.Fatalf("unexpected skills: %#v", got.Skills.Skills)
	}
	if got.GoalScheduler.State != "running" || got.GoalScheduler.Queued != 2 {
		t.Fatalf("unexpected goal scheduler: %#v", got.GoalScheduler)
	}
	if len(got.GoalScheduler.QueuedGoals) != 1 || got.GoalScheduler.QueuedGoals[0].ID != "queued-goal" {
		t.Fatalf("unexpected queued goals: %#v", got.GoalScheduler.QueuedGoals)
	}
	if len(got.Goals) != 1 || got.Goals[0].ID != "goal-active" || got.Goals[0].TokenBudget != 1000 || !got.Goals[0].HasCheckpoint {
		t.Fatalf("unexpected goals: %#v", got.Goals)
	}
	if len(got.Goals[0].Steps) != 1 || got.Goals[0].Steps[0].Title != "inspect web" {
		t.Fatalf("unexpected goal steps: %#v", got.Goals[0].Steps)
	}
	if got.LSP.ActiveServers != 1 || got.LSP.ErrorCount != 2 || got.LSP.WarningCount != 1 {
		t.Fatalf("unexpected lsp summary: %#v", got.LSP)
	}
	if len(got.LSP.Diagnostics) != 1 || got.LSP.Diagnostics[0].Severity != "error" {
		t.Fatalf("unexpected lsp diagnostics: %#v", got.LSP.Diagnostics)
	}
	if len(got.LSP.Servers) != 1 || got.LSP.Servers[0].Name != "gopls" || got.LSP.Servers[0].Source != "project" {
		t.Fatalf("unexpected lsp servers: %#v", got.LSP.Servers)
	}
	if got.MCP.Configured != 1 || got.MCP.Connected != 1 || got.MCP.ToolCount != 2 {
		t.Fatalf("unexpected mcp summary: %#v", got.MCP)
	}
	if len(got.MCP.Servers) != 1 || got.MCP.Servers[0].Name != "filesystem" || got.MCP.Servers[0].Command != "mcp-server" {
		t.Fatalf("unexpected mcp servers: %#v", got.MCP.Servers)
	}
	if got.Git.Branch == "" {
		t.Fatalf("expected git summary: %#v", got.Git)
	}
	if got.Git.Files == nil {
		t.Fatalf("expected git files list: %#v", got.Git)
	}
	if got.Logs.RecentErrors == nil {
		t.Fatalf("expected log summary: %#v", got.Logs)
	}
	if got.AgentGovernance.MaxAgents != 4 || got.AgentGovernance.MaxEvents != 500 || got.AgentGovernance.Summary == "" {
		t.Fatalf("expected agent governance summary: %#v", got.AgentGovernance)
	}
	if got.Credentials.Provider == "" {
		t.Fatalf("expected credential summary: %#v", got.Credentials)
	}
	if len(got.LocalEnv.Tools) == 0 || len(got.LocalEnv.ProviderEnvs) == 0 {
		t.Fatalf("expected local environment summary: %#v", got.LocalEnv)
	}
	if got.ProcessHealth.Status == "" || got.ProcessHealth.Goroutines <= 0 || got.ProcessHealth.HeapAllocBytes == 0 {
		t.Fatalf("expected process health summary: %#v", got.ProcessHealth)
	}
	if len(got.History.Diagnostics) == 0 || got.History.Diagnostics[0].Message != "undefined: thing" {
		t.Fatalf("expected diagnostic history: %#v", got.History)
	}
	if !got.Vision.Enabled || !got.Vision.LocalFallback || got.Vision.Mode != "local_fallback" {
		t.Fatalf("expected local fallback vision status, got %#v", got.Vision)
	}
	if got.Desktop.Platform == "" {
		t.Fatalf("expected desktop capabilities, got %#v", got.Desktop)
	}
	if runtime.GOOS == "windows" {
		if !got.Desktop.Available || !got.Desktop.CanInputActions || !got.Desktop.RequiresApproval {
			t.Fatalf("expected desktop capabilities, got %#v", got.Desktop)
		}
	} else if got.Desktop.Available {
		t.Fatalf("desktop capabilities should be unavailable on %s, got %#v", runtime.GOOS, got.Desktop)
	}
	if len(got.Commands) == 0 {
		t.Fatal("expected commands in status response")
	}

	foundHelp := false
	for _, cmd := range got.Commands {
		if cmd.Name == "/help" {
			foundHelp = true
			break
		}
	}
	if !foundHelp {
		t.Fatal("expected /help command in status response")
	}
}

func TestHandleStatusIncludesPermissionAuditSummary(t *testing.T) {
	engine := permission.NewEngine(types.ModeDefault)
	engine.AddRules(permission.SafeGitRules())
	engine.Check("bash", "git status", types.ToolContext{SessionID: "session-1", CallID: "call-1"})
	engine.Check("web_fetch", "https://example.test/?api_key=demo-value", types.ToolContext{SessionID: "session-1", CallID: "call-2"})
	engine.Check("mcp_call_tool", "local/tool", types.ToolContext{SessionID: "session-1", CallID: "call-3"})
	engine.Check("write", "notes.txt", types.ToolContext{SessionID: "session-1", CallID: "call-4"})
	engine.Check("git_commit", "commit --add-all", types.ToolContext{SessionID: "session-1", CallID: "call-5"})

	srv := &webServer{app: &App{
		Config:           &config.Config{WorkingDir: t.TempDir()},
		PermissionEngine: engine,
	}}
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		PermissionAudit webPermissionAuditSummary `json:"permission_audit"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if !got.PermissionAudit.Enabled || got.PermissionAudit.Count != 5 || len(got.PermissionAudit.Recent) != 5 {
		t.Fatalf("unexpected permission audit summary: %#v", got.PermissionAudit)
	}
	joined := got.PermissionAudit.Recent[0].Input + " " + got.PermissionAudit.Recent[1].Input
	if strings.Contains(joined, "demo-value") {
		t.Fatalf("permission audit summary leaked raw secret placeholder: %q", joined)
	}
	if !strings.Contains(joined, "<redacted>") {
		t.Fatalf("permission audit summary should include redaction marker, got %q", joined)
	}
	if got.PermissionAudit.Recent[1].CallID != "call-2" {
		t.Fatalf("permission audit summary lost call id: %#v", got.PermissionAudit.Recent[1])
	}
	if got.PermissionAudit.Replay.CheckedCount != 5 || got.PermissionAudit.Replay.DriftCount != 0 || len(got.PermissionAudit.Replay.Recent) != 5 {
		t.Fatalf("unexpected permission audit replay summary: %#v", got.PermissionAudit.Replay)
	}
	if got.PermissionAudit.Replay.Recent[1].Sequence != got.PermissionAudit.Recent[1].Sequence || !got.PermissionAudit.Replay.Recent[1].MatchesHistorical {
		t.Fatalf("permission audit replay should preserve sequence and match current rules: %#v", got.PermissionAudit.Replay.Recent[1])
	}
	coverage := map[string]webPermissionAuditBoundaryCoverage{}
	for _, item := range got.PermissionAudit.BoundaryCoverage {
		coverage[item.Boundary] = item
	}
	for _, boundary := range []string{"bash", "mcp", "network", "file_write", "git"} {
		if _, ok := coverage[boundary]; !ok {
			t.Fatalf("missing permission boundary coverage %q in %#v", boundary, got.PermissionAudit.BoundaryCoverage)
		}
	}
	if coverage["bash"].RecentCount != 1 || coverage["network"].RecentCount != 1 || coverage["mcp"].RecentCount != 1 || coverage["file_write"].RecentCount != 1 || coverage["git"].RecentCount != 2 {
		t.Fatalf("unexpected permission boundary counts: %#v", got.PermissionAudit.BoundaryCoverage)
	}
	if !containsString(coverage["git"].ObservedTools, "bash") || !containsString(coverage["git"].ObservedTools, "git_commit") {
		t.Fatalf("git boundary should include bash git and git tool observations: %#v", coverage["git"])
	}
	if coverage["network"].LastRule != "" && strings.Contains(coverage["network"].LastRule, "demo-value") {
		t.Fatalf("permission boundary coverage leaked URL query value: %#v", coverage["network"])
	}
	if len(engine.AuditTrail()) != 5 {
		t.Fatalf("permission audit replay should not append audit records")
	}
}

func TestHandleStatusPostShellRecordsPermissionAudit(t *testing.T) {
	engine := permission.NewEngine(types.ModeDefault)
	srv := &webServer{app: &App{
		Config:           &config.Config{WorkingDir: t.TempDir()},
		PermissionEngine: engine,
	}}

	req := httptest.NewRequest(http.MethodPost, "/api/status?session_id=session-42", bytes.NewBufferString(`{"action":"shell","command":"echo ok"}`))
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	trail := engine.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("expected one status shell audit record, got %d", len(trail))
	}
	got := trail[0]
	if got.ToolName != "bash" || got.Behavior != "allow" || got.Rule != webStatusShellAllowlistRule {
		t.Fatalf("unexpected shell audit record: %#v", got)
	}
	if got.SessionID != "session-42" || got.CallID != "web-status-shell" {
		t.Fatalf("status shell audit should preserve source ids: %#v", got)
	}

	statusReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	statusRR := httptest.NewRecorder()
	srv.handleStatus(statusRR, statusReq)
	if statusRR.Code != http.StatusOK {
		t.Fatalf("unexpected status summary code: %d body=%s", statusRR.Code, statusRR.Body.String())
	}
	var summary struct {
		PermissionAudit webPermissionAuditSummary `json:"permission_audit"`
	}
	if err := json.NewDecoder(statusRR.Body).Decode(&summary); err != nil {
		t.Fatalf("decode status summary: %v", err)
	}
	if summary.PermissionAudit.Count != 1 || summary.PermissionAudit.Replay.DriftCount != 0 {
		t.Fatalf("unexpected status shell replay summary: %#v", summary.PermissionAudit)
	}
	coverage := map[string]webPermissionAuditBoundaryCoverage{}
	for _, item := range summary.PermissionAudit.BoundaryCoverage {
		coverage[item.Boundary] = item
	}
	if coverage["bash"].RecentCount != 1 || coverage["bash"].LastRule != webStatusShellAllowlistRule {
		t.Fatalf("status shell action should count toward bash boundary coverage: %#v", coverage["bash"])
	}
}

func TestHandleStatusPostShellDeniedCommandRecordsPermissionAudit(t *testing.T) {
	engine := permission.NewEngine(types.ModeDefault)
	srv := &webServer{app: &App{
		Config:           &config.Config{WorkingDir: t.TempDir()},
		PermissionEngine: engine,
	}}

	req := httptest.NewRequest(http.MethodPost, "/api/status", bytes.NewBufferString(`{"action":"shell","command":"rm -rf / --token=demo-value"}`))
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	trail := engine.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("expected denied shell audit record, got %d", len(trail))
	}
	got := trail[0]
	if got.ToolName != "bash" || got.Behavior != "deny" || got.Rule != webStatusShellAllowlistRule {
		t.Fatalf("unexpected denied shell audit record: %#v", got)
	}
	if strings.Contains(got.Input, "demo-value") || !strings.Contains(got.Input, "token=<redacted>") {
		t.Fatalf("denied shell audit record leaked sensitive value: %#v", got)
	}
}

func TestHandleStatusIncludesAgentReviewSummary(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "subagent review session", "demo-model")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	readyWorktree := filepath.Join(t.TempDir(), "ready-worktree")
	if err := os.MkdirAll(readyWorktree, 0o755); err != nil {
		t.Fatalf("create ready worktree: %v", err)
	}
	staleWorktree := filepath.Join(t.TempDir(), "missing-worktree")
	resolvedWorktree := filepath.Join(t.TempDir(), "resolved-worktree")

	appendStatusReviewArtifact(t, database, session.ID, agent.RunArtifact{
		ThreadID:   "thread-ready",
		AgentName:  "worker-ready",
		AgentRole:  "developer",
		Status:     string(types.AgentThreadCompleted),
		Worktree:   readyWorktree,
		DiffFiles:  []string{"a.go", "b.go", ".env", "secret-token.txt"},
		DiffCount:  4,
		FinishedAt: time.Now(),
	})
	appendStatusReviewArtifact(t, database, session.ID, agent.RunArtifact{
		ThreadID:   "thread-stale",
		AgentName:  "worker-stale",
		AgentRole:  "tester",
		Status:     string(types.AgentThreadFailed),
		Worktree:   staleWorktree,
		DiffFiles:  []string{"manual.go"},
		DiffCount:  1,
		FinishedAt: time.Now(),
	})
	appendStatusReviewArtifact(t, database, session.ID, agent.RunArtifact{
		ThreadID:   "thread-resolved",
		Status:     string(types.AgentThreadCompleted),
		Worktree:   resolvedWorktree,
		DiffFiles:  []string{"old.go"},
		DiffCount:  1,
		FinishedAt: time.Now(),
	})
	resolvedAt := time.Now()
	appendStatusReviewArtifact(t, database, session.ID, agent.RunArtifact{
		ThreadID:              "thread-resolved",
		Status:                string(types.AgentThreadCompleted),
		ReviewStatus:          "applied",
		ReviewAction:          "none",
		ReviewReason:          "review changes applied to workspace and retained worktree removed",
		ReviewResolvedAt:      &resolvedAt,
		ReviewRemovedWorktree: resolvedWorktree,
		DiffFiles:             []string{"old.go"},
		DiffCount:             1,
		FinishedAt:            time.Now(),
	})

	srv := &webServer{app: &App{DB: database, Config: &config.Config{WorkingDir: t.TempDir()}}}
	req := httptest.NewRequest(http.MethodGet, "/api/status?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		AgentReviews webAgentReviewSummary `json:"agent_reviews"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if got.AgentReviews.Status != "attention" || got.AgentReviews.NextAction != "inspect_stale_worktree" {
		t.Fatalf("unexpected agent review status: %#v", got.AgentReviews)
	}
	if got.AgentReviews.PendingCount != 2 || got.AgentReviews.ReadyCount != 1 || got.AgentReviews.ManualReviewCount != 1 || got.AgentReviews.StaleCount != 1 || got.AgentReviews.ResolvedCount != 1 {
		t.Fatalf("unexpected agent review counts: %#v", got.AgentReviews)
	}
	if got.AgentReviews.ScannedSessions != 1 || got.AgentReviews.ScannedArtifacts != 3 || len(got.AgentReviews.Items) != 2 {
		t.Fatalf("unexpected agent review scan metadata: %#v", got.AgentReviews)
	}
	byThread := map[string]webAgentReviewItem{}
	for _, item := range got.AgentReviews.Items {
		byThread[item.ThreadID] = item
	}
	ready := byThread["thread-ready"]
	if ready.Worktree != readyWorktree || !ready.WorktreeExists || ready.FileCount != 4 || len(ready.Files) != 2 || ready.ReviewAction != "open_review" {
		t.Fatalf("ready review item missing details: %#v", ready)
	}
	if containsString(ready.Files, ".env") || containsString(ready.Files, "secret-token.txt") {
		t.Fatalf("ready review item should not expose sensitive file names: %#v", ready.Files)
	}
	stale := byThread["thread-stale"]
	if stale.Worktree != staleWorktree || stale.WorktreeExists || stale.ReviewAction != "manual_merge" || stale.FileCount != 1 {
		t.Fatalf("stale review item missing details: %#v", stale)
	}
	if _, ok := byThread["thread-resolved"]; ok {
		t.Fatalf("resolved latest artifact should not be listed as pending: %#v", got.AgentReviews.Items)
	}
	if strings.Contains(rr.Body.String(), resolvedWorktree) {
		t.Fatalf("status pending review summary should not list resolved worktree path: %s", rr.Body.String())
	}
}

func appendStatusReviewArtifact(t *testing.T, database *db.DB, sessionID string, art agent.RunArtifact) {
	t.Helper()
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  art.ThreadID,
		Type:      types.SessionEventRunArtifact,
		Data:      &art,
	}); err != nil {
		t.Fatalf("append review artifact: %v", err)
	}
}

func BenchmarkHandleStatus(b *testing.B) {
	srv := newBenchmarkStatusServer(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		clearBenchmarkStatusCaches(srv)
		req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
		rr := httptest.NewRecorder()
		srv.handleStatus(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleStatusWithGitDiff(b *testing.B) {
	srv := newBenchmarkStatusServer(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		clearBenchmarkStatusCaches(srv)
		req := httptest.NewRequest(http.MethodGet, "/api/status?include_git_diff=1", nil)
		rr := httptest.NewRecorder()
		srv.handleStatus(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHandleStatusCached(b *testing.B) {
	srv := newBenchmarkStatusServer(b)
	warmReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	warmRR := httptest.NewRecorder()
	srv.handleStatus(warmRR, warmReq)
	if warmRR.Code != http.StatusOK {
		b.Fatalf("warm status: %d", warmRR.Code)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
		rr := httptest.NewRecorder()
		srv.handleStatus(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func TestHandleStatusGitDiffIsOptIn(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	workingDir := t.TempDir()
	initBenchmarkStatusGitRepo(t, workingDir)
	cfg := &config.Config{WorkingDir: workingDir}
	srv := &webServer{
		app: &App{
			Config:          cfg,
			CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
		},
		cfg: cfg,
	}

	readGit := func(target string) webGitSummary {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		rr := httptest.NewRecorder()
		srv.handleStatus(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s status: %d body=%s", target, rr.Code, rr.Body.String())
		}
		var got struct {
			Git webGitSummary `json:"git"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
			t.Fatalf("decode %s: %v", target, err)
		}
		return got.Git
	}

	quick := readGit("/api/status")
	if quick.DirtyFiles == 0 || len(quick.Files) == 0 {
		t.Fatalf("expected quick git summary to keep changed file counts: %#v", quick)
	}
	if webGitSummaryHasDiffLines(quick) || quick.AddedLines != 0 || quick.RemovedLines != 0 {
		t.Fatalf("default status should omit diff details: %#v", quick)
	}
	if quick.LastCommit != "" || quick.LastCommitMsg != "" {
		t.Fatalf("default status should omit last commit details: %#v", quick)
	}

	withDiff := readGit("/api/status?include_git_diff=1")
	if !webGitSummaryHasDiffLines(withDiff) || withDiff.AddedLines == 0 || withDiff.LastCommit == "" {
		t.Fatalf("include_git_diff should return diff details even after quick cache: %#v", withDiff)
	}
}

func TestGitSummaryForUpgradesQuickCacheWithoutMutatingQuickSummary(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	workingDir := t.TempDir()
	initBenchmarkStatusGitRepo(t, workingDir)
	cfg := &config.Config{WorkingDir: workingDir}
	srv := &webServer{app: &App{Config: cfg}, cfg: cfg}

	quick := srv.gitSummaryQuickFor(workingDir)
	if webGitSummaryHasDiffLines(quick) || quick.LastCommit != "" {
		t.Fatalf("quick summary should not include diff details: %#v", quick)
	}

	withDiff := srv.gitSummaryFor(workingDir)
	if !webGitSummaryHasDiffLines(withDiff) || withDiff.LastCommit == "" {
		t.Fatalf("upgraded diff summary should include details: %#v", withDiff)
	}
	if webGitSummaryHasDiffLines(quick) || quick.LastCommit != "" {
		t.Fatalf("upgrading cache must not mutate previously returned quick summary: %#v", quick)
	}

	srv.gitSummaryMu.Lock()
	cached := srv.gitSummaryCache
	srv.gitSummaryMu.Unlock()
	if cached.WorkingDir != workingDir || !cached.IncludeDiff || !webGitSummaryHasDiffLines(cached.Summary) {
		t.Fatalf("expected upgraded diff cache, got %#v", cached)
	}
}

func webGitSummaryHasDiffLines(summary webGitSummary) bool {
	for _, file := range summary.Files {
		if len(file.Lines) > 0 {
			return true
		}
	}
	return false
}

func TestWebGitSummaryDiffPathsScopesVisibleChangedFiles(t *testing.T) {
	files := []webGitFileSummary{
		{Path: "internal/app/a.go", Unstaged: "modified"},
		{Path: "internal/app/b.go", Staged: "modified"},
		{Path: "internal/app/c.go", Unstaged: "untracked"},
		{Path: "internal/app/a.go", Unstaged: "modified"},
		{Path: "internal/app/d.go", Staged: "added", Unstaged: "modified"},
		{Path: "  "},
	}

	unstaged := webGitSummaryDiffPaths(files, false)
	if got, want := strings.Join(unstaged, ","), "internal/app/a.go,internal/app/d.go"; got != want {
		t.Fatalf("unstaged paths = %q, want %q", got, want)
	}

	staged := webGitSummaryDiffPaths(files, true)
	if got, want := strings.Join(staged, ","), "internal/app/b.go,internal/app/d.go"; got != want {
		t.Fatalf("staged paths = %q, want %q", got, want)
	}
}

func TestWarmStatusCachesPopulatesQuickGitSummary(t *testing.T) {
	skipRealGitIntegrationInShort(t)

	workingDir := t.TempDir()
	initBenchmarkStatusGitRepo(t, workingDir)
	cfg := &config.Config{WorkingDir: workingDir}
	srv := &webServer{
		app: &App{Config: cfg},
		cfg: cfg,
	}

	srv.warmStatusCaches()

	srv.gitSummaryMu.Lock()
	cached := srv.gitSummaryCache
	srv.gitSummaryMu.Unlock()
	if cached.WorkingDir != workingDir || cached.IncludeDiff {
		t.Fatalf("expected quick git summary cache for %q, got %#v", workingDir, cached)
	}
	if cached.ExpiresAt == 0 {
		t.Fatalf("expected cache expiry to be set: %#v", cached)
	}
	if cached.Summary.Branch == "" || cached.Summary.Files == nil || cached.Summary.DirtyFiles == 0 {
		t.Fatalf("expected warmed quick git summary with changed files: %#v", cached.Summary)
	}
	if cached.Summary.LastCommit != "" || cached.Summary.LastCommitMsg != "" || webGitSummaryHasDiffLines(cached.Summary) {
		t.Fatalf("quick warmed git summary should not include diff or last commit details: %#v", cached.Summary)
	}
}

func newBenchmarkStatusServer(tb testing.TB) *webServer {
	tb.Helper()
	workingDir := tb.TempDir()
	initBenchmarkStatusGitRepo(tb, workingDir)
	database, err := db.Connect(tb.TempDir())
	if err != nil {
		tb.Fatalf("connect benchmark db: %v", err)
	}
	tb.Cleanup(func() { _ = database.Close() })
	session, err := database.CreateSession(nil, "status benchmark", "deepseek-chat")
	if err != nil {
		tb.Fatalf("create benchmark session: %v", err)
	}
	for i := 0; i < 5; i++ {
		if err := database.WriteChronicle(fmt.Sprintf("benchmark memory %d", i), "memory", "benchmark", 3); err != nil {
			tb.Fatalf("write benchmark memory: %v", err)
		}
	}
	for i := 0; i < 10; i++ {
		if _, err := database.AppendSessionEvent(&types.SessionEvent{
			SessionID: session.ID,
			ThreadID:  "status-bench",
			Type:      types.SessionEventAgentMessage,
			Data:      map[string]any{"message": fmt.Sprintf("event %d", i)},
		}); err != nil {
			tb.Fatalf("append benchmark event: %v", err)
		}
	}

	svc := &commands.ServiceContext{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("demo-model"),
		DefaultProvider: types.ProviderDeepSeek,
		PermissionMode:  types.ModePlan,
		SandboxLevel:    "restricted",
		MaxTurns:        12,
	}
	registry := commands.NewRegistry()
	cfg := &config.Config{
		WorkingDir:      workingDir,
		DefaultModel:    "deepseek-chat",
		DefaultProvider: types.ProviderDeepSeek,
	}
	app := &App{
		Config:          cfg,
		DB:              database,
		CommandRegistry: registry,
		CommandServices: svc,
	}
	registry.RegisterAll(commands.BuiltinCommands(svc))
	return &webServer{app: app, cfg: app.Config, startedAt: time.Now()}
}

func clearBenchmarkStatusCaches(srv *webServer) {
	if srv == nil {
		return
	}
	srv.clearStatusCache()
	srv.gitSummaryMu.Lock()
	srv.gitSummaryCache = webGitSummaryCacheEntry{}
	srv.gitSummaryMu.Unlock()
}

func initBenchmarkStatusGitRepo(tb testing.TB, dir string) {
	tb.Helper()
	runStatusBenchmarkGit(tb, dir, "init")
	runStatusBenchmarkGit(tb, dir, "config", "user.email", "bench@test.com")
	runStatusBenchmarkGit(tb, dir, "config", "user.name", "Bench")
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		tb.Fatalf("create benchmark src dir: %v", err)
	}
	for i := 0; i < 20; i++ {
		path := filepath.Join(srcDir, fmt.Sprintf("file_%02d.txt", i))
		if err := os.WriteFile(path, fmt.Appendf(nil, "benchmark file %d\n", i), 0644); err != nil {
			tb.Fatalf("write benchmark git file: %v", err)
		}
	}
	runStatusBenchmarkGit(tb, dir, "add", ".")
	runStatusBenchmarkGit(tb, dir, "commit", "-m", "init")
	if err := os.WriteFile(filepath.Join(srcDir, "file_00.txt"), []byte("benchmark file 0\nmodified\n"), 0644); err != nil {
		tb.Fatalf("write dirty benchmark git file: %v", err)
	}
}

func runStatusBenchmarkGit(tb testing.TB, dir string, args ...string) {
	tb.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		tb.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, string(out))
	}
}

func TestWebVisionCapabilitiesOpenAIAdapter(t *testing.T) {
	cfg := &config.Config{
		Vision: config.VisionConfig{
			Enabled:  true,
			Provider: types.ProviderOpenAI,
			Model:    "gpt-4o-mini",
			APIKey:   "test",
			BaseURL:  "https://example.invalid/v1",
		},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.AdapterVision || caps.Mode != "adapter" || caps.Provider != "openai" {
		t.Fatalf("unexpected adapter caps: %#v", caps)
	}
}

func TestWebVisionCapabilitiesAnthropicAdapter(t *testing.T) {
	cfg := &config.Config{
		Vision: config.VisionConfig{
			Enabled:       true,
			Provider:      types.ProviderAnthropic,
			Model:         "claude-sonnet-4-20250514",
			APIKey:        "test",
			MaxImageBytes: 1024,
		},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.AdapterVision || caps.Mode != "adapter" || caps.Provider != "anthropic" {
		t.Fatalf("unexpected adapter caps: %#v", caps)
	}
}

func TestWebVisionCapabilitiesGeminiAdapter(t *testing.T) {
	cfg := &config.Config{
		Vision: config.VisionConfig{
			Enabled:       true,
			Provider:      types.ProviderGemini,
			Model:         "gemini-2.5-flash",
			APIKey:        "test",
			MaxImageBytes: 1024,
		},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.AdapterVision || caps.Mode != "adapter" || caps.Provider != "gemini" {
		t.Fatalf("unexpected adapter caps: %#v", caps)
	}
}

func TestWebVisionCapabilitiesReportsNativeChatModelWithoutAdapter(t *testing.T) {
	cfg := &config.Config{
		DefaultModel:    types.ModelID("gpt-4.1"),
		DefaultProvider: types.ProviderOpenAI,
		Providers:       map[types.ModelProvider]provider.ProviderConfig{},
	}
	caps := webVisionCapabilities(cfg)
	if !caps.Enabled || !caps.LocalFallback || !caps.NativeVision || !caps.SupportsImages {
		t.Fatalf("expected fallback plus native image support, got %#v", caps)
	}
	if caps.Provider != string(types.ProviderOpenAI) || caps.Model != "gpt-4.1" {
		t.Fatalf("expected native model identity, got %#v", caps)
	}
}

func TestWebVisionCapabilitiesReportsTextOnlyChatModel(t *testing.T) {
	cfg := &config.Config{
		DefaultModel:    types.ModelID("o3-mini"),
		DefaultProvider: types.ProviderOpenAI,
		Providers:       map[types.ModelProvider]provider.ProviderConfig{},
	}
	caps := webVisionCapabilities(cfg)
	if caps.NativeVision {
		t.Fatalf("text-only model should not report native vision: %#v", caps)
	}
	if !caps.LocalFallback || !caps.SupportsImages {
		t.Fatalf("fallback screenshot path should remain available: %#v", caps)
	}
}

func TestHandleStatusUsesEffectiveConfigForVision(t *testing.T) {
	cfg := &config.Config{
		DefaultModel:    types.ModelID("gpt-4.1"),
		DefaultProvider: types.ProviderOpenAI,
		Providers: map[types.ModelProvider]provider.ProviderConfig{
			types.ProviderOpenAI: {Provider: types.ProviderOpenAI},
		},
	}
	srv := &webServer{app: &App{Config: cfg}}

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Model        string                       `json:"model"`
		Provider     string                       `json:"provider"`
		ModelRuntime commands.ModelRuntimeSummary `json:"model_runtime"`
		Credentials  webCredentialSummary         `json:"credentials"`
		Vision       types.VisionCapabilities     `json:"vision"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if got.Model != "gpt-4.1" || got.Provider != string(types.ProviderOpenAI) {
		t.Fatalf("status should use app config model/provider when server config is nil: %#v", got)
	}
	if got.ModelRuntime.ModelID != "gpt-4.1" || got.ModelRuntime.Provider != string(types.ProviderOpenAI) || !got.ModelRuntime.SupportsAttachments {
		t.Fatalf("model runtime should use app config when server config is nil: %#v", got.ModelRuntime)
	}
	if got.Credentials.Provider != string(types.ProviderOpenAI) || got.Credentials.EnvVar != "OPENAI_API_KEY" {
		t.Fatalf("credential summary should use app config when server config is nil: %#v", got.Credentials)
	}
	if !got.Vision.NativeVision || got.Vision.Provider != string(types.ProviderOpenAI) || got.Vision.Model != "gpt-4.1" {
		t.Fatalf("status vision should use app config when server config is nil: %#v", got.Vision)
	}
}

func TestHandleStatusBuildsModelRouteDiagnosticsFromConfig(t *testing.T) {
	workingDir := t.TempDir()
	cfg := &config.Config{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("gpt-4.1"),
		DefaultProvider: types.ProviderOpenAI,
		PermissionMode:  types.ModeDefault,
		MaxTurns:        3,
		SandboxEnabled:  true,
		Providers:       map[types.ModelProvider]provider.ProviderConfig{},
		ModelRouting: config.ModelRouting{
			Enabled:  true,
			Planner:  "claude-opus-4-20250514",
			Executor: "gpt-4.1-mini",
			Fallback: "gpt-4.1",
		},
	}
	srv := &webServer{app: &App{Config: cfg}, cfg: cfg}

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var got struct {
		ModelRuntime struct {
			RoutingEnabled bool `json:"routing_enabled"`
			Routes         []struct {
				Route                   string `json:"route"`
				ModelID                 string `json:"model_id"`
				Provider                string `json:"provider"`
				Source                  string `json:"source"`
				UsesMaxCompletionTokens bool   `json:"uses_max_completion_tokens"`
				SupportsThinkingBudget  bool   `json:"supports_thinking_budget"`
				SupportsAttachments     bool   `json:"supports_attachments"`
			} `json:"routes"`
		} `json:"model_runtime"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if !got.ModelRuntime.RoutingEnabled {
		t.Fatal("expected routing enabled")
	}
	if len(got.ModelRuntime.Routes) != 4 {
		t.Fatalf("expected four route diagnostics, got %+v", got.ModelRuntime.Routes)
	}
	byRoute := map[string]struct {
		ModelID                 string
		Provider                string
		Source                  string
		UsesMaxCompletionTokens bool
		SupportsThinkingBudget  bool
		SupportsAttachments     bool
	}{}
	for _, route := range got.ModelRuntime.Routes {
		byRoute[route.Route] = struct {
			ModelID                 string
			Provider                string
			Source                  string
			UsesMaxCompletionTokens bool
			SupportsThinkingBudget  bool
			SupportsAttachments     bool
		}{
			ModelID:                 route.ModelID,
			Provider:                route.Provider,
			Source:                  route.Source,
			UsesMaxCompletionTokens: route.UsesMaxCompletionTokens,
			SupportsThinkingBudget:  route.SupportsThinkingBudget,
			SupportsAttachments:     route.SupportsAttachments,
		}
	}
	if byRoute["planner"].ModelID != "claude-opus-4-20250514" || byRoute["planner"].Provider != string(types.ProviderAnthropic) || byRoute["planner"].Source != "planner" {
		t.Fatalf("unexpected planner route: %+v", byRoute["planner"])
	}
	if byRoute["executor"].ModelID != "gpt-4.1-mini" || byRoute["executor"].Source != "executor" {
		t.Fatalf("unexpected executor route: %+v", byRoute["executor"])
	}
	if byRoute["default"].ModelID != "gpt-4.1" || byRoute["fallback"].ModelID != "gpt-4.1" {
		t.Fatalf("unexpected default/fallback routes: %+v", byRoute)
	}
	if !byRoute["planner"].SupportsAttachments || !byRoute["executor"].SupportsAttachments || !byRoute["default"].SupportsAttachments {
		t.Fatalf("expected attachment capability diagnostics: %+v", byRoute)
	}
}

func TestHandleStatusReportsRouteSpecificModelEffort(t *testing.T) {
	workingDir := t.TempDir()
	cfg := &config.Config{
		WorkingDir:      workingDir,
		DefaultModel:    types.ModelID("gpt-4.1"),
		DefaultProvider: types.ProviderOpenAI,
		Providers:       map[types.ModelProvider]provider.ProviderConfig{},
		ModelRouting: config.ModelRouting{
			Enabled:  true,
			Planner:  "o3",
			Executor: "o4-mini",
			Fallback: "gpt-4.1",
		},
		ModelEffort: config.ModelEffort{
			Default: "low",
			Review:  "high",
			Edit:    "medium",
		},
	}
	srv := &webServer{app: &App{Config: cfg}, cfg: cfg}

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var got struct {
		ModelRuntime struct {
			Routes []struct {
				Route                     string `json:"route"`
				ReasoningEffortConfigured string `json:"reasoning_effort_configured"`
				ReasoningEffortEffective  string `json:"reasoning_effort_effective"`
				SupportsReasoningEffort   bool   `json:"supports_reasoning_effort"`
			} `json:"routes"`
		} `json:"model_runtime"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}

	byRoute := map[string]struct {
		Configured string
		Effective  string
		Supported  bool
	}{}
	for _, route := range got.ModelRuntime.Routes {
		byRoute[route.Route] = struct {
			Configured string
			Effective  string
			Supported  bool
		}{
			Configured: route.ReasoningEffortConfigured,
			Effective:  route.ReasoningEffortEffective,
			Supported:  route.SupportsReasoningEffort,
		}
	}
	if byRoute["default"].Configured != "low" || byRoute["default"].Effective != "" || byRoute["default"].Supported {
		t.Fatalf("unexpected default effort diagnostics: %#v", byRoute["default"])
	}
	if byRoute["planner"].Configured != "high" || byRoute["planner"].Effective != "high" || !byRoute["planner"].Supported {
		t.Fatalf("unexpected planner effort diagnostics: %#v", byRoute["planner"])
	}
	if byRoute["executor"].Configured != "medium" || byRoute["executor"].Effective != "medium" || !byRoute["executor"].Supported {
		t.Fatalf("unexpected executor effort diagnostics: %#v", byRoute["executor"])
	}
}

func TestHandleStatusPostShellNoConfig(t *testing.T) {
	srv := &webServer{app: &App{}}
	body := bytes.NewBufferString(`{"action":"shell","command":"echo hi"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr := httptest.NewRecorder()

	srv.handleStatus(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected service unavailable, got %d body=%s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("working directory not configured")) {
		t.Fatalf("expected missing working dir error, got %q", rr.Body.String())
	}
}

func TestHandleStatusPostShellUsesConfiguredWorkingDir(t *testing.T) {
	workingDir := t.TempDir()
	srv := &webServer{app: &App{
		CommandServices: &commands.ServiceContext{WorkingDir: workingDir},
	}}
	body := bytes.NewBufferString(`{"action":"shell","command":"pwd"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr := httptest.NewRecorder()

	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected ok, got %d body=%s", rr.Code, rr.Body.String())
	}
	var got map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode shell response: %v", err)
	}
	if got["error"] != "" {
		t.Fatalf("unexpected shell error: %q output=%q", got["error"], got["output"])
	}
	if !strings.Contains(got["output"], workingDir) {
		t.Fatalf("shell output = %q, want working dir %q", got["output"], workingDir)
	}
}

func TestHandleStatusMemoryWritesExplicitGroup(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	srv := &webServer{app: &App{DB: database}}

	body := bytes.NewBufferString(`{"action":"update_memory","group":"workflow","key":"release","value":"run release checklist"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}

	body = bytes.NewBufferString(`{"action":"delete_memory","group":"workflow","key":"old","value":""}`)
	req = httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr = httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	body = bytes.NewBufferString(`{"action":"expire_memory","group":"workflow","key":"stale","value":""}`)
	req = httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr = httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	body = bytes.NewBufferString(`{"action":"low_confidence_memory","group":"validation","key":"flaky","value":"needs more evidence"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr = httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}

	entries, err := database.GetChronicle("memory", 10)
	if err != nil {
		t.Fatalf("GetChronicle failed: %v", err)
	}
	contents := make([]string, 0, len(entries))
	for _, entry := range entries {
		content, _ := entry["content"].(string)
		contents = append(contents, content)
	}
	joined := strings.Join(contents, "\n")
	if !strings.Contains(joined, "workflow.release: run release checklist") {
		t.Fatalf("memory update should write explicit group prefix: %q", joined)
	}
	if !strings.Contains(joined, "workflow.old: __deleted__") {
		t.Fatalf("memory delete should write explicit group prefix: %q", joined)
	}
	if !strings.Contains(joined, "workflow.stale: __expired__") {
		t.Fatalf("memory expire should write explicit group prefix: %q", joined)
	}
	if !strings.Contains(joined, "validation.flaky: needs more evidence") {
		t.Fatalf("low confidence memory should write explicit group prefix: %q", joined)
	}

	memories := srv.loadMemoriesForStatus()
	if len(memories) != 2 {
		t.Fatalf("status memories should hide group prefix and deleted/expired entries: %#v", memories)
	}
	byKey := map[string]webMemoryItem{}
	for _, memory := range memories {
		byKey[memory.Key] = memory
	}
	if byKey["release"].Value != "run release checklist" {
		t.Fatalf("release memory missing: %#v", memories)
	}
	if byKey["flaky"].Value != "needs more evidence" || byKey["flaky"].Source != "low_confidence" {
		t.Fatalf("low confidence memory missing: %#v", memories)
	}
}

func TestHandleStatusPostMemoryClearsStatusCache(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	srv := &webServer{app: &App{DB: database}}

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected initial status: %d body=%s", rr.Code, rr.Body.String())
	}
	if len(srv.statusCache.Body) == 0 {
		t.Fatal("expected status cache to be populated")
	}

	body := bytes.NewBufferString(`{"action":"update_memory","group":"workflow","key":"cache","value":"refresh status"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/status", body)
	rr = httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected post status: %d body=%s", rr.Code, rr.Body.String())
	}
	if len(srv.statusCache.Body) != 0 {
		t.Fatal("expected memory update to clear status cache")
	}
}

func TestCachedStatusResponseUsesStoredBodyCopy(t *testing.T) {
	srv := &webServer{}
	body := []byte(`{"ok":true}`)
	srv.storeStatusResponse("session-1", false, body)
	body[6] = 'f'

	cached, ok := srv.cachedStatusResponse("session-1", false)
	if !ok {
		t.Fatal("expected cached status response")
	}
	if string(cached) != `{"ok":true}` {
		t.Fatalf("cached body should use stored copy, got %s", string(cached))
	}

	srv.clearStatusCache()
	if string(cached) != `{"ok":true}` {
		t.Fatalf("clearing cache should not mutate previously returned body: %s", string(cached))
	}
}

func TestHandleStatusIncludesRecoverySummary(t *testing.T) {
	dataDir := t.TempDir()
	database, err := db.Connect(dataDir)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer database.Close()
	session, err := database.CreateSession(nil, "恢复测试", "")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-interrupted",
		Type:      types.SessionEventTaskRun,
		Data: map[string]any{
			"run_id":  "run-interrupted",
			"status":  "executing",
			"summary": "正在执行本地验证",
		},
	}); err != nil {
		t.Fatalf("append interrupted run: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-done",
		Type:      types.SessionEventTaskRun,
		Data:      map[string]any{"run_id": "run-done", "status": "done"},
	}); err != nil {
		t.Fatalf("append done run: %v", err)
	}
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: session.ID,
		ThreadID:  "run-done",
		Type:      types.SessionEventRunReport,
		Data:      map[string]any{"run_id": "run-done", "status": "done"},
	}); err != nil {
		t.Fatalf("append done report: %v", err)
	}

	cfg := &config.Config{DataDir: dataDir, WorkingDir: t.TempDir()}
	writeWebRuntimeState(webRuntimeStatePath(cfg), webRuntimeStateFile{
		StartedAt:           100,
		LastSeenAt:          120,
		LastAbnormalExitAt:  90,
		LastCleanShutdownAt: 80,
	})
	srv := &webServer{
		app: &App{
			DB:     database,
			Config: cfg,
			CommandServices: &commands.ServiceContext{GoalList: func() []commands.GoalInfo {
				return []commands.GoalInfo{{
					ID:          "goal-1",
					SessionID:   session.ID,
					Description: "继续未完成任务",
					Status:      "paused",
				}}
			}},
		},
		cfg: cfg,
	}

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	var got struct {
		Recovery webRecoverySummary `json:"recovery_summary"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if got.Recovery.Status != "attention" {
		t.Fatalf("expected attention recovery status, got %#v", got.Recovery)
	}
	if got.Recovery.LatestSession == nil || got.Recovery.LatestSession.ID != session.ID {
		t.Fatalf("latest session missing: %#v", got.Recovery.LatestSession)
	}
	if got.Recovery.LastAbnormalExitAt != 90 {
		t.Fatalf("last abnormal exit not preserved: %#v", got.Recovery)
	}
	if len(got.Recovery.InterruptedRuns) != 1 || got.Recovery.InterruptedRuns[0].RunID != "run-interrupted" {
		t.Fatalf("unexpected interrupted runs: %#v", got.Recovery.InterruptedRuns)
	}
	if len(got.Recovery.ResumableGoals) != 1 || got.Recovery.ResumableGoals[0].ID != "goal-1" {
		t.Fatalf("unexpected resumable goals: %#v", got.Recovery.ResumableGoals)
	}
	if strings.Contains(fmt.Sprintf("%#v", got.Recovery), dataDir) {
		t.Fatalf("recovery summary should not expose local data dir: %#v", got.Recovery)
	}
}

func TestHandleStatusIncludesLocalEnvironmentSummary(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "configured-for-test")
	cfg := &config.Config{
		DefaultProvider: types.ProviderDeepSeek,
		Providers: map[types.ModelProvider]provider.ProviderConfig{
			types.ProviderDeepSeek: {APIKey: "configured-for-test"},
		},
	}
	srv := &webServer{app: &App{Config: cfg}, cfg: cfg}

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}

	var got struct {
		LocalEnv webLocalEnvironmentSummary `json:"local_environment"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	toolNames := map[string]bool{}
	for _, tool := range got.LocalEnv.Tools {
		toolNames[tool.Name] = true
	}
	for _, want := range []string{"go", "node", "npm", "git", "gh"} {
		if !toolNames[want] {
			t.Fatalf("missing tool status %q in %#v", want, got.LocalEnv.Tools)
		}
	}
	var sawDeepSeek bool
	for _, env := range got.LocalEnv.ProviderEnvs {
		if env.EnvVar == "DEEPSEEK_API_KEY" {
			sawDeepSeek = true
			if !env.Loaded || !env.Current {
				t.Fatalf("deepseek env should be loaded current provider: %#v", env)
			}
		}
	}
	if !sawDeepSeek {
		t.Fatalf("missing deepseek env status: %#v", got.LocalEnv.ProviderEnvs)
	}
	if strings.Contains(fmt.Sprintf("%#v", got.LocalEnv), "configured-for-test") {
		t.Fatalf("local environment summary leaked env value: %#v", got.LocalEnv)
	}
}

func TestHandleStatusIncludesDeepSeekLongSessionSummary(t *testing.T) {
	database, err := db.Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer func() { _ = database.Close() }()

	session, err := database.CreateSession(nil, "deepseek long session", "deepseek-chat")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	session.MessageCount = 8
	session.PromptTokens = 700
	session.CompletionTokens = 100
	if err := database.UpdateSession(session); err != nil {
		t.Fatalf("UpdateSession failed: %v", err)
	}
	if err := database.RecordUsage(session.ID, "deepseek-chat", 100, 10, 20, 0, 0.01); err != nil {
		t.Fatalf("RecordUsage failed: %v", err)
	}

	cfg := &config.Config{
		DefaultProvider: types.ProviderDeepSeek,
		DefaultModel:    types.ModelID("deepseek-chat"),
		Providers: map[types.ModelProvider]provider.ProviderConfig{
			types.ProviderDeepSeek: {
				APIKey:        "deepseek-secret-for-test",
				Provider:      types.ProviderDeepSeek,
				ContextWindow: 1000,
				Model: types.Model{
					ID:            types.ModelID("deepseek-chat"),
					Provider:      types.ProviderDeepSeek,
					ContextWindow: 1000,
				},
			},
		},
	}
	srv := &webServer{app: &App{DB: database, Config: cfg}, cfg: cfg}

	req := httptest.NewRequest(http.MethodGet, "/api/status?session_id="+session.ID, nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "deepseek-secret-for-test") {
		t.Fatalf("status response leaked API key: %s", rr.Body.String())
	}

	var got struct {
		DeepSeek webDeepSeekLongSessionSummary `json:"deepseek_long_session"`
		Stats    *webSessionRuntimeStats       `json:"session_stats"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if !got.DeepSeek.Active || got.DeepSeek.Provider != string(types.ProviderDeepSeek) {
		t.Fatalf("expected active deepseek summary: %#v", got.DeepSeek)
	}
	if got.DeepSeek.ContextWindow != 1000 || got.DeepSeek.SessionTokens != 800 || got.DeepSeek.ContextUsedRatio < 0.79 {
		t.Fatalf("unexpected context fields: %#v", got.DeepSeek)
	}
	if got.DeepSeek.Calls != 1 || got.DeepSeek.InputTokens != 100 || got.DeepSeek.CacheReadTokens != 20 || got.DeepSeek.CacheHitRate != 0.2 {
		t.Fatalf("unexpected usage fields: %#v", got.DeepSeek)
	}
	if got.DeepSeek.Status != "attention" || len(got.DeepSeek.Recommendations) == 0 {
		t.Fatalf("expected high context recommendation: %#v", got.DeepSeek)
	}
	if got.Stats == nil || got.Stats.TokensUsed != 800 {
		t.Fatalf("session stats should still be populated: %#v", got.Stats)
	}
}

func TestDeepSeekLongSessionSummaryInactiveForOtherProviders(t *testing.T) {
	cfg := &config.Config{
		DefaultProvider: types.ProviderOpenAI,
		DefaultModel:    types.ModelID("gpt-4.1"),
		Providers: map[types.ModelProvider]provider.ProviderConfig{
			types.ProviderOpenAI: {Provider: types.ProviderOpenAI},
		},
	}
	srv := &webServer{app: &App{Config: cfg}, cfg: cfg}

	got := srv.deepSeekLongSessionSummary("", nil)

	if got.Active || got.Status != "inactive" {
		t.Fatalf("expected inactive summary: %#v", got)
	}
	if got.Provider == string(types.ProviderDeepSeek) {
		t.Fatalf("inactive summary should preserve current provider: %#v", got)
	}
}

func TestHandleStatusIncludesProcessHealthSummary(t *testing.T) {
	startedAt := time.Now().Add(-2 * time.Hour)
	srv := &webServer{startedAt: startedAt}
	srv.recordRuntimeLog("error", "transient process error")

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	srv.handleStatus(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rr.Code, rr.Body.String())
	}

	var got struct {
		ProcessHealth webProcessHealthSummary `json:"process_health"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if got.ProcessHealth.Status != "attention" {
		t.Fatalf("expected attention process health, got %#v", got.ProcessHealth)
	}
	if got.ProcessHealth.StartedAt != startedAt.Unix() || got.ProcessHealth.UptimeSeconds < 7000 {
		t.Fatalf("unexpected uptime fields: %#v", got.ProcessHealth)
	}
	if got.ProcessHealth.Goroutines <= 0 || got.ProcessHealth.HeapAllocBytes == 0 {
		t.Fatalf("runtime metrics missing: %#v", got.ProcessHealth)
	}
	if got.ProcessHealth.RecentErrorCount != 1 {
		t.Fatalf("expected one recent error: %#v", got.ProcessHealth)
	}
	if strings.Contains(fmt.Sprintf("%#v", got.ProcessHealth), "transient process error") {
		t.Fatalf("process health should expose counts, not raw errors: %#v", got.ProcessHealth)
	}
}

func TestProcessHealthSummaryIncludesHistoryTrend(t *testing.T) {
	startedAt := time.Now().Add(-2 * time.Hour)
	old := webProcessHealthPoint{
		At:             time.Now().Add(-20 * time.Minute).UnixMilli(),
		UptimeSeconds:  1200,
		Goroutines:     1,
		HeapAllocBytes: 1024,
	}
	srv := &webServer{
		startedAt:     startedAt,
		historyLoaded: true,
		history:       webHistorySummary{Process: []webProcessHealthPoint{old}},
	}

	got := srv.processHealthSummary()

	if got.HistoryCount != 2 {
		t.Fatalf("expected current and previous process samples, got %#v", got)
	}
	if got.GoroutineDelta != got.Goroutines-old.Goroutines {
		t.Fatalf("unexpected goroutine delta: %#v", got)
	}
	if got.HeapAllocDelta != int64(got.HeapAllocBytes)-int64(old.HeapAllocBytes) {
		t.Fatalf("unexpected heap delta: %#v", got)
	}
	if got.TrendSummary == "" {
		t.Fatalf("expected trend summary: %#v", got)
	}
}

func TestRecordProcessHealthPointRespectsSampleInterval(t *testing.T) {
	base := time.Now().UnixMilli()
	recent := webProcessHealthPoint{At: base, Goroutines: 2, HeapAllocBytes: 2048}
	srv := &webServer{
		historyLoaded: true,
		history:       webHistorySummary{Process: []webProcessHealthPoint{recent}},
	}

	points := srv.recordProcessHealthPoint(webProcessHealthPoint{
		At:             base + webProcessHealthSampleIntervalMs/2,
		Goroutines:     7,
		HeapAllocBytes: 4096,
	})
	if len(points) != 1 || points[0].Goroutines != recent.Goroutines {
		t.Fatalf("recent sample should not append, got %#v", points)
	}

	points = srv.recordProcessHealthPoint(webProcessHealthPoint{
		At:             base + webProcessHealthSampleIntervalMs + 1,
		Goroutines:     8,
		HeapAllocBytes: 8192,
	})
	if len(points) != 2 || points[0].Goroutines != 8 {
		t.Fatalf("older interval should append newest sample first, got %#v", points)
	}
}

func TestWebCredentialSummaryForDeepSeekEnv(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "test")
	cfg := &config.Config{
		DefaultProvider: types.ProviderDeepSeek,
		Providers: map[types.ModelProvider]provider.ProviderConfig{
			types.ProviderDeepSeek: {APIKey: "test"},
		},
	}
	got := webCredentialSummaryFor(cfg)
	if !got.Loaded || got.EnvVar != "DEEPSEEK_API_KEY" || got.Source != "loaded" {
		t.Fatalf("unexpected credential summary: %#v", got)
	}
	if strings.Contains(fmt.Sprintf("%#v", got), "test") {
		t.Fatalf("credential summary leaked key: %#v", got)
	}
}

func TestWebCredentialSummaryKeepsUnknownWhenDefaultProviderMissing(t *testing.T) {
	got := webCredentialSummaryFor(&config.Config{})

	if got.Provider != "unknown" || got.Source != "unknown" || got.Message == "" {
		t.Fatalf("empty default provider should keep unknown credential summary: %#v", got)
	}
}

func TestNewWebShellCommandUsesBoundedNonInteractiveEnvironment(t *testing.T) {
	t.Setenv("GIT_TERMINAL_PROMPT", "1")
	dir := t.TempDir()
	cmd, err := newWebShellCommand(context.Background(), dir, "echo ok")
	if err != nil {
		t.Fatalf("new web shell command: %v", err)
	}

	if filepath.Clean(cmd.Dir) != filepath.Clean(dir) {
		t.Fatalf("command dir = %q, want %q", cmd.Dir, dir)
	}
	if cmd.WaitDelay != webShellCommandWaitDelay {
		t.Fatalf("WaitDelay = %s, want %s", cmd.WaitDelay, webShellCommandWaitDelay)
	}
	for _, want := range []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	} {
		if !containsString(cmd.Env, want) {
			t.Fatalf("command env missing %q: %#v", want, cmd.Env)
		}
	}
	joinedArgs := strings.Join(cmd.Args, " ")
	if isWindowsShell() {
		if !strings.Contains(joinedArgs, "-NoProfile") || !strings.Contains(joinedArgs, "-NonInteractive") {
			t.Fatalf("Windows shell command should disable profile and interaction: %#v", cmd.Args)
		}
	} else if !strings.Contains(joinedArgs, "--noprofile") || !strings.Contains(joinedArgs, "--norc") {
		t.Fatalf("bash command should disable profile loading: %#v", cmd.Args)
	}
}

func TestRunShellCmdRejectsMissingWorkingDir(t *testing.T) {
	_, err := runShellCmd(filepath.Join(t.TempDir(), "missing"), "echo ok")
	if err == nil {
		t.Fatal("expected missing working directory to be rejected")
	}
}

func TestRunShellCmdRedactsSensitiveOutput(t *testing.T) {
	keyName := "api" + "_key"
	secretLike := strings.Join([]string{"demo", "secret", "value"}, "-")
	out, err := runShellCmd(t.TempDir(), "echo "+keyName+"="+secretLike)
	if err != nil {
		t.Fatalf("run shell command: %v output=%q", err, out)
	}
	if strings.Contains(out, secretLike) {
		t.Fatalf("shell output leaked secret-like value: %q", out)
	}
	if !strings.Contains(out, keyName+"=<redacted>") {
		t.Fatalf("shell output should keep redacted marker, got %q", out)
	}
}

func TestIsShellCommandAllowed(t *testing.T) {
	tests := []struct {
		cmd      string
		expected bool
	}{
		// 精确匹配：合法命令
		{"git status", true},
		{"git status --short", true},
		{"git log --oneline -5", true},
		{"git diff HEAD~1", true},
		{"git diff -- internal/app/web_status.go", true},
		{"go test ./...", true},
		{"npm run build", true},
		{"python script.py", true},
		{"ls -la", true},
		{"cat README.md", true},
		{"find . -name \"*.go\"", true},
		{"echo hello", true},
		{"make", true},
		{"pwd", true},

		// 注入攻击：shell 元字符拼接
		{"git log; rm -rf /", false},
		{"git status|cat /etc/passwd", false},
		{"echo hello&&rm -rf /", false},
		{"ls -la$(whoami)", false},
		{"pwd`id`", false},
		{"cat file>output", false},
		{"find . ; rm -rf /", false},
		{"go test || echo pwned", false},

		// 参数级边界：禁止读取敏感路径、工作区外路径或触发 Git 写文件/越界读取
		{"cat .env", false},
		{"cat ../outside.txt", false},
		{"cat C:\\Users\\local\\.ssh\\id_rsa", false},
		{"cat *", false},
		{"cat README*.md", false},
		{"head secret-token.txt", false},
		{"git diff -- .env", false},
		{"git diff -- *.go", false},
		{"git diff /etc/passwd", false},
		{"git diff --output=changes.diff", false},
		{"git diff --output changes.diff", false},
		{"git diff --no-index README.md ../outside.txt", false},
		{"find .. -name x", false},
		{"find . -name \"*secret*\"", false},
		{"find . -name \".env*\"", false},
		{"find . -path \"*.go\"", false},
		{"find . -delete", false},

		// 不在白名单中的命令
		{"rm -rf /", false},
		{"curl evil.com", false},
		{"wget http://evil.com", false},
		{"bash -c 'rm -rf /'", false},

		// 解释器代码执行参数（绕过防护）
		{"python -c 'import os; os.system(\"rm -rf /\")'", false},
		{"python3 -c 'print(1)'", false},
		{"python -cprint(1)", false},
		{"node -e 'require(\"child_process\").exec(\"rm -rf /\")'", false},
		{"node --eval 'process.exit(1)'", false},
		{"node --eval=process.exit(1)", false},
		{"python --exec 'code'", false},
		{"python --command 'code'", false},

		// 合法的解释器脚本执行
		{"python script.py", true},
		{"python3 main.py --verbose", true},
		{"node server.js", true},

		// 前缀不匹配（部分匹配不算）
		{"gitk", false},
		{"gotest", false},
		{"git statusx", false},
		{"python3evil main.py", false},
	}

	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			got := isShellCommandAllowed(tt.cmd)
			if got != tt.expected {
				t.Errorf("isShellCommandAllowed(%q) = %v, want %v", tt.cmd, got, tt.expected)
			}
		})
	}
}

func TestIsShellCommandAllowedExtraEnv(t *testing.T) {
	// 直接设置缓存，绕过 sync.Once
	shellExtraAllowed = []string{"docker", "kubectl"}

	tests := []struct {
		cmd      string
		expected bool
	}{
		{"docker ps", true},
		{"kubectl get pods", true},
		{"dockerx ps", false},
		{"docker; rm -rf /", false},
		{"kubectl get pods|cat /etc/passwd", false},
		// 原有白名单仍然生效
		{"git status", true},
		{"git log; rm -rf /", false},
		// 空白条目被跳过
		{"unknown_cmd", false},
	}

	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			got := isShellCommandAllowed(tt.cmd)
			if got != tt.expected {
				t.Errorf("isShellCommandAllowed(%q) = %v, want %v", tt.cmd, got, tt.expected)
			}
		})
	}
}

func TestLoadShellExtraRejectsMetaChars(t *testing.T) {
	// 重置全局状态
	shellExtraAllowed = nil
	shellExtraOnce = sync.Once{}

	t.Setenv("ALARIC_SHELL_ALLOW_EXTRA", "docker, curl evil.com, kubectl;rm, ls")

	loadShellExtra()

	// "curl evil.com" 不含元字符，通过格式校验；"kubectl;rm" 含分号，被拒绝
	if len(shellExtraAllowed) != 3 {
		t.Fatalf("expected 3 valid entries, got %d: %v", len(shellExtraAllowed), shellExtraAllowed)
	}
	if shellExtraAllowed[0] != "docker" || shellExtraAllowed[1] != "curl evil.com" || shellExtraAllowed[2] != "ls" {
		t.Fatalf("unexpected entries: %v", shellExtraAllowed)
	}
}

// BenchmarkHandleStatusBreakdown 逐项测量 status 冷聚合各组件耗时，
// 用于定位优化目标。无 DB 环境下 DB 项（loadMemories/deepSeekLong/history）
// 返回空结果，真实耗时需在生产环境测量。
func BenchmarkHandleStatusBreakdown(b *testing.B) {
	srv := newBenchmarkStatusServer(b)

	b.Run("gitSummaryQuick", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webGitSummaryQuickFor(srv.cfg.WorkingDir)
		}
	})

	b.Run("gitSummaryQuickServerCached", func(b *testing.B) {
		clearBenchmarkStatusCaches(srv)
		_ = srv.gitSummaryQuickFor(srv.cfg.WorkingDir)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = srv.gitSummaryQuickFor(srv.cfg.WorkingDir)
		}
	})

	b.Run("gitSummaryWithDiffAfterQuickServerCache", func(b *testing.B) {
		quick := webGitSummaryQuickFor(srv.cfg.WorkingDir)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			srv.gitSummaryMu.Lock()
			srv.gitSummaryCache = webGitSummaryCacheEntry{
				WorkingDir:  srv.cfg.WorkingDir,
				IncludeDiff: false,
				Summary:     cloneWebGitSummary(quick),
				ExpiresAt:   time.Now().Add(webGitSummaryCacheTTL).UnixNano(),
			}
			srv.gitSummaryMu.Unlock()
			_ = srv.gitSummaryFor(srv.cfg.WorkingDir)
		}
	})

	b.Run("gitSummaryWithDiff", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webGitSummaryFor(srv.cfg.WorkingDir)
		}
	})

	b.Run("commandInfoList", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webStatusCommandInfoList(srv.app.CommandRegistry)
		}
	})

	b.Run("loadMemories", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.loadMemoriesForStatus()
		}
	})

	b.Run("processHealth", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.processHealthSummary()
		}
	})

	b.Run("runtimeLogs", func(b *testing.B) {
		hooks := commands.HookSummary{Recent: []commands.HookDiagnostic{}}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.runtimeLogSummary(hooks)
		}
	})

	b.Run("localEnv", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webLocalEnvironmentSummaryFor(srv.effectiveConfig())
		}
	})

	b.Run("localEnvColdTools", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			localToolsOnce = sync.Once{}
			localToolsCache = nil
			_ = webLocalEnvironmentSummaryFor(srv.effectiveConfig())
		}
	})

	b.Run("permissionAudit", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.permissionAuditSummary()
		}
	})

	b.Run("credentials", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webCredentialSummaryFor(srv.cfg)
		}
	})

	b.Run("visionCaps", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webVisionCapabilities(srv.cfg)
		}
	})

	b.Run("desktopCaps", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webDesktopCapabilities()
		}
	})

	b.Run("recovery", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.recoverySummary()
		}
	})

	b.Run("history", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.historySummary()
		}
	})

	b.Run("agentGovernance", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.agentGovernanceForSession("")
		}
	})

	b.Run("agentReviews", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.agentReviewSummary("")
		}
	})

	b.Run("deepSeekLong", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.deepSeekLongSessionSummary("", nil)
		}
	})

	b.Run("jsonEncodeStatusResponse", func(b *testing.B) {
		clearBenchmarkStatusCaches(srv)
		req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
		rr := httptest.NewRecorder()
		srv.handleStatus(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("prepare status response: %d", rr.Code)
		}
		var payload any
		if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
			b.Fatalf("decode status response: %v", err)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var buf bytes.Buffer
			if err := json.NewEncoder(&buf).Encode(payload); err != nil {
				b.Fatalf("encode status response: %v", err)
			}
		}
	})
}

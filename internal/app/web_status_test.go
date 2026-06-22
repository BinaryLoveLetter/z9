package app

import (
	"bytes"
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

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/desktop"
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

func BenchmarkHandleStatus(b *testing.B) {
	srv := newBenchmarkStatusServer(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		srv.clearStatusCache()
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
		srv.clearStatusCache()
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

func webGitSummaryHasDiffLines(summary webGitSummary) bool {
	for _, file := range summary.Files {
		if len(file.Lines) > 0 {
			return true
		}
	}
	return false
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

func TestIsShellCommandAllowed(t *testing.T) {
	tests := []struct {
		cmd      string
		expected bool
	}{
		// 精确匹配：合法命令
		{"git status", true},
		{"git log --oneline -5", true},
		{"git diff HEAD~1", true},
		{"go test ./...", true},
		{"npm run build", true},
		{"python script.py", true},
		{"ls -la", true},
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

		// 不在白名单中的命令
		{"rm -rf /", false},
		{"curl evil.com", false},
		{"wget http://evil.com", false},
		{"bash -c 'rm -rf /'", false},

		// 解释器代码执行参数（绕过防护）
		{"python -c 'import os; os.system(\"rm -rf /\")'", false},
		{"python3 -c 'print(1)'", false},
		{"node -e 'require(\"child_process\").exec(\"rm -rf /\")'", false},
		{"node --eval 'process.exit(1)'", false},
		{"python --exec 'code'", false},
		{"python --command 'code'", false},

		// 合法的解释器脚本执行
		{"python script.py", true},
		{"python3 main.py --verbose", true},
		{"node server.js", true},

		// 前缀不匹配（部分匹配不算）
		{"gitk", false},
		{"gotest", false},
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

	b.Run("gitSummaryWithDiff", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webGitSummaryFor(srv.cfg.WorkingDir)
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

	b.Run("localEnv", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = webLocalEnvironmentSummaryFor(srv.effectiveConfig())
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

	b.Run("deepSeekLong", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = srv.deepSeekLongSessionSummary("", nil)
		}
	})
}

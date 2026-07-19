package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/safego"
)

// NewTestHandler returns the web handler for testing without starting a server.
// The ctx is used to control the lifecycle of background goroutines (e.g. rate-limit cleanup);
// callers should pass t.Context() (Go 1.24+) so goroutines are cancelled when the test ends.
func NewTestHandler(ctx context.Context, a *App, cfg *config.Config) http.Handler {
	srv := newWebServer(a, cfg)
	return traceRequests(rateLimitRequests(ctx, recoverPanic(securityHeaders(checkAPIToken(srv.authSessionStore, limitRequestBody(compressMiddleware(srv.routes())))))))
}

func newWebServer(a *App, cfg *config.Config) *webServer {
	srv := &webServer{
		app:                a,
		cfg:                cfg,
		frontendFS:         frontendFSDefault,
		startEditorCommand: defaultStartEditorCommand,
		authSessionStore:   newWebAuthSessionStore(),
		settings:           loadSettings(cfg.WorkingDir),
		startedAt:          time.Now(),
	}
	safego.Go("web.status_warm_caches", srv.warmStatusCaches)
	return srv
}

func (s *webServer) warmStatusCaches() {
	_ = detectLocalTools()
	workingDir := strings.TrimSpace(s.webWorkingDir())
	if workingDir == "" || !webGitMetadataExists(workingDir) {
		return
	}
	_ = s.gitSummaryQuickFor(workingDir)
}

func (s *webServer) routes() http.Handler {
	mux := http.NewServeMux()
	s.registerRoutes(mux)
	return mux
}

func (s *webServer) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/start", s.handleStart)
	mux.HandleFunc("/api/auth/session", s.handleAuthSession)
	mux.HandleFunc("/api/auth/logout", s.handleAuthLogout)
	mux.HandleFunc("/api/poll", s.handlePoll)
	mux.HandleFunc("/api/stream", s.handleStream)
	mux.HandleFunc("/api/terminal", s.handleTerminal)
	mux.HandleFunc("/api/abort", s.handleAbort)
	mux.HandleFunc("/api/permission", s.handlePermission)
	mux.HandleFunc("/api/sessions", s.handleSessions)
	mux.HandleFunc("/api/session/recommend", s.handleSessionRecommend)
	mux.HandleFunc("/api/capability/plan", s.handleCapabilityPlan)
	mux.HandleFunc("/api/audit/export", s.handleAuditExport)
	mux.HandleFunc("/api/session", s.handleSession)
	mux.HandleFunc("/api/session/events", s.handleSessionEvents)
	mux.HandleFunc("/api/session/recovery", s.handleSessionRecovery)
	mux.HandleFunc("/api/session/resume", s.handleSessionResume)
	mux.HandleFunc("/api/session/snapshot", s.handleSessionSnapshot)
	mux.HandleFunc("/api/session/revert-plan", s.handleSessionRevertPlan)
	mux.HandleFunc("/api/session/new", s.handleNewSession)
	mux.HandleFunc("/api/acp/capabilities", s.handleACPCapabilities)
	mux.HandleFunc("/api/agent/threads", s.handleAgentThreads)
	mux.HandleFunc("/api/agent/abort", s.handleAgentAbort)
	mux.HandleFunc("/api/agent/run", s.handleAgentRun)
	mux.HandleFunc("/api/agent/artifact", s.handleAgentArtifact)
	mux.HandleFunc("/api/agent/run-parallel", s.handleAgentRunParallel)
	mux.HandleFunc("/api/agent/parallel/status", s.handleAgentParallelStatus)
	mux.HandleFunc("/api/agent/parallel/stream", s.handleAgentParallelStream)
	mux.HandleFunc("/api/review/diff", s.handleReviewDiff)
	mux.HandleFunc("/api/review/apply", s.handleReviewApply)
	mux.HandleFunc("/api/review/discard", s.handleReviewDiscard)
	mux.HandleFunc("/api/review/resolve", s.handleReviewResolve)
	mux.HandleFunc("/api/git/status", s.handleGitStatus)
	mux.HandleFunc("/api/git/branches", s.handleGitBranches)
	mux.HandleFunc("/api/git/log", s.handleGitLog)
	mux.HandleFunc("/api/git/branch", s.handleGitBranch)
	mux.HandleFunc("/api/git/commit", s.handleGitCommit)
	mux.HandleFunc("/api/git/push", s.handleGitPush)
	mux.HandleFunc("/api/git/pull", s.handleGitPull)
	mux.HandleFunc("/api/git/pr", s.handleGitPR)
	mux.HandleFunc("/api/git/rollback", s.handleGitRollback)
	mux.HandleFunc("/api/github/status", s.handleGitHubStatus)
	mux.HandleFunc("/api/github/checks", s.handleGitHubChecks)
	mux.HandleFunc("/api/github/comments", s.handleGitHubComments)
	mux.HandleFunc("/api/github/comment/start", s.handleGitHubCommentStart)
	mux.HandleFunc("/api/github/pr/update", s.handleGitHubPRUpdate)
	mux.HandleFunc("/api/github/pr/comment", s.handleGitHubPRComment)
	mux.HandleFunc("/api/automations", s.handleAutomations)
	mux.HandleFunc("/api/automation", s.handleAutomation)
	mux.HandleFunc("/api/triggers/webhook", s.handleTriggerWebhook)
	mux.HandleFunc("/api/triggers/start", s.handleTriggerStart)
	mux.HandleFunc("/api/triggers/history", s.handleTriggerHistory)
	mux.HandleFunc("/api/hooks/github", s.handleGitHubHook)
	mux.HandleFunc("/api/environment/inferred", s.handleEnvInferred)
	mux.HandleFunc("/api/environment/profiles", s.handleEnvProfiles)
	mux.HandleFunc("/api/environment/profile", s.handleEnvProfileSave)
	mux.HandleFunc("/api/environment/active", s.handleEnvActive)
	mux.HandleFunc("/api/environment/activate", s.handleEnvActivate)
	mux.HandleFunc("/api/extensions/summary", s.handleExtensionsSummary)
	mux.HandleFunc("/api/extensions/dry-run", s.handleExtensionDryRun)
	mux.HandleFunc("/api/vault/entries", s.handleVaultEntries)
	mux.HandleFunc("/api/vault/health", s.handleVaultHealth)
	mux.HandleFunc("/api/maintenance", s.handleMaintenance)
	mux.HandleFunc("/api/release/checklist", s.handleReleaseChecklist)
	mux.HandleFunc("/api/vision/analyze", s.handleVisionAnalyze)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/goal/step", s.handleGoalStep)
	mux.HandleFunc("/api/goal/scheduler", s.handleGoalScheduler)
	mux.HandleFunc("/api/goal/outcome", s.handleGoalOutcome)
	mux.HandleFunc("/api/goal/evaluate", s.handleGoalEvaluate)
	mux.HandleFunc("/api/workspace/tree", s.handleWorkspaceTree)
	mux.HandleFunc("/api/workspace/file", s.handleWorkspaceFile)
	mux.HandleFunc("/api/workspace/search", s.handleWorkspaceSearch)
	mux.HandleFunc("/api/workspace/open", s.handleWorkspaceOpen)
	mux.HandleFunc("/api/workspace/save", s.handleWorkspaceSave)
	mux.HandleFunc("/api/git/diff", s.handleGitDiff)
	mux.HandleFunc("/api/usage", s.handleUsage)
	mux.HandleFunc("/api/search", s.handleSearch)
	mux.HandleFunc("/api/session/title", s.handleSessionTitle)
	mux.HandleFunc("/api/session/model", s.handleSessionModel)
	mux.HandleFunc("/api/model/settings", s.handleModelSettings)
	mux.HandleFunc("/api/model/settings/models", s.handleModelSettingsModels)
	mux.HandleFunc("/api/model/settings/test", s.handleModelSettingsTest)
	mux.HandleFunc("/api/model/settings/apply", s.handleModelSettingsApply)
	mux.HandleFunc("/api/mcp/", s.handleMCPManage)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/chronicle", s.handleChronicle)
	mux.HandleFunc("/api/chronicle/generate", s.handleChronicleGenerate)
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", s.handleIndex)
}

func RunWeb(ctx context.Context, a *App, cfg *config.Config) error {
	addr := webListenAddr()
	if err := validateWebListenSecurity(addr, apiToken()); err != nil {
		return err
	}

	srv := newWebServer(a, cfg)
	handler := traceRequests(rateLimitRequests(ctx, securityHeaders(checkAPIToken(srv.authSessionStore, limitRequestBody(compressMiddleware(srv.routes()))))))
	stopRuntimeState := startWebRuntimeState(ctx, cfg)
	defer stopRuntimeState()
	safego.Go("web.session_cleanup", func() { srv.startSessionCleanup(ctx) })
	startAuthSessionCleanup(ctx, srv.authSessionStore)

	fmt.Printf("Alaric Web: %s\n", webDisplayURL(addr))

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	safego.Go("web.server_shutdown", func() {
		<-ctx.Done()
		_ = server.Close()
	})

	if err := server.ListenAndServe(); err != nil && !isServerClosed(err) {
		return err
	}
	return nil
}

func webListenAddr() string {
	addr := strings.TrimSpace(os.Getenv("ALARIC_WEB_ADDR"))
	if addr == "" {
		return "127.0.0.1:9876" // safe default: localhost only
	}
	if _, err := strconv.Atoi(addr); err == nil {
		return ":" + addr
	}
	return addr
}

func webListenAddrIsLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(addr))
	if err != nil {
		return false
	}
	host = strings.TrimSpace(strings.Trim(host, "[]"))
	if strings.EqualFold(host, "localhost") {
		return true
	}
	if zoneIndex := strings.LastIndex(host, "%"); zoneIndex >= 0 {
		host = host[:zoneIndex]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func validateWebListenSecurity(addr, token string) error {
	if strings.TrimSpace(token) == "" && !webListenAddrIsLoopback(addr) {
		return fmt.Errorf("ALARIC_API_TOKEN is required when ALARIC_WEB_ADDR listens beyond loopback")
	}
	return nil
}

func webDisplayURL(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "http://localhost:9876"
	}
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return addr
	}
	if strings.HasPrefix(addr, ":") {
		return "http://localhost" + addr
	}
	if strings.HasPrefix(addr, "0.0.0.0:") {
		return "http://localhost:" + strings.TrimPrefix(addr, "0.0.0.0:")
	}
	if strings.HasPrefix(addr, "[::]:") {
		return "http://localhost:" + strings.TrimPrefix(addr, "[::]:")
	}
	return "http://" + addr
}

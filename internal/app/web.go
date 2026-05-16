package app

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/alaric-ai/alaric/internal/agent"
	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/goal"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/sandbox"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

//go:embed dist/*
var embeddedFrontend embed.FS

// frontendFS returns the embedded frontend filesystem, or os.DirFS
// pointing to the dist directory in development mode.
func frontendFS() fs.FS {
	if _, err := os.Stat("frontend/dist"); err == nil {
		return os.DirFS("frontend/dist")
	}
	// Strip "dist/" prefix from embedded paths so fs.Open("/index.html") works
	sub, err := fs.Sub(embeddedFrontend, "dist")
	if err != nil {
		// Fallback: return raw embed FS (paths have dist/ prefix)
		return embeddedFrontend
	}
	return sub
}

type webServer struct {
	app           *App
	cfg           *config.Config
	settings      *WebSettings
	sessions      sync.Map
	requests      sync.Map
	logsMu        sync.Mutex
	logs          []webRuntimeLogEntry
	historyMu     sync.Mutex
	history       webHistorySummary
	historyLoaded bool
}

type webSession struct {
	mu               sync.Mutex
	messages         []types.Message
	permissionAllows map[string]struct{}
}

type pollRequest struct {
	events      []map[string]any
	permissions map[string]*webPermissionRequest
	done        atomic.Bool
	mu          sync.Mutex
	cancelFn    context.CancelFunc
	sessionID   string
	metadata    map[string]any
	notifyCh    chan struct{} // SSE notification
}

type webPermissionRequest struct {
	id           string
	data         types.PermissionRequestData
	sessionKey   string
	response     chan types.PermissionDecision
	allowSession func(string) error
}

type webSessionPermissionStore interface {
	SaveSessionPermission(sessionID, key string) error
	HasSessionPermission(sessionID, key string) (bool, error)
}

type webStartPlan struct {
	runHarness      bool
	messages        []types.Message
	events          []map[string]any
	updateSession   bool
	sessionMessages []types.Message
	metadata        map[string]any
	sessionID       string
}

type webSessionMessageInfo struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt int64  `json:"created_at"`
	ToolName  string `json:"tool_name,omitempty"`
	ToolInput string `json:"tool_input,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

type webSessionRuntimeStats struct {
	MessageCount  int   `json:"message_count"`
	TurnCount     int   `json:"turn_count"`
	MaxTurns      int   `json:"max_turns"`
	TokensUsed    int64 `json:"tokens_used"`
	TokensLimit   int64 `json:"tokens_limit"`
	AgentThreads  int   `json:"agent_threads"`
	ToolCallCount int   `json:"tool_call_count"`
	ErrorCount    int   `json:"error_count"`
}

type webPermissionDiff struct {
	File      string                  `json:"file,omitempty"`
	Kind      string                  `json:"kind"`
	Summary   string                  `json:"summary"`
	Lines     []webPermissionDiffLine `json:"lines"`
	Truncated bool                    `json:"truncated,omitempty"`
}

type webPermissionDiffLine struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

const webPermissionDiffLineLimit = 120

type webToolCallState struct {
	Name  string
	Input map[string]any
}

type webTestSummary struct {
	Command  string               `json:"command,omitempty"`
	Status   string               `json:"status"`
	Packages []webTestPackageInfo `json:"packages,omitempty"`
	Failures []string             `json:"failures,omitempty"`
}

type webTestPackageInfo struct {
	Package  string `json:"package"`
	Status   string `json:"status"`
	Duration string `json:"duration,omitempty"`
}

type webHistorySummary struct {
	TestRuns    []webHistoryTestRun    `json:"test_runs"`
	Diagnostics []webHistoryDiagnostic `json:"diagnostics"`
	UpdatedAt   int64                  `json:"updated_at,omitempty"`
}

type webHistoryTestRun struct {
	Command  string               `json:"command,omitempty"`
	Status   string               `json:"status"`
	Packages []webTestPackageInfo `json:"packages,omitempty"`
	Failures []string             `json:"failures,omitempty"`
	At       int64                `json:"at"`
}

type webHistoryDiagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	At       int64  `json:"at"`
}

type webHistoryStoreFile struct {
	Version int               `json:"version"`
	Project string            `json:"project"`
	History webHistorySummary `json:"history"`
}

type webGitFileSummary struct {
	Path      string                  `json:"path"`
	Staged    string                  `json:"staged,omitempty"`
	Unstaged  string                  `json:"unstaged,omitempty"`
	Group     string                  `json:"group,omitempty"`
	Added     int                     `json:"added,omitempty"`
	Removed   int                     `json:"removed,omitempty"`
	Lines     []webPermissionDiffLine `json:"lines,omitempty"`
	Truncated bool                    `json:"truncated,omitempty"`
}

type webGitGroupSummary struct {
	Staged    int `json:"staged"`
	Unstaged  int `json:"unstaged"`
	Untracked int `json:"untracked"`
	Mixed     int `json:"mixed"`
}

type webGitSummary struct {
	Branch         string              `json:"branch"`
	DirtyFiles     int                 `json:"dirty_files"`
	StagedFiles    int                 `json:"staged_files"`
	UnstagedFiles  int                 `json:"unstaged_files"`
	UntrackedFiles int                 `json:"untracked_files"`
	MixedFiles     int                 `json:"mixed_files,omitempty"`
	AddedLines     int                 `json:"added_lines,omitempty"`
	RemovedLines   int                 `json:"removed_lines,omitempty"`
	Groups         webGitGroupSummary  `json:"groups"`
	LastCommit     string              `json:"last_commit,omitempty"`
	LastCommitMsg  string              `json:"last_commit_message,omitempty"`
	Error          string              `json:"error,omitempty"`
	Files          []webGitFileSummary `json:"files"`
}

type webLogSummary struct {
	RecentErrors      []string `json:"recent_errors"`
	RecentPermissions int      `json:"recent_permissions"`
	LastPermission    string   `json:"last_permission,omitempty"`
	LastHook          string   `json:"last_hook,omitempty"`
}

type webAgentGovernance struct {
	Mode                 string `json:"mode"`
	MaxAgents            int    `json:"max_agents"`
	MaxEvents            int    `json:"max_events"`
	MaxDurationSeconds   int    `json:"max_duration_seconds"`
	MaxToolCallsPerAgent int    `json:"max_tool_calls_per_agent"`
	ActiveAgents         int    `json:"active_agents"`
	SessionThreads       int    `json:"session_threads,omitempty"`
	RunningThreads       int    `json:"running_threads,omitempty"`
	PendingThreads       int    `json:"pending_threads,omitempty"`
	CurrentEvents        int    `json:"current_events,omitempty"`
	RemainingAgents      int    `json:"remaining_agents"`
	RemainingEvents      int    `json:"remaining_events"`
	Summary              string `json:"summary"`
	StopReason           string `json:"stop_reason,omitempty"`
}

type webCredentialSummary struct {
	Provider string `json:"provider"`
	EnvVar   string `json:"env_var,omitempty"`
	Source   string `json:"source"`
	Loaded   bool   `json:"loaded"`
	Message  string `json:"message"`
}

type webRuntimeLogEntry struct {
	Kind    string
	Message string
	At      time.Time
}

type webSessionRecommendationInfo struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Count     int32   `json:"count"`
	CreatedAt int64   `json:"created_at"`
	UpdatedAt int64   `json:"updated_at"`
	Score     float64 `json:"score"`
	Reason    string  `json:"reason,omitempty"`
}

type webWorkspaceTree struct {
	OK         bool                `json:"ok"`
	Root       string              `json:"root"`
	Entries    []webWorkspaceEntry `json:"entries"`
	EntryCount int                 `json:"entry_count"`
	Truncated  bool                `json:"truncated,omitempty"`
	Error      string              `json:"error,omitempty"`
}

type webWorkspaceEntry struct {
	Name       string              `json:"name"`
	Path       string              `json:"path"`
	Type       string              `json:"type"`
	Size       int64               `json:"size,omitempty"`
	ModifiedAt int64               `json:"modified_at,omitempty"`
	Children   []webWorkspaceEntry `json:"children,omitempty"`
	Truncated  bool                `json:"truncated,omitempty"`
}

type webWorkspaceFile struct {
	OK                bool     `json:"ok"`
	Path              string   `json:"path"`
	Name              string   `json:"name"`
	Size              int64    `json:"size"`
	Hash              string   `json:"hash,omitempty"`
	Lines             []string `json:"lines"`
	LineCount         int      `json:"line_count"`
	Content           string   `json:"content,omitempty"`
	CanEdit           bool     `json:"can_edit,omitempty"`
	EditBlockedReason string   `json:"edit_blocked_reason,omitempty"`
	Truncated         bool     `json:"truncated,omitempty"`
	Redacted          bool     `json:"redacted,omitempty"`
	Error             string   `json:"error,omitempty"`
}

type webWorkspaceSearch struct {
	OK        bool                       `json:"ok"`
	Query     string                     `json:"query"`
	Results   []webWorkspaceSearchResult `json:"results"`
	Count     int                        `json:"count"`
	Scanned   int                        `json:"scanned"`
	Truncated bool                       `json:"truncated,omitempty"`
	Error     string                     `json:"error,omitempty"`
}

type webWorkspaceSearchResult struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Line       int    `json:"line"`
	Preview    string `json:"preview"`
	Redacted   bool   `json:"redacted,omitempty"`
	ModifiedAt int64  `json:"modified_at,omitempty"`
}

type webWorkspaceOpenResponse struct {
	OK      bool   `json:"ok"`
	Path    string `json:"path"`
	Editor  string `json:"editor,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

type webWorkspaceSaveRequest struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	BaseHash string `json:"base_hash"`
}

type webWorkspaceSaveResponse struct {
	OK      bool   `json:"ok"`
	Path    string `json:"path"`
	Hash    string `json:"hash,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

type webGitDiffResponse struct {
	OK        bool                    `json:"ok"`
	Path      string                  `json:"path"`
	Source    string                  `json:"source"`
	Lines     []webPermissionDiffLine `json:"lines"`
	Added     int                     `json:"added,omitempty"`
	Removed   int                     `json:"removed,omitempty"`
	Truncated bool                    `json:"truncated,omitempty"`
	Redacted  bool                    `json:"redacted,omitempty"`
	Error     string                  `json:"error,omitempty"`
	Sources   []webGitDiffSource      `json:"sources,omitempty"`
	Compare   webGitDiffCompare       `json:"compare,omitempty"`
}

type webGitDiffSource struct {
	Source    string `json:"source"`
	Available bool   `json:"available"`
	Added     int    `json:"added,omitempty"`
	Removed   int    `json:"removed,omitempty"`
	Lines     int    `json:"lines,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	Redacted  bool   `json:"redacted,omitempty"`
	Error     string `json:"error,omitempty"`
}

type webGitDiffCompare struct {
	Available []webGitDiffSource `json:"available"`
	Summary   string             `json:"summary,omitempty"`
}

var reqCounter atomic.Int64

const (
	webRuntimeLogLimit            = 50
	webRuntimeLogMaxLen           = 240
	webTestFailureLimit           = 8
	webGitFileLimit               = 40
	webGitDiffLineLimit           = 80
	webWorkspaceMaxDepth          = 3
	webWorkspaceEntryLimit        = 180
	webWorkspaceDirEntryLimit     = 80
	webWorkspaceFileSizeLimit     = 160 * 1024
	webWorkspaceFileLineLimit     = 260
	webWorkspaceDiffLineLimit     = 220
	webWorkspaceSearchFileLimit   = 320
	webWorkspaceSearchResultLimit = 48
	webWorkspaceSearchLineLimit   = 260
	webHistoryTestLimit           = 12
	webHistoryDiagnosticLimit     = 24
)

var goTestPackageLineRE = regexp.MustCompile(`^(ok|FAIL|\?)\s+(\S+)(?:\s+([0-9.]+s|\[[^\]]+\]))?`)

var startWorkspaceEditorCommand = func(name string, args ...string) error {
	return exec.Command(name, args...).Start()
}

type webStartRequest struct {
	Message    string `json:"message"`
	SessionID  string `json:"session_id"`
	GoalID     string `json:"goal_id,omitempty"`
	GoalStepID string `json:"goal_step_id,omitempty"`
	Source     string `json:"source,omitempty"`
}


// securityHeaders adds basic security headers to every response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; worker-src 'self' blob: https://cdn.jsdelivr.net; connect-src 'self' https://cdn.jsdelivr.net")
		next.ServeHTTP(w, r)
	})
}

// apiToken returns the configured API token (empty if auth is disabled).
func apiToken() string {
	return strings.TrimSpace(os.Getenv("ALARIC_API_TOKEN"))
}

// isLocalhost returns true if the request originated from loopback.
func isLocalhost(r *http.Request) bool {
	host := r.Host
	if idx := strings.LastIndex(host, ":"); idx > 0 {
		host = host[:idx]
	}
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || host == ""
}

// checkAPIToken validates the request against the configured API token.
// Special paths (/ping, /, /favicon.ico) skip token validation.
func checkAPIToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := apiToken()
		if token == "" {
			// No token set: only accept localhost connections
			if isLocalhost(r) {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, "ALARIC_API_TOKEN not configured; refusing non-localhost connection", http.StatusForbidden)
			return
		}
		// Skip auth for static/frontend paths and health check
		if r.URL.Path == "/" || r.URL.Path == "/ping" || r.URL.Path == "/favicon.ico" {
			next.ServeHTTP(w, r)
			return
		}
		// Check Authorization header and ?token query param
		if r.Header.Get("Authorization") == "Bearer "+token || r.URL.Query().Get("token") == token {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}` + "\n"))
	})
}


// webFriendlyError returns a user-safe error message for HTTP responses.
// Internal details are logged; the client only sees a sanitized message.
func webFriendlyError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	// Scrub secrets before exposing
	msg = vault.ScrubSecrets(msg)
	// Classify common errors into user-friendly messages
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "api key") || strings.Contains(lower, "unauthorized") || strings.Contains(lower, "401") {
		return "认证失败，请检查 API Key 配置"
	}
	if strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline") {
		return "请求超时，请重试"
	}
	if strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") {
		return "网络连接失败，请检查网络配置"
	}
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}
	return msg
}

// NewTestHandler returns the web handler for testing without starting a server.
func NewTestHandler(a *App, cfg *config.Config) http.Handler {
	srv := &webServer{app: a, cfg: cfg, settings: loadSettings(cfg.WorkingDir)}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/start", srv.handleStart)
	mux.HandleFunc("/api/poll", srv.handlePoll)
	mux.HandleFunc("/api/stream", srv.handleStream)
	mux.HandleFunc("/api/terminal", srv.handleTerminal)
	mux.HandleFunc("/api/abort", srv.handleAbort)
	mux.HandleFunc("/api/permission", srv.handlePermission)
	mux.HandleFunc("/api/sessions", srv.handleSessions)
	mux.HandleFunc("/api/session/recommend", srv.handleSessionRecommend)
	mux.HandleFunc("/api/session", srv.handleSession)
	mux.HandleFunc("/api/session/events", srv.handleSessionEvents)
	mux.HandleFunc("/api/session/new", srv.handleNewSession)
	mux.HandleFunc("/api/agent/threads", srv.handleAgentThreads)
	mux.HandleFunc("/api/agent/abort", srv.handleAgentAbort)
	mux.HandleFunc("/api/agent/run", srv.handleAgentRun)
	mux.HandleFunc("/api/agent/artifact", srv.handleAgentArtifact)
	mux.HandleFunc("/api/review/diff", srv.handleReviewDiff)
	mux.HandleFunc("/api/review/apply", srv.handleReviewApply)
	mux.HandleFunc("/api/review/discard", srv.handleReviewDiscard)
	mux.HandleFunc("/api/git/branch", srv.handleGitBranch)
	mux.HandleFunc("/api/git/commit", srv.handleGitCommit)
	mux.HandleFunc("/api/git/pr", srv.handleGitPR)
	mux.HandleFunc("/api/automations", srv.handleAutomations)
	mux.HandleFunc("/api/automation", srv.handleAutomation)
	mux.HandleFunc("/api/hooks/github", srv.handleGitHubHook)
	mux.HandleFunc("/api/environment/profiles", srv.handleEnvProfiles)
	mux.HandleFunc("/api/environment/profile", srv.handleEnvProfileSave)
	mux.HandleFunc("/api/environment/active", srv.handleEnvActive)
	mux.HandleFunc("/api/environment/activate", srv.handleEnvActivate)
	mux.HandleFunc("/api/vault/entries", srv.handleVaultEntries)
	mux.HandleFunc("/api/vault/health", srv.handleVaultHealth)
	mux.HandleFunc("/api/status", srv.handleStatus)
	mux.HandleFunc("/api/goal/step", srv.handleGoalStep)
	mux.HandleFunc("/api/goal/scheduler", srv.handleGoalScheduler)
	mux.HandleFunc("/api/goal/outcome", srv.handleGoalOutcome)
	mux.HandleFunc("/api/goal/evaluate", srv.handleGoalEvaluate)
	mux.HandleFunc("/api/workspace/tree", srv.handleWorkspaceTree)
	mux.HandleFunc("/api/workspace/file", srv.handleWorkspaceFile)
	mux.HandleFunc("/api/workspace/search", srv.handleWorkspaceSearch)
	mux.HandleFunc("/api/workspace/open", srv.handleWorkspaceOpen)
	mux.HandleFunc("/api/workspace/save", srv.handleWorkspaceSave)
	mux.HandleFunc("/api/git/diff", srv.handleGitDiff)
	mux.HandleFunc("/api/usage", srv.handleUsage)
	mux.HandleFunc("/api/search", srv.handleSearch)
	mux.HandleFunc("/api/session/title", srv.handleSessionTitle)
	mux.HandleFunc("/api/settings", srv.handleSettings)
	mux.HandleFunc("/api/chronicle", srv.handleChronicle)
	mux.HandleFunc("/api/chronicle/generate", srv.handleChronicleGenerate)
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type", "text/plain"); w.Write([]byte("ok")) })
	mux.HandleFunc("/", srv.handleIndex)
	return checkAPIToken(securityHeaders(mux))
}

func RunWeb(ctx context.Context, a *App, cfg *config.Config) error {
	mux := NewTestHandler(a, cfg)

	addr := webListenAddr()
	fmt.Printf("Alaric Web: %s\n", webDisplayURL(addr))

		handler := mux
		server := &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       60 * time.Second,
			WriteTimeout:      120 * time.Second,
			IdleTimeout:       120 * time.Second,
		}

	go func() {
		<-ctx.Done()
		server.Close()
	}()

	return server.ListenAndServe()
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

func (s *webServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Serve SPA: try embedded/development frontend first, fall back to inline chatPage
	fs := frontendFS()
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || path == "/" {
		path = "index.html"
	}
	f, err := fs.Open(path)
	if err == nil {
		defer f.Close()
		// Detect content type from extension
		ct := "application/octet-stream"
		switch {
		case strings.HasSuffix(path, ".html"):
			ct = "text/html; charset=utf-8"
		case strings.HasSuffix(path, ".js"):
			ct = "application/javascript"
		case strings.HasSuffix(path, ".css"):
			ct = "text/css"
		case strings.HasSuffix(path, ".svg"):
			ct = "image/svg+xml"
		case strings.HasSuffix(path, ".png"):
			ct = "image/png"
		case strings.HasSuffix(path, ".ico"):
			ct = "image/x-icon"
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		io.Copy(w, f)
		return
	}
	// SPA fallback: serve index.html for all routes
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		f, err := fs.Open("index.html")
		if err == nil {
			defer f.Close()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			io.Copy(w, f)
			return
		}
	}
	// Ultimate fallback
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	io.WriteString(w, chatPage)
}

func (s *webServer) handleSessions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	type sessInfo struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Count     int32  `json:"count"`
		CreatedAt int64  `json:"created_at"`
		UpdatedAt int64  `json:"updated_at"`
	}
	var list []sessInfo
	if s.app != nil && s.app.DB != nil {
		sessions, err := s.app.DB.ListSessions()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, sess := range sessions {
			list = append(list, sessInfo{
				ID:        sess.ID,
				Title:     sess.Title,
				Count:     sess.MessageCount,
				CreatedAt: sess.CreatedAt.Unix(),
				UpdatedAt: sess.UpdatedAt.Unix(),
			})
		}
		json.NewEncoder(w).Encode(list)
		return
	}
	s.sessions.Range(func(key, val any) bool {
		ws, ok := val.(*webSession)
		if !ok {
			return true
		}
		ws.mu.Lock()
		count := int32(len(ws.messages))
		ws.mu.Unlock()
		id, _ := key.(string)
		list = append(list, sessInfo{ID: id, Title: id, Count: count})
		return true
	})
	json.NewEncoder(w).Encode(list)
}

func (s *webServer) handleSessionRecommend(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	currentID := strings.TrimSpace(r.URL.Query().Get("current_session_id"))
	limit := 5
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 10 {
		limit = 10
	}
	if s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.SessionRecommend == nil {
		json.NewEncoder(w).Encode([]webSessionRecommendationInfo{})
		return
	}
	recs, err := s.app.CommandServices.SessionRecommend(query, currentID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := make([]webSessionRecommendationInfo, 0, len(recs))
	for _, rec := range recs {
		out = append(out, webSessionRecommendationInfo{
			ID:        rec.Session.ID,
			Title:     rec.Session.Title,
			Count:     rec.Session.MessageCount,
			CreatedAt: rec.Session.CreatedAt.Unix(),
			UpdatedAt: rec.Session.UpdatedAt.Unix(),
			Score:     rec.Score,
			Reason:    rec.Reason,
		})
	}
	json.NewEncoder(w).Encode(out)
}

func (s *webServer) handleNewSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04"))
	}

	type resp struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Count     int32  `json:"count"`
		CreatedAt int64  `json:"created_at"`
		UpdatedAt int64  `json:"updated_at"`
	}
	if s.app != nil && s.app.DB != nil {
		sess, err := s.app.DB.CreateSession(nil, title)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.getSession(sess.ID)
		json.NewEncoder(w).Encode(resp{
			ID:        sess.ID,
			Title:     sess.Title,
			Count:     sess.MessageCount,
			CreatedAt: sess.CreatedAt.Unix(),
			UpdatedAt: sess.UpdatedAt.Unix(),
		})
		return
	}

	id := fmt.Sprintf("web_%d", reqCounter.Add(1))
	s.sessions.Store(id, &webSession{permissionAllows: make(map[string]struct{})})
	now := time.Now().Unix()
	json.NewEncoder(w).Encode(resp{ID: id, Title: title, CreatedAt: now, UpdatedAt: now})
}

func (s *webServer) handleSessionEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "session_id required"})
		return
	}
	var after int64
	if v := r.URL.Query().Get("after"); v != "" {
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			after = n
		}
	}
	limitStr := strings.TrimSpace(r.URL.Query().Get("limit"))
	limit := 50
	if limitStr != "" {
		if n, err := strconv.Atoi(limitStr); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	if s.app == nil || s.app.DB == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	events, err := s.app.DB.ReadEventsFrom(sessionID, after, limit)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if events == nil {
		events = []types.SessionEvent{}
	}
	var latestPos int64
	if len(events) > 0 {
		latestPos = events[len(events)-1].Position
	} else {
		latestPos = after
	}
	json.NewEncoder(w).Encode(map[string]any{
		"ok":              true,
		"events":          events,
		"latest_position": latestPos,
	})
}

func (s *webServer) handleAgentThreads(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "session_id required"})
		return
	}
	if s.app == nil || s.app.DB == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	threads, err := s.app.DB.ListAgentThreads(sessionID)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if threads == nil {
		threads = []types.AgentThread{}
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "threads": threads, "governance": s.agentGovernanceForSession(sessionID)})
}

func (s *webServer) handleAgentAbort(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type req struct {
		ThreadID      string `json:"thread_id"`
		SessionID     string `json:"session_id,omitempty"`
		AgentThreadID string `json:"agent_thread_id,omitempty"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	body.ThreadID = strings.TrimSpace(body.ThreadID)
	body.SessionID = strings.TrimSpace(body.SessionID)
	body.AgentThreadID = strings.TrimSpace(body.AgentThreadID)
	if body.ThreadID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "thread_id required"})
		return
	}
	if s.app == nil || s.app.DB == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	thread, _ := s.app.DB.GetAgentThread(body.ThreadID)
	if err := s.app.DB.UpdateAgentThreadStatus(body.ThreadID, types.AgentThreadAborted, "", "用户手动中断"); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	sessionID := body.SessionID
	agentThreadID := body.AgentThreadID
	if thread != nil {
		if sessionID == "" {
			sessionID = thread.SessionID
		}
		if agentThreadID == "" {
			agentThreadID = thread.ThreadID
		}
	}
	summary := s.appendAgentAbortEvent(sessionID, agentThreadID, "用户手动中断")
	resp := map[string]any{"ok": true, "action": "aborted", "thread_id": body.ThreadID}
	if summary != "" {
		resp["summary"] = summary
	}
	json.NewEncoder(w).Encode(resp)
}

func (s *webServer) appendAgentAbortEvent(sessionID, threadID, reason string) string {
	if s == nil || s.app == nil || s.app.DB == nil || strings.TrimSpace(sessionID) == "" {
		return ""
	}
	maxToolCalls := 0
	if s.cfg != nil {
		maxToolCalls = s.cfg.MaxToolCallsPerTurn
	}
	if s.app.Config != nil && s.app.Config.MaxToolCallsPerTurn > 0 {
		maxToolCalls = s.app.Config.MaxToolCallsPerTurn
	}
	policy := agent.DefaultGovernancePolicy(maxToolCalls)
	summary := policy.FailureSummary(reason)
	if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		ThreadID:  threadID,
		Type:      types.SessionEventSessionStatus,
		Data: map[string]any{
			"status":          string(types.AgentThreadAborted),
			"reason":          reason,
			"failure_summary": summary,
			"governance":      s.agentGovernanceForSession(sessionID),
		},
	}); err != nil {
		log.Printf("[web] record abort event failed: %v", err)
	}
	return summary
}

func (s *webServer) handleAgentRun(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type reqBody struct {
		SessionID string   `json:"session_id"`
		Task      string   `json:"task"`
		Roles     []string `json:"roles,omitempty"`
		DryRun    bool     `json:"dry_run,omitempty"`
	}
	var body reqBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	body.SessionID = strings.TrimSpace(body.SessionID)
	body.Task = strings.TrimSpace(body.Task)
	if body.Task == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "task required"})
		return
	}
	if len(body.Roles) == 0 {
		body.Roles = []string{"worker", "reviewer"}
	}
	if s.app == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "app not available"})
		return
	}

	governance := s.agentGovernanceForSession(body.SessionID)

	if err := agent.DefaultGovernancePolicy(s.maxToolCallsPerTurn()).Validate(agent.GovernanceRequest{
		AgentCount:        governance.ActiveAgents + len(body.Roles),
		ToolCallsPerAgent: s.maxToolCallsPerTurn(),
	}); err != nil {
		json.NewEncoder(w).Encode(map[string]any{
			"ok":         false,
			"error":      err.Error(),
			"governance": governance,
		})
		return
	}

	if body.DryRun {
		json.NewEncoder(w).Encode(map[string]any{
			"ok":         true,
			"dry_run":    true,
			"governance": governance,
		})
		return
	}

	defaultProvider, err := s.app.MultiProvider.Default()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}

	allTools := s.app.AllTools()
	if body.SessionID == "" {
		body.SessionID, _ = s.ensureWebSession("")
	} else {
		body.SessionID, _ = s.ensureWebSession(body.SessionID)
	}

	maxTurns := 2
	maxToolCalls := s.maxToolCallsPerTurn()
	permMode := types.ModeDefault
	if s.cfg != nil {
		permMode = s.cfg.PermissionMode
		if s.cfg.MaxTurns > 0 {
			maxTurns = s.cfg.MaxTurns
		}
	}
	permChecker := s.app.PermissionEngine

	// 检查是否包含 coordinator — 走串行编排链路
	hasCoordinator := false
	for _, role := range body.Roles {
		if role == "coordinator" {
			hasCoordinator = true
			break
		}
	}

	if hasCoordinator {
		// 串行链路: coordinator → workers → reviewer，后台 goroutine 执行
		parentThreadID := fmt.Sprintf("run-%s", uuid.New().String()[:8])
		if s.app.DB != nil {
			s.app.DB.AppendSessionEvent(&types.SessionEvent{
				SessionID: body.SessionID,
				ThreadID:  parentThreadID,
				Type:      types.SessionEventSessionStatus,
				Data: map[string]any{
					"status":     "running",
					"task":       body.Task,
					"roles":      body.Roles,
					"mode":       "sequential",
					"governance": governance,
				},
			})
		}
		go func(sessionID, parentID string) {
			run := s.app.AgentOrchestrator.RunSequential(
				defaultProvider, allTools, sessionID, body.Task,
				maxTurns, maxToolCalls, permMode, permChecker,
			)
			// 收集所有结果并写入摘要事件
			var allResults []agent.AgentResult
			if run.Coordinator != nil {
				allResults = append(allResults, *run.Coordinator)
			}
			allResults = append(allResults, run.Workers...)
			if run.Reviewer != nil {
				allResults = append(allResults, *run.Reviewer)
			}
			runResult := &agent.RunResult{
				SessionID:      sessionID,
				ParentThreadID: parentID,
				Tasks:          []string{body.Task},
				Profiles:       body.Roles,
				Results:        allResults,
			}
			summary := agent.BuildRunSummary(runResult)
			if s.app.DB != nil {
				s.app.DB.AppendSessionEvent(&types.SessionEvent{
					SessionID: sessionID,
					ThreadID:  parentID,
					Type:      types.SessionEventSessionStatus,
					Data: map[string]any{
						"status":          "completed",
						"summary":         summary,
						"mode":            "sequential",
						"agent_count":     len(allResults),
						"governance":      governance,
						"completed_count": countResultsByStatus(allResults, types.AgentThreadCompleted),
						"failed_count":    countResultsByStatus(allResults, types.AgentThreadFailed),
						"stopped_count":   countResultsByStatus(allResults, types.AgentThreadStopped) + countResultsByStatus(allResults, types.AgentThreadAborted),
					},
				})
			}
		}(body.SessionID, parentThreadID)

		resp := map[string]any{
			"ok":         true,
			"session_id": body.SessionID,
			"thread_id":  parentThreadID,
			"mode":       "sequential",
			"governance": governance,
		}
		json.NewEncoder(w).Encode(resp)
		return
	}

	// 原有并行 fan-out 链路（无 coordinator 时）
	tasks := make([]string, len(body.Roles))
	for i, role := range body.Roles {
		switch role {
		case "reviewer":
			tasks[i] = "审查以下任务的执行结果:" + body.Task
		default:
			tasks[i] = "执行以下任务:" + body.Task
		}
	}
	parentThreadID := fmt.Sprintf("run-%s", uuid.New().String()[:8])
	states, threads, runErr := s.app.AgentOrchestrator.SpawnParallel(
		defaultProvider, allTools, body.SessionID, parentThreadID,
		tasks, body.Roles,
		maxTurns, maxToolCalls, permMode, permChecker,
	)

	if s.app.DB != nil {
		if _, err := s.app.DB.AppendSessionEvent(&types.SessionEvent{
			SessionID: body.SessionID,
			ThreadID:  parentThreadID,
			Type:      types.SessionEventSessionStatus,
			Data: map[string]any{
				"status":      "running",
				"task":        body.Task,
				"roles":       body.Roles,
				"agent_count": len(states),
				"governance":  governance,
			},
		}); err != nil {
		log.Printf("[web] record agent run event failed: %v", err)
	}

		// 后台收集器：等待所有子线程完成后写入摘要事件
		go func(sessionID, parentID string, task string, roles []string, sts []*agent.State, gov webAgentGovernance) {
			collectPolicy := agent.DefaultGovernancePolicy(maxToolCalls)
			collectTimeout := time.Duration(collectPolicy.MaxDurationSeconds) * time.Second
			deadline := time.Now().Add(collectTimeout)
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()

			threadIDs := make(map[string]bool)
			for _, st := range sts {
				if st != nil {
					threadIDs[st.ThreadID] = true
				}
			}

			var results []agent.AgentResult
			for {
				select {
				case <-ticker.C:
					allDone := true
					allThreads, listErr := s.app.DB.ListAgentThreads(sessionID)
					if listErr == nil {
						for tid := range threadIDs {
							var found *types.AgentThread
							for i := range allThreads {
								if allThreads[i].ThreadID == tid {
									found = &allThreads[i]
									break
								}
							}
							if found == nil || found.Status == types.AgentThreadPending || found.Status == types.AgentThreadRunning {
								allDone = false
								break
							}
						}
					}
					if allDone {
						allThreads, _ := s.app.DB.ListAgentThreads(sessionID)
						for tid := range threadIDs {
							for i := range allThreads {
								if allThreads[i].ThreadID == tid {
									th := allThreads[i]
									ar := agent.AgentResult{
										ThreadID:  th.ThreadID,
										AgentName: th.AgentName,
										AgentRole: th.AgentRole,
										Status:    th.Status,
										Summary:   th.ResultSummary,
										Error:     th.ErrorMessage,
									}
									if th.Status == types.AgentThreadStopped {
										ar.Timeout = true
									}
									results = append(results, ar)
									break
								}
							}
						}
						runResult := &agent.RunResult{
							SessionID:      sessionID,
							ParentThreadID: parentID,
							Tasks:          []string{task},
							Profiles:       roles,
							Results:        results,
						}
						summary := agent.BuildRunSummary(runResult)
						s.app.DB.AppendSessionEvent(&types.SessionEvent{
							SessionID: sessionID,
							ThreadID:  parentID,
							Type:      types.SessionEventSessionStatus,
							Data: map[string]any{
								"status":          "completed",
								"summary":         summary,
								"agent_count":     len(results),
								"governance":      gov,
								"completed_count": countResultsByStatus(results, types.AgentThreadCompleted),
								"failed_count":    countResultsByStatus(results, types.AgentThreadFailed),
								"stopped_count":   countResultsByStatus(results, types.AgentThreadStopped) + countResultsByStatus(results, types.AgentThreadAborted),
							},
						})
						return
					}
					if time.Now().After(deadline) {
						allThreads, _ := s.app.DB.ListAgentThreads(sessionID)
						for tid := range threadIDs {
							for i := range allThreads {
								if allThreads[i].ThreadID == tid {
									th := allThreads[i]
									ar := agent.AgentResult{
										ThreadID:  th.ThreadID,
										AgentName: th.AgentName,
										AgentRole: th.AgentRole,
										Status:    th.Status,
										Summary:   th.ResultSummary,
										Error:     th.ErrorMessage,
									}
									if th.Status == types.AgentThreadPending || th.Status == types.AgentThreadRunning {
										ar.Status = types.AgentThreadStopped
										ar.Error = "收集超时，Agent 状态未确定"
									}
									results = append(results, ar)
									break
								}
							}
						}
						runResult := &agent.RunResult{
							SessionID:      sessionID,
							ParentThreadID: parentID,
							Tasks:          []string{task},
							Profiles:       roles,
							Results:        results,
							Timeout:        true,
						}
						summary := agent.BuildRunSummary(runResult)
						s.app.DB.AppendSessionEvent(&types.SessionEvent{
							SessionID: sessionID,
							ThreadID:  parentID,
							Type:      types.SessionEventSessionStatus,
							Data: map[string]any{
								"status":          "timeout",
								"summary":         summary,
								"agent_count":     len(results),
								"governance":      gov,
								"completed_count": countResultsByStatus(results, types.AgentThreadCompleted),
								"failed_count":    countResultsByStatus(results, types.AgentThreadFailed),
								"stopped_count":   countResultsByStatus(results, types.AgentThreadStopped) + countResultsByStatus(results, types.AgentThreadAborted),
							},
						})
						return
					}
				}
			}
		}(body.SessionID, parentThreadID, body.Task, body.Roles, states, governance)
	}

	resp := map[string]any{
		"ok":          true,
		"session_id":  body.SessionID,
		"thread_id":   parentThreadID,
		"agent_count": len(states),
		"governance":  governance,
	}
	if runErr != nil {
		resp["error"] = runErr.Error()
	}

	type threadSummary struct {
		ThreadID  string `json:"thread_id"`
		AgentName string `json:"agent_name"`
		AgentRole string `json:"agent_role"`
		Status    string `json:"status"`
	}
	ts := make([]threadSummary, 0, len(threads))
	for _, th := range threads {
		if th == nil {
			continue
		}
		ts = append(ts, threadSummary{
			ThreadID:  th.ThreadID,
			AgentName: th.AgentName,
			AgentRole: th.AgentRole,
			Status:    string(th.Status),
		})
	}
	resp["threads"] = ts
	json.NewEncoder(w).Encode(resp)
}

func (s *webServer) handleEnvProfiles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.app == nil || s.app.DB == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	profiles, err := s.app.DB.ListEnvironmentProfiles()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if profiles == nil {
		profiles = []types.EnvironmentProfile{}
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "profiles": profiles})
}

func (s *webServer) handleEnvProfileSave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var p types.EnvironmentProfile
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	if p.Name == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "name required"})
		return
	}
	if p.WorkingDir == "" {
		p.WorkingDir = "."
	}
	if p.SandboxLevel == "" {
		p.SandboxLevel = types.SandboxLevelPlatform
	}
	if s.app == nil || s.app.DB == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	if err := s.app.DB.SaveEnvironmentProfile(&p); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": p.ID})
}

func (s *webServer) handleEnvActive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.app == nil || s.app.DB == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	profile, err := s.app.DB.GetActiveEnvironmentProfile()
	if err != nil || profile == nil {
		defaultP := sandbox.DefaultEnvironmentProfile(".")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "profile": defaultP, "default": true})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "profile": profile})
}

func (s *webServer) handleEnvActivate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type req struct {
		ProfileID string `json:"profile_id"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	if body.ProfileID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "profile_id required"})
		return
	}
	if s.app == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "app not available"})
		return
	}
	if err := s.app.ApplyEnvironmentProfile(body.ProfileID); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "profile_id": body.ProfileID})
}

func (s *webServer) handleVaultEntries(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s.app == nil || s.app.Vault == nil {
		json.NewEncoder(w).Encode(map[string]any{"entries": []any{}})
		return
	}
	entries := s.app.Vault.ResolveAll()
	json.NewEncoder(w).Encode(map[string]any{"entries": entries})
}

func (s *webServer) handleVaultHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s.app == nil || s.app.Vault == nil {
		json.NewEncoder(w).Encode(map[string]any{
			"total": 0, "loaded": 0, "missing": 0, "not_needed": 0,
		})
		return
	}
	health := s.app.Vault.Health()
	json.NewEncoder(w).Encode(health)
}

func (s *webServer) handleSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}

	// DELETE — remove session and its messages
	if r.Method == "DELETE" {
		if s.app == nil || s.app.DB == nil {
			json.NewEncoder(w).Encode(map[string]string{"error": "db not available"})
			return
		}
		if err := s.app.DB.DeleteSession(id); err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	type resp struct {
		ID        string                  `json:"id"`
		Title     string                  `json:"title"`
		Count     int32                   `json:"count"`
		CreatedAt int64                   `json:"created_at"`
		UpdatedAt int64                   `json:"updated_at"`
		Messages  []webSessionMessageInfo `json:"messages"`
	}

	if s.app != nil && s.app.DB != nil {
		sess, err := s.app.DB.GetSession(id)
		if err != nil {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		messages, err := s.app.DB.GetMessages(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out := resp{
			ID:        sess.ID,
			Title:     sess.Title,
			Count:     sess.MessageCount,
			CreatedAt: sess.CreatedAt.Unix(),
			UpdatedAt: sess.UpdatedAt.Unix(),
			Messages:  webMessageInfos(messages),
		}
		ws := s.getSession(id)
		ws.mu.Lock()
		ws.messages = append([]types.Message(nil), messages...)
		ws.mu.Unlock()
		json.NewEncoder(w).Encode(out)
		return
	}

	ws := s.getSession(id)
	ws.mu.Lock()
	messages := append([]types.Message(nil), ws.messages...)
	ws.mu.Unlock()
	json.NewEncoder(w).Encode(resp{ID: id, Title: id, Count: int32(len(messages)), Messages: webMessageInfos(messages)})
}

func webMessageInfos(messages []types.Message) []webSessionMessageInfo {
	out := make([]webSessionMessageInfo, 0, len(messages))
	for _, msg := range messages {
		createdAt := int64(0)
		if !msg.CreatedAt.IsZero() {
			createdAt = msg.CreatedAt.Unix()
		}
		info := webSessionMessageInfo{
			ID:        msg.ID,
			Role:      string(msg.Role),
			CreatedAt: createdAt,
		}
		// Extract tool info from parts
		for _, part := range msg.Parts {
			switch p := part.(type) {
			case types.TextContent:
				info.Content = p.Text
			case types.ToolCall:
				info.Role = "tool"
				info.ToolName = p.Name
				info.ToolInput = string(p.Input)
			case types.ToolResult:
				info.Role = "tool_result"
				info.Content = p.Content
				info.IsError = p.IsError
			}
		}
		// Only skip truly empty messages (no content and no tool info)
		if info.Content == "" && info.ToolName == "" {
			continue
		}
		out = append(out, info)
	}
	return out
}

func webMessageText(msg types.Message) string {
	var sb strings.Builder
	for _, part := range msg.Parts {
		switch p := part.(type) {
		case types.TextContent:
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString(p.Text)
		case types.ToolResult:
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			if p.IsError {
				sb.WriteString("Error: ")
			}
			sb.WriteString(p.Content)
		}
	}
	return sb.String()
}

func webGitSummaryFor(workingDir string) webGitSummary {
	out := webGitSummary{Branch: "unknown", Files: []webGitFileSummary{}}
	if strings.TrimSpace(workingDir) == "" {
		out.Error = "working directory unavailable"
		return out
	}
	branch, err := runGitSummaryCommand(workingDir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		if fallback, fallbackErr := runGitSummaryCommand(workingDir, "symbolic-ref", "--short", "HEAD"); fallbackErr == nil {
			branch = fallback
		} else {
			out.Error = err.Error()
		}
	}
	out.Branch = strings.TrimSpace(branch)
	if out.Branch == "" {
		out.Branch = "unknown"
	}
	if status, err := runGitSummaryCommand(workingDir, "status", "--porcelain"); err == nil {
		out.Files = parseWebGitStatus(status)
		if diff, err := runGitSummaryCommand(workingDir, "diff", "--no-ext-diff", "--unified=3"); err == nil {
			safeDiff, _ := webSafeContent(diff)
			attachWebGitDiff(out.Files, safeDiff)
		}
		if stagedDiff, err := runGitSummaryCommand(workingDir, "diff", "--cached", "--no-ext-diff", "--unified=3"); err == nil {
			safeDiff, _ := webSafeContent(stagedDiff)
			attachWebGitDiff(out.Files, safeDiff)
		}
		finalizeWebGitSummary(&out)
	} else {
		out.Error = err.Error()
		return out
	}
	if commit, err := runGitSummaryCommand(workingDir, "log", "-1", "--pretty=format:%h%x00%s"); err == nil {
		parts := strings.SplitN(commit, "\x00", 2)
		out.LastCommit = strings.TrimSpace(parts[0])
		if len(parts) > 1 {
			out.LastCommitMsg = strings.TrimSpace(parts[1])
		}
	}
	return out
}

func parseWebGitStatus(status string) []webGitFileSummary {
	files := []webGitFileSummary{}
	for _, line := range strings.Split(status, "\n") {
		if len(line) < 3 {
			continue
		}
		path := strings.TrimSpace(line[3:])
		if idx := strings.LastIndex(path, " -> "); idx >= 0 {
			path = strings.TrimSpace(path[idx+4:])
		}
		if path == "" {
			continue
		}
		if webWorkspaceSkipRel(path) {
			continue
		}
		item := webGitFileSummary{Path: path}
		if line[0] != ' ' && line[0] != '?' {
			item.Staged = gitStatusName(line[0])
		}
		if line[1] != ' ' || line[0] == '?' {
			if line[0] == '?' {
				item.Unstaged = "untracked"
			} else {
				item.Unstaged = gitStatusName(line[1])
			}
		}
		item.Group = webGitFileGroup(item)
		files = append(files, item)
		if len(files) >= webGitFileLimit {
			break
		}
	}
	return files
}

func webGitFileGroup(file webGitFileSummary) string {
	switch {
	case file.Unstaged == "untracked":
		return "untracked"
	case file.Staged != "" && file.Unstaged != "":
		return "mixed"
	case file.Staged != "":
		return "staged"
	case file.Unstaged != "":
		return "unstaged"
	default:
		return "changed"
	}
}

func finalizeWebGitSummary(out *webGitSummary) {
	if out == nil {
		return
	}
	out.DirtyFiles = len(out.Files)
	out.StagedFiles = 0
	out.UnstagedFiles = 0
	out.UntrackedFiles = 0
	out.MixedFiles = 0
	out.AddedLines = 0
	out.RemovedLines = 0
	out.Groups = webGitGroupSummary{}
	for i := range out.Files {
		file := &out.Files[i]
		if file.Group == "" {
			file.Group = webGitFileGroup(*file)
		}
		if file.Staged != "" {
			out.StagedFiles++
		}
		if file.Unstaged != "" {
			out.UnstagedFiles++
		}
		switch file.Group {
		case "staged":
			out.Groups.Staged++
		case "unstaged":
			out.Groups.Unstaged++
		case "untracked":
			out.Groups.Untracked++
			out.UntrackedFiles++
		case "mixed":
			out.Groups.Mixed++
			out.MixedFiles++
		}
		out.AddedLines += file.Added
		out.RemovedLines += file.Removed
	}
}

func gitStatusName(b byte) string {
	switch b {
	case 'M':
		return "modified"
	case 'A':
		return "added"
	case 'D':
		return "deleted"
	case 'R':
		return "renamed"
	case 'C':
		return "copied"
	case 'U':
		return "unmerged"
	case '?':
		return "untracked"
	}
	if b == 0 || b == ' ' {
		return ""
	}
	return string(b)
}

func attachWebGitDiff(files []webGitFileSummary, diff string) {
	if len(files) == 0 || strings.TrimSpace(diff) == "" {
		return
	}
	index := make(map[string]int, len(files))
	for i, file := range files {
		index[file.Path] = i
	}
	var current string
	for _, raw := range strings.Split(diff, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.HasPrefix(line, "diff --git ") {
			current = ""
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				current = strings.TrimPrefix(parts[3], "b/")
			}
			continue
		}
		if strings.HasPrefix(line, "+++ b/") {
			current = strings.TrimPrefix(line, "+++ b/")
			continue
		}
		if strings.HasPrefix(line, "--- a/") && current == "" {
			current = strings.TrimPrefix(line, "--- a/")
			continue
		}
		if current == "" || strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---") {
			continue
		}
		pos, ok := index[current]
		if !ok {
			continue
		}
		kind := "context"
		text := line
		switch {
		case strings.HasPrefix(line, "+"):
			kind = "add"
			text = strings.TrimPrefix(line, "+")
			files[pos].Added++
		case strings.HasPrefix(line, "-"):
			kind = "remove"
			text = strings.TrimPrefix(line, "-")
			files[pos].Removed++
		case strings.HasPrefix(line, "@@"):
			text = line
		case strings.HasPrefix(line, " "):
			text = strings.TrimPrefix(line, " ")
		}
		if len(files[pos].Lines) >= webGitDiffLineLimit {
			files[pos].Truncated = true
			continue
		}
		files[pos].Lines = append(files[pos].Lines, webPermissionDiffLine{Type: kind, Text: text})
	}
}

func runGitSummaryCommand(workingDir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = workingDir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *webServer) webWorkingDir() string {
	if s != nil && s.app != nil && s.app.CommandServices != nil && strings.TrimSpace(s.app.CommandServices.WorkingDir) != "" {
		return s.app.CommandServices.WorkingDir
	}
	if s != nil && s.cfg != nil && strings.TrimSpace(s.cfg.WorkingDir) != "" {
		return s.cfg.WorkingDir
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}

func (s *webServer) handleWorkspaceTree(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root := s.webWorkingDir()
	out := webWorkspaceTree{Root: root, Entries: []webWorkspaceEntry{}}
	if strings.TrimSpace(root) == "" {
		out.Error = "working directory unavailable"
		json.NewEncoder(w).Encode(out)
		return
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	count := 0
	entries, truncated := webWorkspaceEntries(absRoot, "", 0, &count)
	out.OK = true
	out.Root = absRoot
	out.Entries = entries
	out.EntryCount = count
	out.Truncated = truncated || count >= webWorkspaceEntryLimit
	json.NewEncoder(w).Encode(out)
}

func (s *webServer) handleWorkspaceFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root := s.webWorkingDir()
	abs, rel, err := safeWorkspaceRelPath(root, r.URL.Query().Get("path"))
	out := webWorkspaceFile{Path: rel, Lines: []string{}}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	info, err := os.Stat(abs)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	out.Name = info.Name()
	out.Size = info.Size()
	if info.IsDir() {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = "directories cannot be previewed"
		json.NewEncoder(w).Encode(out)
		return
	}
	if webWorkspaceSkipRel(rel) || webWorkspaceSkipName(info.Name()) || info.Size() > webWorkspaceFileSizeLimit {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "file is blocked from Web preview"
		json.NewEncoder(w).Encode(out)
		return
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	if webWorkspaceIsBinary(data) {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "binary files cannot be previewed"
		json.NewEncoder(w).Encode(out)
		return
	}
	text, redacted := webSafeContent(string(data))
	lines, truncated := webPreviewLines(text, webWorkspaceFileLineLimit)
	canEdit := !redacted && !truncated
	out.OK = true
	out.Path = rel
	out.Name = info.Name()
	out.Hash = webWorkspaceContentHash(data)
	out.Lines = lines
	out.LineCount = len(lines)
	out.Truncated = truncated
	out.Redacted = redacted
	out.CanEdit = canEdit
	if canEdit {
		out.Content = string(data)
	} else if redacted {
		out.EditBlockedReason = "预览已脱敏，请用本地编辑器修改"
	} else if truncated {
		out.EditBlockedReason = "文件过长或行过长，请用本地编辑器修改"
	}
	json.NewEncoder(w).Encode(out)
}

func (s *webServer) handleWorkspaceSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root := s.webWorkingDir()
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	out := webWorkspaceSearch{Query: query, Results: []webWorkspaceSearchResult{}}
	if query == "" {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = "query is required"
		json.NewEncoder(w).Encode(out)
		return
	}
	if len([]rune(query)) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = "query must be at least 2 characters"
		json.NewEncoder(w).Encode(out)
		return
	}
	absRoot, err := filepath.Abs(root)
	if err != nil || strings.TrimSpace(root) == "" {
		w.WriteHeader(http.StatusBadRequest)
		if err != nil {
			out.Error = err.Error()
		} else {
			out.Error = "working directory unavailable"
		}
		json.NewEncoder(w).Encode(out)
		return
	}
	out.Results, out.Scanned, out.Truncated = webWorkspaceSearchFiles(absRoot, query)
	out.OK = true
	out.Count = len(out.Results)
	json.NewEncoder(w).Encode(out)
}

func (s *webServer) handleWorkspaceOpen(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type request struct {
		Path string `json:"path"`
	}
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	root := s.webWorkingDir()
	abs, rel, err := safeWorkspaceRelPath(root, req.Path)
	out := webWorkspaceOpenResponse{Path: rel}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	if err := webWorkspaceOpenAllowed(abs, rel); err != nil {
		w.WriteHeader(http.StatusForbidden)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	editor, err := openWorkspacePath(abs)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	out.OK = true
	out.Path = rel
	out.Editor = editor
	out.Message = "Opened " + rel
	json.NewEncoder(w).Encode(out)
}

func (s *webServer) handleWorkspaceSave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req webWorkspaceSaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	root := s.webWorkingDir()
	abs, rel, err := safeWorkspaceRelPath(root, req.Path)
	out := webWorkspaceSaveResponse{Path: rel}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	// base_hash is optional (React frontend does not compute hashes)
	if req.BaseHash != "" {
		// Future: verify hash to prevent overwriting external changes
	}
	info, err := os.Stat(abs)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	out.Size = info.Size()
	if info.IsDir() {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = "directories cannot be edited from Web"
		json.NewEncoder(w).Encode(out)
		return
	}
	if webWorkspaceSkipRel(rel) || webWorkspaceSkipName(info.Name()) || info.Size() > webWorkspaceFileSizeLimit {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "file is blocked from Web editing"
		json.NewEncoder(w).Encode(out)
		return
	}
	current, err := os.ReadFile(abs)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	if webWorkspaceIsBinary(current) {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "binary files cannot be edited from Web"
		json.NewEncoder(w).Encode(out)
		return
	}
	currentHash := webWorkspaceContentHash(current)
	out.Hash = currentHash
	// Only check hash conflict if client provided a base_hash (React frontend doesn't)
	if req.BaseHash != "" && !strings.EqualFold(strings.TrimSpace(req.BaseHash), currentHash) {
		w.WriteHeader(http.StatusConflict)
		out.Error = "file changed outside Web; reload before saving"
		json.NewEncoder(w).Encode(out)
		return
	}
	if _, redacted := webSafeContent(string(current)); redacted {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "files with redacted preview cannot be edited from Web"
		json.NewEncoder(w).Encode(out)
		return
	}
	next := []byte(req.Content)
	if len(next) > webWorkspaceFileSizeLimit {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		out.Error = "content is too large for Web editing"
		json.NewEncoder(w).Encode(out)
		return
	}
	if webWorkspaceIsBinary(next) {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "binary content cannot be saved from Web"
		json.NewEncoder(w).Encode(out)
		return
	}
	if _, redacted := webSafeContent(req.Content); redacted {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "content looks like it contains a secret; use a local editor instead"
		json.NewEncoder(w).Encode(out)
		return
	}
	if err := os.WriteFile(abs, next, info.Mode().Perm()); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	out.OK = true
	out.Path = rel
	out.Hash = webWorkspaceContentHash(next)
	out.Size = int64(len(next))
	out.Message = "Saved " + rel
	json.NewEncoder(w).Encode(out)
}

func (s *webServer) handleUsage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "session_id required"})
		return
	}
	sessionCost := s.app.DB.GetSessionCost(sessionID)
	todayCost, monthCost := s.app.DB.GetCostSummary()
	json.NewEncoder(w).Encode(map[string]any{
		"session_cost": sessionCost,
		"today_cost":   todayCost,
		"month_cost":   monthCost,
	})
}

func (s *webServer) handleSessionTitle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		SessionID string `json:"session_id"`
		Title     string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SessionID == "" || req.Title == "" {
		json.NewEncoder(w).Encode(map[string]any{"error": "session_id and title required"})
		return
	}
	if err := s.app.DB.SetSessionTitle(req.SessionID, req.Title); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// handleSettings serves GET (read) and POST (update) for web settings.
// The AI can also modify the underlying file with its edit tool.
func (s *webServer) handleSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case "GET":
		// Reload from disk in case AI edited the file
		s.settings.Reload()
		json.NewEncoder(w).Encode(s.settings.Snapshot())
	case "POST":
			var raw map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

		s.settings.mu.Lock()
		if v, ok := raw["storyline_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.StorylineEnabled = b } }
		if v, ok := raw["achievements_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.AchievementsEnabled = b } }
		if v, ok := raw["mcp_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.MCPEnabled = b } }
		if v, ok := raw["health_report_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.HealthReportEnabled = b } }
		if v, ok := raw["digest_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.DigestEnabled = b } }
		if v, ok := raw["context_hints_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.ContextHintsEnabled = b } }
		if v, ok := raw["review_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.ReviewEnabled = b } }
		if v, ok := raw["war_room_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.WarRoomEnabled = b } }
		if v, ok := raw["workshop_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.WorkshopEnabled = b } }
		if v, ok := raw["memory_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.MemoryEnabled = b } }
		if v, ok := raw["release_notes_enabled"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.ReleaseNotesEnabled = b } }
		if v, ok := raw["approval_mode"]; ok { if str, ok2 := v.(string); ok2 { s.settings.ApprovalMode = str } }
		if v, ok := raw["auto_approve_safe"]; ok { if b, ok2 := v.(bool); ok2 { s.settings.AutoApproveSafe = b } }
		s.settings.mu.Unlock()

		s.settings.Save()
		syncApprovalMode(s, s.settings.ApprovalMode)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// nativeFolderPicker opens a native OS folder selection dialog and returns the path.
func nativeFolderPicker() (string, error) {
	if isWindowsShell() {
		// PowerShell folder picker
		script := `Add-Type -AssemblyName System.Windows.Forms
$f = New-Object System.Windows.Forms.FolderBrowserDialog
$f.Description = '选择项目文件夹'
$f.ShowNewFolderButton = $true
if ($f.ShowDialog() -eq 'OK') { $f.SelectedPath }`
		cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", script)
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("folder picker failed: %w", err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	// Unix: try zenity, fall back to empty
	cmd := exec.Command("zenity", "--file-selection", "--directory", "--title=选择项目文件夹")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("folder picker failed (install zenity): %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func runShellCmd(dir, cmd string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	c := exec.CommandContext(ctx, "bash", "-c", cmd)
	if isWindowsShell() {
		c = exec.CommandContext(ctx, "powershell.exe", "-Command", cmd)
	}
	c.Dir = dir
	out, err := c.CombinedOutput()
	if len(out) > 5000 {
		out = out[:5000]
	}
	if err != nil {
		return string(out), err
	}
	return string(out), nil
}

func (s *webServer) handleChronicle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	cat := r.URL.Query().Get("category")
	results, _ := s.app.DB.GetChronicle(cat, 20)
	if results == nil { results = []map[string]any{} }
	json.NewEncoder(w).Encode(map[string]any{"entries": results})
}

// handleChronicleGenerate generates a chronicle entry from recent session messages.
func (s *webServer) handleChronicleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	// Collect recent session messages as context
	type msgInfo struct{ role, text string }
	var recentMsgs []msgInfo
	s.sessions.Range(func(key, value any) bool {
		ws := value.(*webSession)
		ws.mu.Lock()
		for _, m := range ws.messages {
			if m.Role == "user" || m.Role == "assistant" {
				// Extract text from ContentPart interface
				var text string
				for _, part := range m.Parts {
					switch p := part.(type) {
					case types.TextContent:
						text += p.Text
					case types.ReasoningContent:
						text += p.Content
					}
				}
				if len(text) > 200 {
					text = text[:200] + "..."
				}
				recentMsgs = append(recentMsgs, msgInfo{string(m.Role), text})
			}
		}
		ws.mu.Unlock()
		return true
	})

	// Generate a chronicle entry based on recent context
	if len(recentMsgs) > 0 {
		summary := fmt.Sprintf("会话摘要 (%d 条消息)", len(recentMsgs)/2)
		// Try to extract a meaningful summary from the last user message
		for i := len(recentMsgs) - 1; i >= 0; i-- {
			if recentMsgs[i].role == "user" {
				summary = recentMsgs[i].text
				if len(summary) > 80 {
					summary = summary[:80] + "..."
				}
				break
			}
		}

		// Determine category from message content
		category := "general"
		lower := strings.ToLower(summary)
		switch {
		case strings.Contains(lower, "bug") || strings.Contains(lower, "fix") || strings.Contains(lower, "修复") || strings.Contains(lower, "错误"):
			category = "bug_fix"
		case strings.Contains(lower, "new") || strings.Contains(lower, "add") || strings.Contains(lower, "新增") || strings.Contains(lower, "实现"):
			category = "feature"
		case strings.Contains(lower, "refactor") || strings.Contains(lower, "重构") || strings.Contains(lower, "优化") || strings.Contains(lower, "改进"):
			category = "refactor"
		case strings.Contains(lower, "doc") || strings.Contains(lower, "文档") || strings.Contains(lower, "注释"):
			category = "docs"
		case strings.Contains(lower, "test") || strings.Contains(lower, "测试"):
			category = "test"
		}

		s.app.DB.WriteChronicle(summary, category, "", 3)
	}

	json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func (s *webServer) handleSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query().Get("q")
	if q == "" {
		json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
		return
	}
	results, _ := s.app.DB.SearchMessages(q, 10)
	if results == nil {
		results = make([]db.SearchResult, 0)
	}
	json.NewEncoder(w).Encode(map[string]any{"results": results})
}

func (s *webServer) handleGitDiff(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// If a specific file is requested, return its unified diff
	source := r.URL.Query().Get("source")
	file := r.URL.Query().Get("file")
	path := r.URL.Query().Get("path")
	if file == "" && path == "" {
		if source == "worktree" || source == "staged" || source == "untracked" || source == "all" {
			files := s.listGitChangedFiles(source)
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "files": files})
			return
		}
	}
	if file != "" {
		root := s.webWorkingDir()
		cmd := exec.Command("git", "-C", root, "diff", "HEAD", "--", file)
		out, _ := cmd.Output()
		w.Header().Set("Content-Type", "text/plain")
		w.Write(out)
		return
	}

	root := s.webWorkingDir()
	_, rel, err := safeWorkspaceRelPath(root, r.URL.Query().Get("path"))
	out := webGitDiffResponse{Path: rel, Lines: []webPermissionDiffLine{}}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	if webWorkspaceSkipRel(rel) {
		w.WriteHeader(http.StatusForbidden)
		out.Error = "file is blocked from Web diff preview"
		json.NewEncoder(w).Encode(out)
		return
	}
	out.Sources = webGitDiffSourcesFor(root, rel)
	out.Compare = webGitDiffCompareFor(out.Sources)
	diff, source, err := webGitDiffFor(root, rel, r.URL.Query().Get("source"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		out.Error = err.Error()
		json.NewEncoder(w).Encode(out)
		return
	}
	text, redacted := webSafeContent(diff)
	lines, truncated := parseWebGitDiffLines(text, webWorkspaceDiffLineLimit)
	added, removed := webGitDiffStats(text)
	out.OK = true
	out.Path = rel
	out.Source = source
	out.Lines = lines
	out.Added = added
	out.Removed = removed
	out.Truncated = truncated
	out.Redacted = redacted
	json.NewEncoder(w).Encode(out)
}

func webWorkspaceEntries(root, rel string, depth int, count *int) ([]webWorkspaceEntry, bool) {
	if count == nil || *count >= webWorkspaceEntryLimit || depth > webWorkspaceMaxDepth {
		return []webWorkspaceEntry{}, true
	}
	abs := filepath.Join(root, filepath.FromSlash(rel))
	dirEntries, err := os.ReadDir(abs)
	if err != nil {
		return []webWorkspaceEntry{}, false
	}
	sort.Slice(dirEntries, func(i, j int) bool {
		ia, _ := dirEntries[i].Info()
		ja, _ := dirEntries[j].Info()
		pi := webWorkspacePriority(dirEntries[i].Name())
		pj := webWorkspacePriority(dirEntries[j].Name())
		if pi != pj {
			return pi < pj
		}
		if ia != nil && ja != nil && ia.IsDir() != ja.IsDir() {
			return ia.IsDir()
		}
		return strings.ToLower(dirEntries[i].Name()) < strings.ToLower(dirEntries[j].Name())
	})
	out := []webWorkspaceEntry{}
	truncated := false
	seen := 0
	for _, de := range dirEntries {
		if *count >= webWorkspaceEntryLimit {
			truncated = true
			break
		}
		if seen >= webWorkspaceDirEntryLimit {
			truncated = true
			break
		}
		name := de.Name()
		childRel := strings.Trim(strings.ReplaceAll(filepath.ToSlash(filepath.Join(rel, name)), "\\", "/"), "/")
		if webWorkspaceSkipName(name) || webWorkspaceSkipRel(childRel) {
			continue
		}
		info, err := de.Info()
		if err != nil {
			continue
		}
		seen++
		*count++
		item := webWorkspaceEntry{
			Name:       name,
			Path:       childRel,
			Type:       "file",
			Size:       info.Size(),
			ModifiedAt: info.ModTime().Unix(),
		}
		if info.IsDir() {
			item.Type = "dir"
			if depth < webWorkspaceMaxDepth {
				children, childTruncated := webWorkspaceEntries(root, childRel, depth+1, count)
				item.Children = children
				item.Truncated = childTruncated
				truncated = truncated || childTruncated
			} else {
				item.Truncated = true
				truncated = true
			}
		}
		out = append(out, item)
	}
	return out, truncated
}

func webWorkspaceSearchFiles(root, query string) ([]webWorkspaceSearchResult, int, bool) {
	query = strings.ToLower(strings.TrimSpace(query))
	results := []webWorkspaceSearchResult{}
	scanned := 0
	truncated := false
	if query == "" {
		return results, scanned, false
	}
	_ = filepath.WalkDir(root, func(abs string, de os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if abs == root {
			return nil
		}
		rel, relErr := filepath.Rel(root, abs)
		if relErr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		name := de.Name()
		if de.IsDir() {
			if webWorkspaceSkipName(name) || webWorkspaceSkipRel(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if scanned >= webWorkspaceSearchFileLimit || len(results) >= webWorkspaceSearchResultLimit {
			truncated = true
			return filepath.SkipAll
		}
		if webWorkspaceSkipName(name) || webWorkspaceSkipRel(rel) {
			return nil
		}
		info, infoErr := de.Info()
		if infoErr != nil || info.Size() > webWorkspaceFileSizeLimit {
			return nil
		}
		data, readErr := os.ReadFile(abs)
		if readErr != nil || webWorkspaceIsBinary(data) {
			return nil
		}
		scanned++
		text, redacted := webSafeContent(string(data))
		lines := strings.Split(text, "\n")
		if len(lines) > webWorkspaceFileLineLimit {
			lines = lines[:webWorkspaceFileLineLimit]
		}
		for i, line := range lines {
			if strings.Contains(strings.ToLower(line), query) {
				results = append(results, webWorkspaceSearchResult{
					Path:       rel,
					Name:       name,
					Line:       i + 1,
					Preview:    webWorkspaceSearchPreview(line, webWorkspaceSearchLineLimit),
					Redacted:   redacted,
					ModifiedAt: info.ModTime().Unix(),
				})
				if len(results) >= webWorkspaceSearchResultLimit {
					truncated = true
					return filepath.SkipAll
				}
			}
		}
		return nil
	})
	return results, scanned, truncated
}

func webWorkspaceSearchPreview(line string, limit int) string {
	line = strings.TrimSpace(line)
	if limit <= 0 || len([]rune(line)) <= limit {
		return line
	}
	runes := []rune(line)
	return string(runes[:limit]) + "..."
}

func safeWorkspaceRelPath(root, rel string) (string, string, error) {
	if strings.TrimSpace(root) == "" {
		return "", "", fmt.Errorf("working directory unavailable")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || rel == "." {
		return "", "", fmt.Errorf("path is required")
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", "", fmt.Errorf("path escapes workspace")
	}
	abs := filepath.Join(absRoot, clean)
	abs, err = filepath.Abs(abs)
	if err != nil {
		return "", "", err
	}
	relToRoot, err := filepath.Rel(absRoot, abs)
	if err != nil || strings.HasPrefix(relToRoot, "..") || relToRoot == ".." || filepath.IsAbs(relToRoot) {
		return "", "", fmt.Errorf("path escapes workspace")
	}
	return abs, filepath.ToSlash(relToRoot), nil
}

func webWorkspaceSkipName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return true
	}
	if lower == ".git" || lower == ".idea" || lower == ".vscode" || lower == ".trae" || lower == "node_modules" || lower == "vendor" || lower == "dist" || lower == "build" || lower == "coverage" {
		return true
	}
	if lower == "claude-code-rebuilt" || lower == "codex" || lower == "opencode" {
		return true
	}
	if lower == ".alaric.toml" || strings.HasPrefix(lower, ".alaric.local") || lower == ".alaric.toml" {
		return true
	}
	if lower == ".env" || strings.HasPrefix(lower, ".env.") || strings.HasSuffix(lower, ".env") {
		return true
	}
	blockedExt := map[string]struct{}{
		".exe": {}, ".dll": {}, ".so": {}, ".dylib": {}, ".bin": {}, ".db": {}, ".sqlite": {}, ".sqlite3": {},
		".log": {}, ".key": {}, ".pem": {}, ".p12": {}, ".pfx": {}, ".crt": {}, ".cer": {},
		".zip": {}, ".tar": {}, ".gz": {}, ".tgz": {}, ".rar": {}, ".7z": {},
		".png": {}, ".jpg": {}, ".jpeg": {}, ".gif": {}, ".webp": {}, ".ico": {}, ".pdf": {},
	}
	_, blocked := blockedExt[filepath.Ext(lower)]
	return blocked
}

func webWorkspacePriority(name string) int {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "internal", "cmd", "docs":
		return 0
	case "go.mod", "go.sum", "readme.md":
		return 1
	}
	if strings.HasPrefix(lower, ".") {
		return 8
	}
	return 5
}

func webWorkspaceSkipRel(rel string) bool {
	rel = strings.Trim(strings.ReplaceAll(rel, "\\", "/"), "/")
	if rel == "" {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if webWorkspaceSkipName(part) {
			return true
		}
		lower := strings.ToLower(part)
		if strings.Contains(lower, "apikey") || strings.Contains(lower, "api_key") || strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "password") {
			return true
		}
	}
	return false
}

func webWorkspaceIsBinary(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	limit := len(data)
	if limit > 4096 {
		limit = 4096
	}
	for _, b := range data[:limit] {
		if b == 0 {
			return true
		}
	}
	return !utf8.Valid(data[:limit])
}

func webWorkspaceContentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func webWorkspaceOpenAllowed(abs, rel string) error {
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("directories cannot be opened from Web")
	}
	if webWorkspaceSkipRel(rel) || webWorkspaceSkipName(info.Name()) || info.Size() > webWorkspaceFileSizeLimit {
		return fmt.Errorf("file is blocked from Web open")
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	if webWorkspaceIsBinary(data) {
		return fmt.Errorf("binary files cannot be opened from Web")
	}
	return nil
}

func openWorkspacePath(abs string) (string, error) {
	editor := strings.TrimSpace(os.Getenv("Z9_EDITOR"))
	if editor != "" {
		parts := strings.Fields(editor)
		if len(parts) == 0 {
			return "", fmt.Errorf("Z9_EDITOR is empty")
		}
		args := append([]string{}, parts[1:]...)
		args = append(args, abs)
		if err := startWorkspaceEditorCommand(parts[0], args...); err != nil {
			return parts[0], err
		}
		return parts[0], nil
	}
	switch runtime.GOOS {
	case "windows":
		if err := startWorkspaceEditorCommand("rundll32.exe", "url.dll,FileProtocolHandler", abs); err != nil {
			return "default", err
		}
		return "default", nil
	case "darwin":
		if err := startWorkspaceEditorCommand("open", abs); err != nil {
			return "open", err
		}
		return "open", nil
	default:
		if err := startWorkspaceEditorCommand("xdg-open", abs); err != nil {
			return "xdg-open", err
		}
		return "xdg-open", nil
	}
}

func webSafeContent(text string) (string, bool) {
	original := text
	text = vault.ScrubSecrets(text)
	return text, text != original
}

func webPreviewLines(text string, limit int) ([]string, bool) {
	if limit <= 0 {
		return []string{}, strings.TrimSpace(text) != ""
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	parts := strings.Split(text, "\n")
	truncated := len(parts) > limit
	if truncated {
		parts = parts[:limit]
	}
	for i := range parts {
		if len([]rune(parts[i])) > 260 {
			parts[i] = truncateForWebEvent(parts[i], 260)
			truncated = true
		}
	}
	return parts, truncated
}

func webGitDiffFor(workingDir, rel, requestedSource string) (string, string, error) {
	if strings.TrimSpace(workingDir) == "" {
		return "", "", fmt.Errorf("working directory unavailable")
	}
	if strings.TrimSpace(rel) == "" {
		return "", "", fmt.Errorf("path is required")
	}
	source := strings.ToLower(strings.TrimSpace(requestedSource))
	if source == "" {
		source = "auto"
	}
	switch source {
	case "auto":
		if diff, _, err := webGitDiffFor(workingDir, rel, "worktree"); err == nil {
			return diff, "worktree", nil
		}
		if diff, _, err := webGitDiffFor(workingDir, rel, "staged"); err == nil {
			return diff, "staged", nil
		}
		if diff, _, err := webGitDiffFor(workingDir, rel, "untracked"); err == nil {
			return diff, "untracked", nil
		}
		return "", "", fmt.Errorf("no diff available")
	case "worktree":
		if diff, err := runGitSummaryCommand(workingDir, "diff", "--no-ext-diff", "--unified=4", "--", rel); err == nil && strings.TrimSpace(diff) != "" {
			return diff, "worktree", nil
		}
		return "", "", fmt.Errorf("no worktree diff available")
	case "staged":
		if diff, err := runGitSummaryCommand(workingDir, "diff", "--cached", "--no-ext-diff", "--unified=4", "--", rel); err == nil && strings.TrimSpace(diff) != "" {
			return diff, "staged", nil
		}
		return "", "", fmt.Errorf("no staged diff available")
	case "untracked":
		status, err := runGitSummaryCommand(workingDir, "status", "--porcelain", "--", rel)
		if err != nil || !strings.HasPrefix(strings.TrimSpace(status), "??") {
			return "", "", fmt.Errorf("no untracked diff available")
		}
		abs := filepath.Join(workingDir, filepath.FromSlash(rel))
		data, readErr := os.ReadFile(abs)
		if readErr != nil {
			return "", "", readErr
		}
		if int64(len(data)) > webWorkspaceFileSizeLimit || webWorkspaceIsBinary(data) {
			return "", "", fmt.Errorf("untracked file is too large or binary")
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		var sb strings.Builder
		sb.WriteString("diff --git a/")
		sb.WriteString(rel)
		sb.WriteString(" b/")
		sb.WriteString(rel)
		sb.WriteString("\n--- /dev/null\n+++ b/")
		sb.WriteString(rel)
		sb.WriteString("\n")
		for _, line := range strings.Split(text, "\n") {
			sb.WriteString("+")
			sb.WriteString(line)
			sb.WriteString("\n")
		}
		return sb.String(), "untracked", nil
	default:
		return "", "", fmt.Errorf("invalid diff source")
	}
}

func parseWebGitDiffLines(diff string, limit int) ([]webPermissionDiffLine, bool) {
	lines := []webPermissionDiffLine{}
	truncated := false
	for _, raw := range strings.Split(diff, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "new file mode ") {
			continue
		}
		kind := "context"
		text := line
		switch {
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			kind = "add"
			text = strings.TrimPrefix(line, "+")
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			kind = "remove"
			text = strings.TrimPrefix(line, "-")
		case strings.HasPrefix(line, "@@"):
			text = line
		case strings.HasPrefix(line, " "):
			text = strings.TrimPrefix(line, " ")
		}
		if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++") {
			text = line
		}
		if len([]rune(text)) > 260 {
			text = truncateForWebEvent(text, 260)
			truncated = true
		}
		if len(lines) >= limit {
			truncated = true
			continue
		}
		lines = append(lines, webPermissionDiffLine{Type: kind, Text: text})
	}
	return lines, truncated
}

func webGitDiffStats(diff string) (int, int) {
	added := 0
	removed := 0
	for _, raw := range strings.Split(diff, "\n") {
		line := strings.TrimRight(raw, "\r")
		switch {
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			added++
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			removed++
		}
	}
	return added, removed
}

func webGitDiffSourcesFor(workingDir, rel string) []webGitDiffSource {
	sources := []string{"worktree", "staged", "untracked"}
	out := make([]webGitDiffSource, 0, len(sources))
	for _, source := range sources {
		item := webGitDiffSource{Source: source}
		diff, _, err := webGitDiffFor(workingDir, rel, source)
		if err != nil {
			item.Error = err.Error()
			out = append(out, item)
			continue
		}
		text, redacted := webSafeContent(diff)
		lines, truncated := parseWebGitDiffLines(text, webWorkspaceDiffLineLimit)
		added, removed := webGitDiffStats(text)
		item.Available = true
		item.Added = added
		item.Removed = removed
		item.Lines = len(lines)
		item.Truncated = truncated
		item.Redacted = redacted
		out = append(out, item)
	}
	return out
}

func webGitDiffCompareFor(sources []webGitDiffSource) webGitDiffCompare {
	out := webGitDiffCompare{Available: []webGitDiffSource{}}
	parts := []string{}
	for _, source := range sources {
		if !source.Available {
			continue
		}
		out.Available = append(out.Available, source)
		parts = append(parts, fmt.Sprintf("%s +%d/-%d", source.Source, source.Added, source.Removed))
	}
	if len(parts) > 0 {
		out.Summary = strings.Join(parts, " / ")
	}
	return out
}

func (s *webServer) recordRuntimeLog(kind, message string) {
	if s == nil {
		return
	}
	kind = strings.TrimSpace(kind)
	message = webRuntimeLogMessage(message)
	if kind == "" || message == "" {
		return
	}

	s.logsMu.Lock()
	defer s.logsMu.Unlock()
	s.logs = append(s.logs, webRuntimeLogEntry{Kind: kind, Message: message, At: time.Now()})
	if extra := len(s.logs) - webRuntimeLogLimit; extra > 0 {
		s.logs = append([]webRuntimeLogEntry(nil), s.logs[extra:]...)
	}
}

func (s *webServer) recordRuntimeEvent(evt map[string]any) {
	if s == nil || evt == nil {
		return
	}
	name, _ := evt["event"].(string)
	switch name {
	case "error":
		s.recordRuntimeLog("error", fmt.Sprintf("%v", evt["data"]))
	case "budget":
		s.recordRuntimeLog("error", fmt.Sprintf("%v", evt["data"]))
	}
}

func (s *webServer) recordTestHistory(summary *webTestSummary) {
	if s == nil || summary == nil {
		return
	}
	s.ensureHistoryLoaded()
	item := webHistoryTestRun{
		Command:  truncateForWebEvent(webRuntimeLogMessage(summary.Command), 160),
		Status:   truncateForWebEvent(summary.Status, 40),
		Packages: sanitizeWebTestPackages(summary.Packages, 12),
		Failures: sanitizeWebStrings(summary.Failures, webTestFailureLimit, 240),
		At:       time.Now().UnixMilli(),
	}
	if item.Status == "" {
		item.Status = "unknown"
	}
	s.historyMu.Lock()
	s.history.TestRuns = append([]webHistoryTestRun{item}, s.history.TestRuns...)
	if len(s.history.TestRuns) > webHistoryTestLimit {
		s.history.TestRuns = append([]webHistoryTestRun(nil), s.history.TestRuns[:webHistoryTestLimit]...)
	}
	s.history.UpdatedAt = item.At
	history := sanitizeWebHistorySummary(s.history)
	s.historyMu.Unlock()
	s.saveHistorySummary(history)
}

func (s *webServer) recordDiagnosticsHistory(list []commands.LSPDiagnostic) {
	if s == nil || len(list) == 0 {
		return
	}
	s.ensureHistoryLoaded()
	now := time.Now().UnixMilli()
	items := make([]webHistoryDiagnostic, 0, len(list))
	for _, diag := range list {
		item := webHistoryDiagnostic{
			File:     truncateForWebEvent(webRuntimeLogMessage(diag.File), 180),
			Line:     diag.Line,
			Column:   diag.Column,
			Severity: truncateForWebEvent(diag.Severity, 40),
			Message:  truncateForWebEvent(webRuntimeLogMessage(diag.Message), 240),
			At:       now,
		}
		if item.File == "" && item.Message == "" {
			continue
		}
		items = append(items, item)
		if len(items) >= webHistoryDiagnosticLimit {
			break
		}
	}
	if len(items) == 0 {
		return
	}
	s.historyMu.Lock()
	seen := make(map[string]struct{}, len(items)+len(s.history.Diagnostics))
	merged := make([]webHistoryDiagnostic, 0, len(items)+len(s.history.Diagnostics))
	for _, item := range items {
		key := webHistoryDiagnosticKey(item)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		merged = append(merged, item)
	}
	for _, item := range s.history.Diagnostics {
		key := webHistoryDiagnosticKey(item)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		merged = append(merged, item)
	}
	s.history.Diagnostics = merged
	if len(s.history.Diagnostics) > webHistoryDiagnosticLimit {
		s.history.Diagnostics = append([]webHistoryDiagnostic(nil), s.history.Diagnostics[:webHistoryDiagnosticLimit]...)
	}
	s.history.UpdatedAt = now
	history := sanitizeWebHistorySummary(s.history)
	s.historyMu.Unlock()
	s.saveHistorySummary(history)
}

func webHistoryDiagnosticKey(item webHistoryDiagnostic) string {
	return strings.Join([]string{
		item.File,
		strconv.Itoa(item.Line),
		strconv.Itoa(item.Column),
		item.Severity,
		item.Message,
	}, "\x00")
}

func (s *webServer) historySummary() webHistorySummary {
	out := webHistorySummary{TestRuns: []webHistoryTestRun{}, Diagnostics: []webHistoryDiagnostic{}}
	if s == nil {
		return out
	}
	s.ensureHistoryLoaded()
	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	out.UpdatedAt = s.history.UpdatedAt
	out.TestRuns = append([]webHistoryTestRun(nil), s.history.TestRuns...)
	out.Diagnostics = append([]webHistoryDiagnostic(nil), s.history.Diagnostics...)
	return out
}

func (s *webServer) ensureHistoryLoaded() {
	if s == nil {
		return
	}
	s.historyMu.Lock()
	if s.historyLoaded {
		s.historyMu.Unlock()
		return
	}
	s.historyLoaded = true
	s.historyMu.Unlock()

	history, err := s.loadHistorySummary()
	if err != nil {
		return
	}
	history = sanitizeWebHistorySummary(history)

	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	if len(s.history.TestRuns) == 0 {
		s.history.TestRuns = history.TestRuns
	}
	if len(s.history.Diagnostics) == 0 {
		s.history.Diagnostics = history.Diagnostics
	}
	if history.UpdatedAt > s.history.UpdatedAt {
		s.history.UpdatedAt = history.UpdatedAt
	}
}

func (s *webServer) loadHistorySummary() (webHistorySummary, error) {
	path := s.historyStorePath()
	if path == "" {
		return webHistorySummary{}, fmt.Errorf("history store path unavailable")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return webHistorySummary{}, err
	}
	var store webHistoryStoreFile
	if err := json.Unmarshal(data, &store); err != nil {
		return webHistorySummary{}, err
	}
	if store.Version != 1 {
		return webHistorySummary{}, fmt.Errorf("unsupported history version")
	}
	return store.History, nil
}

func (s *webServer) saveHistorySummary(history webHistorySummary) {
	path := s.historyStorePath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	store := webHistoryStoreFile{
		Version: 1,
		Project: truncateForWebEvent(webRuntimeLogMessage(s.webWorkingDir()), 240),
		History: sanitizeWebHistorySummary(history),
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.WriteFile(path, data, 0600)
		_ = os.Remove(tmp)
	}
}

func (s *webServer) historyStorePath() string {
	if s == nil {
		return ""
	}
	dataDir := ""
	if s.cfg != nil && strings.TrimSpace(s.cfg.DataDir) != "" {
		dataDir = s.cfg.DataDir
	} else if s.app != nil && s.app.Config != nil && strings.TrimSpace(s.app.Config.DataDir) != "" {
		dataDir = s.app.Config.DataDir
	}
	if strings.TrimSpace(dataDir) == "" {
		return ""
	}
	project := strings.TrimSpace(s.webWorkingDir())
	if project == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(filepath.Clean(project)))
	name := hex.EncodeToString(sum[:])[:16] + ".json"
	return filepath.Join(dataDir, "web-history", name)
}

func sanitizeWebHistorySummary(in webHistorySummary) webHistorySummary {
	out := webHistorySummary{TestRuns: []webHistoryTestRun{}, Diagnostics: []webHistoryDiagnostic{}, UpdatedAt: in.UpdatedAt}
	for i, run := range in.TestRuns {
		if i >= webHistoryTestLimit {
			break
		}
		item := webHistoryTestRun{
			Command:  truncateForWebEvent(webRuntimeLogMessage(run.Command), 160),
			Status:   truncateForWebEvent(run.Status, 40),
			Packages: sanitizeWebTestPackages(run.Packages, 12),
			Failures: sanitizeWebStrings(run.Failures, webTestFailureLimit, 240),
			At:       run.At,
		}
		if item.Status == "" {
			item.Status = "unknown"
		}
		if item.At == 0 {
			item.At = in.UpdatedAt
		}
		if item.At > out.UpdatedAt {
			out.UpdatedAt = item.At
		}
		out.TestRuns = append(out.TestRuns, item)
	}
	for i, diag := range in.Diagnostics {
		if i >= webHistoryDiagnosticLimit {
			break
		}
		item := webHistoryDiagnostic{
			File:     truncateForWebEvent(webRuntimeLogMessage(diag.File), 180),
			Line:     diag.Line,
			Column:   diag.Column,
			Severity: truncateForWebEvent(diag.Severity, 40),
			Message:  truncateForWebEvent(webRuntimeLogMessage(diag.Message), 240),
			At:       diag.At,
		}
		if item.File == "" && item.Message == "" {
			continue
		}
		if item.At == 0 {
			item.At = in.UpdatedAt
		}
		if item.At > out.UpdatedAt {
			out.UpdatedAt = item.At
		}
		out.Diagnostics = append(out.Diagnostics, item)
	}
	return out
}

func sanitizeWebTestPackages(in []webTestPackageInfo, limit int) []webTestPackageInfo {
	if limit <= 0 || len(in) == 0 {
		return nil
	}
	if len(in) > limit {
		in = in[:limit]
	}
	out := make([]webTestPackageInfo, 0, len(in))
	for _, pkg := range in {
		out = append(out, webTestPackageInfo{
			Package:  truncateForWebEvent(webRuntimeLogMessage(pkg.Package), 180),
			Status:   truncateForWebEvent(pkg.Status, 40),
			Duration: truncateForWebEvent(pkg.Duration, 40),
		})
	}
	return out
}

func sanitizeWebStrings(in []string, limit, textLimit int) []string {
	if limit <= 0 || len(in) == 0 {
		return nil
	}
	if len(in) > limit {
		in = in[:limit]
	}
	out := make([]string, 0, len(in))
	for _, item := range in {
		text := truncateForWebEvent(webRuntimeLogMessage(item), textLimit)
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

func webRuntimeLogMessage(message string) string {
	message = strings.Join(strings.Fields(strings.TrimSpace(message)), " ")
	if message == "" {
		return ""
	}
	message = vault.ScrubSecrets(message)
	runes := []rune(message)
	if len(runes) > webRuntimeLogMaxLen {
		message = string(runes[:webRuntimeLogMaxLen]) + "..."
	}
	return message
}

func webFriendlyRuntimeError(message string) string {
	message = webRuntimeLogMessage(message)
	if message == "" {
		return ""
	}
	lower := strings.ToLower(message)
	if strings.Contains(lower, "401") || strings.Contains(lower, "authentication fails") || strings.Contains(lower, "authentication failed") || strings.Contains(lower, "unauthorized") {
		return "服务商认证失败。请检查当前进程可读取的服务商 API Key 环境变量，然后重启 Web 服务。"
	}
	return message
}

func (s *webServer) runtimeLogSummary(hooks commands.HookSummary) webLogSummary {
	out := webLogSummary{RecentErrors: []string{}}
	if len(hooks.Recent) > 0 {
		last := hooks.Recent[0]
		out.LastHook = strings.TrimSpace(strings.Join([]string{last.EventName, last.Outcome, last.Error}, " "))
	}
	if s == nil {
		return out
	}

	s.requests.Range(func(_, val any) bool {
		pr, ok := val.(*pollRequest)
		if !ok || pr == nil {
			return true
		}
		pr.mu.Lock()
		out.RecentPermissions += len(pr.permissions)
		pr.mu.Unlock()
		return true
	})

	s.logsMu.Lock()
	entries := append([]webRuntimeLogEntry(nil), s.logs...)
	s.logsMu.Unlock()
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		switch entry.Kind {
		case "error":
			if len(out.RecentErrors) < 5 {
				out.RecentErrors = append(out.RecentErrors, entry.Message)
			}
		case "permission":
			if out.LastPermission == "" {
				out.LastPermission = entry.Message
			}
		}
	}
	return out
}

func (s *webServer) sessionRuntimeStats(sessionID string) *webSessionRuntimeStats {
	if s.app == nil || s.app.DB == nil || sessionID == "" {
		return nil
	}
	database := s.app.DB
	session, err := database.GetSession(sessionID)
	if err != nil || session == nil {
		return nil
	}
	stats := &webSessionRuntimeStats{
		MessageCount: int(session.MessageCount),
		TokensUsed:   session.PromptTokens + session.CompletionTokens,
	}
	events, err := database.ListSessionEvents(sessionID, types.SessionEventFilter{Limit: 500})
	if err == nil {
		for _, evt := range events {
			switch evt.Type {
			case types.SessionEventAgentMessage:
				stats.TurnCount++
			case types.SessionEventAgentToolUse:
				stats.ToolCallCount++
			case types.SessionEventError:
				stats.ErrorCount++
			}
		}
	}
	threads, err := database.ListAgentThreads(sessionID)
	if err == nil {
		stats.AgentThreads = len(threads)
	}
	return stats
}

func webCredentialSummaryFor(cfg *config.Config) webCredentialSummary {
	out := webCredentialSummary{Provider: "unknown", Source: "unknown", Message: "凭据状态不可用"}
	if cfg == nil {
		return out
	}
	providerName := cfg.DefaultProvider
	out.Provider = string(providerName)
	pcfg, ok := cfg.Providers[providerName]
	if !ok {
		out.Message = "服务商尚未初始化"
		return out
	}
	for _, d := range provider.DetectableProviders {
		if d.Provider == providerName {
			out.EnvVar = d.EnvAPIKey
			break
		}
	}
	if out.EnvVar == "" {
		out.Source = "not required"
		out.Loaded = true
		out.Message = "当前服务商不需要 API Key"
		return out
	}
	if strings.TrimSpace(pcfg.APIKey) != "" {
		out.Loaded = true
		out.Source = "process"
		if strings.TrimSpace(os.Getenv(out.EnvVar)) != "" {
			out.Source = "environment"
			out.Message = out.EnvVar + " 已加载到当前 Web 进程"
		} else {
			out.Message = "凭据已从配置加载，但当前 Web 进程看不到对应环境变量"
		}
		return out
	}
	if strings.TrimSpace(os.Getenv(out.EnvVar)) != "" {
		out.Loaded = true
		out.Source = "environment"
		out.Message = out.EnvVar + " 可用于当前 Web 进程"
		return out
	}
	out.Source = "missing"
	out.Message = out.EnvVar + " 未加载到当前 Web 进程。请在本地设置后重启 Web 服务。"
	return out
}

func (s *webServer) maxToolCallsPerTurn() int {
	maxToolCalls := 0
	if s.cfg != nil {
		maxToolCalls = s.cfg.MaxToolCallsPerTurn
	}
	if s.app != nil && s.app.Config != nil && s.app.Config.MaxToolCallsPerTurn > 0 {
		maxToolCalls = s.app.Config.MaxToolCallsPerTurn
	}
	return maxToolCalls
}

func (s *webServer) agentGovernanceForSession(sessionID string) webAgentGovernance {
	maxToolCalls := 0
	if s != nil && s.cfg != nil {
		maxToolCalls = s.cfg.MaxToolCallsPerTurn
	}
	if s != nil && s.app != nil && s.app.Config != nil && s.app.Config.MaxToolCallsPerTurn > 0 {
		maxToolCalls = s.app.Config.MaxToolCallsPerTurn
	}
	policy := agent.DefaultGovernancePolicy(maxToolCalls).Normalize()
	out := webAgentGovernance{
		Mode:                 policy.Mode,
		MaxAgents:            policy.MaxAgents,
		MaxEvents:            policy.MaxEvents,
		MaxDurationSeconds:   policy.MaxDurationSeconds,
		MaxToolCallsPerAgent: policy.MaxToolCallsPerAgent,
		RemainingAgents:      policy.MaxAgents,
		RemainingEvents:      policy.MaxEvents,
		Summary:              policy.LimitText(),
	}
	if s == nil || s.app == nil {
		return out
	}
	if s.app.AgentRegistry != nil {
		out.ActiveAgents = s.app.AgentRegistry.Count()
		out.RemainingAgents = clampNonNegative(policy.MaxAgents - out.ActiveAgents)
		if out.ActiveAgents >= policy.MaxAgents {
			out.StopReason = "已达到 Agent 上限"
		}
	}
	if sessionID != "" && s.app.DB != nil {
		if threads, err := s.app.DB.ListAgentThreads(sessionID); err == nil {
			out.SessionThreads = len(threads)
			for _, thread := range threads {
				switch thread.Status {
				case types.AgentThreadRunning:
					out.RunningThreads++
				case types.AgentThreadPending:
					out.PendingThreads++
				}
			}
		}
		if latest, err := s.app.DB.LatestSessionEvent(sessionID); err == nil && latest != nil {
			out.CurrentEvents = int(latest.Position)
			out.RemainingEvents = clampNonNegative(policy.MaxEvents - out.CurrentEvents)
			if out.CurrentEvents >= policy.MaxEvents && out.StopReason == "" {
				out.StopReason = "已达到事件上限"
			}
		}
	}
	return out
}

func clampNonNegative(v int) int {
	if v < 0 {
		return 0
	}
	return v
}

func countResultsByStatus(results []agent.AgentResult, status types.AgentThreadStatus) int {
	n := 0
	for _, r := range results {
		if r.Status == status {
			n++
		}
	}
	return n
}

func webStepEvent(status, title string) map[string]any {
	status = strings.TrimSpace(status)
	title = strings.TrimSpace(title)
	if status == "" || title == "" {
		return nil
	}
	return map[string]any{"event": "step_update", "data": map[string]any{
		"id":           fmt.Sprintf("step_%d", time.Now().UnixNano()),
		"status":       status,
		"title":        truncateForWebEvent(title, 160),
		"timestamp_ms": time.Now().UnixMilli(),
	}}
}

func (s *webServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Handle POST actions (shell, memory, etc.)
	if r.Method == "POST" {
		var action struct {
			Action  string `json:"action"`
			Command string `json:"command"`
			Key     string `json:"key"`
			Value   string `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&action); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		switch action.Action {
		case "shell":
			if action.Command == "" {
				json.NewEncoder(w).Encode(map[string]string{"error": "command required"})
				return
			}
			out, err := runShellCmd(s.app.Config.WorkingDir, action.Command)
			if err != nil {
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error(), "output": out})
			} else {
				json.NewEncoder(w).Encode(map[string]string{"output": out})
			}
			return
		case "pick_folder":
			path, err := nativeFolderPicker()
			if err != nil {
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			} else {
				json.NewEncoder(w).Encode(map[string]string{"path": path})
			}
			return
		case "update_memory":
			if s.app != nil && s.app.DB != nil && action.Key != "" {
				s.app.DB.WriteChronicle(action.Key+": "+action.Value, "memory", "manual", 3)
			}
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		case "delete_memory":
			if s.app != nil && s.app.DB != nil && action.Key != "" {
				s.app.DB.WriteChronicle(action.Key+": __deleted__", "memory", "manual", 99)
			}
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		}
	}

	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))

	type commandInfo struct {
		Name         string `json:"name"`
		Description  string `json:"description"`
		Type         string `json:"type"`
		Category     string `json:"category"`
		ArgumentHint string `json:"argument_hint"`
		WhenToUse    string `json:"when_to_use"`
		Priority     int    `json:"priority"`
	}
	type statusInfo struct {
		Model           string                        `json:"model"`
		Provider        string                        `json:"provider"`
		WorkingDir      string                        `json:"working_dir"`
		PermissionMode  string                        `json:"permission_mode"`
		SandboxLevel    string                        `json:"sandbox_level"`
		MaxTurns        int                           `json:"max_turns"`
		Commands        []commandInfo                 `json:"commands"`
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
		Memories        []webMemoryItem               `json:"memories"`
		Credentials     webCredentialSummary          `json:"credentials"`
		History         webHistorySummary             `json:"history"`
		SessionStats    *webSessionRuntimeStats       `json:"session_stats,omitempty"`
	}

	out := statusInfo{
		Model:          "unknown",
		Provider:       "unknown",
		PermissionMode: "default",
		SandboxLevel:   "unknown",
		Hooks: commands.HookSummary{
			ByEvent:  map[string]int{},
			Handlers: []commands.HookHandlerInfo{},
			Recent:   []commands.HookDiagnostic{},
		},
		Skills: commands.SkillSummary{
			ByScope: map[string]int{},
			Skills:  []commands.SkillInfo{},
		},
		Sandbox:         commands.SandboxSummary{Level: "unknown", Driver: "unknown"},
		LSP:             commands.LSPSummary{},
		MCP:             commands.MCPSummary{Servers: []commands.MCPServerInfo{}},
		GoalScheduler:   commands.GoalSchedulerSummary{State: "stopped"},
		Goals:           []commands.GoalInfo{},
		Git:             webGitSummary{Branch: "unknown", Files: []webGitFileSummary{}},
		Logs:            webLogSummary{RecentErrors: []string{}},
		AgentGovernance: s.agentGovernanceForSession(sessionID),
		Memories:        s.loadMemoriesForStatus(),
		Credentials:     webCredentialSummaryFor(s.cfg),
		History:         webHistorySummary{TestRuns: []webHistoryTestRun{}, Diagnostics: []webHistoryDiagnostic{}},
	}
	if s.cfg != nil {
		if s.cfg.WorkingDir != "" {
			out.WorkingDir = s.cfg.WorkingDir
		}
		if s.cfg.DefaultModel != "" {
			out.Model = string(s.cfg.DefaultModel)
		}
		if s.cfg.DefaultProvider != "" {
			out.Provider = string(s.cfg.DefaultProvider)
		}
		if s.cfg.PermissionMode != "" {
			out.PermissionMode = string(s.cfg.PermissionMode)
		}
		if s.cfg.MaxTurns > 0 {
			out.MaxTurns = s.cfg.MaxTurns
		}
		if s.cfg.SandboxEnabled {
			out.SandboxLevel = "enabled"
		} else {
			out.SandboxLevel = "disabled"
		}
	}
	if s.app != nil && s.app.CommandServices != nil {
		svc := s.app.CommandServices
		out.Model = string(svc.DefaultModel)
		out.Provider = string(svc.DefaultProvider)
		out.WorkingDir = svc.WorkingDir
		out.PermissionMode = string(svc.PermissionMode)
		out.SandboxLevel = svc.SandboxLevel
		out.MaxTurns = svc.MaxTurns
		if svc.HookSummary != nil {
			out.Hooks = svc.HookSummary()
		}
		if svc.SkillSummary != nil {
			out.Skills = svc.SkillSummary()
		}
		if svc.SandboxSummary != nil {
			out.Sandbox = svc.SandboxSummary()
		}
		if svc.LSPSummary != nil {
			out.LSP = svc.LSPSummary()
		}
		if svc.MCPSummary != nil {
			out.MCP = svc.MCPSummary()
		}
		if svc.GoalScheduler != nil {
			out.GoalScheduler = svc.GoalScheduler()
		}
		if svc.GoalList != nil {
			out.Goals = svc.GoalList()
		}
	}
	if s.app != nil && s.app.HookEngine != nil && out.Hooks.TotalHandlers == 0 && len(out.Hooks.Recent) == 0 {
		out.Hooks = hookSummaryForCommands(s.app.HookEngine)
	}
	if s.app != nil && s.app.SkillManager != nil && out.Skills.TotalSkills == 0 && len(out.Skills.Skills) == 0 {
		out.Skills = skillSummaryForCommands(s.app.SkillManager)
	}
	if s.app != nil && s.app.SandboxManager != nil {
		out.SandboxLevel = s.app.SandboxManager.Level().String()
		out.Sandbox = sandboxSummaryForCommands(s.app.SandboxManager)
	}
	if s.app != nil && s.app.LSPManager != nil && out.LSP.ActiveServers == 0 && len(out.LSP.OpenFiles) == 0 {
		out.LSP = lspSummaryForCommands(s.app.LSPManager)
	}
	if s.app != nil && s.app.MCPManager != nil && out.MCP.Configured == 0 && len(out.MCP.Servers) == 0 {
		out.MCP = mcpSummaryForCommands(s.app.MCPManager)
	}
	if s.app != nil && s.app.CommandRegistry != nil {
		for _, def := range s.app.CommandRegistry.List() {
			out.Commands = append(out.Commands, commandInfo{
				Name:         def.Name,
				Description:  def.Description,
				Type:         string(def.Type),
				Category:     string(def.Category),
				ArgumentHint: def.ArgumentHint,
				WhenToUse:    def.WhenToUse,
				Priority:     def.Priority,
			})
		}
	}
	out.Git = webGitSummaryFor(out.WorkingDir)
	out.Logs = s.runtimeLogSummary(out.Hooks)
	out.AgentGovernance = s.agentGovernanceForSession(sessionID)
	if sessionID != "" && s.app != nil && s.app.DB != nil {
		out.SessionStats = s.sessionRuntimeStats(sessionID)
	}
	out.Credentials = webCredentialSummaryFor(s.cfg)
	if len(out.LSP.Diagnostics) > 0 {
		s.recordDiagnosticsHistory(out.LSP.Diagnostics)
	}
	out.History = s.historySummary()

	json.NewEncoder(w).Encode(out)
}

func (s *webServer) handleGoalStep(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s == nil || s.app == nil || s.app.CommandServices == nil {
		http.Error(w, "goal service is not initialized", http.StatusServiceUnavailable)
		return
	}
	type request struct {
		GoalID string `json:"goal_id"`
		StepID string `json:"step_id"`
		Action string `json:"action"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	req.GoalID = strings.TrimSpace(req.GoalID)
	req.StepID = strings.TrimSpace(req.StepID)
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	req.Title = strings.TrimSpace(req.Title)
	req.Detail = strings.TrimSpace(req.Detail)
	if req.GoalID == "" {
		http.Error(w, "goal_id is required", http.StatusBadRequest)
		return
	}
	svc := s.app.CommandServices
	var (
		step commands.GoalStepInfo
		err  error
	)
	switch req.Action {
	case "add":
		if svc.GoalStepAdd == nil {
			http.Error(w, "goal step add service is not initialized", http.StatusServiceUnavailable)
			return
		}
		if req.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		step, err = svc.GoalStepAdd(req.GoalID, req.Title)
	case "start", "run", "done", "complete", "fail", "skip", "retry":
		if svc.GoalStepUpdate == nil {
			http.Error(w, "goal step update service is not initialized", http.StatusServiceUnavailable)
			return
		}
		if req.StepID == "" {
			http.Error(w, "step_id is required", http.StatusBadRequest)
			return
		}
		step, err = svc.GoalStepUpdate(req.GoalID, req.StepID, req.Action, req.Detail)
	default:
		http.Error(w, "unsupported action", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var goals []commands.GoalInfo
	if svc.GoalList != nil {
		goals = svc.GoalList()
	}
	json.NewEncoder(w).Encode(map[string]any{
		"ok":      true,
		"step":    step,
		"goals":   goals,
		"goal_id": req.GoalID,
	})
}

func (s *webServer) handleGoalScheduler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s == nil || s.app == nil || s.app.GoalScheduler == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "scheduler not available"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		snap := s.app.GoalScheduler.Snapshot()
		out := map[string]any{
			"state":        string(snap.State),
			"queued":       snap.Queued,
			"running":      nil,
			"last_tick":    snap.LastTickAt,
			"last_run":     snap.LastRunAt,
			"last_error":   snap.LastRunErr,
			"queued_goals": snap.QueuedGoals,
		}
		if snap.RunningGoal != nil {
			out["running"] = snap.RunningGoal
		}
		json.NewEncoder(w).Encode(out)
	case http.MethodPost:
		type req struct {
			Action string `json:"action"`
			GoalID string `json:"goal_id"`
		}
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		body.GoalID = strings.TrimSpace(body.GoalID)
		switch body.Action {
		case "enqueue":
			if body.GoalID == "" {
				json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "goal_id required"})
				return
			}
			s.app.GoalScheduler.Enqueue(body.GoalID)
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "action": "enqueued", "goal_id": body.GoalID})
		case "stop":
			s.app.GoalScheduler.Stop()
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "action": "stopped"})
		case "start":
			s.app.GoalScheduler.Start()
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "action": "started"})
		default:
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "unsupported action"})
		}
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *webServer) handleGoalOutcome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type req struct {
		GoalID        string            `json:"goal_id"`
		Outcome       string            `json:"outcome_description"`
		Rubric        []goal.RubricItem `json:"rubric"`
		MaxIterations int               `json:"max_iterations"`
	}
	var body req
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	if body.GoalID == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "goal_id required"})
		return
	}
	if s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.GoalSetOutcome == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "service not available"})
		return
	}
	if err := s.app.CommandServices.GoalSetOutcome(body.GoalID, body.Outcome, body.Rubric, body.MaxIterations); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "goal_id": body.GoalID})
}

func (s *webServer) handleGoalEvaluate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		goalID := strings.TrimSpace(r.URL.Query().Get("goal_id"))
		if goalID == "" {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "goal_id required"})
			return
		}
		if s.app == nil || s.app.DB == nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
			return
		}
		rec, err := s.app.DB.GetGoal(goalID)
		if err != nil || rec == nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "goal not found"})
			return
		}
		result := rec.Goal.EvaluationResult
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "evaluation": result})
	case http.MethodPost:
		type req struct {
			GoalID string `json:"goal_id"`
		}
		var body req
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		if body.GoalID == "" {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "goal_id required"})
			return
		}
		if s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.GoalEvaluate == nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "service not available"})
			return
		}
		result, err := s.app.CommandServices.GoalEvaluate(body.GoalID)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "evaluation": result, "goal_id": body.GoalID})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *webServer) goalsForStatus() []commands.GoalInfo {
	if s == nil || s.app == nil || s.app.CommandServices == nil || s.app.CommandServices.GoalList == nil {
		return nil
	}
	return s.app.CommandServices.GoalList()
}

func (s *webServer) getSession(id string) *webSession {
	if val, ok := s.sessions.Load(id); ok {
		return val.(*webSession)
	}
	ws := &webSession{permissionAllows: make(map[string]struct{})}
	if s.app != nil && s.app.DB != nil && id != "" {
		if messages, err := s.app.DB.GetMessages(id); err == nil {
			ws.messages = append([]types.Message(nil), messages...)
		}
	}
	s.sessions.Store(id, ws)
	return ws
}

func (s *webServer) ensureWebSession(id string) (string, error) {
	if s.app == nil || s.app.DB == nil {
		if id == "" {
			id = "default"
		}
		s.getSession(id)
		return id, nil
	}

	if id == "" {
		sess, err := s.app.DB.CreateSession(nil, fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04")))
		if err != nil {
			return "", err
		}
		s.getSession(sess.ID)
		return sess.ID, nil
	}

	if _, err := s.app.DB.GetSession(id); err == nil {
		s.getSession(id)
		return id, nil
	}

	sess, err := s.app.DB.CreateSession(nil, fmt.Sprintf("Web %s", time.Now().Format("01-02 15:04")))
	if err != nil {
		return "", err
	}
	s.getSession(sess.ID)
	return sess.ID, nil
}

func (ws *webSession) hasPermission(key string) bool {
	if ws == nil {
		return false
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.permissionAllows == nil {
		return false
	}
	_, ok := ws.permissionAllows[key]
	return ok
}

func (ws *webSession) allowPermission(key string) {
	if ws == nil || key == "" {
		return
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.permissionAllows == nil {
		ws.permissionAllows = make(map[string]struct{})
	}
	ws.permissionAllows[key] = struct{}{}
}

func (pr *pollRequest) appendEvent(evt map[string]any) {
	if pr == nil || evt == nil {
		return
	}
	pr.mu.Lock()
	pr.events = append(pr.events, evt)
	pr.mu.Unlock()
	// Notify SSE listeners (non-blocking)
	if pr.notifyCh != nil {
		select {
		case pr.notifyCh <- struct{}{}:
		default:
		}
	}
}

func webSessionMessageCount(ws *webSession) int {
	if ws == nil {
		return 0
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return len(ws.messages)
}

func webStatusEvent(sessionID string, ws *webSession, running bool, extra map[string]any) map[string]any {
	data := map[string]any{
		"session_id":    sessionID,
		"running":       running,
		"message_count": webSessionMessageCount(ws),
		"updated_at":    time.Now().Unix(),
	}
	for key, val := range extra {
		data[key] = val
	}
	return map[string]any{"event": "status", "data": data}
}

func webStatusEventForHarness(sessionID string, ws *webSession, event harness.Event) map[string]any {
	switch event.Type {
	case harness.EventTurnStarted:
		if turn, ok := event.Data.(int); ok {
			return webStatusEvent(sessionID, ws, true, map[string]any{"turn": turn})
		}
	case harness.EventTurnComplete:
		return webStatusEvent(sessionID, ws, false, nil)
	case harness.EventToolCall, harness.EventToolResult:
		return webStatusEvent(sessionID, ws, true, nil)
	case harness.EventUsage:
		return webStatusEvent(sessionID, ws, true, nil)
	case harness.EventError, harness.EventBudgetExceeded:
		return webStatusEvent(sessionID, ws, false, nil)
	}
	return nil
}

func webStepEventForHarness(event harness.Event) map[string]any {
	switch event.Type {
	case harness.EventTurnStarted:
		if turn, ok := event.Data.(int); ok {
			return webStepEvent("running", fmt.Sprintf("Turn %d", turn))
		}
	case harness.EventTurnComplete:
		return webStepEvent("complete", "Turn complete")
	case harness.EventToolCall:
		if td, ok := event.Data.(harness.ToolCallData); ok {
			return webStepEvent("running", "Run "+td.Name+": "+webToolTarget(td.Name, td.Input))
		}
	case harness.EventToolResult:
		if tr, ok := event.Data.(harness.ToolResultData); ok {
			status := "complete"
			if tr.IsError {
				status = "failed"
			}
			return webStepEvent(status, "Finish "+tr.Name+": "+webToolResultTarget(tr))
		}
	case harness.EventError:
		if errStr, ok := event.Data.(string); ok {
			return webStepEvent("failed", errStr)
		}
	}
	return nil
}

func (pr *pollRequest) registerPermission(req *webPermissionRequest) {
	if pr == nil || req == nil {
		return
	}
	pr.mu.Lock()
	if pr.permissions == nil {
		pr.permissions = make(map[string]*webPermissionRequest)
	}
	pr.permissions[req.id] = req
	pr.mu.Unlock()
}

func (pr *pollRequest) resolvePermission(id string, decision types.PermissionDecision, cacheSession bool) bool {
	if pr == nil || id == "" {
		return false
	}
	pr.mu.Lock()
	req, ok := pr.permissions[id]
	if ok {
		delete(pr.permissions, id)
	}
	pr.mu.Unlock()
	if !ok || req == nil {
		return false
	}
	if cacheSession && decision.Behavior == "allow" && req.allowSession != nil {
		if err := req.allowSession(req.sessionKey); err != nil {
			log.Printf("[permission] save session approval failed: %v", err)
		}
	}
	pr.appendPermissionResolution(req, decision, cacheSession, "resolved")
	select {
	case req.response <- decision:
	default:
	}
	return true
}

func (pr *pollRequest) denyPendingPermissions(reason string) {
	if pr == nil {
		return
	}
	pr.mu.Lock()
	pending := make([]*webPermissionRequest, 0, len(pr.permissions))
	for id, req := range pr.permissions {
		pending = append(pending, req)
		delete(pr.permissions, id)
	}
	pr.mu.Unlock()

	for _, req := range pending {
		pr.appendPermissionResolution(req, types.PermissionDecision{Behavior: "deny", Reason: reason}, false, "canceled")
		select {
		case req.response <- types.PermissionDecision{Behavior: "deny", Reason: reason}:
		default:
		}
	}
}

func (pr *pollRequest) cancelPermission(id string, reason string) bool {
	if pr == nil || id == "" {
		return false
	}
	pr.mu.Lock()
	req, ok := pr.permissions[id]
	if ok {
		delete(pr.permissions, id)
	}
	pr.mu.Unlock()
	if !ok || req == nil {
		return false
	}
	pr.appendPermissionResolution(req, types.PermissionDecision{Behavior: "deny", Reason: reason}, false, "canceled")
	return true
}

func (pr *pollRequest) appendPermissionResolution(req *webPermissionRequest, decision types.PermissionDecision, cacheSession bool, status string) {
	if pr == nil || req == nil {
		return
	}
	if status == "" {
		status = "resolved"
	}
	action := decision.Behavior
	if cacheSession && decision.Behavior == "allow" {
		action = "allow_session"
	}
	pr.appendEvent(map[string]any{
		"event": "permission_resolved",
		"data": map[string]any{
			"id":      req.id,
			"status":  status,
			"action":  action,
			"reason":  decision.Reason,
			"allowed": decision.Behavior == "allow",
		},
	})
}

type webPermissionBroker struct {
	server    *webServer
	requestID string
	sessionID string
	pr        *pollRequest
	ws        *webSession
	store     webSessionPermissionStore
}

func newWebPermissionBroker(requestID string, sessionID string, pr *pollRequest, ws *webSession, store webSessionPermissionStore) *webPermissionBroker {
	return newWebPermissionBrokerWithServer(nil, requestID, sessionID, pr, ws, store)
}

func newWebPermissionBrokerWithServer(server *webServer, requestID string, sessionID string, pr *pollRequest, ws *webSession, store webSessionPermissionStore) *webPermissionBroker {
	return &webPermissionBroker{server: server, requestID: requestID, sessionID: sessionID, pr: pr, ws: ws, store: store}
}

func (b *webPermissionBroker) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if b == nil {
		return types.PermissionDecision{Behavior: "deny", Reason: "web permission broker unavailable"}
	}

	key := webPermissionKey(data)
	if b.ws != nil && b.ws.hasPermission(key) {
		return types.PermissionDecision{
			Behavior: "allow",
			Reason:   "allowed for session",
			Rule:     key,
		}
	}
	sessionID := b.sessionID
	if sessionID == "" {
		sessionID = data.SessionID
	}
	if b.store != nil && sessionID != "" {
		allowed, err := b.store.HasSessionPermission(sessionID, key)
		if err != nil {
			log.Printf("[permission] load session approval failed: %v", err)
		} else if allowed {
			if b.ws != nil {
				b.ws.allowPermission(key)
			}
			return types.PermissionDecision{
				Behavior: "allow",
				Reason:   "allowed for session",
				Rule:     key,
			}
		}
	}

	req := &webPermissionRequest{
		id:         fmt.Sprintf("perm_%d", reqCounter.Add(1)),
		data:       data,
		sessionKey: key,
		response:   make(chan types.PermissionDecision, 1),
	}
	req.allowSession = func(key string) error {
		if b.ws != nil {
			b.ws.allowPermission(key)
		}
		if b.store != nil && sessionID != "" {
			return b.store.SaveSessionPermission(sessionID, key)
		}
		return nil
	}
	if b.pr != nil {
		b.pr.registerPermission(req)
		b.pr.appendEvent(map[string]any{
			"event": "permission",
			"data": map[string]any{
				"request_id": b.requestID,
				"id":         req.id,
				"tool_name":  data.ToolName,
				"reason":     data.Reason,
				"rule":       data.Rule,
				"input":      data.Input,
				"preview":    webPermissionPreview(data),
				"diff":       webPermissionDiffFor(data),
			},
		})
	}
	if b.server != nil {
		b.server.recordRuntimeLog("permission", data.ToolName)
	}

	select {
	case decision := <-req.response:
		return decision
	case <-ctx.Done():
		if b.pr != nil {
			b.pr.cancelPermission(req.id, "permission request canceled")
		}
		return types.PermissionDecision{Behavior: "deny", Reason: "permission request canceled"}
	}
}

func webPermissionKey(data types.PermissionRequestData) string {
	payload := map[string]any{
		"tool":  data.ToolName,
		"input": data.Input,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return data.ToolName
	}
	return string(raw)
}

func webPermissionPreview(data types.PermissionRequestData) string {
	switch data.ToolName {
	case "write":
		if content, ok := data.Input["content"]; ok {
			return fmt.Sprintf("%v", content)
		}
	case "edit":
		return fmt.Sprintf("old=%v\nnew=%v", data.Input["old_string"], data.Input["new_string"])
	case "patch":
		return fmt.Sprintf("old=%v\nnew=%v", data.Input["old_lines"], data.Input["new_lines"])
	case "bash":
		if command, ok := data.Input["command"]; ok {
			s := fmt.Sprintf("%v", command)
			if len(s) > 120 {
				s = s[:117] + "..."
			}
			return s
		}
	}
	if reason := strings.TrimSpace(data.Reason); reason != "" {
		return reason
	}
	return fmt.Sprintf("%+v", data.Input)
}

func webPermissionDiffFor(data types.PermissionRequestData) *webPermissionDiff {
	file := webInputString(data.Input, "file_path")
	switch data.ToolName {
	case "write":
		content := webInputString(data.Input, "content")
		lines, truncated := webDiffLines("add", splitWebLines(content), webPermissionDiffLineLimit)
		return &webPermissionDiff{
			File:      file,
			Kind:      "write",
			Summary:   fmt.Sprintf("write %d line(s)", len(splitWebLines(content))),
			Lines:     lines,
			Truncated: truncated,
		}
	case "edit":
		oldLines := splitWebLines(webInputString(data.Input, "old_string"))
		newLines := splitWebLines(webInputString(data.Input, "new_string"))
		lines, truncated := webReplaceDiffLines(oldLines, newLines)
		return &webPermissionDiff{
			File:      file,
			Kind:      "edit",
			Summary:   fmt.Sprintf("replace %d line(s) with %d line(s)", len(oldLines), len(newLines)),
			Lines:     lines,
			Truncated: truncated,
		}
	case "patch":
		oldLines := webInputStringSlice(data.Input, "old_lines")
		newLines := webInputStringSlice(data.Input, "new_lines")
		lines, truncated := webReplaceDiffLines(oldLines, newLines)
		if ctx := webInputString(data.Input, "change_context"); ctx != "" {
			contextLine := webPermissionDiffLine{Type: "context", Text: "@@ " + ctx}
			lines = append([]webPermissionDiffLine{contextLine}, lines...)
		}
		return &webPermissionDiff{
			File:      file,
			Kind:      "patch",
			Summary:   fmt.Sprintf("patch %d line(s) to %d line(s)", len(oldLines), len(newLines)),
			Lines:     lines,
			Truncated: truncated,
		}
	default:
		return nil
	}
}

func webInputString(input map[string]any, key string) string {
	if input == nil {
		return ""
	}
	if val, ok := input[key]; ok && val != nil {
		return fmt.Sprintf("%v", val)
	}
	return ""
}

func webInputStringSlice(input map[string]any, key string) []string {
	if input == nil {
		return nil
	}
	val, ok := input[key]
	if !ok || val == nil {
		return nil
	}
	switch v := val.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, fmt.Sprintf("%v", item))
		}
		return out
	default:
		return splitWebLines(fmt.Sprintf("%v", val))
	}
}

func splitWebLines(text string) []string {
	if text == "" {
		return []string{""}
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func webReplaceDiffLines(oldLines, newLines []string) ([]webPermissionDiffLine, bool) {
	lines := make([]webPermissionDiffLine, 0, len(oldLines)+len(newLines))
	for _, line := range oldLines {
		lines = append(lines, webPermissionDiffLine{Type: "remove", Text: line})
	}
	for _, line := range newLines {
		lines = append(lines, webPermissionDiffLine{Type: "add", Text: line})
	}
	return webLimitDiffLines(lines, webPermissionDiffLineLimit)
}

func webDiffLines(kind string, raw []string, limit int) ([]webPermissionDiffLine, bool) {
	lines := make([]webPermissionDiffLine, 0, len(raw))
	for _, line := range raw {
		lines = append(lines, webPermissionDiffLine{Type: kind, Text: line})
	}
	return webLimitDiffLines(lines, limit)
}

func webLimitDiffLines(lines []webPermissionDiffLine, limit int) ([]webPermissionDiffLine, bool) {
	if limit <= 0 || len(lines) <= limit {
		return lines, false
	}
	return append([]webPermissionDiffLine(nil), lines[:limit]...), true
}

// ============================================================================
// handleStart — POST 启动一次 AI 对话，返回 request_id
// 前端拿到 request_id 后通过 GET /api/poll 轮询获取事件
// ============================================================================

func (s *webServer) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req webStartRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.SessionID == "" {
		sessionID, err := s.ensureWebSession("")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req.SessionID = sessionID
	} else {
		sessionID, err := s.ensureWebSession(req.SessionID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req.SessionID = sessionID
	}

	log.Printf("[start] session=%s msg=%q", req.SessionID, vault.ScrubSecrets(req.Message))

	ws := s.getSession(req.SessionID)
	ws.mu.Lock()
	plan := s.planWebStart(req.SessionID, ws, req)
	ws.mu.Unlock()
	if plan.sessionID != "" && plan.sessionID != req.SessionID {
		req.SessionID = plan.sessionID
		ws = s.getSession(req.SessionID)
	}

	reqID := fmt.Sprintf("req_%d", reqCounter.Add(1))
	ctx, cancel := context.WithCancel(context.Background())
	pr := &pollRequest{cancelFn: cancel, sessionID: req.SessionID, metadata: plan.metadata, notifyCh: make(chan struct{}, 64)}
	s.requests.Store(reqID, pr)
	pr.appendEvent(webStatusEvent(req.SessionID, ws, true, map[string]any{"turn": 0}))
	if goalEvt := webGoalEventFromMetadata(plan.metadata, "active"); goalEvt != nil {
		pr.appendEvent(goalEvt)
	}
	if stepEvt := s.startGoalStepRun(plan.metadata); stepEvt != nil {
		pr.appendEvent(stepEvt)
	}

	if !plan.runHarness {
		if stepEvt := s.finishGoalStepRun(plan.metadata, nil); stepEvt != nil {
			pr.appendEvent(stepEvt)
		}
		if plan.updateSession {
			ws.mu.Lock()
			ws.messages = plan.sessionMessages
			ws.mu.Unlock()
			s.sessions.Store(req.SessionID, ws)
		}
		for _, evt := range plan.events {
			s.recordRuntimeEvent(evt)
			pr.appendEvent(evt)
		}
		pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
		pr.done.Store(true)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"request_id": reqID, "session_id": req.SessionID})
		log.Printf("[start] created req=%s", reqID)
		return
	}

	h, _, err := s.app.NewHarness(&req.SessionID, s.app.Config.MaxTurns)
	if err != nil {
		log.Printf("[start] NewHarness error: %v", err)
		s.recordRuntimeLog("error", err.Error())
		if stepEvt := s.finishGoalStepRun(plan.metadata, err); stepEvt != nil {
			pr.appendEvent(stepEvt)
		}
		s.requests.Delete(reqID)
		cancel()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.SetPermissionRequester(newWebPermissionBrokerWithServer(s, reqID, req.SessionID, pr, ws, s.app.DB))

	go func() {
		defer func() {
			pr.done.Store(true)
			log.Printf("[start] req=%s done", reqID)
		}()

		go func() {
			defer h.CloseEvents()
			msgs, runErr := h.Run(ctx, plan.messages)
			if runErr != nil {
				s.finishWebGoalRunState(pr, plan.metadata, runErr)
				if isGoalAbortError(runErr) {
					pr.appendEvent(map[string]any{"event": "abort", "data": "Command aborted"})
					pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
				} else {
					errMsg := webFriendlyRuntimeError(runErr.Error())
					s.recordRuntimeLog("error", errMsg)
					pr.appendEvent(map[string]any{"event": "error", "data": errMsg})
					pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
				}
			} else {
				s.finishWebGoalRunState(pr, plan.metadata, nil)
				ws.mu.Lock()
				ws.messages = msgs
				ws.mu.Unlock()
				s.sessions.Store(req.SessionID, ws)
				pr.appendEvent(webStatusEvent(req.SessionID, ws, false, nil))
			}
		}()

		toolCalls := make(map[string]webToolCallState)
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-h.Events():
				if !ok {
					return
				}
				evt := harnessEventToMapWithState(event, toolCalls)
				if evt != nil {
					if event.Type == harness.EventToolResult {
						if data, ok := evt["data"].(map[string]any); ok {
							if summary, ok := data["test_summary"].(*webTestSummary); ok {
								s.recordTestHistory(summary)
							}
						}
					}
					s.recordRuntimeEvent(evt)
					pr.appendEvent(evt)
				}
				statusEvt := webStatusEventForHarness(req.SessionID, ws, event)
				if statusEvt != nil {
					pr.appendEvent(statusEvt)
				}
				stepEvt := webStepEventForHarness(event)
				if stepEvt != nil {
					pr.appendEvent(stepEvt)
				}
			}
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"request_id": reqID, "session_id": req.SessionID})
	log.Printf("[start] created req=%s", reqID)
}

// ============================================================================
// handlePoll — GET 轮询获取事件
// 参数: ?request_id=xxx&after=0  (after 是上次已消费的事件索引)
// ============================================================================

func (s *webServer) planWebStart(sessionID string, ws *webSession, req webStartRequest) webStartPlan {
	messages := make([]types.Message, len(ws.messages))
	copy(messages, ws.messages)

	makeUserMessage := func(text string) types.Message {
		return types.Message{
			Role:  types.RoleUser,
			Parts: []types.ContentPart{types.TextContent{Text: text}},
		}
	}

	input := req.Message
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "/") {
		plan := webStartPlan{
			runHarness: true,
			messages:   append(messages, makeUserMessage(input)),
		}
		s.attachGoalStepRunMetadata(plan.metadata, &plan, sessionID, req)
		return plan
	}

	command, args, ok := s.parseWebSlashCommand(trimmed)
	if !ok {
		return webStartPlan{
			events: []map[string]any{{"event": "error", "data": "command system is not initialized"}},
		}
	}
	if command == nil {
		name := trimmed
		if fields := strings.Fields(trimmed); len(fields) > 0 {
			name = fields[0]
		}
		return webStartPlan{
			events: []map[string]any{{"event": "error", "data": fmt.Sprintf("unknown command: %s", name)}},
		}
	}

	result, err := command.Handler.Handle(context.Background(), args, s.webCommandContext(sessionID, ws, messages, trimmed))
	if err != nil {
		return webStartPlan{
			events: []map[string]any{{"event": "error", "data": fmt.Sprintf("command failed: %v", err)}},
		}
	}

	if commands.ShouldRunHarness(command.Def, result) {
		runSessionID := sessionID
		if restoreID, _ := result.Metadata["restore_session_id"].(string); restoreID != "" {
			runSessionID = restoreID
			restored, err := s.webMessagesForSession(restoreID)
			if err != nil {
				return webStartPlan{
					events: []map[string]any{{"event": "error", "data": fmt.Sprintf("restore session failed: %v", err)}},
				}
			}
			messages = restored
		}
		plan := webStartPlan{
			runHarness: true,
			messages:   append(messages, makeUserMessage(result.Content)),
			metadata:   result.Metadata,
			sessionID:  runSessionID,
		}
		s.attachGoalStepRunMetadata(plan.metadata, &plan, runSessionID, req)
		return plan
	}

	events := make([]map[string]any, 0, 4)
	updateSession := false
	sessionMessages := messages
	if clear, _ := result.Metadata["clear"].(bool); clear {
		events = append(events, map[string]any{"event": "clear", "data": true})
		sessionMessages = nil
		updateSession = true
		if s.app != nil && s.app.DB != nil {
			_ = s.app.DB.ClearMessages(sessionID)
		}
	}
	if result.Content != "" && result.Action != commands.ActionCompact && result.Action != commands.ActionAbort {
		events = append(events,
			map[string]any{"event": "delta", "data": result.Content},
			map[string]any{"event": "content_done", "data": result.Content},
		)
	}
	if result.Action == commands.ActionCompact {
		events = append(events, map[string]any{"event": "compact", "data": result.Content})
	}
	if result.Action == commands.ActionAbort {
		events = append(events, map[string]any{"event": "exit", "data": result.Content})
	}
	return webStartPlan{
		events:          events,
		updateSession:   updateSession,
		sessionMessages: sessionMessages,
	}
}

func (s *webServer) attachGoalStepRunMetadata(metadata map[string]any, plan *webStartPlan, sessionID string, req webStartRequest) {
	if plan == nil {
		return
	}
	goalID := strings.TrimSpace(req.GoalID)
	stepID := strings.TrimSpace(req.GoalStepID)
	if goalID == "" || stepID == "" {
		return
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadata["goal_id"] = goalID
	metadata["goal_step_id"] = stepID
	metadata["goal_step_run"] = true
	metadata["goal_step_source"] = strings.TrimSpace(req.Source)
	if _, ok := metadata["session_id"]; !ok && strings.TrimSpace(sessionID) != "" {
		metadata["session_id"] = sessionID
	}
	if _, ok := metadata["description"]; !ok {
		if goalInfo := s.webGoalInfo(goalID); goalInfo != nil {
			metadata["description"] = goalInfo.Description
			metadata["steps"] = goalInfo.Steps
		}
	}
	plan.metadata = metadata
}

func (s *webServer) startGoalStepRun(metadata map[string]any) map[string]any {
	return s.updateGoalStepRun(metadata, "start", "")
}

func webGoalStepRunMetadata(metadata map[string]any) bool {
	if metadata == nil {
		return false
	}
	run, _ := metadata["goal_step_run"].(bool)
	return run
}

func (s *webServer) finishGoalStepRun(metadata map[string]any, runErr error) map[string]any {
	if runErr == nil {
		return s.updateGoalStepRun(metadata, "done", "自动完成：本轮执行已结束")
	}
	reason := webFriendlyRuntimeError(runErr.Error())
	if isGoalAbortError(runErr) {
		reason = "执行已中止"
	}
	return s.updateGoalStepRun(metadata, "fail", reason)
}

func (s *webServer) finishWebGoalRunState(pr *pollRequest, metadata map[string]any, runErr error) {
	stepEvt := s.finishGoalStepRun(metadata, runErr)
	if stepEvt != nil && pr != nil {
		pr.appendEvent(stepEvt)
	}
	if webGoalStepRunMetadata(metadata) {
		if stepEvt == nil && pr != nil {
			if goalEvt := webGoalEventFromMetadata(metadata, "active"); goalEvt != nil {
				pr.appendEvent(goalEvt)
			}
		}
		return
	}
	if s != nil && s.app != nil {
		s.app.finishGoalFromMetadata(metadata, runErr)
	}
	status := "complete"
	if isGoalAbortError(runErr) {
		status = "paused"
	} else if runErr != nil {
		status = "failed"
	}
	if pr != nil {
		if goalEvt := webGoalEventFromMetadata(metadata, status); goalEvt != nil {
			pr.appendEvent(goalEvt)
		}
	}
}

func (s *webServer) updateGoalStepRun(metadata map[string]any, action string, detail string) map[string]any {
	if s == nil || s.app == nil || s.app.CommandServices == nil || metadata == nil {
		return nil
	}
	if run, _ := metadata["goal_step_run"].(bool); !run {
		return nil
	}
	goalID, _ := metadata["goal_id"].(string)
	stepID, _ := metadata["goal_step_id"].(string)
	goalID = strings.TrimSpace(goalID)
	stepID = strings.TrimSpace(stepID)
	if goalID == "" || stepID == "" || s.app.CommandServices.GoalStepUpdate == nil {
		return nil
	}
	step, err := s.app.CommandServices.GoalStepUpdate(goalID, stepID, action, truncateForWebEvent(detail, 220))
	if err != nil {
		s.recordRuntimeLog("error", err.Error())
		return nil
	}
	metadata["goal_step"] = step
	metadata["steps"] = mergeGoalStepMetadata(metadata["steps"], step)
	if goals := s.goalsForStatus(); len(goals) > 0 {
		for _, goalInfo := range goals {
			if goalInfo.ID == goalID {
				metadata["description"] = goalInfo.Description
				metadata["steps"] = goalInfo.Steps
				return webGoalEventFromGoalInfo(goalInfo)
			}
		}
	}
	return webGoalEventFromMetadata(metadata, "active")
}

func mergeGoalStepMetadata(existing any, step commands.GoalStepInfo) []commands.GoalStepInfo {
	steps, ok := existing.([]commands.GoalStepInfo)
	if !ok {
		return []commands.GoalStepInfo{step}
	}
	out := append([]commands.GoalStepInfo(nil), steps...)
	for i := range out {
		if out[i].ID == step.ID {
			out[i] = step
			return out
		}
	}
	return append(out, step)
}

func (s *webServer) webGoalInfo(goalID string) *commands.GoalInfo {
	goals := s.goalsForStatus()
	for i := range goals {
		if goals[i].ID == goalID {
			return &goals[i]
		}
	}
	return nil
}

func (s *webServer) webMessagesForSession(sessionID string) ([]types.Message, error) {
	if sessionID == "" {
		return nil, nil
	}
	if s.app != nil && s.app.DB != nil {
		if _, err := s.app.DB.GetSession(sessionID); err != nil {
			return nil, err
		}
		messages, err := s.app.DB.GetMessages(sessionID)
		if err != nil {
			return nil, err
		}
		return messages, nil
	}
	ws := s.getSession(sessionID)
	ws.mu.Lock()
	defer ws.mu.Unlock()
	messages := make([]types.Message, len(ws.messages))
	copy(messages, ws.messages)
	return messages, nil
}

func webGoalEventFromMetadata(metadata map[string]any, status string) map[string]any {
	if metadata == nil {
		return nil
	}
	id, _ := metadata["goal_id"].(string)
	if strings.TrimSpace(id) == "" {
		return nil
	}
	description, _ := metadata["description"].(string)
	sessionID, _ := metadata["session_id"].(string)
	if restoreID, _ := metadata["restore_session_id"].(string); restoreID != "" {
		sessionID = restoreID
	}
	tokenBudget := 0
	switch v := metadata["token_budget"].(type) {
	case int:
		tokenBudget = v
	case int64:
		tokenBudget = int(v)
	case float64:
		tokenBudget = int(v)
	case uint32:
		tokenBudget = int(v)
	}
	return map[string]any{"event": "goal_update", "data": map[string]any{
		"id":           id,
		"description":  description,
		"session_id":   sessionID,
		"status":       status,
		"token_budget": tokenBudget,
		"steps":        metadata["steps"],
		"resume":       metadata["resume_goal"],
		"updated_at":   time.Now().Unix(),
	}}
}

func webGoalEventFromGoalInfo(info commands.GoalInfo) map[string]any {
	return map[string]any{"event": "goal_update", "data": map[string]any{
		"id":             info.ID,
		"description":    info.Description,
		"session_id":     info.SessionID,
		"status":         info.Status,
		"token_progress": info.TokenProgress,
		"token_count":    info.TokenCount,
		"token_budget":   info.TokenBudget,
		"steps":          info.Steps,
		"updated_at":     time.Now().Unix(),
	}}
}

func (s *webServer) parseWebSlashCommand(input string) (*commands.Command, []string, bool) {
	if s.app == nil || s.app.CommandRegistry == nil {
		return nil, nil, false
	}
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, nil, true
	}
	cmd, ok := s.app.CommandRegistry.Get(fields[0])
	if !ok {
		return nil, fields[1:], true
	}
	return cmd, fields[1:], true
}

func (s *webServer) webCommandContext(sessionID string, ws *webSession, messages []types.Message, input string) commands.CommandContext {
	workingDir := ""
	services := (*commands.ServiceContext)(nil)
	if s.app != nil {
		if s.app.CommandServices != nil {
			svcCopy := *s.app.CommandServices
			services = &svcCopy
		}
		if s.app.Config != nil {
			workingDir = s.app.Config.WorkingDir
		}
	}
	if services != nil {
		if services.WorkingDir != "" {
			workingDir = services.WorkingDir
		}
		services.OnCompact = func() error {
			return s.compactWebSession(sessionID, ws)
		}
	}
	return commands.CommandContext{
		SessionID:  sessionID,
		WorkingDir: workingDir,
		Input:      input,
		Messages:   messages,
		Services:   services,
	}
}

func (s *webServer) compactWebSession(sessionID string, ws *webSession) error {
	if ws == nil {
		ws = s.getSession(sessionID)
	}
	if len(ws.messages) == 0 {
		return nil
	}
	summary := types.Message{
		Role: types.RoleSystem,
		Parts: []types.ContentPart{types.TextContent{
			Text: summarizeWebMessages(ws.messages),
		}},
	}
	keepFrom := webCompactKeepFrom(ws.messages, 5)
	recent := append([]types.Message(nil), ws.messages[keepFrom:]...)
	ws.messages = append([]types.Message{summary}, recent...)
	s.sessions.Store(sessionID, ws)
	if s.app != nil && s.app.DB != nil {
		if err := s.app.DB.ClearMessages(sessionID); err != nil {
			return err
		}
		for i := range ws.messages {
			ws.messages[i].SessionID = sessionID
			if err := s.app.DB.SaveMessage(&ws.messages[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

func webCompactKeepFrom(messages []types.Message, keepUsers int) int {
	if keepUsers <= 0 {
		return len(messages)
	}
	userCount := 0
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == types.RoleUser {
			userCount++
			if userCount >= keepUsers {
				return i
			}
		}
	}
	return len(messages)
}

func summarizeWebMessages(messages []types.Message) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[context compact summary]\n%d earlier messages were compacted.\n", len(messages)))
	for i, msg := range messages {
		if i >= 8 {
			sb.WriteString("...\n")
			break
		}
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				content := text.Text
				if len(content) > 160 {
					content = content[:160] + "..."
				}
				sb.WriteString(fmt.Sprintf("[%s] %s\n", msg.Role, content))
			}
		}
	}
	return sb.String()
}

// ============================================================================
// handleStream — SSE 流式端点 (替代轮询)
// ============================================================================

func (s *webServer) handleStream(w http.ResponseWriter, r *http.Request) {
	reqID := r.URL.Query().Get("request_id")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	val, ok := s.requests.Load(reqID)
	if !ok {
		fmt.Fprintf(w, "event: done\ndata: {}\n\n")
		flusher.Flush()
		return
	}

	pr := val.(*pollRequest)
	ctx := r.Context()
	after := 0

	// Send existing events first
	pr.mu.Lock()
	for i, evt := range pr.events {
		if i >= after {
			writeSSEEvent(w, evt)
		}
	}
	after = len(pr.events)
	pr.mu.Unlock()
	flusher.Flush()

	// Listen for new events via notifyCh
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pr.notifyCh:
			pr.mu.Lock()
			for i := after; i < len(pr.events); i++ {
				writeSSEEvent(w, pr.events[i])
			}
			after = len(pr.events)
			isDone := pr.done.Load()
			pr.mu.Unlock()
			flusher.Flush()
			if isDone {
				fmt.Fprintf(w, "event: done\ndata: {}\n\n")
				flusher.Flush()
				return
			}
		case <-ticker.C:
			pr.mu.Lock()
			isDone := pr.done.Load()
			hasNew := len(pr.events) > after
			pr.mu.Unlock()
			if isDone && !hasNew {
				fmt.Fprintf(w, "event: done\ndata: {}\n\n")
				flusher.Flush()
				return
			}
		}
	}
}

func writeSSEEvent(w io.Writer, evt map[string]any) {
	eventType, _ := evt["event"].(string)
	if eventType == "" {
		eventType = "message"
	}
	data, _ := json.Marshal(evt)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, data)
}

func (s *webServer) handlePoll(w http.ResponseWriter, r *http.Request) {
	reqID := r.URL.Query().Get("request_id")
	afterStr := r.URL.Query().Get("after")
	after := 0
	if afterStr != "" {
		fmt.Sscanf(afterStr, "%d", &after)
	}

	val, ok := s.requests.Load(reqID)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"events": []any{}, "done": true})
		return
	}

	pr := val.(*pollRequest)
	pr.mu.Lock()
	events := pr.events
	isDone := pr.done.Load()
	pr.mu.Unlock()

	var newEvents []map[string]any
	if after < len(events) {
		newEvents = events[after:]
	}

	if isDone && len(newEvents) == 0 {
		s.requests.Delete(reqID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"events": newEvents,
		"done":   isDone && after >= len(events),
		"next":   len(events),
	})
}

// ============================================================================
// handleAbort — POST 中止请求
// ============================================================================

func (s *webServer) handleAbort(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	body, _ := io.ReadAll(r.Body)
	var req struct {
		RequestID string `json:"request_id"`
	}
	json.Unmarshal(body, &req)

	if val, ok := s.requests.Load(req.RequestID); ok {
		pr := val.(*pollRequest)
		if pr.cancelFn != nil {
			pr.cancelFn()
		}
		s.recordRuntimeLog("abort", req.RequestID)
		pr.denyPendingPermissions("request aborted")
		if stepEvt := s.finishGoalStepRun(pr.metadata, context.Canceled); stepEvt != nil {
			pr.appendEvent(stepEvt)
		} else if goalEvt := s.pauseGoalFromRequest(pr); goalEvt != nil {
			pr.appendEvent(goalEvt)
		}
		if pr.sessionID != "" {
			pr.appendEvent(webStatusEvent(pr.sessionID, s.getSession(pr.sessionID), false, nil))
		}
		pr.done.Store(true)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *webServer) pauseGoalFromRequest(pr *pollRequest) map[string]any {
	if s == nil || s.app == nil || pr == nil || pr.metadata == nil {
		return nil
	}
	goalID, _ := pr.metadata["goal_id"].(string)
	if strings.TrimSpace(goalID) == "" {
		return nil
	}
	if err := s.app.pauseGoalFromMetadata(pr.metadata); err != nil {
		s.recordRuntimeLog("error", err.Error())
		return nil
	}
	return webGoalEventFromMetadata(pr.metadata, "paused")
}

func (s *webServer) handlePermission(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req struct {
		RequestID    string `json:"request_id"`
		PermissionID string `json:"permission_id"`
		Action       string `json:"action"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	val, ok := s.requests.Load(req.RequestID)
	if !ok {
		http.Error(w, "request not found", http.StatusNotFound)
		return
	}

	decision := types.PermissionDecision{Behavior: "deny", Reason: "denied by user"}
	cacheSession := false
	switch req.Action {
	case "allow":
		decision = types.PermissionDecision{Behavior: "allow", Reason: "approved by user"}
	case "allow_session":
		decision = types.PermissionDecision{Behavior: "allow", Reason: "approved for session by user"}
		cacheSession = true
	case "deny":
	default:
		http.Error(w, "invalid permission action", http.StatusBadRequest)
		return
	}

	pr := val.(*pollRequest)
	if !pr.resolvePermission(req.PermissionID, decision, cacheSession) {
		http.Error(w, "permission request not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// ============================================================================
// 事件转换
// ============================================================================

func harnessEventToMap(event harness.Event) map[string]any {
	return harnessEventToMapWithState(event, nil)
}

func harnessEventToMapWithState(event harness.Event, toolCalls map[string]webToolCallState) map[string]any {
	switch event.Type {
	case harness.EventTurnStarted:
		if turn, ok := event.Data.(int); ok {
			return map[string]any{"event": "turn_start", "data": map[string]int{"turn": turn}}
		}
	case harness.EventTurnComplete:
		return map[string]any{"event": "turn_done", "data": "{}"}
	case harness.EventContentDelta:
		if delta, ok := event.Data.(string); ok {
			return map[string]any{"event": "delta", "data": delta}
		}
	case harness.EventContentDone:
		if text, ok := event.Data.(string); ok {
			return map[string]any{"event": "content_done", "data": text}
		}
	case harness.EventToolCall:
		if td, ok := event.Data.(harness.ToolCallData); ok {
			if toolCalls != nil && td.ID != "" {
				toolCalls[td.ID] = webToolCallState{Name: td.Name, Input: copyWebToolInput(td.Input)}
			}
			return map[string]any{"event": "tool", "data": map[string]any{
				"id": td.ID, "name": td.Name, "input": td.Input, "status": td.Status,
				"target": webToolTarget(td.Name, td.Input), "timestamp_ms": time.Now().UnixMilli(),
				"diff": webToolDiffFor(td.Name, td.Input),
			}}
		}
	case harness.EventToolResult:
		if tr, ok := event.Data.(harness.ToolResultData); ok {
			status := "done"
			if tr.IsError {
				status = "error"
			}
			var diff *webPermissionDiff
			var testSummary *webTestSummary
			if toolCalls != nil {
				if call, ok := toolCalls[tr.CallID]; ok {
					diff = webToolDiffFor(call.Name, call.Input)
					testSummary = webTestSummaryForTool(call.Name, call.Input, tr.Content, tr.IsError)
				}
			}
			target := webToolResultTarget(tr)
			if diff != nil && strings.TrimSpace(diff.File) != "" {
				target = truncateForWebEvent(diff.File, 120)
			}
			return map[string]any{"event": "tool_result", "data": map[string]any{
				"name": tr.Name, "content": tr.Content, "isError": tr.IsError,
				"callId": tr.CallID, "file": tr.File, "status": status,
				"target": target, "timestamp_ms": time.Now().UnixMilli(),
				"diff": diff, "test_summary": testSummary,
			}}
		}
	case harness.EventError:
		if errStr, ok := event.Data.(string); ok {
			return map[string]any{"event": "error", "data": errStr}
		}
	case harness.EventBudgetExceeded:
		return map[string]any{"event": "budget", "data": "budget exceeded"}
	case harness.EventCompact:
		if info, ok := event.Data.(string); ok {
			return map[string]any{"event": "compact", "data": info}
		}
	case harness.EventThinking:
		if delta, ok := event.Data.(string); ok {
			return map[string]any{"event": "thinking", "data": delta}
		}
	case harness.EventUsage:
		if u, ok := event.Data.(harness.UsageData); ok {
			return map[string]any{"event": "usage", "data": map[string]any{
				"input": u.InputTokens, "output": u.OutputTokens,
			}}
		}
	}
	return nil
}

func copyWebToolInput(input map[string]any) map[string]any {
	if input == nil {
		return nil
	}
	out := make(map[string]any, len(input))
	for key, val := range input {
		out[key] = val
	}
	return out
}

func webToolDiffFor(toolName string, input map[string]any) *webPermissionDiff {
	if toolName == "" || input == nil {
		return nil
	}
	return webPermissionDiffFor(types.PermissionRequestData{
		ToolName: toolName,
		Input:    input,
	})
}

func webToolTarget(name string, input map[string]any) string {
	if len(input) == 0 {
		return name
	}
	preferred := []string{"file_path", "path", "command", "pattern", "query", "url"}
	for _, key := range preferred {
		if val, ok := input[key]; ok && val != nil {
			text := fmt.Sprintf("%v", val)
			if strings.TrimSpace(text) != "" {
				return truncateForWebEvent(text, 120)
			}
		}
	}
	for key, val := range input {
		if val == nil {
			continue
		}
		text := strings.TrimSpace(fmt.Sprintf("%s=%v", key, val))
		if text != "" {
			return truncateForWebEvent(text, 120)
		}
	}
	return name
}

func webToolResultTarget(tr harness.ToolResultData) string {
	if strings.TrimSpace(tr.File) != "" {
		return truncateForWebEvent(tr.File, 120)
	}
	return truncateForWebEvent(tr.Name, 120)
}

func webTestSummaryForTool(name string, input map[string]any, output string, isErr bool) *webTestSummary {
	if name != "bash" {
		return nil
	}
	command := webInputString(input, "command")
	if !strings.Contains(command, "go test") {
		return nil
	}
	if summary := webGoTestJSONSummary(command, output, isErr); summary != nil {
		return summary
	}
	summary := &webTestSummary{
		Command: command,
		Status:  "passed",
	}
	if isErr {
		summary.Status = "failed"
	}
	lines := splitWebLines(output)
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if match := goTestPackageLineRE.FindStringSubmatch(trimmed); match != nil {
			status := match[1]
			if status == "ok" {
				status = "passed"
			} else if status == "FAIL" {
				status = "failed"
				summary.Status = "failed"
			} else {
				status = "skipped"
			}
			pkg := webTestPackageInfo{Package: match[2], Status: status}
			if len(match) > 3 {
				pkg.Duration = strings.Trim(match[3], "[]")
			}
			summary.Packages = append(summary.Packages, pkg)
			continue
		}
		if strings.HasPrefix(trimmed, "--- FAIL:") || strings.HasPrefix(trimmed, "FAIL") || strings.Contains(trimmed, ": expected ") || strings.Contains(trimmed, ": got ") {
			summary.Failures = append(summary.Failures, truncateForWebEvent(trimmed, 240))
			if summary.Status != "failed" && strings.HasPrefix(trimmed, "FAIL") {
				summary.Status = "failed"
			}
			continue
		}
		if isErr && len(summary.Failures) < webTestFailureLimit && i < len(lines) {
			if strings.Contains(trimmed, "Error") || strings.Contains(trimmed, "panic") {
				summary.Failures = append(summary.Failures, truncateForWebEvent(trimmed, 240))
			}
		}
		if len(summary.Failures) > webTestFailureLimit {
			summary.Failures = summary.Failures[:webTestFailureLimit]
		}
	}
	if len(summary.Packages) == 0 && len(summary.Failures) == 0 && strings.TrimSpace(output) == "" {
		return nil
	}
	return summary
}

func webGoTestJSONSummary(command, output string, isErr bool) *webTestSummary {
	lines := splitWebLines(output)
	summary := &webTestSummary{Command: command, Status: "passed"}
	if isErr {
		summary.Status = "failed"
	}
	seenJSON := false
	packages := make(map[string]int)
	type goTestJSONEvent struct {
		Action  string  `json:"Action"`
		Package string  `json:"Package"`
		Test    string  `json:"Test"`
		Output  string  `json:"Output"`
		Elapsed float64 `json:"Elapsed"`
	}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "{") {
			continue
		}
		var evt goTestJSONEvent
		if err := json.Unmarshal([]byte(line), &evt); err != nil {
			continue
		}
		seenJSON = true
		pkg := strings.TrimSpace(evt.Package)
		switch evt.Action {
		case "pass", "fail", "skip":
			if pkg == "" {
				continue
			}
			status := map[string]string{"pass": "passed", "fail": "failed", "skip": "skipped"}[evt.Action]
			item := webTestPackageInfo{Package: pkg, Status: status}
			if evt.Elapsed > 0 {
				item.Duration = fmt.Sprintf("%.2fs", evt.Elapsed)
			}
			if pos, ok := packages[pkg]; ok {
				summary.Packages[pos] = item
			} else {
				packages[pkg] = len(summary.Packages)
				summary.Packages = append(summary.Packages, item)
			}
			if evt.Action == "fail" {
				summary.Status = "failed"
			}
		case "output":
			text := strings.TrimSpace(evt.Output)
			if text == "" {
				continue
			}
			if strings.HasPrefix(text, "--- FAIL:") || strings.HasPrefix(text, "FAIL") || strings.Contains(text, "panic:") {
				if len(summary.Failures) < webTestFailureLimit {
					summary.Failures = append(summary.Failures, truncateForWebEvent(text, 240))
				}
				summary.Status = "failed"
			}
		}
	}
	if !seenJSON {
		return nil
	}
	return summary
}

func truncateForWebEvent(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	if limit <= 3 {
		return string(runes[:limit])
	}
	return string(runes[:limit-3]) + "..."
}

// ============================================================================
// 前端页面
// ============================================================================

const chatPage = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<script>window.ALARIC_API_TOKEN=(function(){try{return new URLSearchParams(location.search).get('token')||localStorage.getItem('alaric_token')||''}catch(e){return''}})()</script>
<script src="https://cdn.jsdelivr.net/npm/monaco-editor@0.52.2/min/vs/loader.js"></script>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/xterm@5.3.0/css/xterm.css">
<script src="https://cdn.jsdelivr.net/npm/xterm@5.3.0/lib/xterm.js"></script>
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Alaric</title>
<style>
:root{--bg:#0d1117;--bg2:#161b22;--bg3:#21262d;--border:#30363d;--text:#c9d1d9;--text2:#8b949e;--accent:#58a6ff;--green:#3fb950;--red:#f85149;--orange:#d2991d;--purple:#a371f7;--radius:8px;--font:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;--mono:'Consolas','Courier New',monospace}
*{margin:0;padding:0;box-sizing:border-box}
html{width:100%;height:100%;overflow:hidden}
body{font-family:var(--font);background:var(--bg);color:var(--text);width:100vw;height:100vh;display:flex;flex-direction:column;overflow:hidden}
.header{background:var(--bg2);border-bottom:1px solid var(--border);padding:0 16px;height:44px;display:flex;align-items:center;justify-content:space-between;gap:12px;flex-shrink:0}
.logo{font-size:18px;font-weight:700;color:var(--accent);flex:0 0 auto}.logo span{color:var(--text2);font-weight:400}
.header-search{flex:0 1 360px;min-width:180px}.search-trigger{width:100%;height:30px;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text2);display:flex;align-items:center;justify-content:space-between;gap:10px;padding:0 10px;font-size:12px;cursor:pointer;text-align:left}.search-trigger:hover,.search-trigger:focus{border-color:var(--accent);color:var(--text);outline:none}.search-trigger .st-label{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.search-trigger .st-badge{font-family:var(--mono);font-size:10px;color:var(--text2);border:1px solid var(--border);border-radius:5px;padding:1px 5px;flex:0 0 auto}
.header-right{display:flex;align-items:center;justify-content:flex-end;gap:6px;min-width:0;overflow:hidden;flex:1}
.badge{display:flex;align-items:center;gap:5px;padding:3px 10px;border-radius:12px;font-size:11px;background:var(--bg3);border:1px solid var(--border);white-space:nowrap;max-width:260px;overflow:hidden;text-overflow:ellipsis}.badge.core{border-color:rgba(88,166,255,.3)}
.conn-dot{width:8px;height:8px;border-radius:50%;background:var(--border);flex:0 0 auto;transition:background .3s}.conn-dot.online{background:var(--green);box-shadow:0 0 0 3px rgba(63,185,80,.12)}.conn-dot.error{background:var(--red);box-shadow:0 0 0 3px rgba(248,81,73,.12)}.conn-dot.sync{background:var(--accent);box-shadow:0 0 0 3px rgba(88,166,255,.12)}
.command-center{position:fixed;inset:0;z-index:1000;display:none}.command-center.open{display:block}.cc-backdrop{position:absolute;inset:0;background:rgba(1,4,9,.62)}.cc-panel{position:absolute;top:56px;left:50%;transform:translateX(-50%);width:min(720px,calc(100vw - 24px));max-height:min(72vh,640px);background:var(--bg2);border:1px solid var(--border);border-radius:8px;box-shadow:0 18px 60px rgba(0,0,0,.35);display:flex;flex-direction:column;overflow:hidden}.cc-input{width:100%;border:none;border-bottom:1px solid var(--border);background:var(--bg);color:var(--text);padding:13px 16px;font-size:15px;outline:none}.cc-input::placeholder{color:var(--text2)}.cc-list{overflow-y:auto;padding:8px;display:flex;flex-direction:column;gap:4px;min-height:96px}.cc-group{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:8px 8px 3px;color:var(--text2);font-family:var(--mono);font-size:10px;text-transform:uppercase}.cc-group span:last-child{text-transform:none}.cc-row{border:1px solid transparent;border-radius:6px;background:transparent;padding:8px 10px;display:grid;gap:4px;cursor:pointer}.cc-row:hover,.cc-row.active{background:var(--bg3);border-color:var(--border)}.cc-top{display:flex;align-items:center;gap:8px;min-width:0}.cc-kind{font-size:10px;text-transform:uppercase;border:1px solid var(--border);border-radius:999px;padding:1px 6px;color:var(--text2);white-space:nowrap}.cc-label{font-size:13px;color:var(--text);min-width:0;flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.cc-detail{font-size:12px;color:var(--text2);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.cc-match{font-family:var(--mono);font-size:10px;color:var(--text2);white-space:nowrap}.cc-empty{font-size:13px;color:var(--text2);padding:18px 10px;text-align:center}
.mobile-nav{display:none}
.main{flex:1;display:grid;grid-template-columns:260px minmax(0,1fr) 320px;overflow:hidden;min-height:0;width:100%;transition:grid-template-columns .25s ease}.main.inspector-collapsed{grid-template-columns:260px minmax(0,1fr) 42px}.main.inspector-collapsed .inspector-body{display:none}.main.inspector-collapsed .inspect-tabs{display:none}.main.inspector-collapsed .inspector{overflow:hidden;align-items:center;justify-content:center}.main.inspector-collapsed .inspector-toggle{margin:12px auto;border-color:rgba(88,166,255,.25);color:var(--accent);font-size:13px}
.sidebar{background:var(--bg2);border-right:1px solid var(--border);display:flex;flex-direction:column;min-width:0;min-height:0;overflow:hidden}
.sidebar-tabs{display:flex;border-bottom:1px solid var(--border);flex-shrink:0}
.side-tab{flex:1;padding:9px 0;font-size:12px;background:transparent;border:none;border-bottom:2px solid transparent;color:var(--text2);cursor:pointer;transition:color .15s,border-color .15s;text-align:center}.side-tab:hover{color:var(--text)}.side-tab.active{color:var(--accent);border-bottom-color:var(--accent)}
.side-panel{display:none;flex-direction:column;flex:1;overflow-y:auto}.side-panel.active{display:flex}
.side-stat-card{padding:10px 14px;border-bottom:1px solid var(--border)}.side-stat-label{font-size:10px;color:var(--text2);text-transform:uppercase;margin-bottom:3px}.side-stat-val{font-size:13px;color:var(--text);line-height:1.4}
.sidebar-hd{padding:12px 16px;border-bottom:1px solid var(--border);font-size:11px;font-weight:600;text-transform:uppercase;color:var(--text2);display:flex;align-items:center;justify-content:space-between;flex:0 0 auto}
.session-tools{padding:10px 12px;border-bottom:1px solid var(--border);display:grid;gap:8px;flex:0 0 auto;max-height:38vh;overflow:auto}.session-search{width:100%;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;outline:none}.session-search:focus{border-color:var(--accent)}.session-actions{display:flex;gap:6px}.session-actions .mini{flex:1}.session-recs{display:flex;flex-direction:column;gap:6px;max-height:180px;overflow-y:auto}.rec-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:7px;display:grid;gap:4px;cursor:pointer}.rec-row:hover{border-color:var(--accent)}.rec-title{font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.rec-meta{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.sidebar-list{flex:1 1 auto;min-height:0;overflow-y:auto;padding:6px 4px;overscroll-behavior:contain;scrollbar-gutter:stable}
.si{padding:8px 10px;border:1px solid transparent;border-radius:6px;cursor:pointer;font-size:13px;margin:2px 4px;min-height:48px;display:grid;gap:4px;color:var(--text2)}.si:hover{background:var(--bg3);color:var(--text)}.si.active{background:var(--bg3);color:var(--text);border-color:rgba(88,166,255,.55);box-shadow:inset 3px 0 0 var(--accent),0 0 0 1px rgba(88,166,255,.08)}.si-main{display:flex;align-items:center;gap:8px;min-width:0}.si-title{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:var(--text)}.si-pill{font-family:var(--mono);font-size:10px;color:var(--accent);border:1px solid rgba(88,166,255,.35);border-radius:999px;padding:1px 6px;white-space:nowrap}.si-meta{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.side-act{display:flex;align-items:center;gap:6px}.icon{width:24px;height:24px;border:1px solid var(--border);border-radius:6px;background:var(--bg3);color:var(--text2);cursor:pointer;font-size:14px;line-height:1}.icon:hover{border-color:var(--accent);color:var(--text)}
.chat{flex:1;display:flex;flex-direction:column;min-width:0;min-height:0;overflow:hidden;position:relative}
.starter{display:flex;gap:7px;padding:8px 16px 0;background:var(--bg2);overflow-x:auto;overflow-y:hidden;scrollbar-gutter:stable;flex-shrink:0}.starter.compact{display:none}.starter-chip{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:4px 10px;font-size:12px;cursor:pointer;white-space:nowrap;flex:0 0 auto}.starter-chip:hover,.starter-chip:focus{border-color:var(--accent);color:var(--text);outline:none}.starter-chip.active{border-color:rgba(88,166,255,.55);color:var(--accent)}
.inspector{background:var(--bg2);border-left:1px solid var(--border);display:flex;flex-direction:column;overflow:hidden;min-width:0;min-height:0}.inspector-top{display:flex;align-items:center;gap:8px;padding:8px;border-bottom:1px solid var(--border);position:sticky;top:0;background:var(--bg2);z-index:3;flex:0 0 auto}.inspector-toggle{width:26px;height:26px;border:1px solid var(--border);border-radius:6px;background:var(--bg3);color:var(--text2);cursor:pointer}.inspector-toggle:hover{border-color:var(--accent);color:var(--text)}.inspect-tabs{display:flex;gap:6px;overflow-x:auto;min-width:0}.it{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:4px 8px;font-size:11px;cursor:pointer;white-space:nowrap}.it.active{background:var(--accent);border-color:var(--accent);color:#fff}.inspector-body{flex:1 1 auto;min-height:0;overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable}.panel-summary{border-bottom:1px solid var(--border);padding:10px 14px;background:rgba(13,17,23,.55);display:grid;gap:7px}.panel-summary-main{display:flex;align-items:center;gap:8px;min-width:0}.panel-summary-title{font-size:13px;color:var(--text);font-weight:700;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.panel-summary-status{margin-left:auto;border:1px solid var(--border);border-radius:999px;padding:1px 8px;font-size:10px;font-family:var(--mono);color:var(--text2);white-space:nowrap}.panel-summary.ready .panel-summary-status{color:var(--green);border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.08)}.panel-summary.warn .panel-summary-status{color:var(--orange);border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.08)}.panel-summary.error .panel-summary-status{color:var(--red);border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.08)}.panel-summary-body{font-size:12px;color:var(--text2);line-height:1.45}.panel-summary-actions{display:flex;gap:6px;flex-wrap:wrap}.panel-summary-action{border:1px solid var(--border);background:var(--bg3);color:var(--text);border-radius:6px;padding:4px 8px;font-size:11px;cursor:pointer}.panel-summary-action:hover{border-color:var(--accent)}.panel-summary-action.primary{background:var(--accent);border-color:var(--accent);color:#fff}.sec{border-bottom:1px solid var(--border);padding:11px 14px}.sec.hidden{display:none}.sec-hd{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:10px;font-size:11px;font-weight:700;text-transform:uppercase;color:var(--text2);letter-spacing:0}.kv{display:grid;gap:8px}.kv-row{display:grid;grid-template-columns:92px minmax(0,1fr);gap:10px;align-items:start;font-size:12px}.kv-k{color:var(--text2)}.kv-v{color:var(--text);font-family:var(--mono);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.kv-v.wrap{white-space:normal;word-break:break-all}.metric-groups{display:grid;gap:10px}.metric-group{display:grid;gap:7px}.metric-group-title{font-size:10px;color:var(--text2);text-transform:uppercase;font-weight:700}.metric-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:7px}.metric{border:1px solid rgba(48,54,61,.72);border-radius:6px;padding:7px;background:rgba(13,17,23,.72);min-width:0}.metric.ok{border-color:rgba(63,185,80,.45)}.metric.warn{border-color:rgba(210,153,29,.45)}.metric.error{border-color:rgba(248,81,73,.45)}.metric .m-k{font-size:11px;color:var(--text2);margin-bottom:4px}.metric .m-v{font-size:13px;font-family:var(--mono);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.cmd-tools{display:grid;gap:8px;margin-bottom:10px}.cmd-search{width:100%;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;outline:none}.cmd-search:focus{border-color:var(--accent)}.cmd-tabs{display:flex;gap:6px;flex-wrap:wrap}.cmd-tab{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:3px 8px;font-size:11px;cursor:pointer}.cmd-tab:hover{border-color:var(--accent);color:var(--text)}.cmd-tab.active{background:var(--accent);border-color:var(--accent);color:#fff}.cmd-list{display:flex;flex-direction:column;gap:8px}.cmd-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:6px}.cmd-top{display:flex;align-items:center;gap:8px}.cmd-name{font-family:var(--mono);font-size:12px;color:var(--accent)}.cmd-type{margin-left:auto;font-size:10px;color:var(--text2);border:1px solid var(--border);border-radius:999px;padding:1px 6px}.cmd-cat{font-size:10px;color:var(--text2);border:1px solid var(--border);border-radius:999px;padding:1px 6px}.cmd-desc{font-size:12px;color:var(--text2);line-height:1.45}.cmd-actions{display:flex;gap:6px}.mini{border:1px solid var(--border);background:var(--bg3);color:var(--text);border-radius:6px;padding:4px 8px;font-size:11px;cursor:pointer}.mini:hover{border-color:var(--accent)}.mini.primary{background:var(--accent);border-color:var(--accent);color:#fff}.evt-timeline{display:flex;flex-direction:column;gap:6px}.evt-row{display:flex;gap:8px;padding:5px 0;border-bottom:1px solid rgba(48,54,61,.4);align-items:flex-start;font-size:12px;line-height:1.4}.evt-row:last-child{border-bottom:none}.evt-dot{width:6px;height:6px;border-radius:50%;margin-top:5px;flex-shrink:0}.evt-dot.user{background:var(--accent);box-shadow:0 0 5px rgba(88,166,255,.45)}.evt-dot.agent{background:var(--green);box-shadow:0 0 5px rgba(63,185,80,.45)}.evt-dot.tool{background:var(--orange);box-shadow:0 0 5px rgba(210,153,29,.45)}.evt-dot.result{background:rgba(139,148,158,.6)}.evt-dot.error{background:var(--red);box-shadow:0 0 5px rgba(248,81,73,.45)}.evt-dot.status{background:rgba(139,148,158,.45)}.evt-dot.context{background:#a371f7;box-shadow:0 0 5px rgba(163,113,247,.35)}.evt-dot.usage{background:rgba(139,148,158,.35)}.evt-body{flex:1;min-width:0}.evt-type{font-size:10px;color:var(--text2);margin-bottom:2px}.evt-summary{color:var(--text);word-break:break-all}.evt-summary.is-trunc{color:var(--text2)}.evt-meta{font-size:10px;color:var(--text2);margin-top:1px}.agent-list{display:flex;flex-direction:column;gap:8px}.agent-card{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:5px}.agent-card.pending{border-color:rgba(139,148,158,.35)}.agent-card.running{border-color:rgba(88,166,255,.45);background:rgba(88,166,255,.04)}.agent-card.completed{border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.04)}.agent-card.failed{border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.04)}.agent-card.aborted{border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.04)}.agent-card.stopped{border-color:rgba(163,113,247,.45);background:rgba(163,113,247,.04)}.agent-card-top{display:flex;align-items:center;gap:8px;min-width:0}.agent-card-name{font-size:12px;color:var(--accent);font-weight:600}.agent-card-role{font-size:10px;color:var(--text2);border:1px solid var(--border);border-radius:999px;padding:1px 6px}.agent-card-status{margin-left:auto;font-size:10px;border:1px solid var(--border);border-radius:999px;padding:1px 7px;white-space:nowrap}.agent-card-status.pending{color:var(--text2)}.agent-card-status.running{color:var(--accent);border-color:rgba(88,166,255,.45)}.agent-card-status.completed{color:var(--green);border-color:rgba(63,185,80,.45)}.agent-card-status.failed{color:var(--red);border-color:rgba(248,81,73,.45)}.agent-card-status.aborted{color:var(--orange);border-color:rgba(210,153,29,.45)}.agent-card-status.stopped{color:var(--purple);border-color:rgba(163,113,247,.45)}.agent-card-thread{font-family:var(--mono);font-size:10px;color:var(--text2);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.agent-card-summary{font-size:12px;color:var(--text);line-height:1.45;word-break:break-all}.agent-card-error{font-size:11px;color:var(--red);line-height:1.4;word-break:break-all}.agent-card-actions{display:flex;gap:6px}.outcome-desc{font-size:12px;color:var(--text);line-height:1.5;margin-bottom:8px}.rubric-list{display:flex;flex-direction:column;gap:4px;margin-bottom:8px}.rubric-row{display:flex;align-items:center;gap:6px;font-size:11px;padding:3px 0;border-bottom:1px solid rgba(48,54,61,.3)}.rubric-row:last-child{border-bottom:none}.rubric-criterion{flex:1;color:var(--text)}.rubric-weight{color:var(--text2);min-width:36px;text-align:right}.rubric-threshold{color:var(--accent);min-width:40px;text-align:right}.eval-result{border:1px solid var(--border);border-radius:6px;padding:8px;margin-bottom:8px;background:var(--bg)}.eval-result.passed{border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.04)}.eval-result.failed{border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.04)}.eval-score{font-size:18px;font-weight:700;font-family:var(--mono)}.eval-score.pass{color:var(--green)}.eval-score.fail{color:var(--red)}.eval-label{font-size:10px;color:var(--text2);margin-bottom:4px}.eval-gaps{margin-top:6px}.eval-gap{font-size:11px;color:var(--red);padding:2px 0}.eval-actions-list{margin-top:6px}.eval-action-item{font-size:11px;color:var(--text2);padding:2px 0}.outcome-input{width:100%;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;outline:none;min-height:60px;resize:vertical;font-family:inherit}.outcome-input:focus{border-color:var(--accent)}.outcome-iter-row{display:flex;align-items:center;gap:8px;margin:8px 0;font-size:12px;color:var(--text2)}.iter-input{width:60px;border:1px solid var(--border);border-radius:4px;background:var(--bg);color:var(--text);padding:3px 6px;font-size:12px;text-align:center}.outcome-actions{display:flex;gap:6px;margin-top:6px}.rubric-form-row{display:flex;gap:4px;margin:4px 0;align-items:center}.rubric-form-row input{border:1px solid var(--border);border-radius:4px;background:var(--bg);color:var(--text);padding:3px 6px;font-size:11px}.rubric-form-row .rf-criterion{flex:1}.rubric-form-row .rf-weight{width:50px;text-align:center}.rubric-form-row .rf-threshold{width:50px;text-align:center}.env-card{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;font-size:12px;line-height:1.5}.env-row{display:flex;justify-content:space-between;padding:2px 0;border-bottom:1px solid rgba(48,54,61,.2)}.env-row:last-child{border-bottom:none}.env-label{color:var(--text2)}.env-value{color:var(--text);font-family:var(--mono);font-size:11px;max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.env-value.on{color:var(--green)}.env-value.off{color:var(--red)}.env-profiles{margin-top:8px;display:flex;flex-direction:column;gap:4px}.env-profile-item{display:flex;align-items:center;gap:6px;padding:4px 6px;border:1px solid var(--border);border-radius:4px;font-size:11px;cursor:pointer}.env-profile-item.active{border-color:var(--accent);background:rgba(88,166,255,.06)}.env-profile-item:hover{background:rgba(88,166,255,.04)}.env-profile-name{flex:1;color:var(--text)}.env-profile-badge{font-size:9px;border:1px solid var(--border);border-radius:999px;padding:0 5px;color:var(--text2)}.vault-summary{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px;margin-bottom:8px}.vault-stat{border:1px solid var(--border);border-radius:6px;padding:6px;text-align:center;background:var(--bg)}.vault-stat .vs-val{font-size:16px;font-weight:700;font-family:var(--mono)}.vault-stat .vs-val.ok{color:var(--green)}.vault-stat .vs-val.warn{color:var(--orange)}.vault-stat .vs-val.err{color:var(--red)}.vault-stat .vs-label{font-size:10px;color:var(--text2);margin-top:2px}.vault-entries{display:flex;flex-direction:column;gap:4px}.vault-entry{display:flex;align-items:center;gap:6px;padding:5px 6px;border:1px solid var(--border);border-radius:4px;font-size:11px}.vault-entry.loaded{border-color:rgba(63,185,80,.35)}.vault-entry.missing{border-color:rgba(248,81,73,.35);background:rgba(248,81,73,.03)}.vault-entry.not_required{border-color:rgba(139,148,158,.25)}.vault-entry-provider{font-weight:600;color:var(--text);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.vault-entry-envvar{font-family:var(--mono);font-size:10px;color:var(--text2);flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.vault-entry-status{font-size:9px;border:1px solid var(--border);border-radius:999px;padding:0 5px;white-space:nowrap}.vault-entry-status.loaded{color:var(--green);border-color:rgba(63,185,80,.45)}.vault-entry-status.missing{color:var(--red);border-color:rgba(248,81,73,.45)}.vault-entry-status.not_required{color:var(--text2);border-color:rgba(139,148,158,.35)}.empty{font-size:12px;color:var(--text2);line-height:1.5}
.skill-list{display:flex;flex-direction:column;gap:8px}.skill-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:5px}.skill-top{display:flex;align-items:center;gap:8px;min-width:0}.skill-name{font-family:var(--mono);font-size:12px;color:var(--accent);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.skill-scope{margin-left:auto;font-size:10px;color:var(--text2);border:1px solid var(--border);border-radius:999px;padding:1px 6px;white-space:nowrap}.skill-desc{font-size:12px;color:var(--text2);line-height:1.45}.skill-path{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ws-tools{display:grid;gap:8px;margin-bottom:10px}.ws-search{width:100%;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;outline:none}.ws-search:focus{border-color:var(--accent)}.ws-actions{display:flex;gap:6px;flex-wrap:wrap}.ws-tree,.ws-preview,.diff-panel,.ws-search-results{border:1px solid var(--border);border-radius:6px;background:var(--bg);overflow:hidden}.ws-tree{display:flex;flex-direction:column;max-height:360px;overflow-y:auto}.ws-row,.ws-search-row{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:8px;align-items:center;border-bottom:1px solid rgba(48,54,61,.55);padding:6px 8px;cursor:pointer}.ws-row:last-child,.ws-search-row:last-child{border-bottom:none}.ws-row:hover,.ws-row.active,.ws-search-row:hover{background:var(--bg3)}.ws-name{font-family:var(--mono);font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.ws-row.dir .ws-name{color:var(--accent)}.ws-meta{font-family:var(--mono);font-size:10px;color:var(--text2);white-space:nowrap}.ws-content-search{display:grid;gap:7px;margin-top:10px}.ws-search-status{font-size:11px;color:var(--text2);font-family:var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.ws-search-results{display:flex;flex-direction:column;max-height:260px;overflow-y:auto}.ws-search-preview{font-size:11px;color:var(--text2);line-height:1.4;word-break:break-word}.file-pre,.diff-pre{max-height:360px;overflow:auto;padding:8px 0}.file-line,.diff-line{display:grid;grid-template-columns:42px minmax(0,1fr);gap:8px;padding:1px 8px;font-family:var(--mono);font-size:11px;line-height:1.55}.file-line.focus{background:rgba(88,166,255,.14);box-shadow:inset 2px 0 0 var(--accent)}.file-ln{color:var(--text2);text-align:right;user-select:none}.file-code,.diff-code{white-space:pre;overflow:hidden;text-overflow:ellipsis}.diff-line.add{background:rgba(63,185,80,.08);color:var(--green)}.diff-line.remove{background:rgba(248,81,73,.08);color:var(--red)}.diff-line.context{color:var(--text2)}.diff-head{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:7px 8px;border-bottom:1px solid var(--border);font-family:var(--mono);font-size:11px;color:var(--text2)}.goal-tools{display:flex;gap:6px;flex-wrap:wrap;margin-bottom:8px}.goal-filter{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:3px 8px;font-size:11px;cursor:pointer}.goal-filter.active{background:var(--accent);border-color:var(--accent);color:#fff}.goal-actions{display:flex;gap:6px;flex-wrap:wrap}
.workspace-edit-area{display:block;width:100%;min-height:340px;max-height:55vh;resize:vertical;border:0;border-top:1px solid var(--border);background:#0d1117;color:var(--text);font-family:var(--mono);font-size:12px;line-height:1.55;padding:10px 12px;outline:none;white-space:pre;overflow:auto}.workspace-edit-area:focus{box-shadow:inset 0 0 0 1px rgba(88,166,255,.35)}.workspace-edit-note{border-top:1px solid var(--border);padding:7px 9px;color:var(--text2);font-family:var(--mono);font-size:11px;background:var(--bg2)}
.ws-row.collapsed .ws-name{color:var(--text2)}.ws-name{display:flex;align-items:center;gap:5px;min-width:0}.ws-indent{width:0;flex:0 0 auto}.ws-toggle{width:14px;color:var(--text2);flex:0 0 14px;text-align:center}.ws-label{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.ws-mark{background:rgba(88,166,255,.18);color:var(--accent);border-radius:3px;padding:0 1px}
.msgs{flex:1 1 auto;min-height:0;overflow-y:auto;padding:16px 24px;overscroll-behavior:contain;scrollbar-gutter:stable}
.new-updates{position:absolute;left:50%;bottom:78px;transform:translateX(-50%) translateY(8px);border:1px solid rgba(88,166,255,.45);background:var(--bg3);color:var(--accent);border-radius:999px;padding:5px 11px;font-size:12px;box-shadow:0 8px 24px rgba(0,0,0,.25);cursor:pointer;opacity:0;pointer-events:none;transition:opacity .16s ease,transform .16s ease;z-index:6}.new-updates.show{opacity:1;pointer-events:auto;transform:translateX(-50%) translateY(0)}.new-updates:hover{border-color:var(--accent);color:#fff}
.scroll-tools{position:absolute;right:16px;bottom:78px;display:flex;gap:6px;opacity:0;pointer-events:none;transform:translateY(8px);transition:opacity .16s ease,transform .16s ease;z-index:6}.scroll-tools.show{opacity:1;pointer-events:auto;transform:translateY(0)}.scroll-tools button{border:1px solid var(--border);background:rgba(33,38,45,.96);color:var(--text2);border-radius:999px;padding:5px 10px;font-size:12px;cursor:pointer;box-shadow:0 8px 24px rgba(0,0,0,.22)}.scroll-tools button:hover{border-color:var(--accent);color:var(--text)}
.welcome{display:grid;gap:12px;align-content:start;min-height:100%;max-width:760px;margin:0 auto;padding:22px 4px;text-align:left}.welcome-panel{display:grid;gap:12px}
.welcome-top{display:flex;align-items:flex-start;justify-content:space-between;gap:16px}.welcome-kicker{font-size:11px;font-weight:700;color:var(--text2);text-transform:uppercase;margin-bottom:4px}.welcome h2{font-size:20px;font-weight:600}.welcome-summary{font-size:13px;color:var(--text2);line-height:1.45}.welcome-state{border:1px solid var(--border);border-radius:999px;padding:3px 9px;font-size:11px;color:var(--text2);white-space:nowrap}.welcome-state.ready{color:var(--green);border-color:rgba(63,185,80,.45)}.welcome-state.running{color:var(--accent);border-color:rgba(88,166,255,.45)}.welcome-state.error{color:var(--red);border-color:rgba(248,81,73,.45)}
.welcome-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}.wtile{border:1px solid var(--border);border-radius:8px;background:var(--bg2);padding:9px;display:grid;gap:4px;min-width:0}.wt-k{font-size:11px;color:var(--text2);text-transform:uppercase}.wt-v,.wt-s{font-family:var(--mono);font-size:13px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.wt-s{font-size:12px;color:var(--text2)}.wtile.warn{border-color:rgba(210,153,29,.45)}.wtile.error{border-color:rgba(248,81,73,.45)}
.hints{display:flex;flex-wrap:wrap;gap:7px}.welcome-actions{display:flex;flex-wrap:wrap;gap:7px}.welcome-hidden{display:none}.hint{padding:6px 12px;border-radius:6px;font-size:12px;background:var(--bg3);border:1px solid var(--border);cursor:pointer;color:var(--text2)}.hint:hover{border-color:var(--accent);color:var(--text)}
.panel-summary{padding:8px 12px;gap:6px}.panel-summary-body{line-height:1.35;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}.panel-summary-actions{gap:5px}.panel-summary-action{padding:3px 7px}
.evt-tools,.agent-tools{display:flex;align-items:center;gap:6px;flex-wrap:wrap;margin-bottom:8px}.evt-filter,.agent-filter{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:3px 8px;font-size:11px;cursor:pointer}.evt-filter:hover,.agent-filter:hover{border-color:var(--accent);color:var(--text)}.evt-filter.active,.agent-filter.active{background:var(--accent);border-color:var(--accent);color:#fff}.evt-filter-label,.agent-filter-label{font-size:11px;color:var(--text2);font-family:var(--mono);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.evt-row.error{border-color:rgba(248,81,73,.38);background:rgba(248,81,73,.04);border-radius:6px;padding:6px}.agent-card.selected{border-color:var(--accent);box-shadow:0 0 0 1px rgba(88,166,255,.16);background:rgba(88,166,255,.06)}.agent-card-rel{font-size:10px;color:var(--text2);font-family:var(--mono);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.agent-child-group{margin-left:16px;border-left:1.5px solid rgba(88,166,255,.18);padding-left:8px}.agent-card-child{margin-left:0}.agent-card-actions .primary{background:var(--accent);border-color:var(--accent);color:#fff}
.agent-governance{border:1px solid var(--border);border-radius:6px;background:rgba(13,17,23,.62);padding:8px;margin-bottom:8px;display:grid;gap:5px}.agent-gov-row{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:11px;color:var(--text2)}.agent-gov-row b{font-family:var(--mono);font-size:11px;color:var(--text);font-weight:600;text-align:right}.agent-gov-row.warn b{color:var(--orange)}.agent-gov-row.error b{color:var(--red)}
.evt-row{scroll-margin-top:12px}.evt-row.highlight{background:rgba(88,166,255,.06);border-color:rgba(88,166,255,.45);border-radius:6px;padding:7px 8px}.evt-row.tool-pair{background:rgba(210,153,29,.03);border-radius:6px;padding:6px 8px}.evt-head{display:flex;align-items:center;gap:6px;min-width:0;margin-bottom:2px}.evt-title{font-size:11px;font-weight:700;color:var(--text);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.evt-badge{font-size:9px;color:var(--text2);border:1px solid var(--border);border-radius:999px;padding:1px 6px;white-space:nowrap}.evt-badge.error{color:var(--red);border-color:rgba(248,81,73,.45)}.evt-badge.warn{color:var(--orange);border-color:rgba(210,153,29,.45)}.evt-thread-badge{font-size:9px;color:var(--purple);border:1px solid rgba(163,113,247,.45);border-radius:999px;padding:1px 6px;white-space:nowrap;background:rgba(163,113,247,.08)}.evt-meta{display:flex;align-items:center;gap:6px;flex-wrap:wrap}.evt-actions{display:flex;gap:5px;flex-wrap:wrap;margin-top:4px}.evt-action{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:6px;padding:2px 6px;font-size:10px;cursor:pointer}.evt-action:hover{border-color:var(--accent);color:var(--text)}.evt-action.primary{background:var(--accent);border-color:var(--accent);color:#fff}.evt-detail{margin-top:5px}.evt-detail>summary{cursor:pointer;font-size:10px;color:var(--text2);list-style:none}.evt-detail>summary::-webkit-details-marker{display:none}.evt-detail>summary::before{content:'+';display:inline-block;width:10px;color:var(--accent)}.evt-detail[open]>summary::before{content:'-'}.evt-detail-body{margin-top:4px;padding:6px;border:1px solid var(--border);border-radius:6px;background:rgba(1,4,9,.35);font-family:var(--mono);font-size:10px;line-height:1.45;white-space:pre-wrap;word-break:break-word;max-height:220px;overflow:auto}
.mb{margin-bottom:18px;animation:fadeIn .2s ease;display:flex;flex-direction:column;align-items:flex-start;gap:5px}
.mb.user{align-items:flex-end}
.msg-head{display:flex;align-items:center;gap:7px;max-width:min(90%,820px);font-size:11px;color:var(--text2);line-height:1}.msg-role{font-weight:700;color:var(--text)}.msg-state{font-family:var(--mono);font-size:10px;border:1px solid var(--border);border-radius:999px;padding:1px 6px;color:var(--text2);white-space:nowrap}.mb.user .msg-head{max-width:min(75%,720px);justify-content:flex-end}.mb.user .msg-role{color:var(--accent)}.mb.streaming .msg-state{color:var(--accent);border-color:rgba(88,166,255,.45);background:rgba(88,166,255,.07)}.mb.done .msg-state{color:var(--green);border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.07)}
.mb.user .ct{max-width:min(75%,720px);background:var(--bg3);border:1px solid var(--border);border-radius:var(--radius);padding:10px 14px;font-size:14px;line-height:1.55}
.mb.asst{max-width:min(90%,820px)}
.mb.asst .ct{font-size:14px;line-height:1.6}.mb.asst .ct:empty{display:none}.mb.asst .ct p{margin:6px 0}.mb.asst .ct a{color:var(--accent)}.mb.asst .ct blockquote{border-left:3px solid var(--border);padding-left:12px;color:var(--text2);margin:8px 0}.mb.asst .ct ul{margin:8px 0 8px 18px;padding-left:14px}.mb.asst .ct li{margin:4px 0;padding-left:2px}.msg-actions{display:flex;align-items:center;gap:7px;margin-top:7px;flex-wrap:wrap}.msg-action{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:3px 9px;font-size:11px;cursor:pointer}.msg-action:hover{border-color:var(--accent);color:var(--text)}.msg-action:disabled{opacity:.55;cursor:not-allowed}.msg-action.done{border-color:rgba(63,185,80,.45);color:var(--green)}.msg-action.warn{border-color:rgba(210,153,29,.45);color:var(--orange)}.msg-action-meta{font-family:var(--mono);font-size:11px;color:var(--text2)}
.code-block{position:relative;margin:10px 0;border:1px solid var(--border);border-radius:var(--radius);overflow:hidden}
.code-block .lang{position:absolute;top:0;right:0;padding:2px 8px;font-size:11px;color:var(--text2);background:rgba(0,0,0,.3);font-family:var(--mono)}
.code-block .cpb{position:absolute;top:4px;right:50px;padding:2px 8px;font-size:11px;color:var(--text2);background:rgba(0,0,0,.3);border:none;border-radius:4px;cursor:pointer;opacity:0;transition:opacity .15s}
.code-block:hover .cpb{opacity:1}
.code-block pre{margin:0;padding:14px 16px;overflow-x:auto;font-family:var(--mono);font-size:13px;line-height:1.5;background:#0d1117}
.code-block pre code{background:transparent;padding:0}
.ic{font-family:var(--mono);font-size:13px;padding:2px 6px;border-radius:4px;background:var(--bg3);border:1px solid var(--border)}
.tc{margin:8px 0;border:1px solid var(--border);border-radius:var(--radius);overflow:hidden;max-width:95%}
.tc-hd{display:flex;align-items:center;gap:8px;padding:8px 12px;background:var(--bg3);cursor:pointer;font-size:13px;font-weight:500;user-select:none}
.tc-hd .nm{color:var(--accent);font-family:var(--mono);white-space:nowrap}.tc-hd .dt{color:var(--text2);font-family:var(--mono);font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1;min-width:0}
.tc-hd .ch{color:var(--text2);font-size:12px;transition:transform .2s}.tc-hd .tool-state{font-family:var(--mono);font-size:11px;border:1px solid var(--border);border-radius:999px;padding:1px 7px;color:var(--text2);white-space:nowrap}.tc-hd .tool-state.running{color:var(--accent);border-color:rgba(88,166,255,.45)}.tc-hd .tool-state.done{color:var(--green);border-color:rgba(63,185,80,.45)}.tc-hd .tool-state.error{color:var(--red);border-color:rgba(248,81,73,.45)}.tool-duration{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap}
.tc-bd{display:none;padding:10px 14px;font-size:13px;line-height:1.55;color:var(--text2);max-height:420px;overflow-y:auto;background:var(--bg)}
.tc.open .tc-bd{display:block}.tc.open .ch{transform:rotate(90deg)}
.tc.call{border-left:3px solid var(--accent)}.tc.result{border-left:3px solid var(--green)}.tc.err{border-left:3px solid var(--red)}
.tc .sp{display:inline-block;width:14px;height:14px;border:2px solid var(--border);border-top-color:var(--accent);border-radius:50%;animation:spin .6s linear infinite;vertical-align:middle;margin-right:6px}
.tc-bd pre{font-family:var(--mono);font-size:12px;margin:0;white-space:pre-wrap;word-break:break-all}.tool-meta{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px;margin-bottom:10px}.tool-meta .mi{border:1px solid var(--border);border-radius:6px;background:var(--bg2);padding:6px 8px;min-width:0}.tool-meta .mk{font-size:10px;color:var(--text2);text-transform:uppercase;margin-bottom:2px}.tool-meta .mv{font-family:var(--mono);font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.tool-section{border:1px solid var(--border);border-radius:6px;overflow:hidden;background:#0d1117;margin-top:8px}.tool-section-hd{display:flex;align-items:center;gap:8px;justify-content:space-between;padding:6px 8px;background:var(--bg2);border-bottom:1px solid var(--border);font-size:11px;color:var(--text2);text-transform:uppercase}.tool-actions{display:flex;gap:6px}.tool-copy,.tool-more{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:5px;padding:2px 7px;font-size:11px;cursor:pointer;text-transform:none}.tool-copy:hover,.tool-more:hover{border-color:var(--accent);color:var(--text)}.tool-pre{padding:10px 12px;max-height:260px;overflow:auto}.tool-pre.collapsed{max-height:150px;overflow:hidden}.ev{display:flex;align-items:center;gap:8px;margin:8px 0;color:var(--text2);font-size:12px;max-width:95%}.ev::before,.ev::after{content:'';height:1px;background:var(--border);flex:1}.ev span{white-space:nowrap}.ev.done span{color:var(--green)}.ev.usage span{font-family:var(--mono)}.goal-note{border:1px solid var(--border);border-left:3px solid var(--purple);border-radius:var(--radius);background:rgba(163,113,247,.08);padding:9px 12px;margin:8px 0;max-width:95%;display:grid;gap:4px}.goal-note .g-title{display:flex;align-items:center;gap:8px;font-size:13px}.goal-note .g-state{font-family:var(--mono);font-size:11px;border:1px solid rgba(163,113,247,.45);border-radius:999px;padding:1px 7px;color:var(--purple);text-transform:uppercase}.goal-note .g-desc{font-size:12px;color:var(--text);line-height:1.45}.goal-note .g-id{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.plan-card{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:9px;display:grid;gap:7px;margin-bottom:8px}.plan-top{display:flex;align-items:center;gap:8px;min-width:0}.plan-state{font-size:10px;text-transform:uppercase;border:1px solid var(--border);border-radius:999px;padding:1px 6px;color:var(--text2);white-space:nowrap}.plan-state.active{color:var(--green);border-color:rgba(63,185,80,.45)}.plan-state.paused,.plan-state.budget_limited{color:var(--orange);border-color:rgba(210,153,29,.45)}.plan-state.complete{color:var(--green);border-color:rgba(63,185,80,.45)}.plan-state.failed{color:var(--red);border-color:rgba(248,81,73,.45)}.plan-title{font-size:12px;color:var(--text);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.plan-id{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.plan-progress{height:5px;border-radius:999px;background:var(--bg3);overflow:hidden}.plan-progress span{display:block;height:100%;background:var(--accent);width:0}.plan-meta{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.goal-list,.diag-list,.test-list,.git-list,.log-list{display:flex;flex-direction:column;gap:8px}.goal-row,.diag-row,.test-row,.git-row,.log-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:5px}.goal-row .goal-title,.diag-title,.test-title{font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.goal-row .goal-meta,.diag-meta,.test-meta,.git-meta,.log-meta{font-size:11px;color:var(--text2);font-family:var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.diag-sev,.test-state{font-size:10px;text-transform:uppercase;border:1px solid var(--border);border-radius:999px;padding:1px 6px;white-space:nowrap}.diag-sev.error,.test-state.failed{color:var(--red);border-color:rgba(248,81,73,.45)}.diag-sev.warning{color:var(--orange);border-color:rgba(210,153,29,.45)}.test-state.passed{color:var(--green);border-color:rgba(63,185,80,.45)}.test-row{cursor:pointer}.test-row:hover{border-color:var(--accent)}.chg-list{display:flex;flex-direction:column;gap:8px}.chg-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:6px;cursor:pointer}.chg-row:hover{border-color:var(--accent)}.chg-top{display:flex;align-items:center;gap:7px;min-width:0}.chg-kind{font-size:10px;color:var(--text);border:1px solid var(--border);border-radius:999px;padding:1px 6px;text-transform:uppercase;white-space:nowrap}.chg-kind.write{color:var(--green);border-color:rgba(63,185,80,.45)}.chg-kind.edit,.chg-kind.patch{color:var(--orange);border-color:rgba(210,153,29,.45)}.chg-file{font-family:var(--mono);font-size:12px;color:var(--accent);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.chg-meta{font-size:11px;color:var(--text2);font-family:var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.chg-summary{font-size:12px;color:var(--text2);line-height:1.4}.chg-mini{border:1px solid var(--border);border-radius:6px;overflow:hidden;max-height:118px;background:#0d1117}.chg-mini-line{display:block;padding:1px 8px;font-family:var(--mono);font-size:11px;white-space:pre;overflow:hidden;text-overflow:ellipsis}.chg-mini-line.add{color:var(--green);background:rgba(63,185,80,.08)}.chg-mini-line.remove{color:var(--red);background:rgba(248,81,73,.08)}.chg-mini-line.context{color:var(--text2)}.tc.focus{box-shadow:0 0 0 1px var(--accent),0 0 0 4px rgba(88,166,255,.12)}
.goal-strip{border-top:1px solid var(--border);border-bottom:1px solid var(--border);background:var(--bg2);padding:7px 16px;display:none;align-items:center;gap:8px;min-width:0;cursor:pointer;flex-shrink:0}.goal-strip.show{display:flex}.goal-strip:hover{background:var(--bg3)}.goal-dot{width:8px;height:8px;border-radius:999px;background:var(--border);flex:0 0 auto}.goal-strip.running .goal-dot{background:var(--accent);box-shadow:0 0 0 3px rgba(88,166,255,.12)}.goal-strip.queued .goal-dot,.goal-strip.paused .goal-dot{background:var(--orange)}.goal-strip.complete .goal-dot{background:var(--green)}.goal-strip.failed .goal-dot{background:var(--red)}.goal-strip-state{font-size:10px;text-transform:uppercase;border:1px solid var(--border);border-radius:999px;padding:1px 6px;font-family:var(--mono);white-space:nowrap;color:var(--text2)}.goal-strip.running .goal-strip-state{color:var(--accent);border-color:rgba(88,166,255,.45)}.goal-strip.queued .goal-strip-state,.goal-strip.paused .goal-strip-state{color:var(--orange);border-color:rgba(210,153,29,.45)}.goal-strip.complete .goal-strip-state{color:var(--green);border-color:rgba(63,185,80,.45)}.goal-strip.failed .goal-strip-state{color:var(--red);border-color:rgba(248,81,73,.45)}.goal-strip-title{font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;min-width:0;flex:1}.goal-strip-meta{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:38%}
.step-form{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:6px;margin-bottom:8px}.step-input{width:100%;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;outline:none;min-width:0}.step-input:focus{border-color:var(--accent)}.step-list{display:flex;flex-direction:column;gap:8px}.step-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:5px}.step-row.persisted{border-color:rgba(88,166,255,.25)}.step-row.current{border-color:rgba(88,166,255,.6);box-shadow:0 0 0 1px rgba(88,166,255,.18);background:rgba(88,166,255,.06)}.step-title{display:flex;align-items:center;gap:6px;font-size:12px;color:var(--text);min-width:0}.step-title span:last-child{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.step-meta{font-size:11px;color:var(--text2);font-family:var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.step-actions,.step-detail-actions{display:flex;gap:5px;flex-wrap:wrap}.step-action{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:5px;padding:2px 6px;font-size:10px;cursor:pointer}.step-action:hover{border-color:var(--accent);color:var(--text)}.step-detail-editor{border:1px solid var(--border);border-radius:6px;background:var(--bg2);padding:7px;display:grid;gap:6px}.step-detail-label{font-size:11px;color:var(--text2);text-transform:uppercase}.step-detail-input{width:100%;min-height:58px;resize:vertical;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;line-height:1.45;outline:none}.step-detail-input:focus{border-color:var(--accent)}.step-state{font-size:10px;text-transform:uppercase;border:1px solid var(--border);border-radius:999px;padding:1px 6px;white-space:nowrap}.step-state.pending{color:var(--text2)}.step-state.running,.step-state.retrying{color:var(--accent);border-color:rgba(88,166,255,.45)}.step-state.complete{color:var(--green);border-color:rgba(63,185,80,.45)}.step-state.failed{color:var(--red);border-color:rgba(248,81,73,.45)}.step-state.skipped,.test-state.skipped,.chg-kind.git{color:var(--orange);border-color:rgba(210,153,29,.45)}
.step-review{border:1px solid rgba(48,54,61,.75);border-radius:6px;background:rgba(13,17,23,.62);padding:7px;display:grid;gap:5px}.step-review.running{border-color:rgba(88,166,255,.35)}.step-review.complete{border-color:rgba(63,185,80,.35)}.step-review.failed,.step-review.canceled{border-color:rgba(248,81,73,.35)}.step-review-top{display:flex;align-items:center;justify-content:space-between;gap:8px;font-family:var(--mono);font-size:11px;color:var(--text2)}.step-review-meta{font-size:11px;color:var(--text2);line-height:1.4;word-break:break-word}.step-review-actions,.step-review-suggestions{display:flex;gap:5px;flex-wrap:wrap}.suggestion-chip{border:1px solid rgba(88,166,255,.28);background:rgba(88,166,255,.08);color:var(--accent);border-radius:999px;padding:2px 7px;font-size:10px;cursor:pointer}.suggestion-chip:hover{border-color:var(--accent);color:#fff}.review-list{display:flex;flex-direction:column;gap:8px}.review-row{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:8px;display:grid;gap:6px;cursor:pointer}.review-row.expanded{background:rgba(13,17,23,.78)}.review-row:hover,.review-row.active{border-color:var(--accent);box-shadow:0 0 0 1px rgba(88,166,255,.12)}.review-top{display:flex;align-items:center;gap:7px;min-width:0}.review-title{font-size:12px;color:var(--text);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.review-meta{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.review-detail{font-size:11px;color:var(--text2);line-height:1.45;word-break:break-word}.review-actions{display:flex;gap:5px;flex-wrap:wrap}.review-expanded{border:1px solid var(--border);border-radius:6px;background:rgba(1,4,9,.32);padding:7px;display:grid;gap:7px}.review-detail-section{display:grid;gap:4px}.review-detail-title{font-size:10px;color:var(--text2);text-transform:uppercase;font-family:var(--mono)}.review-detail-line{font-size:11px;color:var(--text);line-height:1.45;word-break:break-word;white-space:pre-wrap}.review-detail-line.muted{color:var(--text2)}
.review-tools{display:grid;gap:8px;margin-bottom:10px}.review-search{width:100%;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;outline:none}.review-search:focus{border-color:var(--accent)}.review-filters{display:flex;gap:6px;flex-wrap:wrap}.review-filter{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:3px 8px;font-size:11px;cursor:pointer}.review-filter.active{background:var(--accent);border-color:var(--accent);color:#fff}.review-filter:hover{border-color:var(--accent);color:var(--text)}
.perm{border-left:3px solid var(--orange)}.perm .tc-bd{display:block}.perm.resolved,.perm.allowed{border-left-color:var(--green)}.perm.denied,.perm.canceled{border-left-color:var(--red)}.perm.resolved .sp,.perm.denied .sp,.perm.canceled .sp{animation:none;border-color:transparent}.perm.allowed .sp::before{content:'V';color:var(--green);font-size:12px}.perm.denied .sp::before,.perm.canceled .sp::before{content:'X';color:var(--red);font-size:12px}.perm-diff{margin-top:10px;border:1px solid var(--border);border-radius:6px;overflow:hidden;background:var(--bg)}.perm-meta{padding:6px 10px;border-bottom:1px solid var(--border);font-size:12px;color:var(--text2);font-family:var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.perm-diff-body{margin:0;max-height:260px;overflow:auto;background:#0d1117;font-family:var(--mono);font-size:12px;line-height:1.45}.perm-line{display:block;padding:1px 10px;white-space:pre-wrap;word-break:break-word}.perm-line.add{color:var(--green);background:rgba(63,185,80,.08)}.perm-line.remove{color:var(--red);background:rgba(248,81,73,.08)}.perm-line.context{color:var(--text2)}.perm-actions{display:flex;gap:8px;flex-wrap:wrap;margin-top:10px}.perm-actions button{padding:6px 10px;border:1px solid var(--border);border-radius:6px;background:var(--bg3);color:var(--text);cursor:pointer;font-size:12px}.perm-actions button:hover{border-color:var(--accent)}.perm-actions button.deny:hover{border-color:var(--red);color:var(--red)}.perm-res{margin-top:8px;font-size:12px;color:var(--text2)}
.tb{display:flex;align-items:center;gap:10px;margin:14px 0;color:var(--text2)}.tb::before,.tb::after{content:'';flex:1;height:1px;background:var(--border)}.tb span{font-size:11px;font-weight:600;white-space:nowrap}
.eb{background:rgba(248,81,73,.08);border:1px solid rgba(248,81,73,.3);border-radius:var(--radius);padding:10px 14px;margin:8px 0;font-size:13px;color:var(--text);display:grid;gap:5px;max-width:min(95%,760px)}.eb-title{font-size:11px;text-transform:uppercase;font-weight:700;color:var(--red)}.eb-body{line-height:1.45}.eb-detail{font-family:var(--mono);font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.thk{margin:6px 0;border:1px solid var(--border);border-radius:var(--radius);overflow:hidden}
.thk-hd{padding:6px 12px;background:var(--bg3);cursor:pointer;font-size:12px;color:var(--text2);display:flex;align-items:center;gap:6px;user-select:none}
.thk-bd{display:none;padding:8px 14px;font-size:13px;color:var(--text2);line-height:1.55;background:var(--bg);font-style:italic;max-height:250px;overflow-y:auto}
.thk.open .thk-bd{display:block}
.thinking-dock{border:1px solid rgba(88,166,255,.25);border-radius:6px;background:rgba(88,166,255,.06);margin:2px 0 8px;overflow:hidden;max-width:680px}.thinking-head{width:100%;border:0;background:transparent;color:var(--text2);padding:6px 10px;display:flex;align-items:center;gap:7px;cursor:pointer;font-size:12px;text-align:left}.thinking-head:hover{color:var(--text)}.thinking-dot{width:7px;height:7px;border-radius:999px;background:var(--accent);box-shadow:0 0 0 3px rgba(88,166,255,.12);flex:0 0 auto}.thinking-label{font-weight:600}.thinking-size{margin-left:auto;font-family:var(--mono);font-size:11px;color:var(--text2)}.thinking-body{display:none;border-top:1px solid rgba(88,166,255,.18);padding:8px 10px;font-size:12px;color:var(--text2);line-height:1.55;font-style:italic;max-height:180px;overflow:auto;white-space:pre-wrap}.thinking-dock.open .thinking-body{display:block}.thinking-dock.done{border-color:var(--border);background:rgba(139,148,158,.06)}.thinking-dock.done .thinking-dot{background:var(--text2);box-shadow:none}
.ia{background:var(--bg2);border-top:1px solid var(--border);padding:12px 16px;display:flex;gap:10px;align-items:flex-end;flex-shrink:0}.composer-wrap{flex:1;min-width:0;display:grid;gap:6px}.composer-intent{display:flex;align-items:center;gap:8px;min-width:0;font-size:11px;color:var(--text2)}.intent-pill{border:1px solid var(--border);border-radius:999px;padding:1px 7px;font-family:var(--mono);font-size:10px;color:var(--text2);white-space:nowrap}.intent-pill.command{color:var(--orange);border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.06)}.intent-pill.goal{color:var(--purple);border-color:rgba(163,113,247,.45);background:rgba(163,113,247,.06)}.intent-pill.draft{color:var(--accent);border-color:rgba(88,166,255,.45);background:rgba(88,166,255,.06)}.intent-text{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.run-hint{margin-left:auto;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-family:var(--mono);font-size:11px;color:var(--text2)}.run-hint.active{color:var(--accent)}
.command-confirm{border:1px solid rgba(210,153,29,.45);border-radius:6px;background:rgba(210,153,29,.07);padding:6px 8px;display:none;align-items:center;justify-content:space-between;gap:8px;min-width:0}.command-confirm.show{display:flex}.command-confirm-main{display:grid;gap:2px;min-width:0}.command-confirm-title{font-size:12px;color:var(--text);font-weight:600;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.command-confirm-note{font-size:11px;color:var(--text2);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.command-confirm-action{border:1px solid rgba(210,153,29,.6);background:rgba(210,153,29,.12);color:var(--orange);border-radius:5px;padding:3px 8px;font-size:11px;cursor:pointer;white-space:nowrap}.command-confirm-action:hover{border-color:var(--orange);color:var(--text)}
.draft-source{border:1px solid rgba(88,166,255,.28);border-radius:6px;background:rgba(88,166,255,.06);padding:6px 8px;display:none;align-items:center;justify-content:space-between;gap:8px;min-width:0}.draft-source.show{display:flex}.draft-source.edited{border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.06)}.draft-source.appended{border-color:rgba(163,113,247,.45);background:rgba(163,113,247,.06)}.draft-source-main{display:flex;align-items:center;gap:7px;min-width:0}.draft-source-k{font-family:var(--mono);font-size:10px;color:var(--accent);text-transform:uppercase;white-space:nowrap}.draft-source-title{font-size:12px;color:var(--text);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.draft-source-note{font-size:11px;color:var(--text2);white-space:nowrap}.draft-source-actions{display:flex;align-items:center;gap:5px;flex:0 0 auto}.draft-clear{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:5px;padding:2px 7px;font-size:11px;cursor:pointer;white-space:nowrap}.draft-clear:hover{border-color:var(--accent);color:var(--text)}.run-btn{border-color:rgba(163,113,247,.45);background:rgba(163,113,247,.08);color:var(--purple)}.run-btn:hover{border-color:var(--purple);background:rgba(163,113,247,.18)}
.ia textarea{width:100%;background:var(--bg);border:1px solid var(--border);border-radius:var(--radius);padding:10px 14px;color:var(--text);font-size:14px;font-family:var(--font);resize:none;min-height:40px;max-height:150px;outline:none;line-height:1.5}.ia textarea:focus{border-color:var(--accent)}.ia textarea::placeholder{color:var(--border)}
.btn{padding:8px 18px;border:none;border-radius:var(--radius);font-size:14px;font-weight:600;cursor:pointer;white-space:nowrap}
.btn-p{background:var(--accent);color:#fff}.btn-p:hover{filter:brightness(1.15)}.btn-p:disabled{opacity:.35;cursor:not-allowed}
.btn-d{background:var(--red);color:#fff}.btn-d:hover{filter:brightness(1.15)}
.sb{background:var(--bg2);border-top:1px solid var(--border);padding:4px 16px;display:flex;align-items:center;gap:12px;font-size:11px;color:var(--text2);flex-shrink:0}.conn{border:1px solid var(--border);border-radius:999px;padding:1px 7px;font-family:var(--mono);white-space:nowrap}.conn.online{color:var(--green);border-color:rgba(63,185,80,.45)}.conn.running,.conn.sync{color:var(--accent);border-color:rgba(88,166,255,.45)}.conn.error,.conn.offline{color:var(--red);border-color:rgba(248,81,73,.45)}
.dbg{position:fixed;bottom:40px;right:8px;background:var(--bg3);border:1px solid var(--border);border-radius:6px;padding:6px 10px;font-size:11px;color:var(--text2);max-width:300px;max-height:120px;overflow-y:auto;z-index:999;font-family:var(--mono);display:none}
@keyframes fadeIn{from{opacity:0;transform:translateY(4px)}to{opacity:1;transform:translateY(0)}}
@keyframes spin{to{transform:rotate(360deg)}}
@keyframes blink{0%,100%{opacity:1}50%{opacity:0}}
.cursor{display:inline-block;width:8px;height:16px;background:var(--accent);animation:blink .8s infinite;vertical-align:text-bottom;margin-left:2px}
::-webkit-scrollbar{width:6px;height:6px}::-webkit-scrollbar-track{background:transparent}::-webkit-scrollbar-thumb{background:var(--border);border-radius:3px}
@media(max-width:1200px){.main{grid-template-columns:220px minmax(0,1fr) 280px}.main.inspector-collapsed{grid-template-columns:220px minmax(0,1fr) 42px}.kv-row{grid-template-columns:80px minmax(0,1fr)}}
@media(max-width:980px){.header{padding:0 10px}.header-search{flex:0 1 220px;min-width:130px}.header-right{justify-content:flex-end;overflow:hidden}#bProvider,#bPerm{display:none}.header-right .badge{flex:0 1 auto;max-width:150px}.mobile-nav{display:flex;gap:6px;overflow-x:auto;border-bottom:1px solid var(--border);background:var(--bg2);padding:5px 8px;flex-shrink:0}.mobile-nav button{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:4px 10px;font-size:12px;white-space:nowrap}.mobile-nav button.active{background:var(--accent);border-color:var(--accent);color:#fff}.main{grid-template-columns:minmax(0,1fr);grid-template-rows:minmax(0,1fr) 40vh}.main.inspector-collapsed,.main.mobile-status{grid-template-columns:minmax(0,1fr);grid-template-rows:minmax(0,1fr)}.sidebar{display:none}.main.mobile-sessions .sidebar{display:flex;position:fixed;z-index:20;left:0;right:0;top:76px;height:calc(100dvh - 76px);border-right:none;min-height:0;overflow:hidden}.main.mobile-sessions .session-tools{max-height:32vh;overflow-y:auto}.main.mobile-sessions .sidebar-list{overflow-y:auto;-webkit-overflow-scrolling:touch}.main.mobile-sessions .chat,.main.mobile-sessions .inspector{display:none}.main.mobile-status .chat,.main.mobile-status .sidebar{display:none}.inspector{border-left:none;border-top:1px solid var(--border);min-height:0}.main.inspector-collapsed .inspector{display:none}.inspector-top{padding:6px 8px}.panel-summary{padding:8px 10px}.panel-summary-body{line-height:1.35}.sec{padding:9px 10px}.mb.asst{max-width:100%}.starter{padding:6px 10px 0}.starter-chip{padding:3px 9px}.session-tools{padding:8px 10px}.session-recs{max-height:128px}.si{min-height:42px;padding:7px 9px}.goal-strip{padding:6px 10px}.goal-strip-meta{max-width:30%}.msgs{padding:12px}.new-updates{bottom:102px}.scroll-tools{right:10px;bottom:102px}.welcome{padding:14px 0}.welcome-top{flex-direction:column;gap:8px}.welcome-grid{grid-template-columns:1fr}.hints,.welcome-actions{max-width:100%;flex-direction:column;align-items:stretch}.hint{max-width:100%;width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;text-align:center}.ia{padding:10px 12px;gap:8px}.ia textarea{min-height:38px;max-height:120px}.composer-intent{align-items:flex-start;flex-direction:column;gap:4px}.run-hint{margin-left:0}.command-confirm,.draft-source{align-items:flex-start;flex-direction:column}.command-confirm-main,.draft-source-main{width:100%}.command-confirm-note,.draft-source-note{white-space:normal}.draft-source-actions{width:100%;flex-wrap:wrap}.btn{padding:8px 12px}.tool-meta,.metric-grid{grid-template-columns:1fr}.tc{max-width:100%}}
@media(max-width:480px){#bProvider,#bPerm,#bToken,#bTurn{display:none}.header{height:42px;gap:8px}.logo{font-size:16px}.header-search{flex:1 1 auto;min-width:112px}.search-trigger{padding:0 8px}.search-trigger .st-badge{display:none}.header-right .badge{max-width:150px}.mobile-nav{padding:4px 6px}.mobile-nav button{padding:3px 9px;font-size:11px}.main.mobile-sessions .sidebar{top:71px;height:calc(100dvh - 71px)}.msgs{padding:10px}.mb.user .ct,.mb.user .msg-head{max-width:100%}.goal-strip-meta{display:none}.new-updates{bottom:130px;max-width:calc(100vw - 24px);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.scroll-tools{right:10px;bottom:88px}.scroll-tools button{padding:5px 9px;font-size:11px}.ia{padding:9px 10px}.btn{padding:8px 10px}}
.git-review-summary{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px;margin-bottom:8px}.git-review-stat{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:7px;min-width:0}.git-review-stat .k{font-size:10px;color:var(--text2);text-transform:uppercase}.git-review-stat .v{font-family:var(--mono);font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.git-delivery-check{border:1px solid var(--border);border-radius:6px;background:rgba(13,17,23,.62);padding:8px;margin-bottom:8px;display:grid;gap:7px}.git-delivery-check.clean{border-color:rgba(63,185,80,.38);background:rgba(63,185,80,.05)}.git-delivery-check.warn{border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.06)}.git-delivery-check.block{border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.06)}.git-delivery-top{display:flex;align-items:center;justify-content:space-between;gap:8px;min-width:0}.git-delivery-title{font-size:12px;color:var(--text);font-weight:600;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.git-delivery-state{border:1px solid var(--border);border-radius:999px;padding:1px 8px;font-family:var(--mono);font-size:10px;white-space:nowrap}.git-delivery-state.ready{color:var(--green);border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.08)}.git-delivery-state.review{color:var(--orange);border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.08)}.git-delivery-state.block{color:var(--red);border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.08)}.git-delivery-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px}.git-delivery-metric{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:6px;min-width:0}.git-delivery-metric .k{font-size:10px;color:var(--text2);text-transform:uppercase}.git-delivery-metric .v{font-family:var(--mono);font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.git-delivery-notes{display:grid;gap:4px}.git-delivery-note{font-size:11px;color:var(--text2);line-height:1.45}.git-delivery-note.warn{color:var(--orange)}.git-delivery-note.block{color:var(--red)}.git-delivery-actions{display:flex;gap:5px;flex-wrap:wrap}.git-delivery-action{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:5px;padding:2px 6px;font-size:10px;cursor:pointer}.git-delivery-action:hover{border-color:var(--accent);color:var(--text)}.git-review-list{display:flex;flex-direction:column;gap:8px;margin-bottom:10px}.git-review-group{border:1px solid var(--border);border-radius:6px;background:rgba(13,17,23,.55);overflow:hidden}.git-review-group-hd{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:7px 8px;border-bottom:1px solid var(--border);font-family:var(--mono);font-size:11px;color:var(--text2);text-transform:uppercase}.git-review-group-files{display:grid;gap:6px;padding:7px}.git-review-row{background:var(--bg2)}.git-review-row.active{border-color:var(--accent);box-shadow:0 0 0 1px rgba(88,166,255,.15)}.git-review-row .chg-kind.mixed{color:var(--purple);border-color:rgba(163,113,247,.45)}.git-review-row .chg-kind.staged{color:var(--green);border-color:rgba(63,185,80,.45)}.git-review-row .chg-kind.unstaged{color:var(--orange);border-color:rgba(210,153,29,.45)}.git-review-row .chg-kind.untracked{color:var(--accent);border-color:rgba(88,166,255,.45)}.git-review-row .chg-kind.saved{color:var(--green);border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.07)}.chg-kind.risk-medium{color:var(--orange);border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.07)}.chg-kind.risk-high{color:var(--red);border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.07)}.git-diff-review-tools{display:grid;gap:7px;padding:8px;border-bottom:1px solid var(--border);background:rgba(13,17,23,.5)}.git-diff-summary{display:grid;gap:5px}.git-diff-summary-title{font-size:10px;color:var(--text2);font-family:var(--mono);text-transform:uppercase}.git-diff-summary-body{font-size:11px;color:var(--text);font-family:var(--mono);line-height:1.45;word-break:break-word}.git-diff-risk{display:flex;align-items:center;gap:7px;min-width:0;font-size:11px;color:var(--text2);line-height:1.4}.git-risk-pill{border:1px solid var(--border);border-radius:999px;padding:1px 7px;font-family:var(--mono);font-size:10px;white-space:nowrap}.git-risk-pill.low{color:var(--green);border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.07)}.git-risk-pill.medium{color:var(--orange);border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.07)}.git-risk-pill.high{color:var(--red);border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.07)}.git-risk-reasons{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.git-diff-review-actions{display:flex;gap:5px;flex-wrap:wrap}.tool-change-head{display:flex;align-items:center;justify-content:space-between;gap:8px;margin:4px 0 7px;color:var(--text2);font-family:var(--mono);font-size:11px;text-transform:uppercase}.tool-change-head span:last-child{text-transform:none}@media(max-width:720px){.git-review-summary,.git-delivery-grid{grid-template-columns:repeat(2,minmax(0,1fr))}.git-diff-risk{align-items:flex-start;flex-direction:column}.git-risk-reasons{white-space:normal}}@media(max-width:480px){.git-delivery-grid{grid-template-columns:1fr}.git-delivery-top{align-items:flex-start;flex-direction:column}}
.git-candidate-review{border:1px solid var(--border);border-radius:6px;background:rgba(13,17,23,.58);padding:8px;margin-bottom:8px;display:grid;gap:7px}.git-candidate-review.ready{border-color:rgba(63,185,80,.32);background:rgba(63,185,80,.04)}.git-candidate-review.review{border-color:rgba(210,153,29,.42);background:rgba(210,153,29,.05)}.git-candidate-review.block{border-color:rgba(248,81,73,.42);background:rgba(248,81,73,.05)}.git-candidate-top{display:flex;align-items:center;justify-content:space-between;gap:8px;min-width:0}.git-candidate-title{font-size:12px;color:var(--text);font-weight:600;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.git-candidate-state{border:1px solid var(--border);border-radius:999px;padding:1px 8px;font-family:var(--mono);font-size:10px;white-space:nowrap}.git-candidate-state.ready{color:var(--green);border-color:rgba(63,185,80,.45);background:rgba(63,185,80,.08)}.git-candidate-state.review{color:var(--orange);border-color:rgba(210,153,29,.45);background:rgba(210,153,29,.08)}.git-candidate-state.block{color:var(--red);border-color:rgba(248,81,73,.45);background:rgba(248,81,73,.08)}.git-candidate-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px}.git-candidate-metric{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:6px;min-width:0}.git-candidate-metric .k{font-size:10px;color:var(--text2);text-transform:uppercase}.git-candidate-metric .v{font-family:var(--mono);font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.git-candidate-sections{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px}.git-candidate-section{border:1px solid var(--border);border-radius:6px;background:rgba(1,4,9,.28);padding:6px;min-width:0}.git-candidate-section-title{font-size:10px;color:var(--text2);font-family:var(--mono);text-transform:uppercase;margin-bottom:4px}.git-candidate-file{font-family:var(--mono);font-size:11px;color:var(--text);line-height:1.45;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.git-candidate-file.muted{color:var(--text2)}.git-candidate-notes{display:grid;gap:4px}.git-candidate-note{font-size:11px;color:var(--text2);line-height:1.45}.git-candidate-note.warn{color:var(--orange)}.git-candidate-note.block{color:var(--red)}.git-candidate-actions{display:flex;gap:5px;flex-wrap:wrap}.git-candidate-action{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:5px;padding:2px 6px;font-size:10px;cursor:pointer}.git-candidate-action:hover{border-color:var(--accent);color:var(--text)}@media(max-width:720px){.git-candidate-grid,.git-candidate-sections{grid-template-columns:1fr}}
.git-review-tools{display:grid;gap:7px;margin-bottom:9px}.git-review-search{width:100%;border:1px solid var(--border);border-radius:6px;background:var(--bg);color:var(--text);padding:7px 9px;font-size:12px;outline:none}.git-review-search:focus{border-color:var(--accent)}.git-review-filters,.git-diff-tools{display:flex;gap:6px;flex-wrap:wrap;margin-bottom:8px}.git-review-filter,.git-diff-source{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:999px;padding:3px 8px;font-size:11px;cursor:pointer}.git-review-filter.active,.git-diff-source.active{background:var(--accent);border-color:var(--accent);color:#fff}.git-diff-source:disabled{opacity:.45;cursor:not-allowed}.workspace-open-tools{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-bottom:8px}.workspace-open-status{font-size:11px;color:var(--text2);font-family:var(--mono);min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.workspace-open-status.error{color:var(--red)}.git-compare-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px;margin-bottom:8px}.git-compare-card{border:1px solid var(--border);border-radius:6px;background:var(--bg);padding:7px;display:grid;gap:4px;text-align:left;color:var(--text2);cursor:pointer}.git-compare-card.available:hover{border-color:var(--accent);color:var(--text)}.git-compare-card.unavailable{opacity:.55;cursor:not-allowed}.git-compare-name{font-size:10px;text-transform:uppercase;font-family:var(--mono)}.git-compare-stat{font-size:12px;color:var(--text);font-family:var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.git-compare-note{font-size:11px;color:var(--text2);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.chg-actions{display:flex;gap:5px;flex-wrap:wrap}.chg-action{border:1px solid var(--border);background:var(--bg3);color:var(--text2);border-radius:5px;padding:2px 6px;font-size:10px;cursor:pointer}.chg-action:hover{border-color:var(--accent);color:var(--text)}@media(max-width:720px){.git-compare-grid{grid-template-columns:1fr}}
#tabBar{display:flex;gap:2px;padding:4px 8px 0;background:var(--bg2);border-bottom:1px solid var(--border);overflow-x:auto;height:32px;align-items:flex-end}#tabBar .tab{padding:4px 10px;border:1px solid var(--border);border-bottom:none;border-radius:6px 6px 0 0;background:var(--bg3);color:var(--text2);font-size:11px;cursor:pointer;white-space:nowrap;max-width:160px;overflow:hidden;text-overflow:ellipsis;display:flex;align-items:center;gap:4px}#tabBar .tab.active{background:var(--bg);color:var(--text);border-color:var(--border)}#tabBar .tab .close-btn{font-size:14px;line-height:1;opacity:.5;margin-left:2px}#tabBar .tab .close-btn:hover{opacity:1;color:var(--red)}#editorContainer{border:1px solid var(--border);border-radius:8px;overflow:hidden;min-height:120px;max-height:400px}#editor{height:200px;width:100%}</style>
</head>
<body>
<div class="header">
  <div class="logo">Alaric<span>.ai</span></div>
  <div class="header-search">
    <button class="search-trigger" onclick="openCommandCenter()" title="打开命令中心" aria-label="打开命令中心">
      <span class="st-label">搜索工作区</span>
      <span class="st-badge">打开</span>
    </button>
  </div>
  <div class="header-right">
    <span class="conn-dot sync" id="connDot" title="连接状态"></span>
    <div class="badge core" id="bModel">模型未知</div>
  </div>
</div>
<div class="mobile-nav" id="mobileNav">
  <button data-mobile="chat" class="active" onclick="setMobileView('chat')">聊天</button>
  <button data-mobile="sessions" onclick="setMobileView('sessions')">会话</button>
  <button data-mobile="status" onclick="setMobileView('status')">状态</button>
</div>
<div class="main">
  <div class="sidebar">
    <div class="sidebar-tabs">
      <button class="side-tab active" onclick="switchSideTab('sessions')">会话</button>
      <button class="side-tab" onclick="switchSideTab('status')">状态</button>
      <button class="side-tab" onclick="switchSideTab('agent')">智能体</button>
    </div>
    <!-- 会话面板 -->
    <div class="side-panel active" id="sideSessions">
      <div class="sidebar-hd">
        <span>会话 <span id="sessCount">0</span></span>
        <div class="side-act">
          <button class="icon" onclick="refreshSessions()" title="刷新会话">刷</button>
          <button class="icon" onclick="newSess()" title="新建会话">+</button>
        </div>
      </div>
      <div class="session-tools">
        <input class="session-search" id="sessionSearch" placeholder="搜索会话..." oninput="renderSL()">
        <div class="session-actions">
          <button class="mini" onclick="recommendSessions()">推荐</button>
          <button class="mini" onclick="clearSessionSearch()">清空</button>
        </div>
        <div class="session-recs" id="sessionRecs"></div>
      </div>
      <div class="sidebar-list" id="sList"></div>
    </div>
    <!-- 状态面板 -->
    <div class="side-panel" id="sideStatus">
      <div class="sidebar-hd">运行状态</div>
      <div class="side-stat-card"><div class="side-stat-label">服务商</div><div class="side-stat-val" id="sideProvider">-</div></div>
      <div class="side-stat-card"><div class="side-stat-label">模型</div><div class="side-stat-val" id="sideModel">-</div></div>
      <div class="side-stat-card"><div class="side-stat-label">权限模式</div><div class="side-stat-val" id="sidePerm">默认</div></div>
      <div class="side-stat-card"><div class="side-stat-label">Token 用量</div><div class="side-stat-val" id="sideToken">0</div></div>
      <div class="side-stat-card"><div class="side-stat-label">轮次</div><div class="side-stat-val" id="sideTurn">0</div></div>
      <div class="side-stat-card" id="sideGoal"><div class="side-stat-label">活跃 Goal</div><div class="side-stat-val" id="sideGoalState">暂无</div></div>
    </div>
    <!-- 智能体面板 -->
    <div class="side-panel" id="sideAgent">
      <div class="sidebar-hd">智能体配置</div>
      <div class="side-stat-card"><div class="side-stat-label">系统提示词</div><div class="side-stat-val" id="sideSysPrompt" style="max-height:120px;overflow-y:auto;font-size:11px">加载中...</div></div>
      <div class="side-stat-card"><div class="side-stat-label">工具清单</div><div class="side-stat-val" id="sideTools" style="font-size:11px">加载中...</div></div>
      <div class="side-stat-card"><div class="side-stat-label">注入技能</div><div class="side-stat-val" id="sideSkills" style="font-size:11px">加载中...</div></div>
    </div>
  </div>
  <div class="chat">
    <div class="starter" id="taskLauncher" aria-label="任务启动器"></div>
    <div class="goal-strip" id="goalStrip" onclick="openGoalStrip()" title="打开 Goal 面板">
      <span class="goal-dot"></span>
      <span class="goal-strip-state" id="goalStripState">空闲</span>
      <span class="goal-strip-title" id="goalStripTitle">暂无活跃 Goal</span>
      <span class="goal-strip-meta" id="goalStripMeta">0 个排队</span>
    </div>
    <div class="msgs" id="msgs">
      <div class="welcome" id="wel"></div>
    </div>
    <button class="new-updates" id="newUpdates" onclick="jumpToLatest()" type="button">新内容</button>
    <div class="scroll-tools" id="scrollTools" aria-label="聊天滚动导航">
      <button onclick="jumpToTop()" type="button">顶部</button>
      <button onclick="jumpToLatest()" type="button">底部</button>
    </div>
    <div class="ia">
      <div class="composer-wrap">
        <div class="composer-intent" id="composerIntent">
          <span class="intent-pill" id="composerIntentKind">普通消息</span>
          <span class="intent-text" id="composerIntentText">输入后按 Enter 发送，Shift+Enter 换行。</span>
          <span class="run-hint" id="runHint">就绪</span>
        </div>
        <div class="command-confirm" id="commandConfirm">
          <div class="command-confirm-main">
            <div class="command-confirm-title" id="commandConfirmTitle">命令需要确认</div>
            <div class="command-confirm-note" id="commandConfirmNote">再次确认后发送。</div>
          </div>
          <button class="command-confirm-action" id="commandConfirmAction" onclick="confirmCommandIntent()" type="button">确认发送</button>
        </div>
        <div class="draft-source" id="draftSource">
          <div class="draft-source-main">
            <span class="draft-source-k" id="draftSourceKind">草稿</span>
            <span class="draft-source-title" id="draftSourceTitle">已填入草稿</span>
          </div>
          <span class="draft-source-note" id="draftSourceNote">检查后点击发送，不会自动提交。</span>
          <div class="draft-source-actions">
            <button class="draft-clear" id="draftSourceClear" onclick="clearDraftSource()" type="button">清除标记</button>
            <button class="draft-clear" id="draftInputClear" onclick="clearComposerInput()" type="button">清空输入</button>
            <button class="draft-clear run-btn" id="draftRunManaged" onclick="runManagedAgents()" type="button" style="display:none">治理运行</button>
          </div>
        </div>
        <div id="tabBar"></div>
        <div id="editorContainer"><div id="editor"></div></div>
        <textarea id="inp" rows="1" placeholder="描述你的任务..." oninput="onComposerInput()" onkeydown="hk(event)" style="display:none"></textarea>
      </div>
      <button class="btn btn-p" id="sBtn" onclick="doSend()">发送</button>
      <button class="btn btn-d" id="xBtn" onclick="doStop()" style="display:none">停止</button>
    </div>
    <div class="sb"><span class="conn sync" id="connState">加载中</span><span id="sInfo">就绪</span><span style="margin-left:auto;font-family:var(--mono);font-size:10px;color:var(--text2)">Ctrl+K 命令</span></div>
  </div>
  <div class="inspector">
    <div class="inspector-top">
      <button class="inspector-toggle" onclick="toggleInspector()" title="展开检查器" aria-label="展开检查器">◀</button>
      <div class="inspect-tabs" id="inspectTabs">
        <button class="it active" data-tab="runtime" onclick="setInspectorTab('runtime')">运行</button>
        <button class="it" data-tab="workspace" onclick="setInspectorTab('workspace')">工作区</button>
        <button class="it" data-tab="changes" onclick="setInspectorTab('changes')">变更</button>
        <button class="it" data-tab="goal" onclick="setInspectorTab('goal')">Goal</button>
        <button class="it" data-tab="review" onclick="setInspectorTab('review')">复盘</button>
        <button class="it" data-tab="diagnostics" onclick="setInspectorTab('diagnostics')">诊断</button>
        <button class="it" data-tab="commands" onclick="setInspectorTab('commands')">命令</button>
        <button class="it" data-tab="events" onclick="setInspectorTab('events')">事件</button>
        <button class="it" data-tab="agents" onclick="setInspectorTab('agents')">Agent</button>
      </div>
    </div>
    <div class="inspector-body">
    <div class="panel-summary ready" id="panelSummary">
      <div class="panel-summary-main">
        <div class="panel-summary-title" id="panelSummaryTitle">运行概览</div>
        <div class="panel-summary-status" id="panelSummaryStatus">就绪</div>
      </div>
      <div class="panel-summary-body" id="panelSummaryBody">正在加载项目状态...</div>
      <div class="panel-summary-actions" id="panelSummaryActions"></div>
    </div>
    <div class="sec" data-panel="runtime">
      <div class="sec-hd"><span>运行</span><button class="mini" onclick="refreshStatus()">刷新</button></div>
      <div class="metric-groups">
        <div class="metric-group">
          <div class="metric-group-title">运行状态</div>
          <div class="metric-grid">
            <div class="metric"><div class="m-k">模型</div><div class="m-v" id="rtModel">未知</div></div>
            <div class="metric"><div class="m-k">服务商</div><div class="m-v" id="rtProvider">未知</div></div>
            <div class="metric"><div class="m-k">凭据</div><div class="m-v" id="rtCredentials">未知</div></div>
            <div class="metric"><div class="m-k">权限</div><div class="m-v" id="rtPerm">默认</div></div>
            <div class="metric"><div class="m-k">沙箱</div><div class="m-v" id="rtSandbox">未知</div></div>
          </div>
        </div>
        <div class="metric-group">
          <div class="metric-group-title">自动化</div>
          <div class="metric-grid">
            <div class="metric"><div class="m-k">Goal 调度器</div><div class="m-v" id="rtGoalScheduler">已停止</div></div>
            <div class="metric"><div class="m-k">操作</div><div class="m-v"><button class="mini" id="goalSchedulerToggle" onclick="toggleGoalScheduler()">启动</button></div></div>
            <div class="metric"><div class="m-k">Goal 队列</div><div class="m-v" id="rtGoalQueue">0 个排队</div></div>
            <div class="metric"><div class="m-k">Hooks</div><div class="m-v" id="rtHooks">0 个已加载</div></div>
            <div class="metric"><div class="m-k">最近 Hook</div><div class="m-v" id="rtHookLast">无</div></div>
            <div class="metric"><div class="m-k">Agent 治理</div><div class="m-v" id="rtAgentGovernance">未加载</div></div>
          </div>
        </div>
        <div class="metric-group">
          <div class="metric-group-title">项目</div>
          <div class="metric-grid">
            <div class="metric"><div class="m-k">技能</div><div class="m-v" id="rtSkills">0 个已加载</div></div>
            <div class="metric"><div class="m-k">技能范围</div><div class="m-v" id="rtSkillScopes">无</div></div>
            <div class="metric"><div class="m-k">Git</div><div class="m-v" id="rtGit">未知</div></div>
            <div class="metric"><div class="m-k">日志</div><div class="m-v" id="rtLogs">0 个错误</div></div>
          </div>
        </div>
        <div class="metric-group">
          <div class="metric-group-title">工具</div>
          <div class="metric-grid">
            <div class="metric"><div class="m-k">LSP</div><div class="m-v" id="rtLSP">0 个服务器</div></div>
            <div class="metric"><div class="m-k">诊断</div><div class="m-v" id="rtDiagnostics">0 个错误</div></div>
            <div class="metric"><div class="m-k">MCP</div><div class="m-v" id="rtMCP">0 个已连接</div></div>
            <div class="metric"><div class="m-k">MCP 工具</div><div class="m-v" id="rtMCPTools">0 个工具</div></div>
          </div>
        </div>
      </div>
    </div>
    <div class="sec" data-panel="runtime">
      <div class="sec-hd"><span>技能</span><span id="skillCount">0</span></div>
      <div class="skill-list" id="skillList"><div class="empty">暂无加载的技能</div></div>
    </div>
    <div class="sec" data-panel="runtime">
      <div class="sec-hd"><span>LSP</span><span id="lspCount">0</span></div>
      <div class="skill-list" id="lspList"><div class="empty">暂无配置的 LSP 服务器</div></div>
    </div>
    <div class="sec" data-panel="runtime">
      <div class="sec-hd"><span>MCP</span><span id="mcpCount">0</span></div>
      <div class="skill-list" id="mcpList"><div class="empty">暂无配置的 MCP 服务器</div></div>
    </div>
    <div class="sec" data-panel="workspace">
      <div class="sec-hd"><span>工作区</span></div>
      <div class="kv">
        <div class="kv-row"><div class="kv-k">路径</div><div class="kv-v wrap" id="rtWorkdir">-</div></div>
        <div class="kv-row"><div class="kv-k">最大轮次</div><div class="kv-v" id="rtTurns">0</div></div>
        <div class="kv-row"><div class="kv-k">会话</div><div class="kv-v" id="rtSession">-</div></div>
        <div class="kv-row"><div class="kv-k">消息</div><div class="kv-v" id="rtMessages">0</div></div>
      </div>
    </div>
    <div class="sec" data-panel="workspace">
      <div class="sec-hd"><span>文件</span><span id="wsCount">0</span></div>
      <div class="ws-tools">
        <input class="ws-search" id="wsSearch" placeholder="搜索文件..." oninput="renderWorkspaceTree()">
        <div class="ws-actions">
          <button class="mini" onclick="refreshWorkspace()">刷新</button>
          <button class="mini" onclick="expandWorkspaceTree()">展开</button>
          <button class="mini" onclick="collapseWorkspaceTree()">折叠</button>
          <button class="mini" onclick="clearWorkspaceSearch()">清空</button>
        </div>
      </div>
      <div class="ws-tree" id="wsTree"><div class="empty">正在加载工作区...</div></div>
      <div class="ws-content-search">
        <input class="ws-search" id="wsContentSearch" placeholder="搜索文件内容..." onkeydown="if(event.key==='Enter')searchWorkspaceContent()">
        <div class="ws-actions">
          <button class="mini" onclick="searchWorkspaceContent()">搜索内容</button>
          <button class="mini" onclick="clearWorkspaceContentSearch()">清空结果</button>
          <span class="ws-search-status" id="wsContentStatus">输入至少 2 个字符</span>
        </div>
        <div class="ws-search-results" id="wsContentResults"><div class="empty">暂无内容搜索结果</div></div>
      </div>
    </div>
    <div class="sec" data-panel="workspace">
      <div class="sec-hd"><span>预览</span><span id="wsFileMeta">无</span></div>
      <div class="ws-preview" id="wsPreview"><div class="empty">选择文件进行预览</div></div>
    </div>
    <div class="sec" data-panel="goal">
      <div class="sec-hd"><span>计划 / Goal</span><span id="goalCount">0</span></div>
      <div class="goal-tools" id="goalFilters"></div>
      <div id="goalCurrent"><div class="empty">暂无活跃 Goal</div></div>
      <div class="goal-list" id="goalList"></div>
    </div>
    <div class="sec" data-panel="goal">
      <div class="sec-hd"><span>步骤</span><span id="stepCount">0</span></div>
      <div class="step-form">
        <input id="goalStepInput" class="step-input" placeholder="添加检查项..." onkeydown="if(event.key==='Enter')createGoalStep()">
        <button class="mini primary" onclick="createGoalStep()">添加</button>
      </div>
      <div class="step-list" id="stepList"><div class="empty">暂无步骤</div></div>
    </div>
    <div class="sec" data-panel="goal">
      <div class="sec-hd"><span>验收标准</span><span id="outcomeStatus">-</span></div>
      <div id="outcomeSection">
        <div id="outcomeDisplay" style="display:none">
          <div class="outcome-desc" id="outcomeDesc"></div>
          <div class="rubric-list" id="rubricList"></div>
          <div class="eval-result" id="evalResult"></div>
          <div class="outcome-actions">
            <button class="mini primary" onclick="triggerEvaluate()">立即评估</button>
            <button class="mini" onclick="editOutcome()">编辑标准</button>
          </div>
        </div>
        <div id="outcomeForm" style="display:none">
          <textarea id="outcomeInput" class="outcome-input" placeholder="描述验收标准：什么条件下算完成？"></textarea>
          <div id="rubricFormArea"></div>
          <button class="mini" onclick="addRubricRow()">+ 评分规则</button>
          <div class="outcome-iter-row">
            <label>最大迭代次数</label>
            <input id="maxIterInput" type="number" min="0" max="20" value="3" class="iter-input">
          </div>
          <div class="outcome-actions">
            <button class="mini primary" onclick="saveOutcome()">保存</button>
            <button class="mini" onclick="cancelOutcome()">取消</button>
          </div>
        </div>
        <div id="outcomeEmpty"><button class="mini" onclick="editOutcome()">设置验收标准</button></div>
      </div>
    </div>
    <div class="sec" data-panel="changes">
      <div class="sec-hd"><span>变更</span><span id="chgCount">0</span></div>
      <div class="git-review-summary" id="gitReviewSummary"></div>
      <div class="git-delivery-check" id="gitDeliveryCheck"></div>
      <div class="git-candidate-review" id="gitCandidateReview"></div>
      <div class="git-review-tools">
        <input class="git-review-search" id="gitReviewSearch" placeholder="搜索变更文件..." oninput="renderGitReview()">
        <div class="git-review-filters" id="gitReviewFilters"></div>
      </div>
      <div class="git-review-list" id="gitReviewList"><div class="empty">暂无 Git 变更</div></div>
      <div class="tool-change-head"><span>工具变更</span><span id="toolChangeCount">0</span></div>
      <div class="chg-list" id="chgList"><div class="empty">暂无文件变更</div></div>
    </div>
    <div class="sec" data-panel="changes">
      <div class="sec-hd"><span>Git Diff</span><span id="gitDiffMeta">无</span></div>
      <div class="git-diff-tools" id="gitDiffSources"></div>
      <div class="diff-panel" id="gitDiffPanel"><div class="empty">选择一个 Git 变更文件</div></div>
    </div>
    <div class="sec" data-panel="diagnostics">
      <div class="sec-hd"><span>诊断</span><span id="diagCount">0</span></div>
      <div class="diag-list" id="diagList"><div class="empty">暂无诊断</div></div>
    </div>
    <div class="sec" data-panel="diagnostics">
      <div class="sec-hd"><span>测试</span><span id="testCount">0</span></div>
      <div class="test-list" id="testList"><div class="empty">暂无测试运行</div></div>
    </div>
    <div class="sec" data-panel="review">
      <div class="sec-hd"><span>运行复盘</span><span id="reviewCount">0</span></div>
      <div class="review-tools">
        <input class="review-search" id="reviewSearch" placeholder="搜索复盘..." oninput="renderRunReviews()">
        <div class="review-filters" id="reviewFilters"></div>
      </div>
      <div class="review-list" id="reviewList"><div class="empty">暂无步骤复盘</div></div>
    </div>
    <div class="sec" data-panel="workspace">
      <div class="sec-hd"><span>Git</span><span id="gitBranch">未知</span></div>
      <div class="git-list" id="gitList"></div>
    </div>
    <div class="sec" data-panel="runtime">
      <div class="sec-hd"><span>日志</span><span id="logCount">0</span></div>
      <div class="log-list" id="logList"><div class="empty">暂无最近运行日志</div></div>
    </div>
    <div class="sec" data-panel="commands">
      <div class="sec-hd"><span>命令</span><span id="cmdCount">0</span></div>
      <div class="cmd-tools">
        <input class="cmd-search" id="cmdSearch" placeholder="搜索命令..." oninput="renderCommands()">
        <div class="cmd-tabs" id="cmdTabs"></div>
      </div>
      <div class="cmd-list" id="cmdList"><div class="empty">正在加载命令...</div></div>
    </div>
    <div class="sec" data-panel="events">
      <div class="sec-hd"><span>事件时间线</span><span id="eventCount">0</span></div>
      <div class="evt-tools" id="eventFilters"></div>
      <div class="evt-timeline" id="evtTimeline"><div class="empty">运行会话后显示事件</div></div>
    </div>
    <div class="sec" data-panel="agents">
      <div class="sec-hd"><span>Agent 线程</span><span id="agentThreadCount">0</span></div>
      <div class="agent-governance" id="agentGovernance">
        <div class="agent-gov-row"><span>运行边界</span><b id="agentGovLimits">未加载</b></div>
        <div class="agent-gov-row"><span>当前预算</span><b id="agentGovBudget">-</b></div>
        <div class="agent-gov-row" id="agentGovStopRow"><span>停止原因</span><b id="agentGovStop">无</b></div>
      </div>
      <div class="agent-tools" id="agentFilters"></div>
      <div class="agent-list" id="agentList"><div class="empty">暂无活跃 Agent 线程</div></div>
    </div>
    <div class="sec" data-panel="runtime">
      <div class="sec-hd"><span>运行环境</span><span id="envProfileName">默认</span></div>
      <div id="envPanel">
        <div class="env-card" id="envCard"></div>
        <div class="env-profiles" id="envProfilesList"></div>
      </div>
    </div>
    <div class="sec" data-panel="vault">
      <div class="sec-hd"><span>凭证状态</span><span id="vaultHealthBadge">-</span></div>
      <div id="vaultPanel">
        <div class="vault-summary" id="vaultSummary"></div>
        <div class="vault-entries" id="vaultEntriesList"></div>
      </div>
    </div>
    </div>
  </div>
</div>
<div class="dbg" id="dbg"></div>
<div class="command-center" id="commandCenter" aria-hidden="true">
  <div class="cc-backdrop" onclick="closeCommandCenter()"></div>
  <div class="cc-panel" role="dialog" aria-label="命令中心">
    <input class="cc-input" id="ccInput" placeholder="搜索工作区..." oninput="renderCommandCenter()" onkeydown="commandCenterKeyNav(event)">
    <div class="cc-list" id="ccList"></div>
  </div>
</div>
<script>
var M,I,sB,xB;
var running=false,exited=false,curReq=null,pollTimer=null,curBlock=null,streamBuf='',totalTok=0;
var sid='s_'+Date.now().toString(36);
var sess={};
var statusData={commands:[]};
var serverSessions={};
var cmdFilter='all';
var toolCards={};
var changes=[];
var testSummaries=[];
var planSteps=[];
var changeSeq=0;
var stepSeq=0;
var activeGoal=null;
var stepDetailEditor=null;
var pendingGoalStepRun=null;
var eventLatestPos=0;
var sessionEvents=[];
var eventTypeFilter='all';
var eventThreadFilter='';
var highlightedEventPosition=0;
var eventErrorPriority=false;
var eventHighlightTimer=null;
var eventsPollTimer=null;
var agentThreads=[];
var selectedAgentThreadID='';
var agentGovernance=null;
var currentGoalStepRun=null;
var stepRunReviews=[];
var stepRunSeq=0;
var selectedStepRunReviewID='';
var expandedStepRunReviewID='';
var reviewFilter='all';
var inspectorTab='runtime';
var inspectorCollapsed=loadInspectorState();
var mobileView='chat';
var commandCenterOpen=false;
var commandCenterItems=[];
var commandCenterIndex=0;
var commandCenterKeysBound=false;
var commandCenterRecency=loadCommandCenterRecency();
var draftSource=null;
var commandIntentConfirmed=false;
var lastComposerIntent=null;
var userPinnedBottom=true;
var lastScrollMetrics={atTop:true,atBottom:true,canScroll:false};
var clearSessionConfirm=false;
var clearSessionTimer=null;
var workspaceTree=null;
var workspaceFlat=[];
var workspaceSelected='';
var workspaceCollapsed={};
var workspaceFile=null;
var workspaceFocusLine=0;
var workspaceContentResults=[];
var workspaceContentQuery='';
var workspaceContentStatus='';
var workspaceContentTruncated=false;
var workspaceEditing=false;
var workspaceEditText='';
var workspaceEditBaseHash='';
var workspaceSaveStatus='';
var workspaceSaving=false;
var workspaceLastSavedPath='';
var gitDiffData=null;
var gitReviewFilter='all';
var gitDiffSource='auto';
var goalFilter='all';
var diagnosticHistory=[];
var taskTemplates=[
  {id:'bug',label:'修 Bug',detail:'定位异常并给出最小修复',body:'请帮我定位并修复这个问题：\n\n现象：\n复现步骤：\n期望结果：\n实际结果：\n\n请先分析原因，再给出最小改动并运行相关验证。',aliases:['bug','修复','错误','异常','问题','fix']},
  {id:'feature',label:'加功能',detail:'规划并实现一个新功能',body:'请帮我实现这个功能：\n\n功能目标：\n使用场景：\n交互或接口要求：\n验收标准：\n\n请先给出实现计划，再按项目现有风格开发并自检。',aliases:['feature','功能','新增','实现']},
  {id:'ui',label:'优化 UI',detail:'改善前端布局和体验',body:'请帮我优化这个前端体验：\n\n当前不舒服的地方：\n希望达到的效果：\n重点关注：布局、文案、交互状态、移动端适配。\n\n请扫描相关界面，提出并执行小步优化，最后做浏览器或 HTTP 冒烟。',aliases:['ui','ux','前端','界面','体验','布局']},
  {id:'test',label:'写测试',detail:'补齐关键回归测试',body:'请帮我为这块能力补充测试：\n\n目标代码或功能：\n需要覆盖的正常路径：\n需要覆盖的异常路径：\n\n请优先复用项目现有测试风格，完成后运行相关测试。',aliases:['test','测试','回归','覆盖']},
  {id:'review',label:'代码审查',detail:'审查当前变更和风险',body:'/review',aliases:['review','审查','代码审查','风险']},
  {id:'docs',label:'整理文档',detail:'更新开发记录和用户文档',body:'请帮我整理这部分文档：\n\n文档目标：\n需要说明的功能或流程：\n读者是谁：\n\n请保持中文表达清晰，更新项目既有文档结构，并避免写入任何密钥或私密值。',aliases:['docs','文档','记录','说明']}
];

function isNarrowLayout(){
  return window.matchMedia&&window.matchMedia('(max-width: 980px)').matches;
}
function syncResponsiveLayout(){
  if(isNarrowLayout()&&mobileView==='chat')inspectorCollapsed=true;
  updateScrollTools();
}
function init(){
  M=document.getElementById('msgs');I=document.getElementById('inp');
  sB=document.getElementById('sBtn');xB=document.getElementById('xBtn');
  if(!M||!I||!sB||!xB){setTimeout(init,50);return;}
  M.addEventListener('scroll',onMsgScroll);
  syncResponsiveLayout();
  applyInspectorLayout();
  showWelcome();
  updateScrollTools();
  renderTaskLauncher();
  renderRunReviews();
  initMonacoEditor();
  refreshStatus();refreshWorkspace();loadS();I.focus();
  updateComposerIntent();
  bindCommandCenterKeys();
  window.addEventListener('resize',function(){syncResponsiveLayout();applyInspectorLayout();updateScrollTools();});
  setInterval(refreshStatus,15000);setInterval(refreshSessions,12000);
}
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',init);else init();

function welcomeHTML(){
  return '<div class="welcome" id="wel"><div class="welcome-panel"><div class="welcome-top"><div><div class="welcome-kicker">工作台</div><h2 id="welTitle">准备开始</h2></div><div class="welcome-state" id="welState">加载中</div></div><div class="welcome-summary" id="welSummary">正在整理当前项目状态...</div><div class="welcome-grid"><div class="wtile"><div class="wt-k">模型与凭据</div><div class="wt-v" id="welModel">-</div><div class="wt-s" id="welCredentials">-</div></div><div class="wtile"><div class="wt-k">会话与 Git</div><div class="wt-v" id="welSession">-</div><div class="wt-s" id="welGit">-</div></div><div class="wtile"><div class="wt-k">检查</div><div class="wt-v" id="welDiag">-</div><div class="wt-s" id="welTests">-</div></div></div><div class="welcome-actions"><button class="hint" onclick="applyTaskTemplate(&quot;ui&quot;)">优化 UI</button><button class="hint" onclick="draftMultiAgentTask()">多 Agent</button><button class="hint" onclick="setInspectorTab(&quot;workspace&quot;)">工作区</button><button class="hint" onclick="fillCmd(&quot;/doctor&quot;)">运行检查</button></div><div class="welcome-hidden" aria-hidden="true"><span id="welWorkspace">-</span><span id="welGoal">-</span><span id="welLogs">-</span></div></div></div>';
}

function showWelcome(){
  if(!M)return;
  M.innerHTML=welcomeHTML();
  renderWelcome();
  updateStarterState();
}

function setConnectionState(state,label){
  var el=document.getElementById('connState');if(!el)return;
  state=state||'online';
  el.className='conn '+state;
  el.textContent=statusLabel(label||state);
  var d=document.getElementById('connDot');if(d){d.className='conn-dot '+state;}
  renderWelcome();
}

function statusLabel(value){
  var key=String(value||'unknown').toLowerCase();
  var labels={
    ready:'就绪',running:'运行中',error:'错误',online:'在线',offline:'离线',loading:'加载中',
    idle:'空闲',stopped:'已停止',active:'活跃',paused:'已暂停',budget_limited:'预算受限',
    complete:'完成',completed:'完成',failed:'失败',queued:'排队中',pending:'待处理',
    retrying:'重试中',skipped:'已跳过',done:'完成',added:'已添加',start:'已开始',
    fail:'失败',skip:'已跳过',retry:'重试',allowed:'已允许',denied:'已拒绝',
    warning:'警告',warn:'警告',passed:'通过',
    canceled:'已取消',resolved:'已处理',unknown:'未知',clean:'干净',diagnostic:'诊断',
    tests:'测试',step:'步骤'
  };
  return labels[key]||String(value||'未知');
}

function commandCenterKindLabel(kind){
  var labels={command:'命令',task:'任务','multi-agent':'多 Agent',step:'步骤',review:'复盘',session:'会话',goal:'Goal',git:'Git',file:'文件',change:'变更',item:'项目'};
  return labels[String(kind||'item')]||String(kind||'项目');
}

function commandCategoryLabel(name){
  var labels={all:'全部',general:'通用',code:'代码',debug:'调试',system:'系统',git:'Git'};
  return labels[String(name||'general')]||String(name||'通用');
}

function taskTemplateByID(id){
  id=String(id||'');
  for(var i=0;i<taskTemplates.length;i++){
    if(taskTemplates[i].id===id)return taskTemplates[i];
  }
  return null;
}

function renderTaskLauncher(){
  var host=document.getElementById('taskLauncher');if(!host)return;
  host.innerHTML='';
  for(var i=0;i<taskTemplates.length;i++){
    var tpl=taskTemplates[i];
    var b=document.createElement('button');
    b.className='starter-chip';
    b.type='button';
    b.textContent=tpl.label;
    b.title=tpl.detail;
    b.onclick=(function(id){return function(){applyTaskTemplate(id);};})(tpl.id);
    host.appendChild(b);
  }
  updateStarterState();
}

function selectedWorkspaceContext(){
  if(workspaceSelected)return workspaceSelected;
  if(workspaceFile&&workspaceFile.path)return workspaceFile.path;
  return '';
}

function selectedGitContext(){
  if(gitDiffData&&gitDiffData.path)return gitDiffData.path+' / '+gitSourceLabel(gitDiffData.source||gitDiffSource||'diff');
  var git=statusData&&statusData.git?statusData.git:{};
  var files=git.files||[];
  if(files.length)return files.slice(0,3).map(function(f){return f.path||'';}).filter(Boolean).join(', ');
  return '';
}

function currentGoalContext(){
  var goal=(typeof currentGoalForSteps==='function')?currentGoalForSteps():null;
  if(goal&&goal.id)return (goal.description||'未命名 Goal')+' / '+shortGoalID(goal.id)+' / '+statusLabel(goal.status||'unknown');
  return '';
}

function taskTemplateContext(){
  var lines=[];
  var ws=selectedWorkspaceContext();
  var git=selectedGitContext();
  var goal=currentGoalContext();
  if(ws)lines.push('当前文件：'+ws);
  if(git)lines.push('当前变更：'+git);
  if(goal)lines.push('当前 Goal：'+goal);
  return lines.length?'\n\n上下文：\n'+lines.map(function(x){return '- '+x;}).join('\n'):'';
}

function applyTaskTemplate(id){
  var tpl=taskTemplateByID(id);
  if(!tpl||!I||exited)return;
  var text=tpl.body+taskTemplateContext();
  var existing=I.value.trim();
  var appended=!!(existing&&existing!==text);
  if(appended)text=existing+'\n\n---\n'+text;
  fillTaskTemplate(text,tpl.label,appended);
}

function fillTaskTemplate(text,label,appended){
  if(!I||!text||exited)return;
  I.value=text;
  setDraftSource('任务模板',label||'任务','检查模板内容后发送，不会自动运行。',!!appended);
  I.focus();
  setInfo('已填入任务模板：'+(label||'任务'));
}

function multiAgentPromptFromInput(){
  var task=I?I.value.trim():'';
  if(draftSource&&draftSource.kind==='多 Agent'&&draftSource.text===task)return task;
  if(!task)task='请根据当前项目状态选择一个适合多 Agent 协作处理的任务，并先给出执行计划。';
  var lines=[
    '请用多 Agent 协作方式处理当前任务：',
    '',
    task,
    '',
    '协作角色：',
    '- coordinator：拆解任务、确定执行顺序和交付标准。',
    '- explorer：快速阅读相关代码、资料和现有约束。',
    '- worker：按最小必要改动实现。',
    '- tester：运行相关测试、构建或冒烟检查。',
    '- reviewer：自审风险、回归点和遗漏项。',
    '',
    '执行要求：',
    '- 先列出简短计划，再逐项推进。',
    '- 保护用户已有改动，不覆盖无关文件。',
    '- 不写入、展示或提交任何 API Key、Token、密码或私密值。',
    '- 不自动提交、不自动推送；需要提交时先汇总变更和验证结果。',
    '- 完成后汇总每个 Agent 的产出、验证结果、剩余风险和下一步建议。'
  ];
  var context=taskTemplateContext().trim();
  if(context)lines.push('',context);
  return lines.join('\n');
}

function draftMultiAgentTask(){
  if(!I||exited)return;
  var existing=I.value.trim();
  var text=multiAgentPromptFromInput();
  I.value=text;
  setDraftSource('多 Agent','多 Agent 处理当前任务','只填入输入框，不会自动运行。',!!existing);
  I.focus();
  setInfo('已填入多 Agent 协作草稿');
}

function setDraftSource(kind,title,note,appended){
  draftSource={
    kind:String(kind||'草稿'),
    title:String(title||'已填入草稿'),
    note:String(note||'检查后点击发送，不会自动提交。'),
    text:I?I.value:'',
    edited:false,
    appended:!!appended
  };
  commandIntentConfirmed=false;
  renderDraftSource();
  updateComposerIntent();
}

function clearDraftSource(){
  if(draftSource&&draftSource.kind==='Goal 步骤')pendingGoalStepRun=null;
  draftSource=null;
  renderDraftSource();
  updateComposerIntent();
  if(I&&!exited)I.focus();
}

function clearComposerInput(){
  if(!I||exited)return;
  I.value='';
  pendingGoalStepRun=null;
  clearDraftSource();
  setInfo('输入已清空');
}


var orchPollTimer=null;
function startOrchPoll(runThreadId){
  if(orchPollTimer)clearInterval(orchPollTimer);
  orchPollTimer=setInterval(function(){
    fetch('/api/agent/threads?session_id='+encodeURIComponent(SID||''))
      .then(function(r){return r.json();})
      .then(function(d){
        var threads=d.threads||[];
        if(threads.length===0)return;
        var running=threads.filter(function(t){return t.status==='running'||t.status==='pending';});
        var done=threads.filter(function(t){return t.status==='completed';});
        var failed=threads.filter(function(t){return t.status==='failed'||t.status==='stopped';});
        setInfo('编排: '+done.length+'/'+threads.length+' 完成'+(failed.length>0?', '+failed.length+' 失败':'')+(running.length>0?', '+running.length+' 运行中':''));
        if(running.length===0){
          stopOrchPoll();
          refreshAgentThreads();
          setInfo('编排完成: '+done.length+' 成功'+(failed.length>0?', '+failed.length+' 失败':''));
        }
      })
      .catch(function(){stopOrchPoll();});
  },3000);
}
function stopOrchPoll(){
  if(orchPollTimer){clearInterval(orchPollTimer);orchPollTimer=null;}
}

function runManagedAgents(){
  if(!I||exited)return;
  var task=I.value.trim();
  if(!task){setInfo('请先输入任务描述');return;}
  var roles=['worker','reviewer'];
  var payload={session_id:SID||'',task:task,roles:roles,dry_run:true};
  setInfo('正在检测治理边界...');
  fetch('/api/agent/run',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)})
    .then(function(r){return r.json();})
    .then(function(data){
      if(!data.ok){setInfo('治理拒绝: '+data.error);return;}
      var g=data.governance;
      var confirmMsg='治理边界:\n· Agent 上限: '+g.max_agents
        +'\n· 当前活跃: '+g.active_agents
        +'\n· 工具调用/Agent: '+g.max_tool_calls_per_agent
        +'\n· 事件上限: '+g.max_events
        +'\n· 时长上限: '+g.max_duration_seconds+'s'
        +'\n\n确认按此边界运行?';
      if(!confirm(confirmMsg)){setInfo('已取消治理运行');return;}
      payload.dry_run=false;
      setInfo('正在启动多 Agent 编排...');
      return fetch('/api/agent/run',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});
    })
    .then(function(r){if(r)return r.json();})
    .then(function(data){
      if(!data||!data.ok){setInfo('编排失败');return;}
      setInfo('已启动 '+data.agent_count+' 个 Agent');if(data.thread_id){startOrchPoll(data.thread_id);}
      if(data.threads&&data.threads.length>0){
        var names=data.threads.map(function(t){return t.agent_name+'('+t.agent_role+')';}).join(', ');
        setInfo('编排运行中: '+names);
      }
    })
    .catch(function(e){setInfo('请求失败: '+e);});
}

function onComposerInput(){
  commandIntentConfirmed=false;
  if(draftSource){
    if(!I||!I.value.trim()){clearDraftSource();return;}
    draftSource.edited=!!I&&I.value!==draftSource.text;
    renderDraftSource();
  }
  updateComposerIntent();
}

function renderDraftSource(){
  var box=document.getElementById('draftSource');if(!box)return;
  var runBtn=document.getElementById('draftRunManaged');if(runBtn)runBtn.style.display='none';
  if(!draftSource){
    box.classList.remove('show','edited','appended');
    return;
  }
  box.classList.add('show');
  box.classList.toggle('edited',!!draftSource.edited);
  box.classList.toggle('appended',!!draftSource.appended);
  setText('draftSourceKind',draftSource.kind);
  setText('draftSourceTitle',(draftSource.appended?'追加草稿：':'')+draftSource.title);
  setText('draftSourceNote',draftSource.edited?'已手动修改草稿，发送前再确认。':(draftSource.appended?'已追加到现有输入后方，发送前请整体确认。':draftSource.note));
  if(runBtn&&draftSource.title){runBtn.style.display='';}
}

function commandDescription(cmd){
  var name=String(cmd||'').trim().split(/\s+/)[0].toLowerCase();
  var map={
    '/clear':['清空当前会话内容','会清空当前 Web 会话显示和上下文，建议确认后发送。',true],
    '/compact':['压缩当前上下文','会改写当前会话上下文摘要，适合长会话整理。',true],
    '/review':['审查当前变更','会让助手检查当前代码变更和风险，不会自动提交。',false],
    '/doctor':['诊断项目状态','会收集项目状态并生成诊断建议。',false],
    '/goal':['Goal 工作流','会创建、继续或管理 Goal，发送前确认目标描述。',false],
    '/history':['查看历史会话','会读取本地会话历史。',false],
    '/help':['查看命令帮助','展示可用命令说明。',false]
  };
  return map[name]||['命令草稿','这是命令输入，发送后会进入命令处理流程。',false];
}

function composerIntent(){
  var text=I?I.value.trim():'';
  if(!text)return {kind:'empty',label:'普通消息',tone:'',text:'输入后按 Enter 发送，Shift+Enter 换行。',button:'发送'};
  if(pendingGoalStepRun)return {kind:'goal',label:'Goal 步骤',tone:'goal',text:'将作为 Goal 步骤执行请求发送。',button:'执行步骤草稿'};
  if(text.charAt(0)==='/'){
    var info=commandDescription(text);
    return {kind:'command',label:'命令',tone:'command',text:info[0]+'：'+info[1],button:'发送命令',confirm:!!info[2],confirmTitle:info[0],confirmNote:info[1]};
  }
  if(draftSource)return {kind:'draft',label:draftSource.appended?'追加草稿':'草稿',tone:'draft',text:(draftSource.edited?'草稿已手动修改。':draftSource.note),button:'发送草稿'};
  return {kind:'message',label:'普通消息',tone:'',text:'将作为普通对话消息发送。',button:'发送'};
}

function updateComposerIntent(){
  if(!I||!sB)return;
  var info=composerIntent();
  lastComposerIntent=info;
  var pill=document.getElementById('composerIntentKind');
  if(pill){pill.className='intent-pill '+(info.tone||'');pill.textContent=info.label;}
  setText('composerIntentText',info.text);
  sB.textContent=running?'发送中':(info.button||'发送');
  sB.title=info.text||'发送';
  renderCommandConfirm(info);
  renderRunHint();
}

function renderCommandConfirm(info){
  var box=document.getElementById('commandConfirm');if(!box)return;
  var show=!!(info&&info.kind==='command'&&info.confirm&&!commandIntentConfirmed);
  box.classList.toggle('show',show);
  if(!show)return;
  setText('commandConfirmTitle',info.confirmTitle||'命令需要确认');
  setText('commandConfirmNote',info.confirmNote||'再次确认后发送。');
}

function confirmCommandIntent(){
  commandIntentConfirmed=true;
  updateComposerIntent();
  if(I&&!exited)I.focus();
  setInfo('命令已确认，按发送继续');
}

function renderRunHint(){
  var el=document.getElementById('runHint');if(!el)return;
  el.classList.toggle('active',!!running);
  if(running)el.textContent=curReq?'运行中，可停止':'正在启动...';
  else if(lastComposerIntent&&lastComposerIntent.kind==='command'&&lastComposerIntent.confirm&&!commandIntentConfirmed)el.textContent='需要确认';
  else el.textContent='就绪';
}

function goalFilterLabel(name){
  var labels={all:'全部',active:'活跃',paused:'已暂停',failed:'失败',complete:'完成',queued:'排队'};
  return labels[String(name||'all')]||String(name||'全部');
}

function gitGroupLabel(name){
  var labels={all:'全部',mixed:'混合',staged:'已暂存',unstaged:'未暂存',untracked:'未跟踪',changed:'已变更'};
  return labels[String(name||'changed')]||String(name||'已变更');
}

function reviewFilterLabel(name){
  var labels={all:'全部',running:'运行中',complete:'完成',failed:'失败',canceled:'已取消',changed:'有变更',tested:'有测试'};
  return labels[String(name||'all')]||String(name||'全部');
}

function gitSourceLabel(name){
  var labels={auto:'自动',worktree:'工作树',staged:'已暂存',untracked:'未跟踪',diff:'Diff',source:'来源'};
  return labels[String(name||'source')]||String(name||'来源');
}

function permissionModeLabel(value){
  var key=String(value||'default').toLowerCase();
  var labels={default:'默认',plan:'计划',accept_edits:'自动接受编辑',bypass_permissions:'绕过权限',dont_ask:'不询问',auto:'自动'};
  return labels[key]||String(value||'默认');
}

function sandboxLevelLabel(value){
  var key=String(value||'unknown').toLowerCase();
  var labels={unknown:'未知',none:'无',policy:'策略',platform:'平台',kernel:'内核',enabled:'已启用',disabled:'已禁用',restricted:'受限'};
  return labels[key]||String(value||'未知');
}

function commandTypeLabel(value){
  var key=String(value||'').toLowerCase();
  var labels={prompt:'提示词',local:'本地',slash:'命令'};
  return labels[key]||String(value||'').toUpperCase();
}

function skillScopeLabel(value){
  var key=String(value||'unknown').toLowerCase();
  var labels={project:'项目',user:'用户',system:'系统',workspace:'工作区',global:'全局',unknown:'未知'};
  return labels[key]||String(value||'未知');
}

function renderWelcome(){
  var wel=document.getElementById('wel');if(!wel)return;
  var d=statusData||{};
  var git=d.git||{};
  var lsp=d.lsp||{};
  var logs=d.logs||{};
  var credentials=d.credentials||{};
  var scheduler=d.goal_scheduler||{};
  var s=curS?curS():null;
  var errorCount=(logs.recent_errors&&logs.recent_errors.length)||0;
  var state=running?'running':(errorCount?'error':'ready');
  var title=running?'运行中':(errorCount?'需要关注':'就绪');
  setText('welTitle',title);
  var stateEl=document.getElementById('welState');
  if(stateEl){stateEl.className='welcome-state '+state;stateEl.textContent=statusLabel(state);}
  setText('welModel',[d.provider,d.model].filter(Boolean).join(' / ')||'-');
  setText('welCredentials',credentialLabel(credentials));
  setText('welSession',s?(s.title||s.id):sid);
  setText('welGit',[(git.branch||'未知'),gitStatsText(git)].join(' / '));
  setText('welWorkspace',((workspaceFlat&&workspaceFlat.length)||0)+' 个已索引');
  var latestTest=(testSummaries&&testSummaries.length)?testSummaries[0]:null;
  setText('welTests',latestTest?(statusLabel(latestTest.status||'unknown')+' / '+formatTimeValue(latestTest.time||latestTest.at)):testSummaries.length+' 次运行');
  setText('welGoal',[statusLabel(scheduler.state||'stopped'),((scheduler.queued||0)+' 个排队')].join(' / '));
  setText('welDiag',[(lsp.error_count||0)+' 个错误',(lsp.warning_count||0)+' 个警告',diagnosticHistory.length+' 条最近'].join(' / '));
  setText('welLogs',errorCount+' 个错误');
  setText('welSummary',[gitStatsText(git),latestTest?('最近测试 '+statusLabel(latestTest.status||'unknown')):'暂无测试记录',errorCount?(errorCount+' 个错误需处理'):'状态正常'].join(' / '));
  var credTone=credentialTone(credentials);
  markWelcomeTile('welCredentials',credTone==='error'?'error':(credTone==='warn'?'warn':''));
  markWelcomeTile('welLogs',errorCount?'error':'');
  markWelcomeTile('welDiag',(lsp.error_count||0)?'error':((lsp.warning_count||0)?'warn':''));
  markWelcomeTile('welGit',(git.dirty_files||0)?'warn':'');
  markWelcomeTile('welWorkspace',(workspaceTree&&workspaceTree.error)?'warn':'');
  markWelcomeTile('welTests',latestTest&&latestTest.status==='failed'?'error':(testSummaries.length?'warn':''));
  initSidebarPanels(d);
}

function initSidebarPanels(d){
  setText('sideProvider',[d.provider,d.model].filter(Boolean).join(' / ')||'-');
  setText('sideModel',d.model||'-');
  var c=d.credentials||{};
  setText('sidePerm',credentialLabel(c));
  setText('sideSysPrompt','系统提示词加载中...');
  setText('sideTools','初始化中...');
  setText('sideSkills','检测中...');
  fetch('/api/status?session_id='+encodeURIComponent(sid)).then(function(r){return r.json();}).then(function(s){
    if(s.provider){setText('sideProvider',[s.provider,s.model].filter(Boolean).join(' / '));setText('sideModel',s.model);}
    if(s.tools){var t=s.tools.map(function(x){return x.name||x}).join(', ');setText('sideTools',t||'无');}
    if(s.skills){setText('sideSkills',s.skills.join(', ')||'无');}
    if(s.system_prompt){setText('sideSysPrompt',s.system_prompt);}
  }).catch(function(){});}

function switchSideTab(tab){
  document.querySelectorAll('.side-tab').forEach(function(b){b.classList.toggle('active',b.textContent===(tab==='sessions'?'会话':tab==='status'?'状态':'智能体'));});
  document.querySelectorAll('.side-panel').forEach(function(p){p.classList.remove('active');});
  document.getElementById(tab==='sessions'?'sideSessions':tab==='status'?'sideStatus':'sideAgent').classList.add('active');
}

function markWelcomeTile(id,cls){
  var v=document.getElementById(id);if(!v||!v.parentElement)return;
  v.parentElement.classList.remove('warn','error');
  if(cls)v.parentElement.classList.add(cls);
}

function credentialLabel(c){
  if(!c||!c.source)return '未知';
  if(c.loaded){
    if(c.env_var)return c.env_var+' 已加载';
    return '已就绪';
  }
  if(c.env_var)return c.env_var+' 缺失';
  return '缺失';
}

function credentialTone(c){
  if(!c||!c.source)return 'warn';
  if(c.loaded)return 'ok';
  return 'error';
}

function renderCredentialStatus(c){
  var el=document.getElementById('rtCredentials');
  if(!el)return;
  var label=credentialLabel(c);
  setText('rtCredentials',label);
  el.title=(c&&c.message)?c.message:label;
  markMetricTile('rtCredentials',credentialTone(c));
}

function markMetricTile(id,cls){
  var v=document.getElementById(id);if(!v||!v.parentElement)return;
  v.parentElement.classList.remove('ok','warn','error');
  if(cls)v.parentElement.classList.add(cls);
}

function bindCommandCenterKeys(){
  if(commandCenterKeysBound)return;
  commandCenterKeysBound=true;
  document.addEventListener('keydown',function(e){
    var key=(e.key||'').toLowerCase();
    if((e.ctrlKey||e.metaKey)&&key==='k'){
      e.preventDefault();
      openCommandCenter();
      return;
    }
    if((e.ctrlKey||e.metaKey)&&key==='n'){
      e.preventDefault();
      newSess();
      return;
    }
    if((e.ctrlKey||e.metaKey)&&key==='i'){
      e.preventDefault();
      toggleInspector();
      return;
    }
    if(e.key==='?'&&!e.ctrlKey&&!e.metaKey&&!document.getElementById('kbdHelp')){
      e.preventDefault();
      showKeyboardHelp();
      return;
    }
    if(commandCenterOpen&&e.key==='Escape'){
      e.preventDefault();
      closeCommandCenter();
    }
    if(e.key==='Escape'&&document.getElementById('kbdHelp')){
      document.getElementById('kbdHelp').remove();
    }
  });
}

function openCommandCenter(){
  var panel=document.getElementById('commandCenter');
  var input=document.getElementById('ccInput');
  if(!panel||!input)return;
  commandCenterOpen=true;
  commandCenterIndex=0;
  panel.classList.add('open');
  panel.setAttribute('aria-hidden','false');
  renderCommandCenter();
  setTimeout(function(){input.focus();input.select();},0);
}

function closeCommandCenter(focusPrompt){
  var panel=document.getElementById('commandCenter');
  if(panel){
    panel.classList.remove('open');
    panel.setAttribute('aria-hidden','true');
  }
  commandCenterOpen=false;
  if(focusPrompt!==false&&I)I.focus();
}

function commandCenterKeyNav(e){
  if(e.key==='ArrowDown'){
    e.preventDefault();
    setCommandCenterIndex(commandCenterIndex+1);
  }else if(e.key==='ArrowUp'){
    e.preventDefault();
    setCommandCenterIndex(commandCenterIndex-1);
  }else if(e.key==='Enter'){
    e.preventDefault();
    activateCommandCenterItem(commandCenterIndex);
  }else if(e.key==='Escape'){
    e.preventDefault();
    closeCommandCenter();
  }
}

function setCommandCenterIndex(idx){
  if(!commandCenterItems.length){commandCenterIndex=0;return;}
  commandCenterIndex=(idx+commandCenterItems.length)%commandCenterItems.length;
  syncCommandCenterActive();
}

function renderCommandCenter(){
  var input=document.getElementById('ccInput');
  var q=input?input.value.trim():'';
  commandCenterItems=collectCommandCenterItems(q);
  if(commandCenterIndex>=commandCenterItems.length)commandCenterIndex=0;
  renderCommandCenterRows();
}

function renderCommandCenterRows(){
  var host=document.getElementById('ccList');if(!host)return;
  host.innerHTML='';
  if(!commandCenterItems.length){
    var empty=document.createElement('div');
    empty.className='cc-empty';
    empty.textContent='没有匹配项';
    host.appendChild(empty);
    return;
  }
  var lastGroup='';
  for(var i=0;i<commandCenterItems.length;i++){
    var item=commandCenterItems[i]||{};
    var group=commandCenterGroupLabel(item);
    if(group!==lastGroup){
      lastGroup=group;
      var gh=document.createElement('div');
      gh.className='cc-group';
      var gl=document.createElement('span');
      gl.textContent=group;
      gh.appendChild(gl);
      var gc=document.createElement('span');
      var groupCount=commandCenterGroupCount(commandCenterItems,item.group);
      gc.textContent=groupCount+' 项';
      gh.appendChild(gc);
      host.appendChild(gh);
    }
    var row=document.createElement('div');
    row.className='cc-row'+(i===commandCenterIndex?' active':'');
    row.setAttribute('role','option');
    row.onclick=(function(idx){return function(){activateCommandCenterItem(idx);};})(i);
    row.onmouseenter=(function(idx){return function(){commandCenterIndex=idx;syncCommandCenterActive();};})(i);
    var top=document.createElement('div');
    top.className='cc-top';
    var kind=document.createElement('span');
    kind.className='cc-kind';
    kind.textContent=commandCenterKindLabel(item.kind||'item');
    top.appendChild(kind);
    var label=document.createElement('div');
    label.className='cc-label';
    label.textContent=item.label||'-';
    top.appendChild(label);
    var match=document.createElement('span');
    match.className='cc-match';
    match.textContent=commandCenterMatchLabel(item);
    top.appendChild(match);
    row.appendChild(top);
    var detail=document.createElement('div');
    detail.className='cc-detail';
    detail.textContent=item.detail||'';
    row.appendChild(detail);
    host.appendChild(row);
  }
}

function commandCenterGroupCount(items,group){
  var count=0;
  for(var i=0;i<(items||[]).length;i++){
    if((items[i]&&items[i].group)===group)count++;
  }
  return count;
}

function syncCommandCenterActive(){
  var host=document.getElementById('ccList');if(!host)return;
  var rows=host.querySelectorAll('.cc-row');
  for(var i=0;i<rows.length;i++){
    rows[i].classList.toggle('active',i===commandCenterIndex);
    if(i===commandCenterIndex)rows[i].scrollIntoView({block:'nearest'});
  }
}

function collectCommandCenterItems(query){
  var q=normalizeCommandQuery(query);
  var items=[];
  function add(kind,label,detail,action,payload,order,rank){
    label=String(label||'');
    detail=String(detail||'');
    rank=rank||{};
    var match=commandCenterMatch(q,kind,label,detail,rank.aliases||[]);
    if(!match)return;
    var key=commandCenterItemKey(kind,payload||label);
    var priority=Number(rank.priority)||0;
    var recency=commandCenterRecencyScore(key,rank.updatedAt||rank.time||0);
    var typeBoost=commandCenterTypeBoost(kind);
    var group=commandCenterGroupFor(kind);
    var groupOrder=commandCenterGroupOrder(group,q);
    var score=match.score-priority-typeBoost-recency;
    items.push({kind:kind,group:group,label:label,detail:detail,action:action,payload:payload,score:score,groupOrder:groupOrder,order:order||0,match:match.type,priority:priority,recency:recency});
  }
  var order=0;
  for(var t=0;t<taskTemplates.length;t++){
    var tpl=taskTemplates[t]||{};
    add('task',tpl.label||'',tpl.detail||'填入任务模板','template-fill',tpl.id||'',order++,{priority:40,aliases:[tpl.label,tpl.detail,tpl.id].concat(tpl.aliases||[])});
  }
  add('multi-agent','多 Agent 处理当前任务','coordinator 拆解，worker 执行，reviewer 自审','multi-agent-draft','current-task',order++,{priority:46,aliases:['multi agent','agent','多 Agent','多智能体','协作','coordinator','explorer','worker','tester','reviewer','编排','并行']});
  var cmds=statusData&&statusData.commands?statusData.commands:[];
  for(var i=0;i<cmds.length;i++){
    var c=cmds[i]||{};
    add('command',c.name||'',(c.description||c.category||'')+' '+(c.argument_hint||''),'command',c.name||'',order++,{priority:commandCenterCommandPriority(c),aliases:[c.name,c.description,c.category,c.argument_hint,c.when_to_use]});
  }
  var keys=Object.keys(sess||{}).sort(function(a,b){return (sess[b].updated_at||0)-(sess[a].updated_at||0);});
  for(var s=0;s<keys.length;s++){
    var ss=sess[keys[s]]||{};
    add('session',ss.title||ss.id,(sessionMsgCount(ss)+' 本地 / '+serverMsgCount(ss.id)+' 远端'),'session',ss.id,order++,{updatedAt:ss.updated_at||0,aliases:[ss.title,ss.id]});
  }
  var goals=statusData&&statusData.goals?statusData.goals:[];
  for(var g=0;g<goals.length;g++){
    var goal=goals[g]||{};
    add('goal',goal.description||goal.id,statusLabel(goal.status||'unknown')+' / '+shortGoalID(goal.id),'goal',goal.id,order++,{priority:commandCenterGoalPriority(goal),updatedAt:commandCenterTimestamp(goal.last_active_at||goal.updated_at),aliases:[goal.description,goal.id,goal.status]});
    var steps=Array.isArray(goal.steps)?goal.steps:[];
    for(var gs=0;gs<steps.length;gs++){
      var step=steps[gs]||{};
      var stepID=String(step.id||'');
      if(!stepID)continue;
      add('step',step.title||stepID,(goal.description||goal.id||'Goal')+' / '+statusLabel(step.status||'pending'),'goal-step',goal.id+'|'+stepID,order++,{priority:commandCenterStepPriority(step,goal),updatedAt:commandCenterTimestamp(step.updated_at||step.created_at||step.completed_at||goal.updated_at),aliases:[step.title,step.detail,step.status,goal.description,goal.id,stepID,'goal step','步骤执行','执行步骤']});
    }
  }
  var queued=statusData&&statusData.goal_scheduler&&statusData.goal_scheduler.queued_goals?statusData.goal_scheduler.queued_goals:[];
  for(var qg=0;qg<queued.length;qg++){
    var queuedGoal=queued[qg]||{};
    add('goal',queuedGoal.description||queuedGoal.id,'排队中 / '+statusLabel(queuedGoal.status||'unknown'),'goal',queuedGoal.id,order++,{priority:32,updatedAt:commandCenterTimestamp(queuedGoal.queued_at),aliases:[queuedGoal.description,queuedGoal.id,queuedGoal.status,'queued']});
  }
  var git=statusData&&statusData.git?statusData.git:{};
  var files=git.files||[];
  for(var f=0;f<files.length;f++){
    var file=files[f]||{};
    add('git',file.path||'-',gitFileMetaText(file),'git',file.path||'',order++,{priority:file.staged?18:12,aliases:[file.path,file.staged,file.unstaged,file.group,'git changed',gitStatsText(file)]});
  }
  for(var wf=0;wf<workspaceFlat.length;wf++){
    var entry=workspaceFlat[wf]||{};
    if(entry.type==='file')add('file',entry.path||entry.name,workspaceEntryMeta(entry),'workspace-file',entry.path||'',order++,{priority:6,updatedAt:(entry.modified_at||0)*1000,aliases:[entry.path,entry.name,'workspace file']});
  }
  for(var ch=0;ch<changes.length;ch++){
    var change=changes[ch]||{};
    add('change',change.file||'-',(change.kind||'change')+' / '+(change.summary||''),'change',change.callId||'',order++,{priority:16,updatedAt:change.time||0,aliases:[change.file,change.kind,change.summary,change.tool]});
  }
  for(var rr=0;rr<stepRunReviews.length;rr++){
    var review=stepRunReviews[rr]||{};
    add('review',review.title||review.id,stepRunReviewText(review),'review',review.id||'',order++,{priority:26,updatedAt:review.ended_at||review.started_at||0,aliases:[review.title,review.goal_id,review.step_id,review.status,'复盘','运行复盘','review']});
  }
  items.sort(function(a,b){return (a.groupOrder-b.groupOrder)||(a.score-b.score)||(b.priority-a.priority)||(b.recency-a.recency)||(a.order-b.order);});
  return commandCenterLimitItems(items,q);
}

function normalizeCommandQuery(query){
  return String(query||'').trim().toLowerCase();
}

function commandCenterMatch(q,kind,label,detail,aliases){
  var fields=[kind,label,detail].concat(aliases||[]);
  var normalized=[];
  for(var i=0;i<fields.length;i++){
    var value=String(fields[i]||'').toLowerCase();
    if(value)normalized.push(value);
  }
  if(!q)return {score:800,type:'empty'};
  var best=null;
  for(var j=0;j<normalized.length;j++){
    var text=normalized[j];
    var bare=text.charAt(0)==='/'?text.substring(1):text;
    var compact=text.replace(/\s+/g,'');
    var compactQ=q.replace(/\s+/g,'');
    var idx=text.indexOf(q);
    var bareIdx=bare.indexOf(q);
    var compactIdx=compact.indexOf(compactQ);
    if(idx<0&&bareIdx<0&&compactIdx<0)continue;
    var firstIdx=idx>=0?idx:(bareIdx>=0?bareIdx:compactIdx);
    var score=500+firstIdx;
    var type='contains';
    if(text===q||bare===q){score=0;type='exact';}
    else if(text.indexOf(q)===0||bare.indexOf(q)===0){score=60;type='prefix';}
    else if(compact.indexOf(compactQ)===0){score=90;type='compact-prefix';}
    else if(text.indexOf(' '+q)>=0||text.indexOf('/'+q)>=0){score=180+(idx>=0?idx:bareIdx);type='word-prefix';}
    if(!best||score<best.score)best={score:score,type:type};
  }
  return best;
}

function commandCenterGroupFor(kind){
  if(kind==='task')return 'tasks';
  if(kind==='multi-agent')return 'agents';
  if(kind==='command')return 'commands';
  if(kind==='goal'||kind==='step')return 'goals';
  if(kind==='review')return 'reviews';
  if(kind==='git'||kind==='change')return 'changes';
  if(kind==='file')return 'files';
  if(kind==='session')return 'sessions';
  return 'other';
}

function commandCenterGroupLabel(item){
  var group=String((item&&item.group)||'other');
  var labels={tasks:'任务模板',agents:'Agent',commands:'命令',goals:'Goal',reviews:'复盘',changes:'变更',files:'文件',sessions:'会话',other:'其他'};
  return labels[group]||'其他';
}

function commandCenterGroupOrder(group,q){
  var compact=String(q||'');
  var base={tasks:5,agents:7,commands:10,goals:20,reviews:25,changes:30,files:40,sessions:50,other:90};
  if(compact){
    base={tasks:8,agents:10,commands:20,goals:25,reviews:28,changes:30,files:35,sessions:45,other:90};
  }
  return base[group]||90;
}

function commandCenterLimitItems(items,q){
  items=items||[];
  var query=String(q||'');
  var limit=query?50:36;
  var groupLimits=query?{tasks:8,agents:4,commands:12,goals:10,reviews:8,changes:10,files:14,sessions:8,other:4}:{tasks:6,agents:2,commands:8,goals:6,reviews:5,changes:6,files:8,sessions:6,other:2};
  var counts={};
  var out=[];
  for(var i=0;i<items.length;i++){
    var item=items[i]||{};
    var group=item.group||'other';
    counts[group]=counts[group]||0;
    if(counts[group]>=(groupLimits[group]||4))continue;
    counts[group]++;
    out.push(item);
    if(out.length>=limit)break;
  }
  return out;
}

function commandCenterMatchLabel(item){
  item=item||{};
  var label=String(item.match||'match');
  var labels={empty:'浏览',exact:'精确',prefix:'前缀',contains:'包含','compact-prefix':'紧凑前缀','word-prefix':'词首',match:'匹配'};
  label=labels[label]||'匹配';
  if(item.recency>0)label+=' / 最近';
  return label;
}

function commandCenterCommandPriority(command){
  return (Number(command&&command.priority)||0)*2;
}

function commandCenterGoalPriority(goal){
  var status=String((goal&&goal.status)||'');
  if(status==='active'||status==='running')return 50;
  if(status==='paused'||status==='budget_limited')return 35;
  if(status==='failed')return 28;
  if(status==='complete')return 8;
  return 18;
}

function commandCenterStepPriority(step,goal){
  var status=String((step&&step.status)||'pending');
  var score=20;
  if(status==='pending')score=45;
  else if(status==='retrying'||status==='failed')score=38;
  else if(status==='running')score=30;
  else if(status==='complete'||status==='completed'||status==='skipped')score=6;
  return score+Math.floor(commandCenterGoalPriority(goal)/3);
}

function commandCenterTypeBoost(kind){
  if(kind==='task')return 38;
  if(kind==='multi-agent')return 36;
  if(kind==='command')return 35;
  if(kind==='step')return 24;
  if(kind==='review')return 23;
  if(kind==='session')return 22;
  if(kind==='goal')return 18;
  if(kind==='git')return 10;
  if(kind==='file')return 8;
  return 0;
}

function commandCenterItemKey(kind,payload){
  return String(kind||'item')+':'+String(payload||'');
}

function commandCenterRecencyScore(key,updatedAt){
  var now=Date.now();
  var score=0;
  var used=Number(commandCenterRecency&&commandCenterRecency[key])||0;
  if(used>0)score+=Math.max(0,120-Math.min(120,(now-used)/60000));
  var updated=Number(updatedAt)||0;
  if(updated>0){
    if(updated<1000000000000)updated*=1000;
    score+=Math.max(0,80-Math.min(80,(now-updated)/60000));
  }
  return score;
}

function commandCenterTimestamp(value){
  if(value==null||value==='')return 0;
  if(typeof value==='number')return value;
  var parsed=Date.parse(value);
  return isNaN(parsed)?0:parsed;
}

function rememberCommandCenterItem(item){
  if(!item)return;
  commandCenterRecency[commandCenterItemKey(item.kind,item.payload||item.label)]=Date.now();
  try{localStorage.setItem('alaric.cc.recency',JSON.stringify(commandCenterRecency));}catch(e){}
}

function loadCommandCenterRecency(){
  try{
    var raw=localStorage.getItem('alaric.cc.recency');
    var parsed=raw?JSON.parse(raw):{};
    return parsed&&typeof parsed==='object'?parsed:{};
  }catch(e){return {};}
}

function activateCommandCenterItem(idx){
  var item=commandCenterItems[idx];
  if(!item)return;
  rememberCommandCenterItem(item);
  if(item.action==='command'){
    fillCmd(item.payload);
    closeCommandCenter();
  }else if(item.action==='template-fill'){
    applyTaskTemplate(item.payload);
    closeCommandCenter();
  }else if(item.action==='multi-agent-draft'){
    draftMultiAgentTask();
    closeCommandCenter();
  }else if(item.action==='session'){
    closeCommandCenter(false);
    switchS(item.payload);
  }else if(item.action==='goal'){
    var goal=findGoalByID(statusData.goals||[],item.payload);
    if(goal)activeGoal=goal;
    openInspectorPanel('goal');
    renderGoals();renderSteps();renderRunReviews();renderGoalStrip();
    closeCommandCenter();
  }else if(item.action==='goal-step'){
    var parts=String(item.payload||'').split('|');
    var stepGoal=findGoalByID(statusData.goals||[],parts[0]||'');
    if(stepGoal)activeGoal=stepGoal;
    openInspectorPanel('goal');
    renderGoals();renderSteps();renderRunReviews();renderGoalStrip();
    prepareGoalStepRun(parts[1]||'');
    closeCommandCenter();
  }else if(item.action==='git'){
    openGitDiff(item.payload);
    closeCommandCenter();
  }else if(item.action==='workspace-file'){
    openWorkspaceFile(item.payload);
    closeCommandCenter();
  }else if(item.action==='change'){
    openInspectorPanel('changes');
    focusToolCard(item.payload);
    closeCommandCenter();
  }else if(item.action==='review'){
    activateRunReview(item.payload);
    openInspectorPanel('review');
    closeCommandCenter();
  }
}

function openInspectorPanel(tab){
  inspectorTab=tab||'runtime';
  if(isNarrowLayout()){
    mobileView=inspectorTab;
    inspectorCollapsed=false;
  }else{
    inspectorCollapsed=false;
  }
  applyInspectorLayout();
}

function safeText(v){return v==null||v===''?'-':String(v);}
function escHtml(s){return String(s||'').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');}
function escJS(s){return String(s||'').replace(/\\/g,'\\\\').replace(/'/g,"\\'").replace(/\r?\n/g,' ');}
function timeLabel(ts){if(!ts)return '-';var d=new Date((typeof ts==='number'&&ts<1e12)?ts*1000:ts);return d.toLocaleTimeString();}
function setText(id,v){var el=document.getElementById(id);if(el)el.textContent=safeText(v);}
function setSandboxStatus(d){
  var el=document.getElementById('rtSandbox');if(!el)return;
  var s=d&&d.sandbox?d.sandbox:{};
  var level=s.level||d.sandbox_level||'unknown';
  var text=sandboxLevelLabel(level);
  if(s.driver)text+=' / '+s.driver;
  if(s.native_available===false)text+=' / 回退';
  el.textContent=safeText(text);
  el.title=s.fallback_reason||level;
}
function xhrJSON(method,url,body,cb){
  var x=new XMLHttpRequest();
  x.open(method,url,true);
  if(method!=='GET')x.setRequestHeader('Content-Type','application/json');
  x.onload=function(){
    if(x.status!==200){
      try{
        var errPayload=JSON.parse(x.responseText);
        if(errPayload&&typeof errPayload==='object'){if(cb)cb(errPayload);return;}
      }catch(e){}
      setConnectionState('error','HTTP '+x.status);if(cb)cb(null);return;
    }
    setConnectionState(running?'running':'online',running?'运行中':'在线');
    try{cb(JSON.parse(x.responseText));}catch(e){if(cb)cb(null);}
  };
  x.onerror=function(){setConnectionState('offline','离线');if(cb)cb(null);};
  x.send(body?JSON.stringify(body):null);
}
function fetchEvents(){
  xhrJSON('GET','/api/session/events?session_id='+encodeURIComponent(sid)+'&after='+eventLatestPos+'&limit=50',null,function(data){
    if(!data||!data.ok&&data.ok!==undefined&&!data.events)return;
    var events=data.events||[];
    if(events.length){
      mergeSessionEvents(events);
      if(sessionEvents.length>500)sessionEvents=sessionEvents.slice(sessionEvents.length-500);
      renderEventTimeline(sessionEvents,false);
    }else if(inspectorTab==='events'||inspectorTab==='agents'){
      renderEventTimeline(sessionEvents,false);
    }
    if(typeof data.latest_position==='number'&&data.latest_position>eventLatestPos)eventLatestPos=data.latest_position;
    if(inspectorTab==='events'||inspectorTab==='agents')renderPanelSummary();
  });
}
function resetEventTimeline(){
  eventLatestPos=0;
  sessionEvents=[];
  eventTypeFilter='all';
  eventThreadFilter='';
  selectedAgentThreadID='';
  highlightedEventPosition=0;
  eventErrorPriority=false;
  if(eventHighlightTimer){clearTimeout(eventHighlightTimer);eventHighlightTimer=null;}
  var host=document.getElementById('evtTimeline');if(host)host.innerHTML='<div class="empty">运行会话后显示事件</div>';
  renderEventFilters();
  setText('eventCount','0');
}
function fetchAgentThreads(){
  if(!sid)return;
  xhrJSON('GET','/api/agent/threads?session_id='+encodeURIComponent(sid),null,function(data){
    if(!data||!data.ok)return;
    var prevRunning=agentThreads.filter(function(t){return t.status==='running'||t.status==='pending';}).length;
    agentThreads=data.threads||[];
    agentGovernance=data.governance||agentGovernance;
    renderAgentThreads(agentThreads);
    renderAgentGovernance(agentGovernance);
    renderEventFilters();
    if(inspectorTab==='agents'||inspectorTab==='events')renderPanelSummary();
    var currRunning=agentThreads.filter(function(t){return t.status==='running'||t.status==='pending';}).length;
    if(!agentPollTimer&&currRunning>0){startAgentPoll();}
    if(currRunning===0&&agentPollTimer){stopAgentPoll();}
  });
}

var agentPollTimer=null;
function startAgentPoll(){
  if(agentPollTimer)return;
  agentPollTimer=setInterval(function(){fetchAgentThreads();},3000);
}
function stopAgentPoll(){
  if(agentPollTimer){clearInterval(agentPollTimer);agentPollTimer=null;}
}
function selectAgentThread(threadID){
  selectedAgentThreadID=threadID||'';
  eventThreadFilter=selectedAgentThreadID;
  highlightedEventPosition=latestEventPositionForThread(selectedAgentThreadID);
  setInspectorTab('events');
  renderAgentThreads(agentThreads);
  renderEventTimeline(sessionEvents,false);
  renderEventFilters();
  renderPanelSummary();
  scrollToEventPosition(highlightedEventPosition);
}
function setEventTypeFilter(type){
  eventTypeFilter=type||'all';
  highlightedEventPosition=0;
  renderEventTimeline(sessionEvents,false);
  renderEventFilters();
  renderPanelSummary();
}
function setEventErrorPriority(enabled){
  eventErrorPriority=!!enabled;
  renderEventTimeline(sessionEvents,false);
  renderEventFilters();
  renderPanelSummary();
}
function clearEventThreadFilter(){
  selectedAgentThreadID='';
  eventThreadFilter='';
  highlightedEventPosition=0;
  renderAgentThreads(agentThreads);
  renderEventTimeline(sessionEvents,false);
  renderEventFilters();
  renderPanelSummary();
}
function clearEventFilters(){
  eventTypeFilter='all';
  eventErrorPriority=false;
  if(eventHighlightTimer){clearTimeout(eventHighlightTimer);eventHighlightTimer=null;}
  clearEventThreadFilter();
}
function buildAgentSummaryBody(){
  var govText=agentGovernance?('边界 '+agentGovernanceSummary(agentGovernance)+'；'):'';
  if(selectedAgentThreadID){return govText+'正在查看 '+selectedAgentThreadID+' 的事件';}
  if(sessionEvents&&sessionEvents.length){
    for(var i=sessionEvents.length-1;i>=0;i--){
      var e=sessionEvents[i];
      if(e&&e.type==='session.status'&&e.data&&e.data.summary){
        var completed=e.data.completed_count||0;
        var failed=e.data.failed_count||0;
        var stopped=e.data.stopped_count||0;
        var parts=[];
        if(completed)parts.push('完成 '+completed);
        if(failed)parts.push('失败 '+failed);
        if(stopped)parts.push('停止 '+stopped);
        return govText+'编排摘要: '+parts.join(' / ')+' （最近运行结果）';
      }
    }
  }
  return govText+'点击任一线程即可跳到对应事件复盘。';
}
function latestEventPositionForThread(threadID){
  threadID=String(threadID||'');
  if(!threadID)return 0;
  var pos=0;
  for(var i=0;i<sessionEvents.length;i++){
    var e=sessionEvents[i]||{};
    if(String(e.thread_id||'')!==threadID)continue;
    var p=Number(e.position)||0;
    if(p>pos)pos=p;
  }
  return pos;
}
function jumpToEventPosition(position){
  var pos=Number(position)||0;
  if(!pos)return;
  highlightedEventPosition=pos;
  setInspectorTab('events');
  renderEventTimeline(sessionEvents,false);
  renderEventFilters();
  renderPanelSummary();
  setTimeout(function(){scrollToEventPosition(pos);},0);
  if(eventHighlightTimer)clearTimeout(eventHighlightTimer);
  eventHighlightTimer=setTimeout(function(){
    if(highlightedEventPosition===pos){
      highlightedEventPosition=0;
      renderEventTimeline(sessionEvents,false);
      renderEventFilters();
      renderPanelSummary();
    }
  },1200);
}
function scrollToEventPosition(position){
  var pos=String(Number(position)||0);
  if(!pos)return;
  var host=document.getElementById('evtTimeline');if(!host)return;
  var rows=host.querySelectorAll('.evt-row');
  for(var i=0;i<rows.length;i++){
    var row=rows[i];
    var positions=String(row.getAttribute('data-positions')||row.getAttribute('data-position')||'').split(',');
    if(positions.indexOf(pos)>=0){
      if(row.scrollIntoView)row.scrollIntoView({block:'center'});
      return;
    }
  }
}
function mergeSessionEvents(events){
  var seen={};
  for(var i=0;i<sessionEvents.length;i++){
    var old=sessionEvents[i]||{};
    seen[(old.position||'')+'|'+(old.id||'')]=true;
  }
  for(var j=0;j<events.length;j++){
    var e=events[j]||{};
    var key=(e.position||'')+'|'+(e.id||'');
    if(!seen[key]){
      sessionEvents.push(e);
      seen[key]=true;
    }
  }
  sessionEvents.sort(function(a,b){return (a.position||0)-(b.position||0);});
}
function renderAgentThreads(threads){
  var host=document.getElementById('agentList');if(!host)return;
  host.innerHTML='';
  renderAgentFilters();
  renderAgentGovernance(agentGovernance);
  if(!threads||!threads.length){host.innerHTML='<div class="empty">暂无活跃 Agent 线程</div>';setText('agentThreadCount','0');return;}
  setText('agentThreadCount',threads.length);

  var childrenMap={};
  var topThreads=[];
  for(var i=0;i<threads.length;i++){
    var t=threads[i];
    var pid=t.parent_thread_id||'';
    if(pid){
      if(!childrenMap[pid])childrenMap[pid]=[];
      childrenMap[pid].push(t);
    }else{
      topThreads.push(t);
    }
  }
  // 部分线程的 parent_thread_id 可能不在当前列表（跨 run），归入 top
  for(var i=0;i<threads.length;i++){
    var t=threads[i];
    var pid=t.parent_thread_id||'';
    if(pid&&!findThread(threads,pid)){topThreads.push(t);}
  }
  topThreads.sort(function(a,b){return (b.created_at||0)-(a.created_at||0);});

  function renderCard(t,isChild){
    var statusLabel={'pending':'等待','running':'运行','completed':'完成','failed':'失败','aborted':'中断','stopped':'停止'}[t.status]||t.status;
    var card=document.createElement('div');
    var threadID=t.thread_id||'';
    card.className='agent-card '+(isChild?' agent-card-child ':'')+t.status+(selectedAgentThreadID&&selectedAgentThreadID===threadID?' selected':'');
    if(isChild)card.setAttribute('data-child','1');
    card.innerHTML=
      '<div class="agent-card-top">'+
        '<span class="agent-card-name">'+escHtml(t.agent_name)+'</span>'+
        '<span class="agent-card-role">'+escHtml(t.agent_role)+'</span>'+
        '<span class="agent-card-status '+t.status+'">'+statusLabel+'</span>'+
      '</div>'+
      '<div class="agent-card-thread">'+escHtml(threadID)+'</div>'+
      (t.parent_thread_id&&!isChild?'<div class="agent-card-rel">子线程: '+(childrenMap[t.thread_id]?childrenMap[t.thread_id].length:0)+' 个</div>':'')+
      (t.result_summary?'<div class="agent-card-summary">'+escHtml(t.result_summary)+'</div>':'')+
      (t.error_message?'<div class="agent-card-error">'+escHtml(t.error_message)+'</div>':'')+
      '<div class="agent-card-actions">'+
        '<button class="mini primary" onclick="selectAgentThread(\''+escJS(threadID)+'\')">查看事件</button>'+
        ((t.status==='running'||t.status==='pending')?'<button class="mini error-hint" onclick="abortAgentThread(\''+escJS(t.id)+'\',\''+escJS(threadID)+'\')">中断</button>':'')+
      '</div>';
    host.appendChild(card);

    var children=childrenMap[t.thread_id];
    if(children&&children.length){
      children.sort(function(a,b){return (a.created_at||0)-(b.created_at||0);});
      var group=document.createElement('div');
      group.className='agent-child-group';
      for(var j=0;j<children.length;j++){renderCard(children[j],true);}
      host.appendChild(group);
    }
  }

  for(var i=0;i<topThreads.length;i++){
    var t=topThreads[i];
    if(t.parent_thread_id&&!findThread(threads,t.parent_thread_id))continue; // orphan with known parent not in list
    if(t.thread_id&&childrenMap[t.thread_id]&&!topThreads.some(function(x){return x.thread_id===t.thread_id;}))continue;
    renderCard(t,false);
  }

  var orphanIds={};
  for(var i=0;i<topThreads.length;i++){orphanIds[topThreads[i].thread_id]=true;}
  for(var i=0;i<threads.length;i++){if(!orphanIds[threads[i].thread_id]&&!threads[i].parent_thread_id){renderCard(threads[i],false);orphanIds[threads[i].thread_id]=true;}}
}

function findThread(threads,tid){
  for(var i=0;i<threads.length;i++){if(threads[i].thread_id===tid)return threads[i];}
  return null;
}
function agentGovernanceSummary(gov){
  gov=gov||{};
  var maxAgents=Number(gov.max_agents)||0;
  var maxEvents=Number(gov.max_events)||0;
  var duration=Number(gov.max_duration_seconds)||0;
  var calls=Number(gov.max_tool_calls_per_agent)||0;
  if(!maxAgents&&!maxEvents&&!duration&&!calls)return '未加载';
  var mins=duration?Math.round(duration/60):0;
  return maxAgents+' Agent / '+maxEvents+' 事件 / '+mins+' 分钟 / '+calls+' 工具';
}
function renderAgentGovernance(gov){
  gov=gov||{};
  setText('rtAgentGovernance',agentGovernanceSummary(gov));
  setText('agentGovLimits',agentGovernanceSummary(gov));
  var budget='剩余 '+(gov.remaining_agents!=null?gov.remaining_agents:'-')+' Agent / '+(gov.remaining_events!=null?gov.remaining_events:'-')+' 事件';
  var active=Number(gov.active_agents)||0;
  var running=Number(gov.running_threads)||0;
  var pending=Number(gov.pending_threads)||0;
  if(active||running||pending)budget+='；活跃 '+active+'，运行 '+running+'，等待 '+pending;
  setText('agentGovBudget',budget);
  var stop=String(gov.stop_reason||'');
  setText('agentGovStop',stop||'无');
  var row=document.getElementById('agentGovStopRow');
  if(row)row.className='agent-gov-row '+(stop?'error':'');
}
function renderAgentFilters(){
  var host=document.getElementById('agentFilters');if(!host)return;
  host.innerHTML='';
  var label=document.createElement('span');
  label.className='agent-filter-label';
  label.textContent=selectedAgentThreadID?'已筛选 '+selectedAgentThreadID:'点击线程查看对应事件';
  host.appendChild(label);
  if(selectedAgentThreadID){
    var clear=document.createElement('button');
    clear.className='agent-filter';
    clear.type='button';
    clear.textContent='清除筛选';
    clear.onclick=clearEventThreadFilter;
    host.appendChild(clear);
  }
}
function abortAgentThread(dbID,threadID){
  if(!confirm('确认中断 Agent 线程 '+threadID+' ?'))return;
  xhrJSON('POST','/api/agent/abort',{thread_id:dbID,session_id:sid,agent_thread_id:threadID},function(data){
    if(data&&data.ok){fetchAgentThreads();fetchEvents();}
    else alert('中断失败: '+(data&&data.error||'unknown'));
  });
}

function eventSafeText(value){
  var text=String(value==null?'':value);
  text=text.replace(/sk-[A-Za-z0-9_-]{16,}/g,'sk-...');
  text=text.replace(/\b(bearer)\s+[A-Za-z0-9._-]{20,}/gi,'$1 ...');
  text=text.replace(/(["']?)(api[_-]?key|token|secret|password)\1(\s*[:=]\s*)(["'])[^"']{12,}\4/gi,function(_,q,key,sep,vq){return (q||'')+key+(q||'')+sep+vq+'...'+vq;});
  text=text.replace(/\b(api[_-]?key|token|secret|password)\s*[:=]\s*[A-Za-z0-9._-]{12,}/gi,'$1=...');
  return text;
}

function eventShortText(value,limit){
  var text=eventSafeText(value);
  limit=Number(limit)||120;
  return text.length>limit?text.slice(0,limit)+'...':text;
}

function eventStringifyText(value,limit){
  var text='';
  try{
    text=typeof value==='string'?value:JSON.stringify(value,null,2);
  }catch(e){
    text=String(value||'');
  }
  return eventShortText(text,limit||1200);
}

function eventCallID(record){
  record=record||{};
  var data=record.data||record;
  return String(data.call_id||data.tool_use_id||data.id||'');
}

function eventToolName(record){
  record=record||{};
  var data=record.data||record;
  return eventShortText(data.name||data.tool||data.tool_name||data.command||'',80);
}

function eventToolTarget(record){
  record=record||{};
  var data=record.data||record;
  var input=data.input||{};
  if(typeof input==='string')return eventShortText(input,90);
  var parts=[];
  var target=input.file_path||input.path||input.file||input.target||input.command||input.url||input.name||'';
  if(target)parts.push(eventShortText(target,90));
  if(input.args&&Array.isArray(input.args)&&input.args.length)parts.push(eventShortText(input.args.join(' '),90));
  if(!parts.length&&input.content)parts.push(eventShortText(input.content,90));
  return parts.join(' · ');
}

function eventToolResultText(record){
  record=record||{};
  var data=record.data||record;
  var content=data.content||data.result||data.output||data.message||'';
  if(typeof content==='object')content=eventStringifyText(content,260);
  return eventShortText(content,180);
}

function eventToolResultStatus(record){
  record=record||{};
  var data=record.data||record;
  return data&&data.is_error?'失败':'成功';
}

function eventIsToolType(type){
  return type==='agent.tool_use'||type==='agent.tool_result';
}

function eventRowFromEvent(e,index){
  e=e||{};
  return {
    kind:'event',
    index:Number(index)||0,
    event:e,
    type:String(e.type||''),
    position:Number(e.position)||0,
    created_at:Number(e.created_at)||0,
    thread_id:String(e.thread_id||'')
  };
}

function eventRowFromToolPair(row){
  row=row||{};
  return {
    kind:'tool_pair',
    index:Number(row.index)||0,
    call_id:String(row.call_id||''),
    tool_use:row.tool_use||null,
    tool_result:row.tool_result||null,
    events:row.events||[],
    position:Number(row.position)||0,
    created_at:Number(row.created_at)||0,
    thread_id:String(row.thread_id||''),
    type:row.tool_result&&row.tool_result.data&&row.tool_result.data.is_error?'error':'agent.tool_use'
  };
}

function eventTimelineRows(events){
  events=events||[];
  var rows=[];
  var pairMap={};
  var order=0;
  for(var i=0;i<events.length;i++){
    var e=events[i]||{};
    var type=String(e.type||'');
    if(eventIsToolType(type)){
      var cid=eventCallID(e);
      if(cid){
        var pair=pairMap[cid];
        if(!pair){
          pair={kind:'tool_pair',index:order++,call_id:cid,events:[],position:Number(e.position)||0,created_at:Number(e.created_at)||0,thread_id:String(e.thread_id||''),tool_use:null,tool_result:null};
          pairMap[cid]=pair;
          rows.push(pair);
        }
        pair.events.push(e);
        var pos=Number(e.position)||0;
        if(!pair.position||pos<pair.position)pair.position=pos;
        var created=Number(e.created_at)||0;
        if(!pair.created_at||created<pair.created_at)pair.created_at=created;
        if(e.type==='agent.tool_use'&&!pair.tool_use)pair.tool_use=e;
        if(e.type==='agent.tool_result'&&!pair.tool_result)pair.tool_result=e;
        if(e.thread_id&&!pair.thread_id)pair.thread_id=String(e.thread_id||'');
        continue;
      }
    }
    rows.push(eventRowFromEvent(e,order++));
  }
  if(eventErrorPriority){
    rows.sort(function(a,b){
      return (eventRowErrorScore(b)-eventRowErrorScore(a))||(a.position-b.position)||(a.index-b.index);
    });
  }
  return rows;
}

function eventRowErrorScore(row){
  row=row||{};
  if(row.kind==='tool_pair'){
    return (row.tool_result&&row.tool_result.data&&row.tool_result.data.is_error)?1:0;
  }
  if(row.type==='error')return 1;
  if(row.type==='agent.tool_result'&&row.event&&row.event.data&&row.event.data.is_error)return 1;
  if(row.event&&row.event.data&&row.event.data.is_error)return 1;
  return 0;
}

function eventRowPositions(row){
  row=row||{};
  if(row.kind==='tool_pair'){
    var out=[];
    if(row.tool_use&&Number(row.tool_use.position))out.push(Number(row.tool_use.position));
    if(row.tool_result&&Number(row.tool_result.position)&&out.indexOf(Number(row.tool_result.position))<0)out.push(Number(row.tool_result.position));
    if(!out.length&&Number(row.position))out.push(Number(row.position));
    return out;
  }
  return Number(row.position)?[Number(row.position)]:[];
}

function eventRowMatchesPosition(row,pos){
  pos=Number(pos)||0;
  if(!pos)return false;
  var positions=eventRowPositions(row);
  for(var i=0;i<positions.length;i++)if(Number(positions[i])===pos)return true;
  return false;
}

function eventRowTypeLabel(row){
  row=row||{};
  if(row.kind==='tool_pair'){
    return row.tool_result&&row.tool_result.data&&row.tool_result.data.is_error?'工具失败':'工具链';
  }
  return evtTypeLabel(row.type);
}

function eventRowDotClass(row){
  row=row||{};
  if(row.kind==='tool_pair'){
    return row.tool_result&&row.tool_result.data&&row.tool_result.data.is_error?'error':'tool';
  }
  return evtDotClass(row.type);
}

function eventRowTitle(row){
  row=row||{};
  if(row.kind==='tool_pair'){
    var name=eventToolName(row.tool_use||row.tool_result||row);
    return name?'工具 · '+name:'工具调用';
  }
  return evtTypeLabel(row.type);
}

function eventRowSummary(row){
  row=row||{};
  if(row.kind==='tool_pair'){
    var parts=[];
    var toolName=eventToolName(row.tool_use||row.tool_result||row);
    var target=eventToolTarget(row.tool_use||row.tool_result||row);
    if(toolName)parts.push(toolName);
    if(target)parts.push(target);
    if(row.tool_use&&!row.tool_result)parts.push('等待结果');
    if(row.tool_result){
      parts.push(eventToolResultStatus(row.tool_result)+': '+eventToolResultText(row.tool_result));
    }
    return parts.join(' / ')||'工具调用';
  }
  var e=row.event||{};
  if(!e.data)return '(无数据)';
  if(typeof e.data==='string')return eventShortText(e.data,140);
  if(row.type==='user.message'||row.type==='agent.message'){
    var parts=e.data.parts||[e.data.content||''];
    var txt='';
    for(var i=0;i<parts.length;i++){
      if(typeof parts[i]==='string')txt+=parts[i];
      else if(parts[i]&&parts[i].text)txt+=parts[i].text;
    }
    if(!txt&&e.data.summary)txt=e.data.summary;
    if(!txt&&e.data.content)txt=e.data.content;
    return eventShortText(txt||'(空消息)',140);
  }
  if(row.type==='agent.tool_use'){
    var useParts=[];
    var name=eventToolName(e);
    var target=eventToolTarget(e);
    if(name)useParts.push(name);
    if(target)useParts.push(target);
    return '调用: '+(useParts.length?useParts.join(' / '):eventShortText(e.data.command||e.data.tool||'',140));
  }
  if(row.type==='agent.tool_result'){
    return eventToolResultStatus(e)+': '+eventToolResultText(e);
  }
  if(row.type==='error'){
    return eventShortText(e.data.error||e.data.message||e.data||'',140);
  }
  if(row.type==='session.status'){
    var status=e.data.status||e.data||'';
    var reason=e.data.reason||'';
    return eventShortText(status+(reason?' / '+reason:''),140);
  }
  if(row.type==='usage'){
    return eventShortText(eventStringifyText(e.data,160),140);
  }
  if(row.type==='context.transform'){
    return eventShortText(eventStringifyText(e.data,160),140);
  }
  return eventShortText(eventStringifyText(e.data,160),140);
}

function eventRowDetail(row){
  row=row||{};
  if(row.kind==='tool_pair'){
    var bits=[];
    if(row.tool_use){
      bits.push('调用');
      bits.push(eventStringifyText(row.tool_use.data,900));
    }
    if(row.tool_result){
      bits.push('结果');
      bits.push(eventStringifyText(row.tool_result.data,900));
    }
    return bits.join('\n\n');
  }
  var e=row.event||{};
  return eventStringifyText(e.data,900);
}

function eventRowHTML(row){
  row=row||{};
  var posList=eventRowPositions(row);
  var firstPos=posList.length?posList[0]:(Number(row.position)||0);
  var positions=posList.length?posList.join(','):String(firstPos||'');
  var isHighlight=highlightedEventPosition&&eventRowMatchesPosition(row,highlightedEventPosition);
  var cls='evt-row '+eventRowDotClass(row)+(row.kind==='tool_pair'?' tool-pair':'')+(eventRowErrorScore(row)?' error':'')+(isHighlight?' highlight':'');
  var meta=[];
  if(posList.length===1)meta.push('#'+posList[0]);
  else if(posList.length>1)meta.push('#'+posList[0]+' → #'+posList[posList.length-1]);
  else if(firstPos)meta.push('#'+firstPos);
  if(row.thread_id)meta.push(row.thread_id);
  if(row.kind==='tool_pair'&&row.call_id)meta.push('call '+eventShortText(row.call_id,16));
  var threadLabel='';
  if(row.thread_id){
    var shortTID=row.thread_id.length>10?row.thread_id.substring(0,8):row.thread_id;
    threadLabel='<span class="evt-thread-badge">'+escHtml(shortTID)+'</span>';
  }
  var badge=eventRowErrorScore(row)?'<span class="evt-badge error">错误</span>':(row.kind==='tool_pair'?'<span class="evt-badge warn">折叠</span>':'');
  var actions=['<button class="evt-action primary" onclick="jumpToEventPosition('+firstPos+')">定位</button>'];
  if(row.thread_id)actions.push('<button class="evt-action" onclick="selectAgentThread(\''+escHtml(escJS(row.thread_id))+'\')">线程</button>');
  var detail=eventRowDetail(row);
  return '<div class="'+cls+'" data-position="'+firstPos+'" data-positions="'+escHtml(positions)+'" id="evt-pos-'+firstPos+'">'+
    '<div class="evt-dot '+eventRowDotClass(row)+'"></div>'+
    '<div class="evt-body">'+
      '<div class="evt-head"><div class="evt-title">'+escHtml(eventRowTitle(row))+'</div>'+threadLabel+badge+'</div>'+
      '<div class="evt-summary">'+escHtml(eventRowSummary(row))+'</div>'+
      '<div class="evt-meta">'+escHtml(meta.join(' · '))+'</div>'+
      '<div class="evt-actions">'+actions.join('')+'</div>'+
      (detail?'<details class="evt-detail"><summary>查看详情</summary><div class="evt-detail-body">'+escHtml(detail)+'</div></details>':'')+
    '</div>'+
  '</div>';
}

function renderEventTimeline(events,append){
  var host=document.getElementById('evtTimeline');if(!host)return;
  renderEventFilters();
  var visible=filteredSessionEvents(events||[]);
  var rows=eventTimelineRows(visible);
  setText('eventCount',rows.length===visible.length?String(rows.length):(rows.length+'/'+visible.length));
  if(!append){
    host.innerHTML='';
    if(!rows.length){
      host.innerHTML='<div class="empty">'+eventEmptyText()+'</div>';
      return;
    }
  }
  var frag=document.createDocumentFragment();
  for(var i=0;i<rows.length;i++){
    var wrapper=document.createElement('div');
    wrapper.innerHTML=eventRowHTML(rows[i]);
    while(wrapper.firstChild)frag.appendChild(wrapper.firstChild);
  }
  if(append)host.appendChild(frag);else{host.innerHTML='';host.appendChild(frag);}
  if(highlightedEventPosition)scrollToEventPosition(highlightedEventPosition);else host.scrollTop=host.scrollHeight;
}

function filteredSessionEvents(events){
  var out=[];
  for(var i=0;i<events.length;i++){
    var e=events[i]||{};
    if(eventTypeFilter&&eventTypeFilter!=='all'&&e.type!==eventTypeFilter)continue;
    if(eventThreadFilter&&e.thread_id!==eventThreadFilter)continue;
    out.push(e);
  }
  return out;
}

function eventEmptyText(){
  if(eventTypeFilter!=='all'||eventThreadFilter)return '没有符合筛选条件的事件';
  return '运行会话后显示事件';
}

function renderEventFilters(){
  var host=document.getElementById('eventFilters');if(!host)return;
  var types=[
    ['all','全部'],
    ['agent.message','回复'],
    ['agent.tool_use','工具'],
    ['agent.tool_result','结果'],
    ['error','错误']
  ];
  host.innerHTML='';
  for(var i=0;i<types.length;i++){
    var type=types[i][0],label=types[i][1];
    var btn=document.createElement('button');
    btn.type='button';
    btn.className='evt-filter '+(eventTypeFilter===type?'active':'');
    btn.textContent=label;
    btn.onclick=(function(t){return function(){setEventTypeFilter(t);};})(type);
    host.appendChild(btn);
  }
  var priority=document.createElement('button');
  priority.type='button';
  priority.className='evt-filter '+(eventErrorPriority?'active':'');
  priority.textContent='错误优先';
  priority.onclick=function(){setEventErrorPriority(!eventErrorPriority);};
  host.appendChild(priority);
  if(eventThreadFilter){
    var thread=document.createElement('span');
    thread.className='evt-filter-label';
    thread.textContent='线程 '+eventThreadFilter;
    host.appendChild(thread);
    var clear=document.createElement('button');
    clear.type='button';
    clear.className='evt-filter';
    clear.textContent='清除线程';
    clear.onclick=clearEventThreadFilter;
    host.appendChild(clear);
  }
}

function evtDotClass(t){
  var m={
    'user.message':'user','agent.message':'agent','agent.tool_use':'tool',
    'agent.tool_result':'result','session.status':'status',
    'context.transform':'context','usage':'usage','error':'error'
  };
  return m[t]||'status';
}

function evtTypeLabel(t){
  var m={
    'user.message':'用户消息','agent.message':'Agent 回复','agent.tool_use':'工具调用',
    'agent.tool_result':'工具结果','session.status':'会话状态',
    'context.transform':'上下文转换','usage':'用量','error':'错误'
  };
  return m[t]||t;
}

function evtSummary(e){
  return eventRowSummary(eventRowFromEvent(e||{},0));
}

var currentOutcomeGoalID=null;
function editOutcome(){
  if(!currentOutcomeGoalID){alert('请先选择一个 Goal');return;}
  document.getElementById('outcomeForm').style.display='block';
  document.getElementById('outcomeDisplay').style.display='none';
  document.getElementById('outcomeEmpty').style.display='none';
}
function cancelOutcome(){
  document.getElementById('outcomeForm').style.display='none';
  refreshOutcomeDisplay();
}
function addRubricRow(){
  var area=document.getElementById('rubricFormArea');
  var row=document.createElement('div');row.className='rubric-form-row';
  row.innerHTML='<input class="rf-criterion" placeholder="评分标准"><input class="rf-weight" type="number" min="0" max="1" step="0.1" value="1.0"><input class="rf-threshold" type="number" min="0" max="1" step="0.1" value="0.8"><button class="mini" onclick="this.parentElement.remove()">×</button>';
  area.appendChild(row);
}
function saveOutcome(){
  if(!currentOutcomeGoalID)return;
  var desc=document.getElementById('outcomeInput').value;
  var rows=document.querySelectorAll('#rubricFormArea .rubric-form-row');
  var rubric=[];
  for(var i=0;i<rows.length;i++){
    var inputs=rows[i].querySelectorAll('input');
    var c=inputs[0].value.trim();if(!c)continue;
    rubric.push({criterion:c,weight:parseFloat(inputs[1].value)||1.0,pass_threshold:parseFloat(inputs[2].value)||0.8});
  }
  var maxIter=parseInt(document.getElementById('maxIterInput').value)||3;
  xhrJSON('POST','/api/goal/outcome',{goal_id:currentOutcomeGoalID,outcome_description:desc,rubric:rubric,max_iterations:maxIter},function(data){
    if(data&&data.ok){document.getElementById('outcomeForm').style.display='none';refreshGoalPanel();}
    else alert('保存失败: '+(data&&data.error||'unknown'));
  });
}
function triggerEvaluate(){
  if(!currentOutcomeGoalID)return;
  xhrJSON('POST','/api/goal/evaluate',{goal_id:currentOutcomeGoalID},function(data){
    if(data&&data.ok)renderEvalResult(data.evaluation);
    else alert('评估失败: '+(data&&data.error||'unknown'));
  });
}
function renderEvalResult(ev){
  if(!ev)return;
  var el=document.getElementById('evalResult');if(!el)return;
  var cls=ev.passed?'passed':'failed';
  var scorePct=Math.round(ev.score*100);
  el.className='eval-result '+cls;
  el.innerHTML='<div class="eval-label">评估结果</div><div class="eval-score '+(ev.passed?'pass':'fail')+'">'+scorePct+'% '+(ev.passed?'✓ 通过':'✗ 未通过')+'</div>';
  if(ev.gaps&&ev.gaps.length){
    el.innerHTML+='<div class="eval-gaps">';
    for(var i=0;i<ev.gaps.length;i++)el.innerHTML+='<div class="eval-gap">⚠ '+escHtml(ev.gaps[i].criterion)+': '+Math.round(ev.gaps[i].score*100)+'% (需 '+Math.round(ev.gaps[i].required*100)+'%)</div>';
    el.innerHTML+='</div>';
  }
  if(ev.suggested_actions&&ev.suggested_actions.length){
    el.innerHTML+='<div class="eval-actions-list">';
    for(var i=0;i<ev.suggested_actions.length;i++)el.innerHTML+='<div class="eval-action-item">→ '+escHtml(ev.suggested_actions[i])+'</div>';
    el.innerHTML+='</div>';
  }
  el.style.display='block';
  setText('outcomeStatus',ev.passed?'✓':'✗ '+(scorePct+'%'));
}
function refreshOutcomeDisplay(){
  var display=document.getElementById('outcomeDisplay');
  var empty=document.getElementById('outcomeEmpty');
  var form=document.getElementById('outcomeForm');
  form.style.display='none';
  if(!currentOutcomeGoalID){display.style.display='none';empty.style.display='block';return;}
  xhrJSON('GET','/api/goal/evaluate?goal_id='+encodeURIComponent(currentOutcomeGoalID),null,function(data){
    if(!data||!data.ok){display.style.display='none';empty.style.display='block';return;}
    var ev=data.evaluation;
    if(ev){renderEvalResult(ev);display.style.display='block';empty.style.display='none';}
    else{display.style.display='none';empty.style.display='block';}
  });
}
function fetchEnvProfile(){
  xhrJSON('GET','/api/environment/active',null,function(data){
    if(!data||!data.ok)return;
    renderEnvCard(data.profile,data.default);
  });
  xhrJSON('GET','/api/environment/profiles',null,function(data){
    if(!data||!data.ok)return;
    renderEnvProfiles(data.profiles||[]);
  });
}
function renderEnvCard(p,isDefault){
  if(!p)return;
  var card=document.getElementById('envCard');if(!card)return;
  var levelLabel={'none':'无','policy':'策略','platform':'平台','kernel':'内核'}[p.sandbox_level]||p.sandbox_level;
  var netCls=p.network_allowed?'on':'off';
  var netLabel=p.network_allowed?'允许':'禁止';
  card.innerHTML=
    '<div class="env-row"><span class="env-label">配置名</span><span class="env-value">'+escHtml(p.name||'默认')+'</span></div>'+
    '<div class="env-row"><span class="env-label">沙箱级别</span><span class="env-value">'+escHtml(levelLabel)+'</span></div>'+
    '<div class="env-row"><span class="env-label">网络</span><span class="env-value '+netCls+'">'+netLabel+'</span></div>'+
    '<div class="env-row"><span class="env-label">超时</span><span class="env-value">'+(p.timeout?p.timeout/1000+'s':'默认')+'</span></div>'+
    '<div class="env-row"><span class="env-label">最大文件</span><span class="env-value">'+(p.max_file_size?Math.round(p.max_file_size/1024/1024)+'MB':'无限制')+'</span></div>'+
    '<div class="env-row"><span class="env-label">工作目录</span><span class="env-value">'+escHtml(p.working_dir||'.')+'</span></div>'+
    (p.package_managers&&p.package_managers.length?'<div class="env-row"><span class="env-label">包管理</span><span class="env-value">'+escHtml(p.package_managers.join(', '))+'</span></div>':'');
  setText('envProfileName',p.name||'默认');
}
function renderEnvProfiles(profiles){
  var list=document.getElementById('envProfilesList');if(!list)return;
  list.innerHTML='';
  if(!profiles||!profiles.length)return;
  for(var i=0;i<profiles.length;i++){
    var p=profiles[i];
    var item=document.createElement('div');
    item.className='env-profile-item'+(p.is_active?' active':'');
    item.setAttribute('data-id',p.id);
    item.innerHTML='<span class="env-profile-name">'+escHtml(p.name)+'</span>'+
      '<span class="env-profile-badge">'+escHtml(p.sandbox_level)+'</span>';
    item.onclick=(function(pid){return function(){activateEnvProfile(pid);};})(p.id);
    list.appendChild(item);
  }
}
function activateEnvProfile(id){
  xhrJSON('POST','/api/environment/activate',{profile_id:id},function(data){
    if(data&&data.ok)fetchEnvProfile();
    else alert('激活失败: '+(data&&data.error||'unknown'));
  });
}
function fetchVaultHealth(){
  xhrJSON('GET','/api/vault/health',null,function(data){
    if(!data)return;
    var badge=document.getElementById('vaultHealthBadge');if(badge){
      badge.textContent=data.loaded+'/'+data.total;
      badge.style.color=data.missing>0?'var(--red)':'var(--green)';
    }
    var summary=document.getElementById('vaultSummary');if(summary){
      var lCls=data.loaded>0?'ok':'err';
      var mCls=data.missing>0?'err':'ok';
      summary.innerHTML='<div class="vault-stat"><div class="vs-val '+lCls+'">'+data.loaded+'</div><div class="vs-label">已加载</div></div>'+
        '<div class="vault-stat"><div class="vs-val '+mCls+'">'+data.missing+'</div><div class="vs-label">缺失</div></div>'+
        '<div class="vault-stat"><div class="vs-val">'+data.not_needed+'</div><div class="vs-label">不需要</div></div>';
    }
  });
}
function fetchVaultEntries(){
  xhrJSON('GET','/api/vault/entries',null,function(data){
    if(!data||!data.entries)return;
    var list=document.getElementById('vaultEntriesList');if(!list)return;
    list.innerHTML='';
    for(var i=0;i<data.entries.length;i++){
      var e=data.entries[i];
      var statusCls=e.status==='loaded'?'loaded':(e.status==='missing'?'missing':'not_required');
      var statusLabel=e.status==='loaded'?'已加载':(e.status==='missing'?'缺失':'不需要');
      var envVar=e.env_var_name||'-';
      var div=document.createElement('div');div.className='vault-entry '+statusCls;
      div.innerHTML='<span class="vault-entry-provider">'+escHtml(e.provider)+'</span>'+
        '<span class="vault-entry-envvar">'+escHtml(envVar)+'</span>'+
        '<span class="vault-entry-status '+statusCls+'">'+statusLabel+'</span>';
      list.appendChild(div);
    }
    if(!data.entries.length){list.innerHTML='<div class="empty">暂无凭证信息</div>';}
  });
}
function sessionMsgCount(s){return s&&s.msgs?s.msgs.length:0;}
function serverMsgCount(id){return serverSessions&&serverSessions[id]!=null?serverSessions[id]:0;}
function preferredCommands(){
  return ['/help','/review','/doctor','/model','/history','/compact','/clear','/init','/goal'];
}
function refreshStatus(){
  xhrJSON('GET','/api/status?session_id='+encodeURIComponent(sid),null,function(data){
    statusData=data&&typeof data==='object'?data:{commands:[]};
    if(!statusData.commands)statusData.commands=[];
    renderStatus();
    renderQuickActions();
    renderCommandTabs();
    renderCommands();
    if(commandCenterOpen)renderCommandCenter();
  });
}

function refreshWorkspace(){
  xhrJSON('GET','/api/workspace/tree',null,function(data){
    workspaceTree=data&&typeof data==='object'?data:null;
    workspaceFlat=[];
    flattenWorkspace(workspaceTree&&workspaceTree.entries?workspaceTree.entries:[],workspaceFlat);
    renderWorkspaceTree();
    renderWorkspaceContentResults();
    if(commandCenterOpen)renderCommandCenter();
  });
}

function flattenWorkspace(entries,out,depth){
  entries=entries||[];out=out||[];
  depth=Number(depth)||0;
  for(var i=0;i<entries.length;i++){
    var e=entries[i]||{};
    e.depth=depth;
    out.push(e);
    if(e.children&&e.children.length)flattenWorkspace(e.children,out,depth+1);
  }
  return out;
}

function clearWorkspaceSearch(){
  var el=document.getElementById('wsSearch');if(el)el.value='';
  renderWorkspaceTree();
}

function searchWorkspaceContent(){
  var input=document.getElementById('wsContentSearch');
  var q=(input&&input.value?input.value:'').trim();
  workspaceContentQuery=q;
  workspaceContentStatus='';
  if(q.length<2){
    workspaceContentResults=[];
    workspaceContentTruncated=false;
    workspaceContentStatus='请输入至少 2 个字符';
    renderWorkspaceContentResults();
    return;
  }
  workspaceContentStatus='搜索中...';
  renderWorkspaceContentResults();
  xhrJSON('GET','/api/workspace/search?q='+encodeURIComponent(q),null,function(data){
    if(!data||!data.ok){
      workspaceContentResults=[];
      workspaceContentTruncated=false;
      workspaceContentStatus=(data&&data.error)?data.error:'搜索失败';
      renderWorkspaceContentResults();
      return;
    }
    workspaceContentQuery=data.query||q;
    workspaceContentResults=Array.isArray(data.results)?data.results:[];
    workspaceContentTruncated=!!data.truncated;
    workspaceContentStatus=workspaceContentResults.length+' 个结果 / 扫描 '+(data.scanned||0)+' 个文件'+(workspaceContentTruncated?' / 已截断':'');
    renderWorkspaceContentResults();
  });
}

function clearWorkspaceContentSearch(){
  var input=document.getElementById('wsContentSearch');if(input)input.value='';
  workspaceContentQuery='';
  workspaceContentResults=[];
  workspaceContentTruncated=false;
  workspaceContentStatus='输入至少 2 个字符';
  renderWorkspaceContentResults();
}

function renderWorkspaceContentResults(){
  setText('wsContentStatus',workspaceContentStatus||'输入至少 2 个字符');
  var host=document.getElementById('wsContentResults');if(!host)return;
  host.innerHTML='';
  var results=workspaceContentResults||[];
  if(!results.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent=workspaceContentQuery?'没有匹配的内容':'暂无内容搜索结果';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<results.length;i++)host.appendChild(workspaceSearchResultRow(results[i]));
}

function workspaceSearchResultRow(result){
  result=result||{};
  var row=document.createElement('div');
  row.className='ws-search-row';
  row.title=(result.path||'')+':'+(result.line||1);
  row.onclick=function(){openWorkspaceSearchResult(result);};
  var left=document.createElement('div');
  left.className='ws-name';
  var label=document.createElement('span');
  label.className='ws-label';
  appendWorkspaceHighlight(label,(result.path||result.name||'-')+':'+(result.line||1),workspaceContentQuery);
  left.appendChild(label);
  var preview=document.createElement('div');
  preview.className='ws-search-preview';
  appendWorkspaceHighlight(preview,result.preview||'',workspaceContentQuery);
  left.appendChild(preview);
  row.appendChild(left);
  var meta=document.createElement('div');
  meta.className='ws-meta';
  meta.textContent=result.redacted?'已脱敏':'匹配';
  row.appendChild(meta);
  return row;
}

function openWorkspaceSearchResult(result){
  if(!result||!result.path)return;
  openWorkspaceFile(result.path,result.line||1);
}

function expandWorkspaceTree(){
  workspaceCollapsed={};
  renderWorkspaceTree();
}

function collapseWorkspaceTree(){
  workspaceCollapsed={};
  var entries=workspaceFlat||[];
  for(var i=0;i<entries.length;i++){
    var entry=entries[i]||{};
    if(entry.type==='dir'&&entry.path)workspaceCollapsed[entry.path]=true;
  }
  renderWorkspaceTree();
}

function refreshSessions(){
  xhrJSON('GET','/api/sessions',null,function(data){
    var previous=sid;
    var old=sess||{};
    serverSessions={};
    sess={};
    if(data&&data.length){
      for(var i=0;i<data.length;i++){
        var item=data[i]||{};
        var id=String(item.id||'');
        if(!id)continue;
        sess[id]={id:id,title:item.title||id,msgs:old[id]&&old[id].msgs?old[id].msgs:[],count:item.count||0,updated_at:item.updated_at||0};
        serverSessions[id]=item.count||0;
      }
    }
    if(Object.keys(sess).length){
      sid=sess[previous]?previous:Object.keys(sess)[0];
    }
    renderSL();
    renderRuntime();
    if(commandCenterOpen)renderCommandCenter();
  });
}

function applyHistory(history){
  history=history||{};
  var runs=history.test_runs||[];
  if(runs.length){
    testSummaries=[];
    for(var i=0;i<runs.length&&i<12;i++){
      var run=runs[i]||{};
      testSummaries.push({
        command:String(run.command||'go test'),
        status:String(run.status||'unknown'),
        packages:run.packages||[],
        failures:run.failures||[],
        callId:'',
        time:Number(run.at)||Date.now(),
        persisted:true
      });
    }
  }
  diagnosticHistory=history.diagnostics||[];
}

function renderStatus(){
  var d=statusData||{};
  applyHistory(d.history||{});
  setText('bModel','模型 '+safeText(d.model));
  setText('bProvider','服务商 '+safeText(d.provider));
  setText('bPerm','权限 '+permissionModeLabel(d.permission_mode));
  setText('sideProvider',[d.provider,d.model].filter(Boolean).join(' / '));
  setText('sideModel',d.model);
  setText('sidePerm',permissionModeLabel(d.permission_mode));
  setText('rtModel',d.model);
  setText('rtProvider',d.provider);
  renderCredentialStatus(d.credentials||{});
  setText('rtPerm',permissionModeLabel(d.permission_mode));
  setSandboxStatus(d);
  setText('rtWorkdir',d.working_dir);
  setText('rtTurns',d.max_turns||0);
  setText('cmdCount',(d.commands&&d.commands.length)||0);
  var hooks=d.hooks||{};
  setText('rtHooks',(hooks.total_handlers||0)+' 个已加载');
  var recent=hooks.recent&&hooks.recent.length?hooks.recent[0]:null;
  if(recent){
    var hookText=[recent.event_name||'-',recent.outcome||'-',(recent.duration_ms||0)+'ms'].join(' ');
    setText('rtHookLast',hookText);
  }else{
    setText('rtHookLast','无');
  }
  var skills=d.skills||{};
  var skillTotal=skills.total_skills||0;
  setText('rtSkills',skillTotal+' 个已加载');
  setText('skillCount',skillTotal);
  setText('rtSkillScopes',skillScopeText(skills.by_scope||{}));
  var lsp=d.lsp||{};
  setText('rtLSP',(lsp.active_servers||0)+' 个服务器 / '+((lsp.open_files&&lsp.open_files.length)||0)+' 个文件');
  setText('rtDiagnostics',(lsp.error_count||0)+' 个错误 / '+(lsp.warning_count||0)+' 个警告');
  setText('lspCount',((lsp.servers&&lsp.servers.length)||0)+' 个服务器');
  var mcp=d.mcp||{};
  setText('rtMCP',(mcp.connected||0)+' / '+(mcp.configured||0)+' 个已连接');
  setText('rtMCPTools',(mcp.tool_count||0)+' 工具 / '+(mcp.resource_count||0)+' 资源 / '+(mcp.prompt_count||0)+' 提示');
  setText('mcpCount',(mcp.configured||0)+' 个服务器');
  var goalScheduler=d.goal_scheduler||{};
  setText('rtGoalScheduler',statusLabel(goalScheduler.state||'stopped'));
  setText('rtGoalQueue',(goalScheduler.queued||0)+' 个排队');
  agentGovernance=d.agent_governance||agentGovernance;
  renderAgentGovernance(agentGovernance);
  var schedBtn=document.getElementById('goalSchedulerToggle');
  if(schedBtn){
    var isRunning=String(goalScheduler.state||'').toLowerCase()==='running';
    schedBtn.textContent=isRunning?'停止':'启动';
    schedBtn.className=isRunning?'mini danger':'mini primary';
  }
  var git=d.git||{};
  setText('rtGit',(git.branch||'未知')+' / '+(git.dirty_files||0)+' 个变更');
  var logs=d.logs||{};
  setText('rtLogs',((logs.recent_errors&&logs.recent_errors.length)||0)+' 个错误');
  renderSkills();
  renderLSP();
  renderMCP();
  renderWorkspaceTree();
  renderGoals();
  renderSteps();
  renderRunReviews();
  renderGoalStrip();
  renderDiagnostics();
  renderGit();
  renderLogs();
  renderRuntime();
  renderWelcome();
  renderPanelSummary();
  applyInspectorLayout();
}
function applyStatusEvent(d){
  if(!d||typeof d!=='object')return;
  var fields=['model','provider','working_dir','permission_mode','sandbox_level','max_turns'];
  for(var i=0;i<fields.length;i++){var k=fields[i];if(d[k]!=null)statusData[k]=d[k];}
  if(d.session_id){
    var id=String(d.session_id);
    sid=id;
    if(!sess[id])sess[id]={id:id,title:id,msgs:[],count:0,updated_at:0};
  }
  var s=curS();
  if(d.message_count!=null){
    var count=Number(d.message_count)||0;
    serverSessions[sid]=count;
    if(s)s.count=count;
  }
  if(d.updated_at!=null&&s)s.updated_at=Number(d.updated_at)||s.updated_at;
  if(d.turn!=null)setText('bTurn','轮次 '+d.turn);
  if(d.total_tokens!=null){
    totalTok=Number(d.total_tokens)||0;
    setText('bToken',totalTok+' tok');
  }else if(d.input_tokens!=null||d.output_tokens!=null){
    totalTok+=(Number(d.input_tokens)||0)+(Number(d.output_tokens)||0);
    setText('bToken',totalTok+' tok');
  }
  if(d.turn!=null)setText('sideTurn',d.turn+'');
  setText('sideToken',totalTok+' tok');
  renderStatus();
  renderSL();
  renderSessionBar();
  updateQuickbarState();
  updateStarterState();
}
function renderRuntime(){
  var s=curS();
  setText('rtSession',sid);
  var liveCount=M?M.querySelectorAll('.mb').length:sessionMsgCount(s);
  setText('rtMessages',liveCount+' 本地 / '+serverMsgCount(sid)+' 远端');
  setText('sessCount',Object.keys(sess).length);
  renderSessionBar();
  renderChanges();
  renderTests();
  renderWorkspaceTree();
  renderGoalStrip();
  renderWelcome();
  renderPanelSummary();
  updateStarterState();
}

function renderSessionBar(){}

function inspectorPanelSummary(tab){
  tab=String(tab||inspectorTab||'runtime');
  var d=statusData||{};
  var git=d.git||{};
  var lsp=d.lsp||{};
  var logs=d.logs||{};
  var goals=d.goals||[];
  var scheduler=d.goal_scheduler||{};
  var workspaceCount=(workspaceFlat&&workspaceFlat.length)||0;
  var gitDirty=Number(git.dirty_files||0);
  var errorCount=(logs.recent_errors&&logs.recent_errors.length)||0;
  var diagErrors=Number(lsp.error_count||0);
  var diagWarnings=Number(lsp.warning_count||0);
  var latestTest=(testSummaries&&testSummaries.length)?testSummaries[0]:null;
  var activeGoal=currentGoalForSteps();
  var summaries={
    runtime:{
      title:'运行概览',
      tone:errorCount?'error':'ready',
      status:errorCount?(errorCount+' 个错误'):'就绪',
      body:'模型 '+(d.model||'未知')+'；权限 '+permissionModeLabel(d.permission_mode)+'；Git '+gitStatsText(git),
      actions:[['刷新状态','refreshStatus',true],['打开命令中心','openCommandCenter']]
    },
    workspace:{
      title:'工作区',
      tone:workspaceTree&&workspaceTree.error?'warn':'ready',
      status:workspaceCount?workspaceCount+' 个文件':'待加载',
      body:workspaceCount+' 个文件，可浏览、搜索、编辑。',
      actions:[['刷新文件','refreshWorkspace',true],['搜索内容','focusWorkspaceContentSearch']]
    },
    changes:{
      title:'变更与交付',
      tone:gitDirty?'warn':'ready',
      status:gitDirty?gitDirty+' 个变更':'干净',
      body:'当前 '+gitGroupSummaryText(git)+'，可审查候选提交或验证。',
      actions:[['审查候选提交','draftGitCandidateReview',true,'review'],['验证任务','draftDeliveryValidation',false,'app-tests']]
    },
    goal:{
      title:'Goal 与步骤',
      tone:activeGoal?'warn':'ready',
      status:activeGoal?statusLabel(activeGoal.status||'active'):(goals.length+' 个 Goal'),
      body:activeGoal?('当前：'+(activeGoal.description||activeGoal.id)):('排队 '+(scheduler.queued||0)+' 个，步骤可在这里执行。'),
      actions:[['添加步骤','focusGoalStepInput',true],['打开命令中心','openCommandCenter']]
    },
    review:{
      title:'运行复盘',
      tone:stepRunReviews.length?'warn':'ready',
      status:stepRunReviews.length+' 条复盘',
      body:'聚合步骤结果、变更、测试和下一步草稿。',
      actions:[['筛选复盘','focusReviewSearch',true],['回到 Goal','setInspectorTab',false,'goal']]
    },
    diagnostics:{
      title:'诊断与测试',
      tone:diagErrors?'error':(diagWarnings||latestTest&&latestTest.status==='failed'?'warn':'ready'),
      status:diagErrors+' 错误 / '+diagWarnings+' 警告',
      body:'LSP '+diagErrors+' 错误 / '+diagWarnings+' 警告；最近测试 '+deliveryTestLabel(latestTest),
      actions:[['刷新状态','refreshStatus',true],['应用测试','draftDeliveryValidation',false,'app-tests']]
    },
    commands:{
      title:'命令中心',
      tone:'ready',
      status:((d.commands&&d.commands.length)||0)+' 个命令',
      body:'搜索命令、任务模板和工作区入口。',
      actions:[['搜索命令','focusCommandSearch',true],['打开命令中心','openCommandCenter']]
    },
    events:{
      title:'事件时间线',
      tone:filteredSessionEvents(sessionEvents||[]).some(function(e){return e&&e.type==='error';})?'warn':'ready',
      status:eventTimelineRows(filteredSessionEvents(sessionEvents||[])).length+' 卡片 / '+filteredSessionEvents(sessionEvents||[]).length+' 条',
      body:(eventThreadFilter?'线程 '+eventThreadFilter+'；':'')+(eventErrorPriority?'错误优先；':'')+'实时显示会话运行时事件，可按类型和 Agent 线程筛选。',
      actions:[['刷新事件','fetchEvents',true],['清除筛选','clearEventFilters']]
    },
    agents:{
      title:'Agent 协作',
      tone:agentGovernance&&agentGovernance.stop_reason?'warn':'ready',
      status:(agentThreads&&agentThreads.length?agentThreads.length+' 个线程':'暂无线程'),
      body:buildAgentSummaryBody(),
      actions:[['刷新线程','fetchAgentThreads',true],['清除筛选','clearEventThreadFilter']]
    }
  };
  return summaries[tab]||summaries.runtime;
}

function renderPanelSummary(){
  var host=document.getElementById('panelSummary');if(!host)return;
  var s=inspectorPanelSummary(inspectorTab);
  host.className='panel-summary '+(s.tone||'ready');
  setText('panelSummaryTitle',s.title||'概览');
  setText('panelSummaryStatus',s.status||'就绪');
  setText('panelSummaryBody',s.body||'');
  var actions=document.getElementById('panelSummaryActions');if(!actions)return;
  actions.innerHTML='';
  var list=s.actions||[];
  for(var i=0;i<list.length;i++){
    var item=list[i]||[];
    var btn=document.createElement('button');
    btn.className='panel-summary-action'+(item[2]?' primary':'');
    btn.type='button';
    btn.textContent=item[0]||'操作';
    btn.onclick=(function(fn,arg){return function(){runPanelSummaryAction(fn,arg);};})(item[1],item[3]);
    actions.appendChild(btn);
  }
}

function runPanelSummaryAction(fn,arg){
  if(fn==='refreshStatus')refreshStatus();
  else if(fn==='openCommandCenter')openCommandCenter();
  else if(fn==='refreshWorkspace')refreshWorkspace();
  else if(fn==='focusWorkspaceContentSearch')focusElementById('wsContentSearch');
  else if(fn==='draftGitCandidateReview')draftGitCandidateReview(arg||'review');
  else if(fn==='draftDeliveryValidation')draftDeliveryValidation(arg||'app-tests');
  else if(fn==='focusGoalStepInput')focusElementById('goalStepInput');
  else if(fn==='focusReviewSearch')focusElementById('reviewSearch');
  else if(fn==='focusCommandSearch')focusElementById('cmdSearch');
  else if(fn==='setInspectorTab')setInspectorTab(arg||'runtime');
  else if(fn==='fetchEvents')fetchEvents();
  else if(fn==='fetchAgentThreads')fetchAgentThreads();
  else if(fn==='clearEventThreadFilter')clearEventThreadFilter();
  else if(fn==='clearEventFilters')clearEventFilters();
}

function focusElementById(id){
  var el=document.getElementById(id);
  if(!el)return;
  el.focus();
  if(el.scrollIntoView)el.scrollIntoView({block:'center',behavior:'smooth'});
}

function renderGoalStrip(){
  var strip=document.getElementById('goalStrip');if(!strip)return;
  var info=goalStripInfo();
  if(!info){
    strip.className='goal-strip';
    setText('goalStripState','空闲');
    setText('goalStripTitle','暂无活跃 Goal');
    setText('goalStripMeta','0 个排队');
    setText('sideGoalState','暂无');
    return;
  }
  strip.className='goal-strip show '+info.kind;
  setText('goalStripState',statusLabel(info.state));
  setText('goalStripTitle',info.title);
  setText('goalStripMeta',info.meta);
  setText('sideGoalState',info.title||'活跃');
}

function goalStripInfo(){
  var scheduler=statusData&&statusData.goal_scheduler?statusData.goal_scheduler:{};
  var runningGoal=scheduler.running_goal||null;
  if(runningGoal&&runningGoal.id){
    return goalStripPayload('running',runningGoal.description||runningGoal.id,runningGoal.id,scheduler);
  }
  var current=currentGoalForSteps();
  if(current&&current.id){
    var status=String(current.status||'active');
    var kind=goalStripKind(status);
    return goalStripPayload(kind,current.description||current.id,current.id,scheduler,current);
  }
  var queued=scheduler.queued_goals||[];
  if(queued.length){
    var next=queued[0]||{};
    return goalStripPayload('queued',next.description||next.id,next.id,scheduler,next);
  }
  return null;
}

function goalStripKind(status){
  status=String(status||'').toLowerCase();
  if(status==='complete'||status==='completed')return 'complete';
  if(status==='failed')return 'failed';
  if(status==='paused'||status==='budget_limited')return 'paused';
  if(status==='queued'||status==='pending')return 'queued';
  return 'running';
}

function goalStripPayload(kind,title,id,scheduler,goal){
  scheduler=scheduler||{};goal=goal||{};
  var queued=Number(scheduler.queued)||((scheduler.queued_goals&&scheduler.queued_goals.length)||0);
  var progress=goal.token_progress!=null?Number(goal.token_progress).toFixed(1)+'%':'';
  var bits=[shortGoalID(id)];
  if(progress)bits.push(progress);
  bits.push(queued+' 个排队');
  return {kind:kind,state:kind,title:title||'Goal',meta:bits.filter(Boolean).join(' / ')};
}

function openGoalStrip(){
  setInspectorTab('goal');
}

function setInspectorTab(tab){
  inspectorTab=tab||'runtime';
  inspectorCollapsed=false;
  if(isNarrowLayout())mobileView='status';
  applyInspectorLayout();
}
function loadInspectorState(){
  try{var v=localStorage.getItem('alaric.inspector.collapsed');return v==='1';}
  catch(e){return true;}
}
function saveInspectorState(){
  try{localStorage.setItem('alaric.inspector.collapsed',inspectorCollapsed?'1':'0');}catch(e){}
}
function toggleInspector(){
  inspectorCollapsed=!inspectorCollapsed;
  saveInspectorState();
  applyInspectorLayout();
}

function toggleGoalScheduler(){
  var btn=document.getElementById('goalSchedulerToggle');
  var isRunning=btn&&btn.textContent==='停止';
  var action=isRunning?'stop':'start';
  xhrJSON('POST','/api/goal/scheduler',JSON.stringify({action:action}),function(resp){
    if(resp&&resp.ok)refreshStatus();
  });
}
function applyInspectorLayout(){
  var main=document.querySelector('.main');
  if(main)main.classList.toggle('inspector-collapsed',inspectorCollapsed);
  if(main)main.classList.toggle('mobile-sessions',mobileView==='sessions');
  if(main)main.classList.toggle('mobile-status',mobileView==='status');
  var toggle=document.querySelector('.inspector-toggle');
  if(toggle)toggle.textContent=inspectorCollapsed?'◀':'▶';
  if(toggle)toggle.title=inspectorCollapsed?'展开检查器':'折叠检查器';
  var tabs=document.querySelectorAll('.it');
  for(var i=0;i<tabs.length;i++){
    tabs[i].classList.toggle('active',tabs[i].dataset.tab===inspectorTab);
  }
  var panels=document.querySelectorAll('[data-panel]');
  for(var j=0;j<panels.length;j++){
    panels[j].classList.toggle('hidden',panels[j].dataset.panel!==inspectorTab);
  }
  renderPanelSummary();
  fetchEnvProfile();
  fetchVaultHealth();
  fetchVaultEntries();
  if(inspectorTab==='events'){
    if(!eventsPollTimer){eventLatestPos=0;fetchEvents();eventsPollTimer=setInterval(fetchEvents,3000);}
  }else{
    if(eventsPollTimer){clearInterval(eventsPollTimer);eventsPollTimer=null;}
  }
  if(inspectorTab==='agents'){
    fetchAgentThreads();
    if(!eventsPollTimer){eventsPollTimer=setInterval(function(){fetchAgentThreads();fetchEvents();},3000);}
  }
  var mobileBtns=document.querySelectorAll('#mobileNav button');
  for(var k=0;k<mobileBtns.length;k++){
    mobileBtns[k].classList.toggle('active',mobileBtns[k].dataset.mobile===mobileView);
  }
}
function setMobileView(view){
  mobileView=view||'chat';
  if(mobileView==='sessions'){
    inspectorCollapsed=true;
  }else if(mobileView==='chat'){
    inspectorCollapsed=true;
  }else if(mobileView==='status'){
    inspectorCollapsed=false;
    if(inspectorTab==='workspace'||inspectorTab==='commands')inspectorTab='runtime';
  }else{
    inspectorCollapsed=false;
    setInspectorTab(mobileView);
    return;
  }
  applyInspectorLayout();
  if(mobileView==='sessions')setTimeout(scrollActiveSessionIntoView,0);
}
function skillScopeText(byScope){
  var keys=Object.keys(byScope||{}).sort();
  if(!keys.length)return'无';
  var parts=[];
  for(var i=0;i<keys.length;i++)parts.push(skillScopeLabel(keys[i])+':'+byScope[keys[i]]);
  return parts.join(' ');
}
function renderSkills(){
 var host=document.getElementById('skillList');if(!host)return;
  var summary=statusData&&statusData.skills?statusData.skills:{};
  var list=summary.skills||[];
  host.innerHTML='';
  if(!list.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无加载的技能';
    host.appendChild(empty);
    return;
  }
  var limit=Math.min(list.length,8);
  for(var i=0;i<limit;i++){
    var skill=list[i]||{};
    var row=document.createElement('div');
    row.className='skill-row';
    var top=document.createElement('div');
    top.className='skill-top';
    var name=document.createElement('div');
    name.className='skill-name';
    name.textContent=skill.name||'-';
    top.appendChild(name);
    var scope=document.createElement('div');
    scope.className='skill-scope';
    scope.textContent=skillScopeLabel(skill.scope||'unknown');
    top.appendChild(scope);
    row.appendChild(top);
    if(skill.description){
      var desc=document.createElement('div');
      desc.className='skill-desc';
      desc.textContent=skill.description;
      row.appendChild(desc);
    }
    if(skill.path){
      var path=document.createElement('div');
      path.className='skill-path';
      path.textContent=skill.path;
      path.title=skill.path;
      row.appendChild(path);
    }
    host.appendChild(row);
  }
  if(list.length>limit){
    var more=document.createElement('div');
    more.className='empty';
    more.textContent='还有 '+(list.length-limit)+' 个技能';
    host.appendChild(more);
  }
}

function renderLSP(){
  var host=document.getElementById('lspList');if(!host)return;
  var summary=statusData&&statusData.lsp?statusData.lsp:{};
  var list=summary.servers||[];
  setText('lspCount',list.length+' 个服务器');
  host.innerHTML='';
  if(!list.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无配置的 LSP 服务器';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<list.length&&i<8;i++){
    var server=list[i]||{};
    var row=document.createElement('div');
    row.className='skill-row';
    var top=document.createElement('div');
    top.className='skill-top';
    var name=document.createElement('div');
    name.className='skill-name';
    name.textContent=server.name||server.language_id||'-';
    top.appendChild(name);
    var state=document.createElement('div');
    state.className='skill-scope';
    state.textContent=server.active?'活跃':(server.enabled?'可用':'禁用');
    top.appendChild(state);
    row.appendChild(top);
    var desc=document.createElement('div');
    desc.className='skill-desc';
    desc.textContent=(server.source||'-')+' / '+(server.command||'-');
    row.appendChild(desc);
    var patterns=server.file_patterns||[];
    if(patterns.length){
      var path=document.createElement('div');
      path.className='skill-path';
      path.textContent=patterns.join(', ');
      path.title=path.textContent;
      row.appendChild(path);
    }
    if(server.last_error){
      var err=document.createElement('div');
      err.className='skill-path';
      err.textContent=server.last_error;
      err.title=server.last_error;
      row.appendChild(err);
    }
    host.appendChild(row);
  }
}

function renderMCP(){
  var host=document.getElementById('mcpList');if(!host)return;
  var summary=statusData&&statusData.mcp?statusData.mcp:{};
  var list=summary.servers||[];
  setText('mcpCount',(summary.configured||0)+' 个服务器');
  host.innerHTML='';
  if(!list.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无配置的 MCP 服务器';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<list.length&&i<8;i++){
    var server=list[i]||{};
    var row=document.createElement('div');
    row.className='skill-row';
    var top=document.createElement('div');
    top.className='skill-top';
    var name=document.createElement('div');
    name.className='skill-name';
    name.textContent=server.name||'-';
    top.appendChild(name);
    var state=document.createElement('div');
    state.className='skill-scope';
    state.textContent=server.connected?'已连接':(server.enabled?'失败':'禁用');
    top.appendChild(state);
    row.appendChild(top);
    var desc=document.createElement('div');
    desc.className='skill-desc';
    desc.textContent=(server.tool_count||0)+' 个工具 / '+(server.command||'-');
    row.appendChild(desc);
    if(server.last_error){
      var err=document.createElement('div');
      err.className='skill-path';
      err.textContent=server.last_error;
      err.title=server.last_error;
      row.appendChild(err);
    }
    host.appendChild(row);
  }
}

function renderDiagnostics(){
  var host=document.getElementById('diagList');if(!host)return;
  var lsp=statusData&&statusData.lsp?statusData.lsp:{};
  var list=lsp.diagnostics||[];
  var history=diagnosticHistory||[];
  setText('diagCount',list.length+' 当前 / '+history.length+' 最近');
  host.innerHTML='';
  if(!list.length&&!history.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无诊断';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<list.length&&i<12;i++){
    var d=list[i]||{};
    host.appendChild(diagnosticRow(d,false));
  }
  if(history.length){
    var label=document.createElement('div');
    label.className='empty';
    label.textContent=list.length?'最近诊断':'上次刷新留下的最近诊断';
    host.appendChild(label);
    for(var h=0;h<history.length&&h<12;h++){
      host.appendChild(diagnosticRow(history[h],true));
    }
  }
}

function diagnosticRow(d,persisted){
  d=d||{};
  var row=document.createElement('div');
  row.className='diag-row';
  var title=document.createElement('div');
  title.className='diag-title';
  var sev=document.createElement('span');
  sev.className='diag-sev '+String(d.severity||'');
  sev.textContent=statusLabel(d.severity||'diagnostic');
  title.appendChild(sev);
  var msg=document.createElement('span');
  msg.textContent=' '+(d.message||'');
  title.appendChild(msg);
  row.appendChild(title);
  var meta=document.createElement('div');
  meta.className='diag-meta';
  meta.textContent=(persisted?'最近 / ':'')+(d.file||'-')+':'+(d.line||0)+':'+(d.column||0)+(d.at?' / '+formatTimeValue(d.at):'');
  meta.title=meta.textContent;
  row.appendChild(meta);
  return row;
}

function renderTests(){
  var host=document.getElementById('testList');if(!host)return;
  setText('testCount',testSummaries.length+' 次运行');
  host.innerHTML='';
  if(!testSummaries.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无测试运行';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<testSummaries.length&&i<8;i++){
    var t=testSummaries[i]||{};
    var row=document.createElement('div');
    row.className='test-row';
    row.onclick=(function(callId){return function(){if(callId)focusToolCard(callId);};})(t.callId);
    var title=document.createElement('div');
    title.className='test-title';
    var state=document.createElement('span');
    state.className='test-state '+String(t.status||'');
    state.textContent=statusLabel(t.status||'tests');
    title.appendChild(state);
    var cmd=document.createElement('span');
    cmd.textContent=' '+(t.command||'go test');
    title.appendChild(cmd);
    row.appendChild(title);
    var meta=document.createElement('div');
    meta.className='test-meta';
    meta.textContent=(t.persisted?'最近 / ':'')+(t.packages?t.packages.length:0)+' 个包 / '+((t.failures&&t.failures.length)||0)+' 个失败 / '+formatTimeValue(t.time||t.at);
    row.appendChild(meta);
    if(t.failures&&t.failures.length){
      var fail=document.createElement('div');
      fail.className='test-meta';
      fail.textContent=t.failures[0];
      fail.title=t.failures.join('\n');
      row.appendChild(fail);
    }
    host.appendChild(row);
  }
}

function renderWorkspaceTree(){
  var host=document.getElementById('wsTree');if(!host)return;
  var q=(document.getElementById('wsSearch')||{}).value||'';
  q=q.toLowerCase().trim();
  var entries=workspaceTree&&workspaceTree.entries?workspaceTree.entries:[];
  var visible=workspaceVisibleEntries(entries,q,0);
  setText('wsCount',(q?(visible.matchCount+' 个匹配'):visible.rows.length)+(workspaceTree&&workspaceTree.truncated?'+':''));
  host.innerHTML='';
  if(workspaceTree&&workspaceTree.error){
    var err=document.createElement('div');
    err.className='empty';
    err.textContent=workspaceTree.error;
    host.appendChild(err);
    return;
  }
  if(!visible.rows.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent=workspaceFlat.length?'没有匹配的文件':'暂无加载的工作区文件';
    host.appendChild(empty);
    return;
  }
  var limit=Math.min(visible.rows.length,160);
  for(var j=0;j<limit;j++){
    host.appendChild(workspaceRow(visible.rows[j],q));
  }
  if(visible.rows.length>limit){
    var more=document.createElement('div');
    more.className='empty';
    more.textContent='还有 '+(visible.rows.length-limit)+' 个结果';
    host.appendChild(more);
  }
}

function workspaceVisibleEntries(entries,query,depth){
  entries=entries||[];
  depth=Number(depth)||0;
  var out={rows:[],matchCount:0};
  for(var i=0;i<entries.length;i++){
    var entry=entries[i]||{};
    var haystack=String((entry.path||entry.name||'')+' '+(entry.name||'')).toLowerCase();
    var matched=!query||haystack.indexOf(query)>=0;
    var children=workspaceVisibleEntries(entry.children||[],query,depth+1);
    var hasChildMatch=query&&children.rows.length>0;
    if(query){
      if(matched||hasChildMatch){
        out.rows.push({entry:entry,depth:depth,forceOpen:hasChildMatch,matched:matched});
        Array.prototype.push.apply(out.rows,children.rows);
      }
      if(matched)out.matchCount++;
      out.matchCount+=children.matchCount;
      continue;
    }
    out.rows.push({entry:entry,depth:depth,forceOpen:false,matched:false});
    if(!(entry.type==='dir'&&workspaceCollapsed[entry.path])){
      Array.prototype.push.apply(out.rows,children.rows);
    }
  }
  if(!query)out.matchCount=out.rows.length;
  return out;
}

function workspaceRow(item,query){
  item=item||{};
  var entry=item.entry||item;
  var depth=Number(item.depth)||0;
  var row=document.createElement('div');
  var hasChildren=entry.type==='dir'&&entry.children&&entry.children.length;
  var collapsed=!!(entry.type==='dir'&&workspaceCollapsed[entry.path]&&!query);
  row.className='ws-row '+(entry.type==='dir'?'dir':'file')+(workspaceSelected===entry.path?' active':'')+(collapsed?' collapsed':'');
  row.title=entry.path||entry.name||'';
  row.dataset.path=entry.path||'';
  if(entry.type==='dir'){
    row.setAttribute('aria-expanded',String(!collapsed));
    row.onclick=(function(path){return function(){toggleWorkspaceDir(path);};})(entry.path||'');
  }else{
    row.onclick=(function(path){return function(){openWorkspaceFile(path);};})(entry.path||'');
  }
  var name=document.createElement('div');
  name.className='ws-name';
  var indent=document.createElement('span');
  indent.className='ws-indent';
  indent.style.width=(depth*12)+'px';
  name.appendChild(indent);
  var toggle=document.createElement('span');
  toggle.className='ws-toggle';
  toggle.textContent=hasChildren?(collapsed?'>':'v'):'';
  name.appendChild(toggle);
  var label=document.createElement('span');
  label.className='ws-label';
  appendWorkspaceHighlight(label,workspaceEntryLabel(entry,query),query);
  name.appendChild(label);
  row.appendChild(name);
  var meta=document.createElement('div');
  meta.className='ws-meta';
  meta.textContent=workspaceEntryMeta(entry);
  row.appendChild(meta);
  return row;
}

function workspaceEntryLabel(entry,query){
  entry=entry||{};
  var name=String(entry.name||entry.path||'-');
  var path=String(entry.path||name);
  var q=String(query||'').trim().toLowerCase();
  if(q&&path.toLowerCase().indexOf(q)>=0&&name.toLowerCase().indexOf(q)<0)name=path;
  return (entry.type==='dir'?'[] ':'')+name;
}

function toggleWorkspaceDir(path){
  path=String(path||'');
  if(!path)return;
  workspaceCollapsed[path]=!workspaceCollapsed[path];
  renderWorkspaceTree();
}

function appendWorkspaceHighlight(host,text,query){
  text=String(text||'');
  query=String(query||'').trim().toLowerCase();
  if(!query){
    host.textContent=text;
    return;
  }
  var lower=text.toLowerCase();
  var start=0;
  var idx=lower.indexOf(query,start);
  while(idx>=0){
    if(idx>start)host.appendChild(document.createTextNode(text.slice(start,idx)));
    var mark=document.createElement('span');
    mark.className='ws-mark';
    mark.textContent=text.slice(idx,idx+query.length);
    host.appendChild(mark);
    start=idx+query.length;
    idx=lower.indexOf(query,start);
  }
  if(start<text.length)host.appendChild(document.createTextNode(text.slice(start)));
}

function workspaceEntryMeta(entry){
  if(!entry)return'-';
  if(entry.type==='dir')return (entry.children?entry.children.length:0)+(entry.truncated?'+':'')+' 项';
  var size=Number(entry.size)||0;
  if(size>1024*1024)return(size/1024/1024).toFixed(1)+' MB';
  if(size>1024)return(size/1024).toFixed(1)+' KB';
  return size+' B';
}

function openWorkspaceFile(path,line,editAfterLoad){
  if(!path)return;
  if(workspaceSelected&&workspaceSelected!==String(path)){
    workspaceEditing=false;
    workspaceEditText='';
    workspaceEditBaseHash='';
    workspaceSaveStatus='';
    workspaceSaving=false;
  }
  workspaceSelected=String(path);
  workspaceFocusLine=Number(line)||0;
  expandWorkspaceAncestors(workspaceSelected);
  openInspectorPanel('workspace');
  renderWorkspaceTree();
  xhrJSON('GET','/api/workspace/file?path='+encodeURIComponent(path),null,function(data){
    workspaceFile=data&&typeof data==='object'?data:{ok:false,error:'预览失败',path:path,lines:[]};
    if(editAfterLoad&&workspaceFile&&workspaceFile.ok)startWorkspaceEdit(workspaceFile);
    else renderWorkspaceFile(workspaceFile);
  });
}

function expandWorkspaceAncestors(path){
  var parts=String(path||'').split('/');
  var current='';
  for(var i=0;i<parts.length-1;i++){
    current=current?current+'/'+parts[i]:parts[i];
    if(current)delete workspaceCollapsed[current];
  }
}

function workspaceFileEditText(data){
  if(data&&typeof data.content==='string')return data.content;
  var lines=data&&Array.isArray(data.lines)?data.lines:[];
  return lines.join('\n');
}

function startWorkspaceEdit(data){
  data=data||workspaceFile||{};
  if(!data.ok)return;
  if(!data.can_edit){
    workspaceSaveStatus=data.edit_blocked_reason||'该文件暂不支持网页编辑';
    renderWorkspaceFile(data);
    return;
  }
  if(!data.hash){
    workspaceSaveStatus='缺少文件版本信息，请刷新后再编辑';
    renderWorkspaceFile(data);
    return;
  }
  workspaceEditing=true;
  workspaceSaving=false;
  workspaceEditText=workspaceFileEditText(data);
  workspaceEditBaseHash=String(data.hash||'');
  workspaceSaveStatus='编辑中';
  workspaceLastSavedPath='';
  renderWorkspaceFile(data);
  setTimeout(function(){var area=document.getElementById('wsEditArea');if(area)area.focus();},0);
}

function cancelWorkspaceEdit(){
  workspaceEditing=false;
  workspaceSaving=false;
  workspaceEditText='';
  workspaceEditBaseHash='';
  workspaceSaveStatus='已取消编辑';
  workspaceLastSavedPath='';
  renderWorkspaceFile(workspaceFile);
}

function saveWorkspaceFile(){
  if(!workspaceFile||!workspaceFile.path||workspaceSaving)return;
  var area=document.getElementById('wsEditArea');
  if(area)workspaceEditText=area.value;
  if(!workspaceEditBaseHash){
    workspaceSaveStatus='缺少文件版本信息，请刷新后再保存';
    renderWorkspaceFile(workspaceFile);
    return;
  }
  workspaceSaving=true;
  workspaceSaveStatus='正在保存...';
  renderWorkspaceFile(workspaceFile);
  xhrJSON('POST','/api/workspace/save',{path:workspaceFile.path,content:workspaceEditText,base_hash:workspaceEditBaseHash},function(data){
    workspaceSaving=false;
    if(data&&data.ok){
      workspaceEditing=false;
      workspaceEditText='';
      workspaceEditBaseHash=data.hash||'';
      workspaceLastSavedPath=data.path||workspaceFile.path||'';
      workspaceSaveStatus='已保存';
      refreshWorkspace();
      refreshStatus();
      openWorkspaceFile(data.path||workspaceFile.path,workspaceFocusLine);
      return;
    }
    workspaceSaveStatus=(data&&data.error)?data.error:'保存失败';
    renderWorkspaceFile(workspaceFile);
  });
}

function openWorkspaceSavedDiff(path){
  path=String(path||workspaceLastSavedPath||workspaceSelected||'');
  if(!path)return;
  workspaceSaveStatus='正在打开变更...';
  if(workspaceFile)renderWorkspaceFile(workspaceFile);
  refreshStatus();
  openGitDiff(path,'auto');
}

function renderWorkspaceFile(data){
  var host=document.getElementById('wsPreview');if(!host)return;
  data=data||{};
  setText('wsFileMeta',data.path?(data.path+(data.redacted?' / 已脱敏':'')+(data.truncated?' / 已截断':'')):'无');
  host.innerHTML='';
  if(!data.ok){
    var err=document.createElement('div');
    err.className='empty';
    err.textContent=data.error||'文件无法预览';
    host.appendChild(err);
    return;
  }
  var tools=document.createElement('div');
  tools.className='workspace-open-tools';
  var openBtn=document.createElement('button');
  openBtn.className='mini';
  openBtn.textContent='打开';
  openBtn.title='用本地编辑器或系统默认应用打开该文件';
  openBtn.onclick=function(){openWorkspaceFileExternal(data.path);};
  tools.appendChild(openBtn);
  var editBtn=document.createElement('button');
  editBtn.className='mini';
  editBtn.textContent='编辑';
  editBtn.disabled=!data.can_edit||workspaceSaving;
  editBtn.title=data.can_edit?'在网页中编辑该文件':(data.edit_blocked_reason||'该文件暂不支持网页编辑');
  editBtn.onclick=function(){startWorkspaceEdit(data);};
  tools.appendChild(editBtn);
  if(!workspaceEditing&&workspaceLastSavedPath&&workspaceLastSavedPath===data.path){
    var diffBtn=document.createElement('button');
    diffBtn.className='mini';
    diffBtn.textContent='查看变更';
    diffBtn.title='打开该文件的 Git Diff';
    diffBtn.onclick=function(){openWorkspaceSavedDiff(data.path);};
    tools.appendChild(diffBtn);
  }
  if(workspaceEditing&&workspaceSelected===data.path){
    var saveBtn=document.createElement('button');
    saveBtn.className='mini primary';
    saveBtn.textContent=workspaceSaving?'保存中':'保存';
    saveBtn.disabled=workspaceSaving;
    saveBtn.onclick=function(){saveWorkspaceFile();};
    tools.appendChild(saveBtn);
    var cancelBtn=document.createElement('button');
    cancelBtn.className='mini';
    cancelBtn.textContent='取消';
    cancelBtn.disabled=workspaceSaving;
    cancelBtn.onclick=function(){cancelWorkspaceEdit();};
    tools.appendChild(cancelBtn);
  }
  var status=document.createElement('span');
  status.className='workspace-open-status'+(workspaceSaveStatus&&workspaceSaveStatus.indexOf('失败')>=0?' error':'');
  status.id=workspaceEditing?'wsSaveStatus':'wsOpenStatus';
  status.textContent=workspaceSaveStatus||data.edit_blocked_reason||(data.redacted?'预览已脱敏':'就绪');
  tools.appendChild(status);
  host.appendChild(tools);
  if(workspaceEditing&&workspaceSelected===data.path){
    var editor=document.createElement('textarea');
    editor.className='workspace-edit-area';
    editor.id='wsEditArea';
    editor.spellcheck=false;
    editor.value=workspaceEditText;
    editor.oninput=function(){workspaceEditText=editor.value;};
    host.appendChild(editor);
    var note=document.createElement('div');
    note.className='workspace-edit-note';
    note.textContent='保存时会检查文件版本，若外部已修改会要求重新加载。';
    host.appendChild(note);
    return;
  }
  var pre=document.createElement('div');
  pre.className='file-pre';
  var lines=data.lines||[];
  for(var i=0;i<lines.length;i++){
    var row=document.createElement('div');
    row.className='file-line';
    row.dataset.line=String(i+1);
    if(workspaceFocusLine&&workspaceFocusLine===i+1){
      row.className+=' focus';
      setTimeout((function(target){return function(){if(target.scrollIntoView)target.scrollIntoView({block:'center'});};})(row),0);
    }
    var ln=document.createElement('div');
    ln.className='file-ln';
    ln.textContent=String(i+1);
    row.appendChild(ln);
    var code=document.createElement('div');
    code.className='file-code';
    code.textContent=String(lines[i]||'');
    row.appendChild(code);
    pre.appendChild(row);
  }
  if(data.truncated){
    var more=document.createElement('div');
    more.className='empty';
    more.textContent='预览已截断';
    pre.appendChild(more);
  }
  if(!lines.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='文件为空';
    pre.appendChild(empty);
  }
  host.appendChild(pre);
}

function openWorkspaceFileExternal(path){
  path=String(path||'');
  var status=document.getElementById('wsOpenStatus');
  if(status){status.className='workspace-open-status';status.textContent='正在打开...';}
  xhrJSON('POST','/api/workspace/open',{path:path},function(data){
    if(!status)return;
    if(data&&data.ok){
      status.className='workspace-open-status';
      status.textContent=(data.editor?('已通过 '+data.editor+' 打开'):'已打开');
      return;
    }
    status.className='workspace-open-status error';
    status.textContent=(data&&data.error)?data.error:'打开失败';
  });
}

function renderGit(){
  var host=document.getElementById('gitList');if(!host)return;
  var git=statusData&&statusData.git?statusData.git:{};
  setText('gitBranch',git.branch||'未知');
  host.innerHTML='';
  var rows=[
    ['分支',git.branch||'未知'],
    ['变更',gitStatsText(git)],
    ['分组',gitGroupSummaryText(git)],
    ['最近提交',[(git.last_commit||''),(git.last_commit_message||'')].join(' ').trim()||'-']
  ];
  if(git.error)rows.push(['错误',git.error]);
  for(var i=0;i<rows.length;i++){
    var row=document.createElement('div');
    row.className='git-row';
    var meta=document.createElement('div');
    meta.className='git-meta';
    meta.textContent=rows[i][0]+': '+rows[i][1];
    meta.title=meta.textContent;
    row.appendChild(meta);
    host.appendChild(row);
  }
  var files=git.files||[];
  for(var j=0;j<files.length&&j<8;j++){
    host.appendChild(gitReviewFileRow(files[j],false));
  }
}

function openGitDiff(path,source){
  if(!path)return;
  if(source)gitDiffSource=String(source);
  else if(!gitDiffData||gitDiffData.path!==path)gitDiffSource='auto';
  openInspectorPanel('changes');
  setText('gitDiffMeta',path);
  renderGitDiffSources(path);
  var url='/api/git/diff?path='+encodeURIComponent(path);
  if(gitDiffSource&&gitDiffSource!=='auto')url+='&source='+encodeURIComponent(gitDiffSource);
  xhrJSON('GET',url,null,function(data){
    gitDiffData=data&&typeof data==='object'?data:{ok:false,error:'Diff 加载失败',path:path,lines:[]};
    renderGitDiff(gitDiffData);
    renderGitReview();
    renderGitDiffSources(path);
  });
}

function renderGitDiff(data){
  var host=document.getElementById('gitDiffPanel');if(!host)return;
  data=data||{};
  setText('gitDiffMeta',data.path?(data.path+' / '+gitSourceLabel(data.source||'diff')+(data.redacted?' / 已脱敏':'')):'无');
  host.innerHTML='';
  if(!data.ok){
    var err=document.createElement('div');
    err.className='empty';
    err.textContent=data.error||'暂无可用 diff';
    host.appendChild(err);
    return;
  }
  renderGitDiffReviewTools(host,data);
  renderGitCompareSummary(host,data);
  var head=document.createElement('div');
  head.className='diff-head';
  head.textContent=gitSourceLabel(data.source||'diff')+' / '+gitStatsText(data)+' / '+(data.lines?data.lines.length:0)+' 行'+(data.truncated?' / 已截断':'');
  host.appendChild(head);
  var pre=document.createElement('div');
  pre.className='diff-pre';
  var lines=data.lines||[];
  for(var i=0;i<lines.length;i++){
    var line=lines[i]||{};
    var type=String(line.type||'context');
    var row=document.createElement('div');
    row.className='diff-line '+type;
    var ln=document.createElement('div');
    ln.className='file-ln';
    ln.textContent=type==='add'?'+':(type==='remove'?'-':' ');
    row.appendChild(ln);
    var code=document.createElement('div');
    code.className='diff-code';
    code.textContent=String(line.text||'');
    row.appendChild(code);
    pre.appendChild(row);
  }
  host.appendChild(pre);
}

function renderGitDiffReviewTools(host,data){
  if(!host||!data||!data.path)return;
  var risk=gitDiffRiskInfo(data,gitReviewFindFile(data.path));
  var wrap=document.createElement('div');
  wrap.className='git-diff-review-tools';
  var summary=document.createElement('div');
  summary.className='git-diff-summary';
  var title=document.createElement('div');
  title.className='git-diff-summary-title';
  title.textContent='变更摘要';
  summary.appendChild(title);
  var body=document.createElement('div');
  body.className='git-diff-summary-body';
  body.textContent=formatGitDiffSummary(data);
  summary.appendChild(body);
  var riskLine=document.createElement('div');
  riskLine.className='git-diff-risk '+risk.level;
  var riskPill=document.createElement('span');
  riskPill.className='git-risk-pill '+risk.level;
  riskPill.textContent='风险：'+gitDiffRiskLabel(risk.level);
  riskLine.appendChild(riskPill);
  var riskReasons=document.createElement('span');
  riskReasons.className='git-risk-reasons';
  riskReasons.textContent=gitDiffRiskText(risk);
  riskReasons.title=riskReasons.textContent;
  riskLine.appendChild(riskReasons);
  summary.appendChild(riskLine);
  wrap.appendChild(summary);
  var actions=document.createElement('div');
  actions.className='git-diff-review-actions';
  var back=document.createElement('button');
  back.className='chg-action';
  back.textContent='回到编辑';
  back.onclick=function(){openWorkspaceFile(data.path,0,true);};
  actions.appendChild(back);
  var copyPath=document.createElement('button');
  copyPath.className='chg-action';
  copyPath.textContent='复制路径';
  copyPath.onclick=function(){cpText(data.path||'',copyPath,'复制路径');};
  actions.appendChild(copyPath);
  var copySummary=document.createElement('button');
  copySummary.className='chg-action';
  copySummary.textContent='复制摘要';
  copySummary.onclick=function(){cpText(formatGitDiffSummary(data),copySummary,'复制摘要');};
  actions.appendChild(copySummary);
  var copyCommit=document.createElement('button');
  copyCommit.className='chg-action';
  copyCommit.textContent='复制提交说明';
  copyCommit.onclick=function(){cpText(formatGitCommitDraft(data),copyCommit,'复制提交说明');};
  actions.appendChild(copyCommit);
  var refresh=document.createElement('button');
  refresh.className='chg-action';
  refresh.textContent='刷新 Diff';
  refresh.onclick=function(){openGitDiff(data.path,gitDiffSource||data.source||'auto');};
  actions.appendChild(refresh);
  var draft=document.createElement('button');
  draft.className='chg-action';
  draft.textContent='生成审查提示';
  draft.onclick=function(){draftGitDiffReviewPrompt(data);};
  actions.appendChild(draft);
  var commitDraft=document.createElement('button');
  commitDraft.className='chg-action';
  commitDraft.textContent='生成提交草稿';
  commitDraft.onclick=function(){draftGitCommitMessage(data);};
  actions.appendChild(commitDraft);
  wrap.appendChild(actions);
  host.appendChild(wrap);
}

function gitDiffRiskLabel(level){
  level=String(level||'low');
  if(level==='high')return '高';
  if(level==='medium')return '中';
  return '低';
}

function gitDiffRiskText(risk){
  risk=risk||{};
  var reasons=Array.isArray(risk.reasons)?risk.reasons:[];
  return reasons.length?reasons.join('；'):'未发现明显高风险信号';
}

function gitDiffRiskInfo(data,file){
  data=data||{};
  file=file||gitReviewFindFile(data.path)||{};
  var path=String(data.path||file.path||'');
  var lower=path.toLowerCase().replace(/\\/g,'/');
  var added=Number(data.added!=null?data.added:file.added)||0;
  var removed=Number(data.removed!=null?data.removed:file.removed)||0;
  var changed=added+removed;
  var score=0;
  var reasons=[];
  function addReason(points,text){score+=points;if(text&&reasons.indexOf(text)<0)reasons.push(text);}
  if(data.redacted) addReason(2,'Diff 已脱敏，需确认没有凭据或私密值');
  if(data.truncated||file.truncated) addReason(2,'Diff 已截断，需查看完整变更');
  if(changed>=250) addReason(2,'变更规模较大：'+changed+' 行');
  else if(changed>=80) addReason(1,'变更规模中等：'+changed+' 行');
  if(removed>=80) addReason(2,'删除较多：'+removed+' 行');
  else if(removed>=30) addReason(1,'删除较多：'+removed+' 行');
  var statusText=String([file.staged,file.unstaged].join(' '));
  if(statusText.indexOf('deleted')>=0) addReason(2,'包含删除文件或删除状态');
  if(statusText.indexOf('unmerged')>=0) addReason(3,'包含未合并状态');
  if(file.unstaged==='untracked'||data.source==='untracked') addReason(1,'包含未跟踪文件');
  if(file.group==='mixed') addReason(1,'同一文件同时有暂存和未暂存变更');
  var risky=[
    ['internal/','核心 internal 路径'],
    ['cmd/','启动入口路径'],
    ['config','配置路径'],
    ['auth','认证路径'],
    ['permission','权限路径'],
    ['provider','服务商路径'],
    ['mcp','MCP 路径'],
    ['sandbox','沙箱路径'],
    ['hook','Hook 路径'],
    ['database','持久化路径'],
    ['migration','数据库迁移'],
    ['credential','凭据相关路径']
  ];
  for(var i=0;i<risky.length;i++){
    if(lower.indexOf(risky[i][0])>=0){addReason(1,risky[i][1]);break;}
  }
  if(/\.(toml|ya?ml|json|env|pem|key)$/i.test(path)) addReason(1,'配置或凭据相邻文件类型');
  var level=score>=4?'high':(score>=2?'medium':'low');
  if(!reasons.length)reasons.push('小范围元数据变更');
  return {level:level,score:score,reasons:reasons};
}

function formatGitDiffSummary(data){
  data=data||{};
  var risk=gitDiffRiskInfo(data,gitReviewFindFile(data.path));
  var parts=[
    '文件：'+(data.path||'-'),
    '来源：'+gitSourceLabel(data.source||gitDiffSource||'diff'),
    '变更：+'+(data.added||0)+' / -'+(data.removed||0),
    '行数：'+((data.lines&&data.lines.length)||0),
    '风险：'+gitDiffRiskLabel(risk.level)
  ];
  if(data.redacted)parts.push('已脱敏');
  if(data.truncated)parts.push('已截断，摘要可能不完整');
  return clientSafeText(parts.join(' / '));
}

function gitDiffReviewPrompt(data){
  data=data||gitDiffData||{};
  var risk=gitDiffRiskInfo(data,gitReviewFindFile(data.path));
  var lines=[
    '请审查当前 Git 变更：',
    '',
    formatGitDiffSummary(data),
    '风险信号：'+gitDiffRiskText(risk),
    '',
    '重点检查：',
    '- 逻辑错误或行为回归',
    '- 安全风险和敏感信息泄漏',
    '- 测试缺口',
    '- UI 或用户体验影响',
    '',
    '要求：先给风险结论，再给修复建议；如需要改动，请按项目现有风格实现并验证。不要写入任何 API Key、token 或私密值。'
  ];
  return lines.join('\n');
}

function draftGitDiffReviewPrompt(data){
  fillReviewSuggestion(gitDiffReviewPrompt(data),'审查提示');
}

function gitCommitChangedFiles(data){
  data=data||{};
  var files=((statusData&&statusData.git&&statusData.git.files)||[]).slice();
  if(!files.length&&data.path)files.push({path:data.path,added:data.added||0,removed:data.removed||0,group:data.source||'changed'});
  files.sort(function(a,b){
    var ap=String((a&&a.path)||''),bp=String((b&&b.path)||'');
    if(data.path&&ap===data.path)return -1;
    if(data.path&&bp===data.path)return 1;
    return ap.localeCompare(bp);
  });
  return files;
}

function gitCommitSubject(data,files){
  data=data||{};
  files=files||[];
  var paths=files.map(function(f){return String((f&&f.path)||'');}).filter(Boolean);
  if(data.path&&paths.indexOf(data.path)<0)paths.unshift(data.path);
  var joined=paths.join(' ').toLowerCase();
  var docsOnly=paths.length>0&&paths.every(function(p){return /^docs\//i.test(p)||/\.md$/i.test(p);});
  var testsOnly=paths.length>0&&paths.every(function(p){return /(^|[\\/])test/i.test(p)||/_test\.go$/i.test(p);});
  if(docsOnly)return 'docs: update project records';
  if(testsOnly)return 'test: update web coverage';
  if(joined.indexOf('internal/app/web.go')>=0)return 'feat: refine changes review workbench';
  if(joined.indexOf('internal/app')>=0)return 'feat: update web experience';
  return 'chore: update workspace changes';
}

function gitCommitFileLine(file){
  file=file||{};
  var meta=gitFileMetaText(file);
  return '- '+(file.path||'-')+'（'+meta+'）';
}

function formatGitCommitDraft(data){
  data=data||gitDiffData||{};
  var git=statusData&&statusData.git?statusData.git:{};
  var files=gitCommitChangedFiles(data);
  var focus=gitReviewFindFile(data.path)||files[0]||{};
  var risk=gitDiffRiskInfo(data,focus);
  var lines=[
    gitCommitSubject(data,files),
    '',
    '变更范围：'
  ];
  if(files.length){
    for(var i=0;i<files.length&&i<8;i++)lines.push(gitCommitFileLine(files[i]));
    if(files.length>8)lines.push('- 另外 '+(files.length-8)+' 个文件未展开');
  }else{
    lines.push('- '+(data.path||'当前工作区变更'));
  }
  lines.push('', '摘要：');
  lines.push('- 分支：'+(git.branch||'unknown'));
  lines.push('- 当前 Diff：'+formatGitDiffSummary(data));
  lines.push('- 自审风险：'+gitDiffRiskLabel(risk.level)+'（'+gitDiffRiskText(risk)+'）');
  lines.push('', '提交前确认：');
  lines.push('- 已运行相关测试和静态检查');
  lines.push('- 已检查 Diff，不包含 API Key、token 或私密值');
  lines.push('- 已更新开发记录或文档');
  return clientSafeText(lines.join('\n'));
}

function draftGitCommitMessage(data){
  fillReviewSuggestion(formatGitCommitDraft(data),'提交草稿');
}

function renderGitCompareSummary(host,data){
  var compare=data&&data.compare?data.compare:{};
  var sources=data&&data.sources?data.sources:[];
  if(!sources.length)return;
  var grid=document.createElement('div');
  grid.className='git-compare-grid';
  for(var i=0;i<sources.length;i++){
    var item=sources[i]||{};
    var card=document.createElement('button');
    card.className='git-compare-card '+(item.available?'available':'unavailable');
    card.disabled=!item.available;
    card.onclick=(function(src,path){return function(){openGitDiff(path,src);};})(item.source,data.path||'');
    var name=document.createElement('div');
    name.className='git-compare-name';
    name.textContent=gitSourceLabel(item.source||'source');
    card.appendChild(name);
    var stat=document.createElement('div');
    stat.className='git-compare-stat';
    stat.textContent=item.available?('+'+(item.added||0)+' / -'+(item.removed||0)):'不可用';
    card.appendChild(stat);
    var note=document.createElement('div');
    note.className='git-compare-note';
    note.textContent=item.available?((item.lines||0)+' 行'+(item.truncated?' / 已截断':'')):(item.error||'无 diff');
    note.title=note.textContent;
    card.appendChild(note);
    grid.appendChild(card);
  }
  host.appendChild(grid);
  if(compare.summary){
    var summary=document.createElement('div');
    summary.className='diff-head';
    summary.textContent='对比：'+compare.summary;
    host.appendChild(summary);
  }
}

function renderGitDiffSources(path){
  var host=document.getElementById('gitDiffSources');if(!host)return;
  host.innerHTML='';
  var file=gitReviewFindFile(path||(gitDiffData&&gitDiffData.path));
  var options=[
    ['auto','自动',true],
    ['worktree','工作树',!!(file&&file.unstaged&&file.unstaged!=='untracked')],
    ['staged','已暂存',!!(file&&file.staged)],
    ['untracked','未跟踪',!!(file&&file.unstaged==='untracked')]
  ];
  for(var i=0;i<options.length;i++){
    var src=options[i][0],label=options[i][1],enabled=options[i][2];
    var btn=document.createElement('button');
    btn.className='git-diff-source'+(gitDiffSource===src?' active':'');
    btn.textContent=label;
    btn.disabled=!enabled;
    btn.onclick=(function(source,target){return function(){openGitDiff(target,source);};})(src,file&&file.path?file.path:(path||(gitDiffData&&gitDiffData.path)||''));
    host.appendChild(btn);
  }
}

function gitStatsText(item){
  item=item||{};
  var changed=Number(item.dirty_files||0);
  var added=Number(item.added_lines!=null?item.added_lines:item.added)||0;
  var removed=Number(item.removed_lines!=null?item.removed_lines:item.removed)||0;
  var parts=[];
  if(changed)parts.push(changed+' 个变更');
  if(added||removed)parts.push('+'+added+' / -'+removed);
  return parts.join(' / ')||'干净';
}

function gitGroupSummaryText(git){
  git=git||{};
  var groups=git.groups||{};
  return [
    (groups.staged||0)+' 已暂存',
    (groups.unstaged||0)+' 未暂存',
    (groups.untracked||0)+' 未跟踪',
    (groups.mixed||0)+' 混合'
  ].join(' / ');
}

function gitFileMetaText(file){
  file=file||{};
  var parts=[];
  if(file.staged)parts.push('已暂存 '+file.staged);
  if(file.unstaged)parts.push((file.unstaged==='untracked'?'工作树 ':'工作树 ')+file.unstaged);
  var stats=gitStatsText(file);
  if(stats!=='干净')parts.push(stats);
  if(file.truncated)parts.push('已截断');
  return parts.join(' / ')||'已变更';
}

function latestDeliveryTest(){
  return testSummaries&&testSummaries.length?testSummaries[0]:null;
}

function deliveryTestLabel(test){
  if(!test)return '未运行';
  var label=statusLabel(test.status||'unknown');
  return label+' / '+(test.command||'测试')+' / '+formatTimeValue(test.time||test.at);
}

function deliveryDocsChanged(files){
  files=files||[];
  for(var i=0;i<files.length;i++){
    var path=String((files[i]&&files[i].path)||'').toLowerCase();
    if(path.indexOf('docs/')===0||/\.md$/.test(path))return true;
  }
  return false;
}

function deliveryValidationActions(){
  return [
    ['app-tests','应用测试','go test -count=1 ./internal/app'],
    ['full-tests','全量测试','go test -count=1 ./...'],
    ['vet','go vet','go vet ./...'],
    ['diff-check','空白检查','git diff --check'],
    ['secret-scan','敏感扫描','扫描当前 diff 和 staged diff 的 key/token/password 形态']
  ];
}

function deliveryValidationPrompt(kind,git){
  git=git||((statusData&&statusData.git)||{});
  var check=gitDeliveryCheck(git);
  var files=git.files||[];
  var changed=files.map(function(f){return f.path||'';}).filter(Boolean).slice(0,8);
  var action=deliveryValidationActions().filter(function(item){return item[0]===kind;})[0]||deliveryValidationActions()[0];
  var lines=[
    '请执行交付前验证任务：'+action[1],
    '',
    '建议命令：'+action[2],
    '当前结论：'+check.label,
    '变更概览：'+files.length+' 个文件，风险 '+check.high+' 高 / '+check.medium+' 中，未跟踪 '+check.untracked+' 个。',
    '最近测试：'+deliveryTestLabel(check.test)
  ];
  if(changed.length)lines.push('相关文件：'+changed.join(', ')+(files.length>changed.length?' 等':''));
  if(check.notes&&check.notes.length){
    lines.push('', '交付检查提示：');
    for(var i=0;i<check.notes.length&&i<5;i++)lines.push('- '+check.notes[i].text);
  }
  lines.push('', '要求：');
  if(kind==='secret-scan'){
    lines.push('- 只扫描 diff/staged 中的密钥形态，不输出任何真实密钥值。');
    lines.push('- 如发现疑似 API Key、token、password、bearer 值，停止提交并报告位置。');
  }else{
    lines.push('- 运行建议命令并总结结果。');
  }
  lines.push('- 如验证失败，先定位原因并给出最小修复建议。');
  lines.push('- 不写入任何 API Key、token 或私密值。');
  return clientSafeText(lines.join('\n'));
}

function draftDeliveryValidation(kind){
  fillReviewSuggestion(deliveryValidationPrompt(kind,(statusData&&statusData.git)||{}),'验证任务');
}

function gitCandidateReview(git){
  git=git||{};
  var files=git.files||[];
  var out={
    state:'ready',
    label:'候选清晰',
    staged:0,
    notIncluded:0,
    mixed:0,
    untracked:0,
    high:0,
    medium:0,
    truncated:0,
    redacted:0,
    docsChanged:deliveryDocsChanged(files),
    test:latestDeliveryTest(),
    include:[],
    pending:[],
    notes:[]
  };
  if(git.error)out.notes.push({level:'block',text:'Git 状态读取失败：'+git.error});
  for(var i=0;i<files.length;i++){
    var file=files[i]||{};
    var hasStaged=!!file.staged;
    var hasUnstaged=!!file.unstaged;
    if(hasStaged){
      out.staged++;
      out.include.push(file);
      var risk=gitDiffRiskInfo({path:file.path,added:file.added||0,removed:file.removed||0,truncated:file.truncated},file);
      if(risk.level==='high')out.high++;
      else if(risk.level==='medium')out.medium++;
      if(file.truncated)out.truncated++;
      if(file.redacted)out.redacted++;
    }
    if(hasUnstaged){
      if(file.group==='mixed')out.mixed++;
      if(file.unstaged==='untracked')out.untracked++;
      if(!hasStaged||file.group==='mixed'){
        out.notIncluded++;
        out.pending.push(file);
      }
    }
  }
  out.docsChanged=deliveryDocsChanged(out.include);
  if(!files.length&&!git.error){
    out.label='无候选';
    out.notes.push({level:'ready',text:'当前工作区没有 Git 变更。'});
    return out;
  }
  if(!out.staged)out.notes.push({level:'warn',text:'当前没有已暂存内容，提交候选为空。'});
  else out.notes.push({level:'ready',text:out.staged+' 个文件会进入下一次提交。'});
  if(out.high)out.notes.push({level:'block',text:'候选提交中有 '+out.high+' 个高风险文件。'});
  if(out.redacted)out.notes.push({level:'block',text:'候选提交包含已脱敏 Diff，提交前必须确认没有凭据或私密值。'});
  if(out.truncated)out.notes.push({level:'block',text:'候选提交有 '+out.truncated+' 个 Diff 已截断，需要查看完整变更。'});
  if(out.mixed)out.notes.push({level:'warn',text:out.mixed+' 个混合文件只有已暂存部分会进入提交。'});
  if(out.notIncluded)out.notes.push({level:'warn',text:out.notIncluded+' 个工作树变更未纳入或需要确认。'});
  if(out.untracked)out.notes.push({level:'warn',text:out.untracked+' 个未跟踪文件不会进入提交，除非先纳入。'});
  if(out.medium)out.notes.push({level:'warn',text:'候选提交中有 '+out.medium+' 个中风险文件建议审查。'});
  if(!out.test)out.notes.push({level:'warn',text:'尚未记录测试运行。'});
  else if(String(out.test.status||'').toLowerCase()==='failed')out.notes.push({level:'block',text:'最近测试失败：'+(out.test.command||'测试')});
  else out.notes.push({level:'ready',text:'最近测试：'+deliveryTestLabel(out.test)});
  if(!out.docsChanged)out.notes.push({level:'warn',text:'本轮尚未看到文档或开发记录变更。'});
  else out.notes.push({level:'ready',text:'已包含文档或开发记录变更。'});
  var hasBlock=out.notes.some(function(n){return n.level==='block';});
  var hasWarn=out.notes.some(function(n){return n.level==='warn';});
  if(hasBlock){
    out.state='block';
    out.label='候选需处理';
  }else if(hasWarn){
    out.state='review';
    out.label=out.staged?'候选需复查':'尚未暂存';
  }
  return out;
}

function gitCandidateReviewActions(){
  return [
    ['review','审查候选提交','检查会进入提交的已暂存内容'],
    ['excluded','检查未纳入','检查未暂存、混合和未跟踪内容'],
    ['checklist','提交前清单','生成提交前人工确认清单'],
    ['commit','提交说明草稿','基于候选提交生成提交说明草稿']
  ];
}

function gitCandidateFilePaths(files,limit){
  files=files||[];
  limit=limit||6;
  var out=[];
  for(var i=0;i<files.length&&out.length<limit;i++){
    var path=String((files[i]&&files[i].path)||'');
    if(path)out.push(path);
  }
  if(files.length>out.length)out.push('另外 '+(files.length-out.length)+' 个文件未展开');
  return out;
}

function formatGitCandidateCommitDraft(git){
  git=git||((statusData&&statusData.git)||{});
  var review=gitCandidateReview(git);
  var files=review.include.length?review.include:(git.files||[]);
  var lines=[
    gitCommitSubject({},files),
    '',
    '候选提交范围：'
  ];
  if(review.include.length){
    for(var i=0;i<review.include.length&&i<8;i++)lines.push(gitCommitFileLine(review.include[i]));
    if(review.include.length>8)lines.push('- 另外 '+(review.include.length-8)+' 个候选文件未展开');
  }else{
    lines.push('- 当前没有已暂存文件，提交候选为空。');
  }
  if(review.pending.length){
    lines.push('', '未纳入或需确认：');
    for(var p=0;p<review.pending.length&&p<6;p++)lines.push(gitCommitFileLine(review.pending[p]));
    if(review.pending.length>6)lines.push('- 另外 '+(review.pending.length-6)+' 个文件未展开');
  }
  lines.push('', '摘要：');
  lines.push('- 分支：'+(git.branch||'unknown'));
  lines.push('- 候选状态：'+review.label);
  lines.push('- 候选风险：'+review.high+' 高 / '+review.medium+' 中');
  lines.push('- 最近测试：'+deliveryTestLabel(review.test));
  lines.push('', '提交前确认：');
  lines.push('- 已审查候选提交和未纳入变更');
  lines.push('- 已运行相关测试、静态检查和空白检查');
  lines.push('- 已检查 Diff，不包含 API Key、token 或私密值');
  lines.push('- 已更新开发记录或文档');
  return clientSafeText(lines.join('\n'));
}

function gitCandidatePrompt(kind,git){
  git=git||((statusData&&statusData.git)||{});
  var review=gitCandidateReview(git);
  if(kind==='commit')return formatGitCandidateCommitDraft(git);
  var include=gitCandidateFilePaths(review.include,6);
  var pending=gitCandidateFilePaths(review.pending,6);
  var lines=[
    '请审查当前候选提交：',
    '',
    '候选状态：'+review.label,
    '会进入提交：'+review.staged+' 个；未纳入/需确认：'+review.notIncluded+' 个；混合：'+review.mixed+' 个；未跟踪：'+review.untracked+' 个。',
    '候选风险：'+review.high+' 高 / '+review.medium+' 中。',
    '最近测试：'+deliveryTestLabel(review.test)
  ];
  if(include.length){
    lines.push('', '会进入提交：');
    for(var i=0;i<include.length;i++)lines.push('- '+include[i]);
  }
  if(pending.length){
    lines.push('', '未纳入或需确认：');
    for(var p=0;p<pending.length;p++)lines.push('- '+pending[p]);
  }
  if(review.notes&&review.notes.length){
    lines.push('', '候选检查提示：');
    for(var n=0;n<review.notes.length&&n<6;n++)lines.push('- '+review.notes[n].text);
  }
  lines.push('', '要求：');
  if(kind==='excluded'){
    lines.push('- 重点判断未暂存、混合和未跟踪内容是否应该纳入本次提交。');
    lines.push('- 对混合文件说明已暂存部分和工作树部分的风险。');
  }else if(kind==='checklist'){
    lines.push('- 生成提交前人工确认清单，覆盖候选范围、未纳入范围、测试、文档和敏感信息。');
  }else{
    lines.push('- 审查会进入提交的内容是否完整、风险是否可接受。');
    lines.push('- 指出提交前必须处理的问题和可稍后处理的问题。');
  }
  lines.push('- 只使用 Git 元数据和已脱敏摘要，不复制 raw diff 内容。');
  lines.push('- 不自动暂存、不自动提交、不自动发送。');
  lines.push('- 不写入任何 API Key、token 或私密值。');
  return clientSafeText(lines.join('\n'));
}

function draftGitCandidateReview(kind){
  fillReviewSuggestion(gitCandidatePrompt(kind,(statusData&&statusData.git)||{}),'候选提交');
}

function gitDeliveryCheck(git){
  git=git||{};
  var files=git.files||[];
  var out={
    state:'ready',
    label:'可提交',
    dirty:files.length,
    high:0,
    medium:0,
    untracked:0,
    truncated:0,
    mixed:0,
    redacted:0,
    docsChanged:deliveryDocsChanged(files),
    test:latestDeliveryTest(),
    notes:[]
  };
  for(var i=0;i<files.length;i++){
    var file=files[i]||{};
    var risk=gitDiffRiskInfo({path:file.path,added:file.added||0,removed:file.removed||0,truncated:file.truncated},file);
    if(risk.level==='high')out.high++;
    else if(risk.level==='medium')out.medium++;
    if(file.unstaged==='untracked')out.untracked++;
    if(file.truncated)out.truncated++;
    if(file.group==='mixed')out.mixed++;
    if(file.redacted)out.redacted++;
  }
  if(git.error)out.notes.push({level:'block',text:'Git 状态读取失败：'+git.error});
  if(!files.length&&!git.error){
    out.label='无变更';
    out.notes.push({level:'ready',text:'当前工作区没有 Git 变更。'});
    return out;
  }
  if(out.high)out.notes.push({level:'block',text:out.high+' 个高风险文件需要先复查。'});
  if(out.redacted)out.notes.push({level:'block',text:'存在已脱敏 Diff，提交前必须确认没有凭据或私密值。'});
  if(out.truncated)out.notes.push({level:'block',text:out.truncated+' 个 Diff 已截断，需要查看完整变更。'});
  if(out.untracked)out.notes.push({level:'warn',text:out.untracked+' 个未跟踪文件需要确认是否纳入提交。'});
  if(out.mixed)out.notes.push({level:'warn',text:out.mixed+' 个文件同时存在暂存和未暂存变更。'});
  if(out.medium)out.notes.push({level:'warn',text:out.medium+' 个中风险文件建议提交前审查。'});
  if(!out.test)out.notes.push({level:'warn',text:'尚未记录测试运行。'});
  else if(String(out.test.status||'').toLowerCase()==='failed')out.notes.push({level:'block',text:'最近测试失败：'+(out.test.command||'测试')});
  else out.notes.push({level:'ready',text:'最近测试：'+deliveryTestLabel(out.test)});
  if(!out.docsChanged)out.notes.push({level:'warn',text:'本轮尚未看到文档或开发记录变更。'});
  else out.notes.push({level:'ready',text:'已包含文档或开发记录变更。'});
  var hasBlock=out.notes.some(function(n){return n.level==='block';});
  var hasWarn=out.notes.some(function(n){return n.level==='warn';});
  if(hasBlock){
    out.state='block';
    out.label='高风险，建议先处理';
  }else if(hasWarn){
    out.state='review';
    out.label='需要复查';
  }
  return out;
}

function renderGitDeliveryCheck(git,visibleCount){
  var host=document.getElementById('gitDeliveryCheck');if(!host)return;
  var check=gitDeliveryCheck(git||{});
  host.className='git-delivery-check '+(check.state==='block'?'block':(check.state==='review'?'warn':'clean'));
  host.innerHTML='';
  var top=document.createElement('div');
  top.className='git-delivery-top';
  var title=document.createElement('div');
  title.className='git-delivery-title';
  title.textContent='交付检查';
  top.appendChild(title);
  var state=document.createElement('div');
  state.className='git-delivery-state '+check.state;
  state.textContent=check.label;
  state.title=check.label;
  top.appendChild(state);
  host.appendChild(top);
  var metrics=[
    ['变更文件',check.dirty+' 个'],
    ['可见文件',Number(visibleCount||0)+' 个'],
    ['风险',check.high+' 高 / '+check.medium+' 中'],
    ['未跟踪',check.untracked+' 个'],
    ['测试',deliveryTestLabel(check.test)],
    ['文档记录',check.docsChanged?'已包含':'未看到']
  ];
  var grid=document.createElement('div');
  grid.className='git-delivery-grid';
  for(var i=0;i<metrics.length;i++){
    var metric=document.createElement('div');
    metric.className='git-delivery-metric';
    var k=document.createElement('div');
    k.className='k';
    k.textContent=metrics[i][0];
    metric.appendChild(k);
    var v=document.createElement('div');
    v.className='v';
    v.textContent=metrics[i][1];
    v.title=metrics[i][1];
    metric.appendChild(v);
    grid.appendChild(metric);
  }
  host.appendChild(grid);
  var notes=document.createElement('div');
  notes.className='git-delivery-notes';
  for(var n=0;n<check.notes.length&&n<5;n++){
    var note=document.createElement('div');
    note.className='git-delivery-note '+(check.notes[n].level||'');
    note.textContent=check.notes[n].text||'';
    notes.appendChild(note);
  }
  host.appendChild(notes);
  var actions=document.createElement('div');
  actions.className='git-delivery-actions';
  var validationActions=deliveryValidationActions();
  for(var a=0;a<validationActions.length;a++){
    var item=validationActions[a];
    var btn=document.createElement('button');
    btn.className='git-delivery-action';
    btn.type='button';
    btn.textContent=item[1];
    btn.title='填入验证提示：'+item[2];
    btn.onclick=(function(kind){return function(){draftDeliveryValidation(kind);};})(item[0]);
    actions.appendChild(btn);
  }
  host.appendChild(actions);
}

function appendGitCandidateSection(host,title,files,emptyText){
  var section=document.createElement('div');
  section.className='git-candidate-section';
  var hd=document.createElement('div');
  hd.className='git-candidate-section-title';
  hd.textContent=title;
  section.appendChild(hd);
  files=files||[];
  if(!files.length){
    var empty=document.createElement('div');
    empty.className='git-candidate-file muted';
    empty.textContent=emptyText;
    section.appendChild(empty);
  }else{
    for(var i=0;i<files.length&&i<5;i++){
      var row=document.createElement('div');
      row.className='git-candidate-file';
      row.textContent=files[i].path||'-';
      row.title=gitFileMetaText(files[i]);
      section.appendChild(row);
    }
    if(files.length>5){
      var more=document.createElement('div');
      more.className='git-candidate-file muted';
      more.textContent='另外 '+(files.length-5)+' 个文件未展开';
      section.appendChild(more);
    }
  }
  host.appendChild(section);
}

function renderGitCandidateReview(git){
  var host=document.getElementById('gitCandidateReview');if(!host)return;
  var review=gitCandidateReview(git||{});
  host.className='git-candidate-review '+(review.state==='block'?'block':(review.state==='review'?'review':'ready'));
  host.innerHTML='';
  var top=document.createElement('div');
  top.className='git-candidate-top';
  var title=document.createElement('div');
  title.className='git-candidate-title';
  title.textContent='候选提交';
  top.appendChild(title);
  var state=document.createElement('div');
  state.className='git-candidate-state '+review.state;
  state.textContent=review.label;
  state.title=review.label;
  top.appendChild(state);
  host.appendChild(top);
  var metrics=[
    ['会进入提交',review.staged+' 个'],
    ['未纳入',review.notIncluded+' 个'],
    ['混合',review.mixed+' 个'],
    ['未跟踪',review.untracked+' 个'],
    ['候选风险',review.high+' 高 / '+review.medium+' 中'],
    ['测试',deliveryTestLabel(review.test)]
  ];
  var grid=document.createElement('div');
  grid.className='git-candidate-grid';
  for(var i=0;i<metrics.length;i++){
    var metric=document.createElement('div');
    metric.className='git-candidate-metric';
    var k=document.createElement('div');
    k.className='k';
    k.textContent=metrics[i][0];
    metric.appendChild(k);
    var v=document.createElement('div');
    v.className='v';
    v.textContent=metrics[i][1];
    v.title=metrics[i][1];
    metric.appendChild(v);
    grid.appendChild(metric);
  }
  host.appendChild(grid);
  var sections=document.createElement('div');
  sections.className='git-candidate-sections';
  appendGitCandidateSection(sections,'会进入提交',review.include,'当前没有已暂存内容');
  appendGitCandidateSection(sections,'未纳入/需确认',review.pending,'没有额外工作树变更');
  host.appendChild(sections);
  var notes=document.createElement('div');
  notes.className='git-candidate-notes';
  for(var n=0;n<review.notes.length&&n<6;n++){
    var note=document.createElement('div');
    note.className='git-candidate-note '+(review.notes[n].level||'');
    note.textContent=review.notes[n].text||'';
    notes.appendChild(note);
  }
  host.appendChild(notes);
  var actions=document.createElement('div');
  actions.className='git-candidate-actions';
  var items=gitCandidateReviewActions();
  for(var a=0;a<items.length;a++){
    var item=items[a];
    var btn=document.createElement('button');
    btn.className='git-candidate-action';
    btn.type='button';
    btn.textContent=item[1];
    btn.title='填入候选提交提示：'+item[2];
    btn.onclick=(function(kind){return function(){draftGitCandidateReview(kind);};})(item[0]);
    actions.appendChild(btn);
  }
  host.appendChild(actions);
}

function gitReviewGroups(files){
  var grouped={mixed:[],staged:[],unstaged:[],untracked:[],changed:[]};
  files=files||[];
  for(var i=0;i<files.length;i++){
    var f=files[i]||{};
    var group=String(f.group||'changed');
    if(!grouped[group])group='changed';
    grouped[group].push(f);
  }
  return grouped;
}

function gitReviewFilterOptions(git){
  git=git||{};
  var groups=git.groups||{};
  return [
    ['all','全部',git.files?git.files.length:0],
    ['mixed','混合',groups.mixed||0],
    ['staged','已暂存',groups.staged||0],
    ['unstaged','未暂存',groups.unstaged||0],
    ['untracked','未跟踪',groups.untracked||0]
  ];
}

function renderGitReviewFilters(git){
  var host=document.getElementById('gitReviewFilters');if(!host)return;
  host.innerHTML='';
  var options=gitReviewFilterOptions(git);
  for(var i=0;i<options.length;i++){
    var opt=options[i];
    var btn=document.createElement('button');
    btn.className='git-review-filter'+(gitReviewFilter===opt[0]?' active':'');
    btn.textContent=opt[1]+' '+opt[2];
    btn.onclick=(function(value){return function(){setGitReviewFilter(value);};})(opt[0]);
    host.appendChild(btn);
  }
}

function setGitReviewFilter(filter){
  gitReviewFilter=String(filter||'all');
  renderGitReview();
}

function gitReviewSearchQuery(){
  var input=document.getElementById('gitReviewSearch');
  return input?String(input.value||'').trim().toLowerCase():'';
}

function gitReviewFilteredFiles(files){
  files=files||[];
  var q=gitReviewSearchQuery();
  var out=[];
  for(var i=0;i<files.length;i++){
    var file=files[i]||{};
    var group=String(file.group||'changed');
    if(gitReviewFilter!=='all'&&group!==gitReviewFilter)continue;
    if(q&&String([file.path,file.staged,file.unstaged,group].join(' ')).toLowerCase().indexOf(q)<0)continue;
    out.push(file);
  }
  return out;
}

function gitReviewFindFile(path){
  path=String(path||'');
  if(!path)return null;
  var files=(statusData&&statusData.git&&statusData.git.files)||[];
  for(var i=0;i<files.length;i++){
    if(String((files[i]&&files[i].path)||'')===path)return files[i];
  }
  return null;
}

function renderGitReview(){
  var summary=document.getElementById('gitReviewSummary');
  var host=document.getElementById('gitReviewList');
  if(!summary||!host)return;
  var git=statusData&&statusData.git?statusData.git:{};
  var files=git.files||[];
  var visibleFiles=gitReviewFilteredFiles(files);
  setText('chgCount',visibleFiles.length+'/'+files.length+' Git / '+changes.length+' 工具');
  renderGitReviewFilters(git);
  renderGitDeliveryCheck(git,visibleFiles.length);
  renderGitCandidateReview(git);
  summary.innerHTML='';
  var stats=[
    ['分支',git.branch||'未知'],
    ['变更',gitStatsText(git)],
    ['可见',visibleFiles.length+' / '+files.length]
  ];
  for(var s=0;s<stats.length;s++){
    var stat=document.createElement('div');
    stat.className='git-review-stat';
    var k=document.createElement('div');
    k.className='k';
    k.textContent=stats[s][0];
    stat.appendChild(k);
    var v=document.createElement('div');
    v.className='v';
    v.textContent=stats[s][1];
    v.title=stats[s][1];
    stat.appendChild(v);
    summary.appendChild(stat);
  }
  host.innerHTML='';
  if(git.error){
    var err=document.createElement('div');
    err.className='empty';
    err.textContent=git.error;
    host.appendChild(err);
    return;
  }
  if(!files.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无 Git 变更';
    host.appendChild(empty);
    return;
  }
  if(!visibleFiles.length){
    var none=document.createElement('div');
    none.className='empty';
    none.textContent='没有匹配当前筛选的 Git 变更';
    host.appendChild(none);
    return;
  }
  var grouped=gitReviewGroups(visibleFiles);
  var order=[['mixed','混合'],['staged','已暂存'],['unstaged','未暂存'],['untracked','未跟踪'],['changed','已变更']];
  for(var i=0;i<order.length;i++){
    var key=order[i][0],label=order[i][1],list=grouped[key]||[];
    if(!list.length)continue;
    var group=document.createElement('div');
    group.className='git-review-group '+key;
    var hd=document.createElement('div');
    hd.className='git-review-group-hd';
    var title=document.createElement('span');
    title.textContent=label;
    hd.appendChild(title);
    var count=document.createElement('span');
    count.textContent=list.length+' 个文件';
    hd.appendChild(count);
    group.appendChild(hd);
    var body=document.createElement('div');
    body.className='git-review-group-files';
    for(var j=0;j<list.length;j++)body.appendChild(gitReviewFileRow(list[j],true));
    group.appendChild(body);
    host.appendChild(group);
  }
}

function gitReviewFileRow(file,showPreview){
  file=file||{};
  var group=String(file.group||'changed');
  var row=document.createElement('div');
  row.className='chg-row git-review-row '+(gitDiffData&&gitDiffData.path===file.path?'active':'');
  row.title='打开 Git diff';
  row.onclick=(function(path){return function(){openGitDiff(path,'auto');};})(file.path||'');
  var top=document.createElement('div');
  top.className='chg-top';
  var kind=document.createElement('span');
  kind.className='chg-kind '+group;
  kind.textContent=gitGroupLabel(group);
  top.appendChild(kind);
  if(workspaceLastSavedPath&&file.path===workspaceLastSavedPath){
    var saved=document.createElement('span');
    saved.className='chg-kind saved';
    saved.textContent='最近保存';
    top.appendChild(saved);
  }
  var risk=gitDiffRiskInfo({path:file.path,added:file.added||0,removed:file.removed||0,truncated:file.truncated},file);
  if(risk.level==='high'||risk.level==='medium'){
    var riskKind=document.createElement('span');
    riskKind.className='chg-kind risk-'+risk.level;
    riskKind.textContent=gitDiffRiskLabel(risk.level)+'风险';
    riskKind.title=gitDiffRiskText(risk);
    top.appendChild(riskKind);
  }
  var path=document.createElement('div');
  path.className='chg-file';
  path.textContent=file.path||'-';
  path.title=file.path||'-';
  top.appendChild(path);
  row.appendChild(top);
  var meta=document.createElement('div');
  meta.className='chg-meta';
  meta.textContent=gitFileMetaText(file);
  meta.title=meta.textContent;
  row.appendChild(meta);
  var actions=gitReviewDiffActions(file);
  if(actions)row.appendChild(actions);
  if(showPreview&&file.lines&&file.lines.length)row.appendChild(changePreview(file.lines));
  return row;
}

function gitReviewDiffActions(file){
  file=file||{};
  var options=[];
  if(file.unstaged&&file.unstaged!=='untracked')options.push(['worktree','工作树']);
  if(file.staged)options.push(['staged','已暂存']);
  if(file.unstaged==='untracked')options.push(['untracked','未跟踪']);
  if(options.length<2)return null;
  var bar=document.createElement('div');
  bar.className='chg-actions';
  for(var i=0;i<options.length;i++){
    var btn=document.createElement('button');
    btn.className='chg-action';
    btn.textContent=options[i][1];
    btn.onclick=(function(path,source){return function(e){e.stopPropagation();openGitDiff(path,source);};})(file.path||'',options[i][0]);
    bar.appendChild(btn);
  }
  return bar;
}

function renderLogs(){
  var host=document.getElementById('logList');if(!host)return;
  var logs=statusData&&statusData.logs?statusData.logs:{};
  var errors=logs.recent_errors||[];
  setText('logCount',errors.length+' 个错误');
  host.innerHTML='';
  if(logs.last_hook){
    var hook=document.createElement('div');
    hook.className='log-row';
    hook.innerHTML='<div class="log-meta">Hook：'+esc(logs.last_hook)+'</div>';
    host.appendChild(hook);
  }
  if(logs.last_permission){
    var perm=document.createElement('div');
    perm.className='log-row';
    perm.innerHTML='<div class="log-meta">权限：'+esc(logs.last_permission)+'</div>';
    host.appendChild(perm);
  }
  for(var i=0;i<errors.length;i++){
    var row=document.createElement('div');
    row.className='log-row';
    var meta=document.createElement('div');
    meta.className='log-meta';
    var err=runtimeErrorInfo(errors[i]);
    meta.textContent=err.title+': '+err.body;
    if(err.detail)meta.title=err.detail;
    row.appendChild(meta);
    host.appendChild(row);
  }
  if(!host.children.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无最近运行日志';
    host.appendChild(empty);
  }
}

function renderGoals(){
  var currentHost=document.getElementById('goalCurrent');
  var listHost=document.getElementById('goalList');
  if(!currentHost||!listHost)return;
  var goals=statusData&&statusData.goals?statusData.goals:[];
  var scheduler=statusData&&statusData.goal_scheduler?statusData.goal_scheduler:{};
  setText('goalCount',goals.length+' 个 Goal');
  renderGoalFilters(goals,scheduler);
  var current=currentGoalForSteps();
  currentHost.innerHTML='';
  if(current){
    currentHost.appendChild(goalPlanCard(current,true));
    currentOutcomeGoalID=current.id;
  }else{
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无活跃 Goal';
    currentHost.appendChild(empty);
  }
  listHost.innerHTML='';
  var queued=scheduler.queued_goals||[];
  var showQueued=goalFilter==='all'||goalFilter==='queued';
  if(showQueued){
    for(var q=0;q<queued.length&&q<3;q++){
      listHost.appendChild(goalQueueRow(queued[q]));
    }
  }
  var shown=0;
  for(var i=0;i<goals.length&&shown<5;i++){
    var g=goals[i]||{};
    if(current&&g.id===current.id)continue;
    if(!goalMatchesFilter(g))continue;
    listHost.appendChild(goalPlanCard(g,false));
    shown++;
  }
  if((!showQueued||!queued.length)&&!shown){
    var none=document.createElement('div');
    none.className='empty';
    none.textContent=goalFilter==='all'?'暂无排队或最近 Goal':'没有匹配的 Goal';
    listHost.appendChild(none);
  }
}

function renderGoalFilters(goals,scheduler){
  var host=document.getElementById('goalFilters');if(!host)return;
  goals=goals||[];scheduler=scheduler||{};
  var counts={all:goals.length,active:0,paused:0,failed:0,complete:0,queued:(scheduler.queued_goals||[]).length};
  for(var i=0;i<goals.length;i++){
    var status=String((goals[i]&&goals[i].status)||'').toLowerCase();
    if(status==='active'||status==='running'||status==='budget_limited')counts.active++;
    else if(status==='paused')counts.paused++;
    else if(status==='failed')counts.failed++;
    else if(status==='complete'||status==='completed')counts.complete++;
  }
  var order=['all','active','paused','failed','complete','queued'];
  host.innerHTML='';
  for(var j=0;j<order.length;j++){
    var key=order[j];
    var b=document.createElement('button');
    b.className='goal-filter'+(goalFilter===key?' active':'');
    b.textContent=goalFilterLabel(key)+' '+(counts[key]||0);
    b.onclick=(function(v){return function(){goalFilter=v;renderGoals();};})(key);
    host.appendChild(b);
  }
}

function goalMatchesFilter(goal){
  if(goalFilter==='all')return true;
  var status=String((goal&&goal.status)||'').toLowerCase();
  if(goalFilter==='active')return status==='active'||status==='running'||status==='budget_limited';
  if(goalFilter==='complete')return status==='complete'||status==='completed';
  return status===goalFilter;
}

function renderSteps(){
  var host=document.getElementById('stepList');if(!host)return;
  var steps=displaySteps();
  setText('stepCount',steps.length+' 个步骤');
  host.innerHTML='';
  if(!steps.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无步骤';
    host.appendChild(empty);
    refreshPlanExtractActions();
    return;
  }
  for(var i=0;i<steps.length&&i<12;i++){
    var step=steps[i]||{};
    var row=document.createElement('div');
    row.className='step-row'+(step.persisted?' persisted':'')+(isCurrentGoalStepRun(step)?' current':'');
    var title=document.createElement('div');
    title.className='step-title';
    var state=document.createElement('span');
    state.className='step-state '+String(step.status||'');
    state.textContent=statusLabel(step.status||'step');
    title.appendChild(state);
    var text=document.createElement('span');
    text.textContent=' '+(step.title||'未命名步骤');
    title.appendChild(text);
    row.appendChild(title);
    var meta=document.createElement('div');
    meta.className='step-meta';
    meta.textContent=stepMetaText(step);
    row.appendChild(meta);
    if(step.persisted){
      var review=latestStepRunReview(step);
      if(review)row.appendChild(stepRunReviewEl(review));
      var actions=stepActionBar(step);
      if(actions)row.appendChild(actions);
      if(stepDetailEditor&&stepDetailEditor.stepID===String(step.id)){
        row.appendChild(stepDetailEditorEl(step));
      }
    }
    host.appendChild(row);
  }
  refreshPlanExtractActions();
}

function displaySteps(){
  var current=currentGoalForSteps();
  var persisted=current&&Array.isArray(current.steps)?current.steps:[];
  if(!persisted.length)return planSteps;
  var out=[];
  for(var i=0;i<persisted.length;i++){
    var step=persisted[i]||{};
    out.push({
      id:String(step.id||('persisted_'+i)),
      status:String(step.status||'pending'),
      title:String(step.title||'未命名步骤'),
      detail:String(step.detail||step.last_error||''),
      attempt:Number(step.attempt)||0,
      time:Date.parse(step.updated_at||step.created_at||step.completed_at)||Date.now(),
      persisted:true
    });
  }
  for(var j=0;j<planSteps.length;j++){
    out.push(planSteps[j]);
  }
  return out;
}

function stepMetaText(step){
  var parts=[formatClock(step.time||Date.now())];
  if(isCurrentGoalStepRun(step))parts.push('本轮执行中');
  if(step.attempt)parts.push('第 '+step.attempt+' 次尝试');
  if(step.detail)parts.push(step.detail);
  return parts.join(' / ');
}

function isCurrentGoalStepRun(step){
  if(!step||!currentGoalStepRun)return false;
  return String(step.id||'')===String(currentGoalStepRun.step_id||'')&&String((currentGoalForSteps()||{}).id||'')===String(currentGoalStepRun.goal_id||'');
}

function latestStepRunReview(step){
  if(!step)return null;
  var goal=currentGoalForSteps()||{};
  var goalID=String(goal.id||'');
  var stepID=String(step.id||'');
  for(var i=0;i<stepRunReviews.length;i++){
    var review=stepRunReviews[i]||{};
    if(String(review.step_id||'')===stepID&&(!goalID||String(review.goal_id||'')===goalID))return review;
  }
  return null;
}

function stepRunReviewByID(id){
  id=String(id||'');
  if(!id)return null;
  for(var i=0;i<stepRunReviews.length;i++){
    var review=stepRunReviews[i]||{};
    if(String(review.id||'')===id)return review;
  }
  return null;
}

function findStepRunGoal(review){
  if(!review)return null;
  return findGoalByID(statusData.goals||[],review.goal_id)||((activeGoal&&String(activeGoal.id||'')===String(review.goal_id||''))?activeGoal:null);
}

function findStepRunStep(review){
  var goal=findStepRunGoal(review);
  var steps=goal&&Array.isArray(goal.steps)?goal.steps:[];
  for(var i=0;i<steps.length;i++){
    var step=steps[i]||{};
    if(String(step.id||'')===String((review&&review.step_id)||''))return step;
  }
  return null;
}

function stepRunReviewEl(review){
  var box=document.createElement('div');
  box.className='step-review '+String(review.status||'');
  var top=document.createElement('div');
  top.className='step-review-top';
  var state=document.createElement('span');
  state.className='step-state '+String(review.status||'');
  state.textContent='复盘 '+statusLabel(review.status||'running');
  top.appendChild(state);
  var time=document.createElement('span');
  time.textContent=formatClock(review.ended_at||review.started_at||Date.now());
  top.appendChild(time);
  box.appendChild(top);
  var meta=document.createElement('div');
  meta.className='step-review-meta';
  meta.textContent=stepRunReviewText(review);
  box.appendChild(meta);
  var actions=stepRunReviewActions(review);
  if(actions)box.appendChild(actions);
  var suggestions=stepRunSuggestionBar(review);
  if(suggestions)box.appendChild(suggestions);
  return box;
}

function stepRunReviewText(review){
  review=review||{};
  var parts=[];
  var files=review.files||[];
  var tests=review.tests||[];
  parts.push(files.length+' 个文件变更');
  if(tests.length){
    var latest=tests[0]||{};
    parts.push('测试 '+statusLabel(latest.status||'unknown'));
  }else{
    parts.push('暂无测试摘要');
  }
  if(review.error)parts.push(review.error);
  return parts.join(' / ');
}

function formatRunReviewSummary(review){
  review=sanitizeStepRunReview(review||{});
  var files=review.files||[];
  var tests=review.tests||[];
  var lines=['步骤复盘：'+(review.title||'未命名步骤')];
  lines.push('状态：'+statusLabel(review.status||'unknown'));
  lines.push('时间：'+formatClock(review.ended_at||review.started_at||Date.now()));
  if(review.goal_id)lines.push('Goal：'+shortGoalID(review.goal_id));
  if(review.step_id)lines.push('Step：'+String(review.step_id).substring(0,8));
  lines.push('变更：'+files.length+' 个文件');
  for(var i=0;i<files.length;i++){
    var file=files[i]||{};
    lines.push('- '+(file.file||'未命名文件')+(file.kind?' / '+file.kind:'')+(file.summary?'：'+file.summary:''));
  }
  if(!files.length)lines.push('- 暂无文件变更摘要');
  lines.push('测试：'+(tests.length?tests.length+' 条摘要':'暂无测试摘要'));
  for(var j=0;j<tests.length;j++)lines.push('- '+reviewTestSummaryLine(tests[j]||{}));
  if(review.error)lines.push('失败原因：'+review.error);
  lines.push('下一步建议：'+runReviewNextActionLabel(review));
  return lines.join('\n');
}

function formatRunReviewMarkdown(review){
  review=sanitizeStepRunReview(review||{});
  var files=review.files||[];
  var tests=review.tests||[];
  var lines=['## 步骤复盘：'+(review.title||'未命名步骤'),''];
  lines.push('- 状态：'+statusLabel(review.status||'unknown'));
  lines.push('- 时间：'+formatClock(review.ended_at||review.started_at||Date.now()));
  if(review.goal_id)lines.push('- Goal：'+shortGoalID(review.goal_id));
  if(review.step_id)lines.push('- Step：'+String(review.step_id).substring(0,8));
  lines.push('');
  lines.push('### 变更文件');
  var tick=String.fromCharCode(96);
  if(files.length){
    for(var i=0;i<files.length;i++){
      var file=files[i]||{};
      lines.push('- '+tick+(file.file||'未命名文件')+tick+(file.kind?'（'+file.kind+'）':'')+(file.summary?'：'+file.summary:''));
    }
  }else{
    lines.push('- 暂无文件变更摘要');
  }
  lines.push('');
  lines.push('### 测试结果');
  if(tests.length){
    for(var j=0;j<tests.length;j++)lines.push('- '+reviewTestSummaryLine(tests[j]||{}));
  }else{
    lines.push('- 暂无测试摘要');
  }
  if(review.error){
    lines.push('', '### 失败原因', '- '+review.error);
  }
  lines.push('', '### 下一步建议', '- '+runReviewNextActionLabel(review));
  return lines.join('\n');
}

function reviewTestSummaryLine(test){
  test=test||{};
  var parts=[(test.command||'测试'),statusLabel(test.status||'unknown')];
  var packages=test.packages||[];
  var failures=test.failures||[];
  if(packages.length)parts.push(packages.length+' 个包');
  if(failures.length)parts.push(failures.length+' 个失败');
  return parts.join(' / ');
}

function copyRunReviewSummary(review,mode,btn){
  var text=mode==='markdown'?formatRunReviewMarkdown(review):formatRunReviewSummary(review);
  cpText(text,btn,btn?btn.textContent:'复制');
  setInfo(mode==='markdown'?'已复制复盘 Markdown':'已复制复盘摘要');
}

function stepRunReviewActions(review){
  var hasFiles=review&&review.files&&review.files.length;
  var hasTests=review&&review.tests&&review.tests.length;
  var bar=document.createElement('div');
  bar.className='step-review-actions';
  var copyBtn=document.createElement('button');
  copyBtn.className='step-action';
  copyBtn.type='button';
  copyBtn.textContent='复制摘要';
  copyBtn.onclick=function(e){if(e)e.stopPropagation();copyRunReviewSummary(review,'text',copyBtn);};
  bar.appendChild(copyBtn);
  var mdBtn=document.createElement('button');
  mdBtn.className='step-action';
  mdBtn.type='button';
  mdBtn.textContent='复制 Markdown';
  mdBtn.onclick=function(e){if(e)e.stopPropagation();copyRunReviewSummary(review,'markdown',mdBtn);};
  bar.appendChild(mdBtn);
  if(hasFiles){
    var changesBtn=document.createElement('button');
    changesBtn.className='step-action';
    changesBtn.textContent='查看变更';
    changesBtn.onclick=function(e){if(e)e.stopPropagation();setInspectorTab('changes');openStepRunReviewFirstChange(review);};
    bar.appendChild(changesBtn);
  }
  if(hasTests){
    var testsBtn=document.createElement('button');
    testsBtn.className='step-action';
    testsBtn.textContent='查看测试';
    testsBtn.onclick=function(e){if(e)e.stopPropagation();setInspectorTab('diagnostics');focusStepRunReviewTest(review);};
    bar.appendChild(testsBtn);
  }
  return bar;
}

function openStepRunReviewFirstChange(review){
  if(!review||!review.files||!review.files.length)return;
  var file=review.files[0];
  if(file&&file.callId)focusToolCard(file.callId);
}

function focusStepRunReviewTest(review){
  if(!review||!review.tests||!review.tests.length)return;
  var test=review.tests[0];
  if(test&&test.callId)focusToolCard(test.callId);
}

function stepRunReviewStorageKey(){
  return 'alaric.stepRunReviews.'+String(sid||'local');
}

function safeReviewString(value,limit){
  limit=Number(limit)||180;
  return clientSafeText(String(value||'')).substring(0,limit);
}

function sanitizeStepRunReview(review){
  review=review||{};
  var files=[];
  var rawFiles=Array.isArray(review.files)?review.files:[];
  for(var i=0;i<rawFiles.length&&i<8;i++){
    var file=rawFiles[i]||{};
    files.push({
      file:safeReviewString(file.file,220),
      kind:safeReviewString(file.kind,40),
      summary:safeReviewString(file.summary,160),
      callId:safeReviewString(file.callId,80),
      time:Number(file.time)||0
    });
  }
  var tests=[];
  var rawTests=Array.isArray(review.tests)?review.tests:[];
  for(var j=0;j<rawTests.length&&j<4;j++){
    var test=rawTests[j]||{};
    var packages=Array.isArray(test.packages)?test.packages:[];
    var failures=Array.isArray(test.failures)?test.failures:[];
    tests.push({
      command:safeReviewString(test.command,180),
      status:safeReviewString(test.status,40),
      packages:packages.slice(0,10).map(function(pkg){
        if(pkg&&typeof pkg==='object')return {package:safeReviewString(pkg.package||pkg.name,160),status:safeReviewString(pkg.status,40),duration:safeReviewString(pkg.duration,40)};
        return {package:safeReviewString(pkg,160),status:'',duration:''};
      }),
      failures:failures.slice(0,5).map(function(f){return safeReviewString(f,180);}),
      callId:safeReviewString(test.callId,80),
      time:Number(test.time)||0
    });
  }
  return {
    id:safeReviewString(review.id,80)||'step_run_'+(++stepRunSeq),
    request_id:safeReviewString(review.request_id,80),
    goal_id:safeReviewString(review.goal_id,120),
    step_id:safeReviewString(review.step_id,120),
    title:safeReviewString(review.title||'步骤',120),
    status:safeReviewString(review.status||'running',40),
    started_at:Number(review.started_at)||Date.now(),
    ended_at:Number(review.ended_at)||0,
    files:files,
    tests:tests,
    error:safeReviewString(review.error,180)
  };
}

function maxStepRunSeq(reviews){
  var max=0;
  reviews=reviews||[];
  for(var i=0;i<reviews.length;i++){
    var m=String((reviews[i]&&reviews[i].id)||'').match(/^step_run_(\d+)$/);
    if(m)max=Math.max(max,Number(m[1])||0);
  }
  return max;
}

function persistStepRunReviews(){
  try{
    var safe=(stepRunReviews||[]).slice(0,24).map(sanitizeStepRunReview);
    localStorage.setItem(stepRunReviewStorageKey(),JSON.stringify(safe));
  }catch(e){}
}

function loadStepRunReviews(){
  try{
    var raw=localStorage.getItem(stepRunReviewStorageKey());
    var parsed=raw?JSON.parse(raw):[];
    stepRunReviews=Array.isArray(parsed)?parsed.slice(0,24).map(sanitizeStepRunReview):[];
    stepRunSeq=Math.max(stepRunSeq,maxStepRunSeq(stepRunReviews));
    if(selectedStepRunReviewID&&!stepRunReviewByID(selectedStepRunReviewID))selectedStepRunReviewID='';
  }catch(e){
    stepRunReviews=[];
  }
}

function renderRunReviews(){
  var host=document.getElementById('reviewList');if(!host)return;
  renderReviewFilters();
  var reviews=reviewFilteredReviews();
  var search=(document.getElementById('reviewSearch')||{}).value||'';
  setText('reviewCount',(search.trim()||reviewFilter!=='all')?(reviews.length+'/'+stepRunReviews.length):stepRunReviews.length+' 条');
  if(selectedStepRunReviewID&&!stepRunReviewByID(selectedStepRunReviewID))selectedStepRunReviewID='';
  host.innerHTML='';
  if(!reviews.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent=stepRunReviews.length?'没有匹配的步骤复盘':'暂无步骤复盘';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<reviews.length&&i<24;i++){
    host.appendChild(runReviewRow(reviews[i]||{}));
  }
}

function renderReviewFilters(){
  var host=document.getElementById('reviewFilters');if(!host)return;
  var counts={all:stepRunReviews.length,running:0,complete:0,failed:0,canceled:0,changed:0,tested:0};
  for(var i=0;i<stepRunReviews.length;i++){
    var review=stepRunReviews[i]||{};
    var status=String(review.status||'').toLowerCase();
    if(status==='complete'||status==='completed')counts.complete++;
    else if(status==='failed')counts.failed++;
    else if(status==='canceled'||status==='cancelled')counts.canceled++;
    else if(status==='running')counts.running++;
    if(review.files&&review.files.length)counts.changed++;
    if(review.tests&&review.tests.length)counts.tested++;
  }
  var order=['all','running','complete','failed','canceled','changed','tested'];
  host.innerHTML='';
  for(var j=0;j<order.length;j++){
    var key=order[j];
    var b=document.createElement('button');
    b.className='review-filter'+(reviewFilter===key?' active':'');
    b.type='button';
    b.textContent=reviewFilterLabel(key)+' '+(counts[key]||0);
    b.onclick=(function(v){return function(){reviewFilter=v;renderRunReviews();};})(key);
    host.appendChild(b);
  }
}

function reviewFilteredReviews(){
  var q=((document.getElementById('reviewSearch')||{}).value||'').toLowerCase().trim();
  var out=[];
  for(var i=0;i<stepRunReviews.length;i++){
    var review=stepRunReviews[i]||{};
    if(!reviewMatchesFilter(review,reviewFilter))continue;
    if(q&&reviewSearchText(review).indexOf(q)<0)continue;
    out.push(review);
  }
  return out;
}

function reviewMatchesFilter(review,filter){
  filter=String(filter||'all');
  if(filter==='all')return true;
  var status=String((review&&review.status)||'').toLowerCase();
  if(filter==='complete')return status==='complete'||status==='completed';
  if(filter==='canceled')return status==='canceled'||status==='cancelled';
  if(filter==='changed')return !!(review&&review.files&&review.files.length);
  if(filter==='tested')return !!(review&&review.tests&&review.tests.length);
  return status===filter;
}

function reviewSearchText(review){
  review=review||{};
  var bits=[review.title,review.status,review.goal_id,review.step_id,review.error];
  var files=review.files||[];
  for(var i=0;i<files.length;i++)bits.push(files[i].file,files[i].kind,files[i].summary);
  var tests=review.tests||[];
  for(var j=0;j<tests.length;j++)bits.push(tests[j].command,tests[j].status,(tests[j].failures||[]).join(' '));
  return bits.join(' ').toLowerCase();
}

function runReviewRow(review){
  var row=document.createElement('div');
  var expanded=String(review.id||'')===expandedStepRunReviewID;
  row.className='review-row'+(String(review.id||'')===selectedStepRunReviewID?' active':'')+(expanded?' expanded':'');
  row.onclick=function(){activateRunReview(review.id||review);};
  var top=document.createElement('div');
  top.className='review-top';
  var state=document.createElement('span');
  state.className='step-state '+String(review.status||'running');
  state.textContent=statusLabel(review.status||'running');
  top.appendChild(state);
  var title=document.createElement('div');
  title.className='review-title';
  title.textContent=review.title||'步骤复盘';
  title.title=title.textContent;
  top.appendChild(title);
  row.appendChild(top);
  var meta=document.createElement('div');
  meta.className='review-meta';
  meta.textContent=stepRunReviewMeta(review);
  meta.title=meta.textContent;
  row.appendChild(meta);
  var detail=document.createElement('div');
  detail.className='review-detail';
  detail.textContent=stepRunReviewText(review);
  row.appendChild(detail);
  var actions=runReviewActions(review);
  if(actions)row.appendChild(actions);
  if(expanded)row.appendChild(runReviewExpandedDetail(review));
  var suggestions=stepRunSuggestionBar(review);
  if(suggestions)row.appendChild(suggestions);
  return row;
}

function stepRunReviewMeta(review){
  review=review||{};
  var parts=[formatClock(review.ended_at||review.started_at||Date.now())];
  if(review.goal_id)parts.push('Goal '+shortGoalID(review.goal_id));
  if(review.step_id)parts.push('Step '+String(review.step_id).substring(0,8));
  return parts.join(' / ');
}

function activateRunReview(reviewOrID){
  var review=typeof reviewOrID==='object'?reviewOrID:stepRunReviewByID(reviewOrID);
  if(!review)return;
  selectedStepRunReviewID=String(review.id||'');
  if(expandedStepRunReviewID&&!stepRunReviewByID(expandedStepRunReviewID))expandedStepRunReviewID='';
  var goal=findStepRunGoal(review);
  if(goal)activeGoal=goal;
  renderGoals();renderSteps();renderRunReviews();renderGoalStrip();
  setInfo('已定位复盘：'+(review.title||'步骤'));
}

function runReviewActions(review){
  var bar=document.createElement('div');
  bar.className='review-actions';
  var expand=document.createElement('button');
  expand.className='step-action';
  expand.type='button';
  expand.textContent=String(review.id||'')===expandedStepRunReviewID?'收起详情':'展开详情';
  expand.onclick=function(e){if(e)e.stopPropagation();toggleRunReviewDetail(review);};
  bar.appendChild(expand);
  var draft=document.createElement('button');
  draft.className='step-action';
  draft.type='button';
  draft.textContent='下一步草稿';
  draft.onclick=function(e){if(e)e.stopPropagation();draftRunReviewNextStep(review);};
  bar.appendChild(draft);
  var locate=document.createElement('button');
  locate.className='step-action';
  locate.textContent='定位步骤';
  locate.onclick=function(e){if(e)e.stopPropagation();activateRunReview(review);openInspectorPanel('goal');};
  bar.appendChild(locate);
  var actions=stepRunReviewActions(review);
  if(actions){
    while(actions.firstChild)bar.appendChild(actions.firstChild);
  }
  return bar;
}

function toggleRunReviewDetail(review){
  var id=String((review&&review.id)||'');
  expandedStepRunReviewID=expandedStepRunReviewID===id?'':id;
  if(id)selectedStepRunReviewID=id;
  renderRunReviews();
}

function runReviewExpandedDetail(review){
  review=review||{};
  var box=document.createElement('div');
  box.className='review-expanded';
  box.appendChild(reviewDetailSection('摘要',[formatRunReviewSummary(review)]));
  var fileLines=(review.files||[]).map(function(file){
    file=file||{};
    return (file.file||'未命名文件')+(file.kind?' / '+file.kind:'')+(file.summary?'：'+file.summary:'');
  });
  box.appendChild(reviewDetailSection('变更文件',fileLines.length?fileLines:['暂无文件变更摘要']));
  var testLines=(review.tests||[]).map(function(test){return reviewTestSummaryLine(test||{});});
  box.appendChild(reviewDetailSection('测试结果',testLines.length?testLines:['暂无测试摘要']));
  if(review.error)box.appendChild(reviewDetailSection('失败原因',[review.error]));
  return box;
}

function reviewDetailSection(title,lines){
  var sec=document.createElement('div');
  sec.className='review-detail-section';
  var hd=document.createElement('div');
  hd.className='review-detail-title';
  hd.textContent=title;
  sec.appendChild(hd);
  lines=lines&&lines.length?lines:['暂无'];
  for(var i=0;i<lines.length;i++){
    var line=document.createElement('div');
    line.className='review-detail-line'+(String(lines[i]||'').indexOf('暂无')===0?' muted':'');
    line.textContent=String(lines[i]||'');
    sec.appendChild(line);
  }
  return sec;
}

function stepRunSuggestions(review){
  review=review||{};
  var status=String(review.status||'').toLowerCase();
  var out=[];
  if(status==='failed'||status==='canceled')out.push(['retry','重试失败步骤']);
  out.push(['continue','继续下一个步骤']);
  if(!review.tests||!review.tests.length)out.push(['tests','补充测试']);
  if(review.files&&review.files.length)out.push(['review','做代码审查']);
  if(status==='complete'||status==='completed'||(review.files&&review.files.length))out.push(['docs','更新文档']);
  return out;
}

function stepRunSuggestionBar(review){
  var list=stepRunSuggestions(review);
  if(!list.length)return null;
  var bar=document.createElement('div');
  bar.className='step-review-suggestions';
  for(var i=0;i<list.length;i++){
    var item=list[i];
    var b=document.createElement('button');
    b.className='suggestion-chip';
    b.type='button';
    b.textContent=item[1];
    b.onclick=(function(kind,label){return function(e){if(e)e.stopPropagation();applyStepRunSuggestion(kind,review,label);};})(item[0],item[1]);
    bar.appendChild(b);
  }
  return bar;
}

function applyStepRunSuggestion(kind,review,label){
  review=review||{};
  kind=String(kind||'');
  if(review.id)activateRunReview(review);
  if(kind==='retry'){
    var step=findStepRunStep(review);
    if(step&&review.step_id){prepareGoalStepRun(review.step_id);return;}
  }
  if(kind==='continue'){
    var next=nextStepAfterReview(review);
    if(next&&next.id){prepareGoalStepRun(next.id);return;}
  }
  fillReviewSuggestion(stepRunSuggestionPrompt(kind,review),label||'建议');
}

function nextStepAfterReview(review){
  var goal=findStepRunGoal(review)||currentGoalForSteps();
  var steps=goal&&Array.isArray(goal.steps)?goal.steps:[];
  var seen=false;
  var fallback=null;
  for(var i=0;i<steps.length;i++){
    var step=steps[i]||{};
    var status=String(step.status||'pending').toLowerCase();
    var runnable=status==='pending'||status==='retrying'||status==='failed';
    if(String(step.id||'')===String((review&&review.step_id)||'')){seen=true;continue;}
    if(runnable&&seen)return step;
    if(runnable&&!fallback)fallback=step;
  }
  return fallback;
}

function stepRunSuggestionPrompt(kind,review){
  review=review||{};
  var goal=findStepRunGoal(review)||{};
  var step=findStepRunStep(review)||{};
  var files=(review.files||[]).map(function(f){return f.file||'';}).filter(Boolean).slice(0,6);
  var tests=(review.tests||[]).map(function(t){return (t.command||'测试')+' / '+statusLabel(t.status||'unknown');}).slice(0,3);
  var lines=[];
  if(kind==='tests')lines.push('请为这个步骤补充或运行相关测试：');
  else if(kind==='review')lines.push('/review');
  else if(kind==='docs')lines.push('请根据这个步骤的执行结果更新开发记录和相关文档：');
  else lines.push('请继续处理这个步骤复盘后的后续工作：');
  lines.push('', 'Goal：'+(goal.description||review.goal_id||'未命名 Goal'), '步骤：'+(step.title||review.title||'未命名步骤'), '复盘状态：'+statusLabel(review.status||'unknown'));
  if(files.length)lines.push('相关文件：'+files.join(', '));
  if(tests.length)lines.push('已有测试：'+tests.join('；'));
  if(review.error)lines.push('错误摘要：'+review.error);
  if(kind==='tests')lines.push('', '要求：补齐关键回归覆盖，运行相关测试，并把结果记录到开发记录。');
  else if(kind==='review')lines.push('', '请重点审查这些变更的行为风险、测试缺口和可维护性问题。');
  else if(kind==='docs')lines.push('', '要求：只记录安全元数据，不写入任何 API Key、Token 或私密值。');
  else lines.push('', '要求：先确认下一步，再按项目现有流程执行并自审。');
  return lines.join('\n');
}

function runReviewNextActionLabel(review){
  review=review||{};
  var status=String(review.status||'').toLowerCase();
  if(status==='failed')return '先定位失败原因，修复后补充验证。';
  if(status==='canceled'||status==='cancelled')return '确认中断原因，必要时重新执行该步骤。';
  if(!review.tests||!review.tests.length)return '补充或运行相关测试。';
  if(review.files&&review.files.length)return '做一次代码审查并更新开发记录。';
  return '继续推进下一个待执行步骤。';
}

function runReviewNextStepPrompt(review){
  review=sanitizeStepRunReview(review||{});
  var status=String(review.status||'').toLowerCase();
  var lines=[];
  if(status==='failed')lines.push('请根据这次步骤复盘定位并修复失败：');
  else if(status==='canceled'||status==='cancelled')lines.push('请根据这次步骤复盘确认中断原因，并继续推进：');
  else lines.push('请根据这次步骤复盘继续推进下一步：');
  lines.push('', formatRunReviewMarkdown(review));
  lines.push('', '要求：先自审风险，再运行相关验证，最后更新开发记录；不要写入任何 API Key、token 或私密值。');
  return lines.join('\n');
}

function draftRunReviewNextStep(review){
  fillReviewSuggestion(runReviewNextStepPrompt(review),'下一步草稿');
}

function fillReviewSuggestion(text,label){
  if(!I||!text||exited)return;
  var existing=I.value.trim();
  var appended=!!(existing&&existing!==text);
  if(appended)text=existing+'\n\n---\n'+text;
  I.value=text;
  setDraftSource('建议草稿',label||'建议','来自复盘/变更/验证面板，只填入输入框。',appended);
  I.focus();
  setInfo('已填入建议：'+(label||'建议'));
}

function stepActionBar(step){
  var bar=document.createElement('div');
  bar.className='step-actions';
  var status=String(step.status||'pending');
  var actions=[];
  actions.push(['execute','执行']);
  if(status==='pending'||status==='retrying')actions.push(['start','开始']);
  if(status==='running'||status==='retrying')actions.push(['done','完成'],['fail','失败']);
  if(status==='pending'||status==='failed')actions.push(['skip','跳过']);
  if(status==='failed')actions.push(['retry','重试']);
  if(!actions.length)return null;
  for(var i=0;i<actions.length;i++){
    var action=actions[i][0],label=actions[i][1];
    var b=document.createElement('button');
    b.className='step-action';
    b.textContent=label;
    b.onclick=(function(a,id){return function(){
      if(a==='execute')prepareGoalStepRun(id);
      else if(a==='fail'||a==='skip')openStepDetail(a,id);
      else updateGoalStep(a,id,'');
    };})(action,step.id);
    bar.appendChild(b);
  }
  return bar;
}

function goalStepByID(stepID){
  var steps=displaySteps();
  stepID=String(stepID||'');
  for(var i=0;i<steps.length;i++){
    if(String((steps[i]&&steps[i].id)||'')===stepID)return steps[i];
  }
  return null;
}

function goalStepRunPrompt(step,goal){
  step=step||{};
  goal=goal||currentGoalForSteps()||{};
  var lines=[
    '请继续执行当前 Goal 的这个步骤：',
    '',
    'Goal：'+(goal.description||goal.id||'未命名 Goal'),
    '步骤：'+(step.title||'未命名步骤')
  ];
  if(step.detail)lines.push('补充信息：'+step.detail);
  lines.push('', '要求：', '- 先确认这一步需要改哪些文件或验证哪些行为。', '- 按项目现有风格完成最小必要改动。', '- 执行相关测试或冒烟检查。', '- 完成后更新开发记录并报告结果。');
  return lines.join('\n');
}

function prepareGoalStepRun(stepID){
  var goal=currentGoalForSteps();
  var step=goalStepByID(stepID);
  if(!goal||!goal.id){setInfo('暂无可执行步骤的活跃 Goal');return;}
  if(!step){setInfo('找不到这个步骤');return;}
  pendingGoalStepRun={goal_id:goal.id,step_id:step.id,title:step.title||'步骤',source:'goal_step'};
  fillGoalStepPrompt(goalStepRunPrompt(step,goal),step);
}

function fillGoalStepPrompt(text,step){
  if(!I||!text||exited)return;
  var existing=I.value.trim();
  var appended=!!(existing&&existing!==text);
  if(appended)text=existing+'\n\n---\n'+text;
  I.value=text;
  setDraftSource('Goal 步骤',(step&&step.title)||'步骤','来自 Goal 步骤执行入口，只填入输入框。',appended);
  I.focus();
  setInfo('已填入步骤执行：'+((step&&step.title)||'步骤'));
}

function beginStepRunReview(stepRun,requestID){
  if(!stepRun||!stepRun.goal_id||!stepRun.step_id)return null;
  var now=Date.now();
  var review={
    id:'step_run_'+(++stepRunSeq),
    request_id:String(requestID||''),
    goal_id:String(stepRun.goal_id||''),
    step_id:String(stepRun.step_id||''),
    title:String(stepRun.title||'步骤'),
    status:'running',
    started_at:now,
    ended_at:0,
    files:[],
    tests:[],
    error:''
  };
  stepRunReviews.unshift(review);
  if(stepRunReviews.length>24)stepRunReviews=stepRunReviews.slice(0,24);
  selectedStepRunReviewID=review.id;
  currentGoalStepRun={goal_id:review.goal_id,step_id:review.step_id,title:review.title,source:stepRun.source||'goal_step',request_id:review.request_id,review_id:review.id};
  persistStepRunReviews();
  renderSteps();
  renderRunReviews();
  return review;
}

function currentStepRunReview(){
  if(!currentGoalStepRun)return null;
  var reviewID=String(currentGoalStepRun.review_id||'');
  for(var i=0;i<stepRunReviews.length;i++){
    var review=stepRunReviews[i]||{};
    if(reviewID&&String(review.id||'')===reviewID)return review;
  }
  for(var j=0;j<stepRunReviews.length;j++){
    var r=stepRunReviews[j]||{};
    if(String(r.goal_id||'')===String(currentGoalStepRun.goal_id||'')&&String(r.step_id||'')===String(currentGoalStepRun.step_id||''))return r;
  }
  return null;
}

function finishCurrentStepRunReview(status,error){
  var review=currentStepRunReview();
  if(review){
    if(status)review.status=status;
    else if(review.status==='running')review.status='complete';
    if(error)review.error=String(error).substring(0,180);
    review.ended_at=Date.now();
  }
  currentGoalStepRun=null;
  persistStepRunReviews();
  renderSteps();
  renderRunReviews();
}

function failPendingStepRunReview(stepRun,error){
  if(!stepRun)return;
  var review=beginStepRunReview(stepRun,'');
  if(review){
    review.status='failed';
    review.error=String(error||'启动失败').substring(0,180);
    review.ended_at=Date.now();
  }
  currentGoalStepRun=null;
  pendingGoalStepRun=null;
  persistStepRunReviews();
  renderSteps();
  renderRunReviews();
}

function attachChangeToCurrentStepRun(change){
  var review=currentStepRunReview();
  if(!review||!change||!change.file)return;
  var files=review.files||[];
  for(var i=0;i<files.length;i++){
    if(files[i].file===change.file){files.splice(i,1);break;}
  }
  files.unshift({file:change.file,kind:change.kind,summary:change.summary,callId:change.callId,time:change.time});
  review.files=files.slice(0,8);
  persistStepRunReviews();
  renderSteps();
  renderRunReviews();
}

function attachTestToCurrentStepRun(test){
  var review=currentStepRunReview();
  if(!review||!test)return;
  var tests=review.tests||[];
  tests.unshift({command:test.command,status:test.status,packages:test.packages||[],failures:test.failures||[],callId:test.callId,time:test.time});
  review.tests=tests.slice(0,4);
  persistStepRunReviews();
  renderSteps();
  renderRunReviews();
}

function updateCurrentStepRunFromGoal(goal){
  var review=currentStepRunReview();
  if(!review||!goal||String(goal.id||'')!==String(review.goal_id||''))return;
  var steps=goal.steps||[];
  for(var i=0;i<steps.length;i++){
    var step=steps[i]||{};
    if(String(step.id||'')!==String(review.step_id||''))continue;
    var status=String(step.status||'');
    if(status==='complete'||status==='completed')review.status='complete';
    else if(status==='failed')review.status='failed';
    else if(status==='running'||status==='retrying')review.status='running';
    var err=String(step.last_error||step.detail||'');
    if(err&&review.status==='failed')review.error=err.substring(0,180);
    persistStepRunReviews();
    renderRunReviews();
    return;
  }
}

function stepDetailEditorEl(step){
  var wrap=document.createElement('div');
  wrap.className='step-detail-editor';
  var action=stepDetailEditor&&stepDetailEditor.action==='skip'?'skip':'fail';
  var label=document.createElement('div');
  label.className='step-detail-label';
  label.textContent=action==='fail'?'失败原因':'跳过原因';
  wrap.appendChild(label);
  var input=document.createElement('textarea');
  input.className='step-detail-input';
  input.id='stepDetailInput';
  input.placeholder=action==='fail'?'哪里失败了？':'为什么跳过这一步？';
  input.value=stepDetailEditor&&stepDetailEditor.detail?stepDetailEditor.detail:(step.detail||'');
  input.oninput=function(){if(stepDetailEditor)stepDetailEditor.detail=input.value;};
  input.onkeydown=function(e){
    if(e.key==='Escape')cancelStepDetail();
    if((e.ctrlKey||e.metaKey)&&e.key==='Enter')submitStepDetail();
  };
  wrap.appendChild(input);
  var actions=document.createElement('div');
  actions.className='step-detail-actions';
  var apply=document.createElement('button');
  apply.className='mini primary';
  apply.textContent='应用';
  apply.onclick=submitStepDetail;
  actions.appendChild(apply);
  var cancel=document.createElement('button');
  cancel.className='mini';
  cancel.textContent='取消';
  cancel.onclick=cancelStepDetail;
  actions.appendChild(cancel);
  wrap.appendChild(actions);
  return wrap;
}

function openStepDetail(action,stepID){
  stepDetailEditor={action:action,stepID:String(stepID||''),detail:''};
  renderSteps();
  setTimeout(function(){var el=document.getElementById('stepDetailInput');if(el)el.focus();},0);
}

function cancelStepDetail(){
  stepDetailEditor=null;
  renderSteps();
}

function submitStepDetail(){
  if(!stepDetailEditor)return;
  var input=document.getElementById('stepDetailInput');
  var action=stepDetailEditor.action;
  var stepID=stepDetailEditor.stepID;
  var detail=input?input.value.trim():(stepDetailEditor.detail||'');
  stepDetailEditor=null;
  updateGoalStep(action,stepID,detail);
}

function currentGoalForSteps(){
  var goals=statusData&&statusData.goals?statusData.goals:[];
  if(activeGoal&&activeGoal.id){
    var match=findGoalByID(goals,activeGoal.id);
    return match||activeGoal;
  }
  return findCurrentGoal(goals);
}

function createGoalStep(){
  var goal=currentGoalForSteps();
  if(!goal||!goal.id){setInfo('暂无可添加步骤的活跃 Goal');return;}
  var input=document.getElementById('goalStepInput');
  var title=input?input.value.trim():'';
  if(!title){setInfo('需要填写步骤标题');return;}
  postGoalStep({goal_id:goal.id,action:'add',title:title},function(data){
    if(input)input.value='';
    applyGoalStepResponse(data,'added');
  });
}

function updateGoalStep(action,stepID,detail){
  var goal=currentGoalForSteps();
  if(!goal||!goal.id||!stepID)return;
  detail=detail||'';
  postGoalStep({goal_id:goal.id,step_id:stepID,action:action,detail:detail},function(data){
    applyGoalStepResponse(data,action);
  });
}

function postGoalStep(payload,cb,errCb){
  xhrJSON('POST','/api/goal/step',payload,function(data){
    if(!data||data.ok!==true){addErr('Goal 步骤更新失败');if(errCb)errCb(data);return;}
    if(cb)cb(data);
  });
}

function applyGoalStepResponse(data,label){
  statusData=statusData||{};
  if(data.goals)statusData.goals=data.goals;
  if(activeGoal&&activeGoal.id){
    var match=findGoalByID(statusData.goals||[],activeGoal.id);
    if(match)activeGoal=match;
  }
  var step=data.step||{};
  if(!data.goals)recordStep({id:step.id,status:step.status,title:'步骤 '+statusLabel(label)+': '+(step.title||'步骤'),detail:step.detail||step.last_error||'',attempt:step.attempt||0,timestamp_ms:Date.now()});
  setInfo('Goal 步骤 '+statusLabel(label));
  renderGoals();
  renderSteps();
  renderGoalStrip();
}

function normalizePlanStepTitle(text){
  var s=String(text||'').trim();
  if(!s)return'';
  s=s.replace(/^\s*(?:[-*+]\s+\[[ xX]\]|[-*+]|(?:\d+|[一二三四五六七八九十]+)[\.、\)]|第[一二三四五六七八九十\d]+[步阶段项]?[：:]?)\s*/,'');
  s=s.replace(/^\s*(?:步骤|任务|阶段|计划|事项|Step|Task)\s*(?:\d+|[一二三四五六七八九十]+)?[：:\.\-、)]?\s*/i,'');
  s=s.replace(/\s+/g,' ').trim();
  s=s.replace(/[。；;，,]+$/,'').trim();
  if(s.length>96)s=s.substring(0,96).trim()+'...';
  return s;
}

function planStepTitleKey(text){
  return normalizePlanStepTitle(text).toLowerCase().replace(/[ \t\r\n"'*_~<>()[\]{}。，、：:；;,.!?！？\-]+/g,'');
}

function currentGoalStepTitleKeys(goal){
  var keys={};
  var steps=goal&&Array.isArray(goal.steps)?goal.steps:[];
  for(var i=0;i<steps.length;i++){
    var key=planStepTitleKey(steps[i]&&steps[i].title);
    if(key)keys[key]=true;
  }
  return keys;
}

function candidatePlanStepLines(text){
  var lines=String(text||'').split(/\r?\n/);
  var out=[];
  var inCode=false;
  for(var i=0;i<lines.length;i++){
    var raw=String(lines[i]||'');
    if(raw.trim().indexOf('\x60\x60\x60')===0){inCode=!inCode;continue;}
    if(inCode)continue;
    var line=raw.trim();
    if(!line)continue;
    if(/^#{1,6}\s+/.test(line))continue;
    if(/^[-*+]\s*(?:\[[ xX]\]\s*)?/.test(line)||/^(?:\d+|[一二三四五六七八九十]+)[\.、\)]\s+/.test(line)||/^第[一二三四五六七八九十\d]+[步阶段项]?[：:]\s*/.test(line)||/^(?:步骤|任务|阶段|计划|事项)\s*(?:\d+|[一二三四五六七八九十]+)?[：:\.\-、)]\s+/.test(line)){
      out.push(line);
    }
  }
  return out;
}

function extractPlanSteps(text){
  var lines=candidatePlanStepLines(text);
  var out=[],seen={};
  for(var i=0;i<lines.length;i++){
    var title=normalizePlanStepTitle(lines[i]);
    var key=planStepTitleKey(title);
    if(!title||title.length<4||key.length<4)continue;
    if(/^(完成|通过|暂无|没有|无|ok|done)$/i.test(title))continue;
    if(!seen[key]){
      seen[key]=true;
      out.push(title);
    }
  }
  return out.length>=2?out:[];
}

function planExtractHash(items){
  return items.map(planStepTitleKey).join('|');
}

function planExtractableSteps(text,goal){
  var items=extractPlanSteps(text);
  var existing=currentGoalStepTitleKeys(goal);
  var out=[];
  for(var i=0;i<items.length;i++){
    var key=planStepTitleKey(items[i]);
    if(key&&!existing[key])out.push(items[i]);
  }
  return out;
}

function updatePlanExtractAction(block,text,final){
  if(!block||!block.classList||!block.classList.contains('asst'))return;
  text=String(text!=null?text:(block.dataset.rawText||''));
  var all=extractPlanSteps(text);
  var actions=block.querySelector('.msg-actions');
  if(!final&&!actions)return;
  if(!all.length){
    if(actions)actions.remove();
    return;
  }
  if(!actions){
    actions=document.createElement('div');
    actions.className='msg-actions';
    block.appendChild(actions);
  }
  var btn=actions.querySelector('[data-action="extract-plan-steps"]');
  if(!btn){
    btn=document.createElement('button');
    btn.type='button';
    btn.className='msg-action';
    btn.dataset.action='extract-plan-steps';
    btn.onclick=function(){extractPlanStepsFromBlock(block);};
    actions.appendChild(btn);
  }
  var meta=actions.querySelector('.msg-action-meta');
  if(!meta){
    meta=document.createElement('span');
    meta.className='msg-action-meta';
    actions.appendChild(meta);
  }
  var goal=currentGoalForSteps();
  var available=planExtractableSteps(text,goal);
  block.dataset.planStepHash=planExtractHash(all);
  if(block.dataset.planStepExtracted==='true'){
    btn.textContent='已提取 '+(block.dataset.planStepExtractedCount||0)+' 项';
    btn.className='msg-action done';
    btn.disabled=true;
    meta.textContent='已写入 Goal Steps';
  }else{
    btn.disabled=!final||!available.length;
    btn.className=available.length?'msg-action':'msg-action warn';
    btn.textContent=available.length?'提取步骤 '+available.length:'无新步骤';
    meta.textContent=goal&&goal.id?'写入当前 Goal':'暂无可写入 Goal';
  }
}

function refreshPlanExtractActions(){
  if(!M)return;
  var blocks=M.querySelectorAll('.mb.asst');
  for(var i=0;i<blocks.length;i++){
    updatePlanExtractAction(blocks[i],blocks[i].dataset.rawText||'',true);
  }
}

function extractPlanStepsFromBlock(block){
  if(!block||block.dataset.planStepExtracting==='true')return;
  var goal=currentGoalForSteps();
  if(!goal||!goal.id){setInfo('暂无可写入步骤的活跃 Goal');updatePlanExtractAction(block,block.dataset.rawText||'',true);return;}
  var items=planExtractableSteps(block.dataset.rawText||'',goal);
  if(!items.length){setInfo('没有可提取的新步骤');updatePlanExtractAction(block,block.dataset.rawText||'',true);return;}
  var btn=block.querySelector('[data-action="extract-plan-steps"]');
  var meta=block.querySelector('.msg-action-meta');
  block.dataset.planStepExtracting='true';
  var done=0;
  if(btn){btn.disabled=true;btn.textContent='提取中 0/'+items.length;}
  function next(){
    if(done>=items.length){
      block.dataset.planStepExtracting='false';
      block.dataset.planStepExtracted='true';
      block.dataset.planStepExtractedCount=String(items.length);
      setInfo('已提取 '+items.length+' 个步骤');
      renderGoals();renderSteps();renderRunReviews();renderGoalStrip();refreshPlanExtractActions();
      return;
    }
    var title=items[done];
    postGoalStep({goal_id:goal.id,action:'add',title:title},function(data){
      applyGoalStepResponse(data,'added');
      done++;
      if(btn)btn.textContent='提取中 '+done+'/'+items.length;
      if(meta)meta.textContent=title;
      next();
    },function(){
      block.dataset.planStepExtracting='false';
      setInfo('步骤提取失败，已添加 '+done+' 个步骤');
      updatePlanExtractAction(block,block.dataset.rawText||'',true);
    });
  }
  next();
}

function findGoalByID(goals,id){
  goals=goals||[];id=String(id||'');
  if(!id)return null;
  for(var i=0;i<goals.length;i++){
    if(String((goals[i]&&goals[i].id)||'')===id)return goals[i];
  }
  return null;
}

function recordStep(data){
  if(!data||typeof data!=='object')return;
  var item={
    id:String(data.id||('step_'+(++stepSeq))),
    status:String(data.status||'running'),
    title:String(data.title||'步骤'),
    detail:String(data.detail||data.last_error||''),
    attempt:Number(data.attempt)||0,
    time:Number(data.timestamp_ms)||Date.now()
  };
  planSteps.unshift(item);
  if(planSteps.length>30)planSteps=planSteps.slice(0,30);
  renderSteps();
  renderGoalStrip();
}

function findCurrentGoal(goals){
  goals=goals||[];
  for(var i=0;i<goals.length;i++){
    var s=String((goals[i]&&goals[i].status)||'');
    if(s==='active'||s==='budget_limited')return goals[i];
  }
  for(var j=0;j<goals.length;j++){
    if(String((goals[j]&&goals[j].status)||'')==='paused')return goals[j];
  }
  return null;
}

function goalPlanCard(goal,current){
  goal=goal||{};
  var row=document.createElement('div');
  row.className=current?'plan-card':'goal-row';
  var top=document.createElement('div');
  top.className=current?'plan-top':'goal-title';
  if(current){
    var state=document.createElement('span');
    state.className='plan-state '+String(goal.status||'');
    state.textContent=statusLabel(goal.status||'goal');
    top.appendChild(state);
    var title=document.createElement('div');
    title.className='plan-title';
    title.textContent=goal.description||'未命名 Goal';
    title.title=goal.description||'未命名 Goal';
    top.appendChild(title);
    row.appendChild(top);
    var id=document.createElement('div');
    id.className='plan-id';
    id.textContent=shortGoalID(goal.id)+' / '+(goal.session_id||sid||'-');
    row.appendChild(id);
    var pct=Number(goal.token_progress)||0;
    var progress=document.createElement('div');
    progress.className='plan-progress';
    progress.innerHTML='<span style="width:'+Math.max(0,Math.min(100,pct)).toFixed(1)+'%"></span>';
    row.appendChild(progress);
    var meta=document.createElement('div');
    meta.className='plan-meta';
    meta.textContent=goalProgressText(goal);
    row.appendChild(meta);
    var actions=goalActionBar(goal);
    if(actions)row.appendChild(actions);
    return row;
  }
  top.textContent=goal.description||'未命名 Goal';
  top.title=goal.description||'未命名 Goal';
  row.appendChild(top);
  var meta2=document.createElement('div');
  meta2.className='goal-meta';
  meta2.textContent=statusLabel(goal.status||'unknown')+' / '+shortGoalID(goal.id)+' / '+goalProgressText(goal);
  row.appendChild(meta2);
  var actions2=goalActionBar(goal);
  if(actions2)row.appendChild(actions2);
  return row;
}

function goalActionBar(goal){
  goal=goal||{};
  var id=String(goal.id||'');
  if(!id)return null;
  var bar=document.createElement('div');
  bar.className='goal-actions';
  var inspect=document.createElement('button');
  inspect.className='mini';
  inspect.textContent='查看';
  inspect.onclick=function(e){if(e)e.stopPropagation();activeGoal=goal;renderGoals();renderSteps();renderRunReviews();renderGoalStrip();};
  bar.appendChild(inspect);
  var status=String(goal.status||'').toLowerCase();
  if(status==='paused'||status==='budget_limited'){
    var resume=document.createElement('button');
    resume.className='mini primary';
    resume.textContent='继续';
    resume.onclick=function(e){if(e)e.stopPropagation();fillCmd('/goal resume '+id);};
    bar.appendChild(resume);
  }
  var canQueue=status==='active'||status==='paused'||status==='budget_limited';
  if(canQueue&&String(goal.token_progress||'0')!=='100'){
    var enq=document.createElement('button');
    enq.className='mini';
    enq.textContent='加入队列';
    enq.title='暂停并加入后台调度队列';
    enq.onclick=(function(gid){return function(e){if(e)e.stopPropagation();
      if(status==='active')xhrJSON('POST','/api/goal/step',JSON.stringify({goal_id:gid,action:'pause'}),function(){});
      xhrJSON('POST','/api/goal/scheduler',JSON.stringify({action:'enqueue',goal_id:gid}),function(resp){
        if(resp&&resp.ok){refreshStatus();}
      });
    };})(id);
    bar.appendChild(enq);
  }
  return bar;
}

function goalQueueRow(goal){
  goal=goal||{};
  var row=document.createElement('div');
  row.className='goal-row';
  var title=document.createElement('div');
  title.className='goal-title';
  title.textContent=goal.description||'排队中的 Goal';
  row.appendChild(title);
  var meta=document.createElement('div');
  meta.className='goal-meta';
  meta.textContent='排队中 / '+statusLabel(goal.status||'unknown')+' / '+shortGoalID(goal.id);
  row.appendChild(meta);
  return row;
}

function goalProgressText(goal){
  var pct=Number(goal.token_progress)||0;
  var count=Number(goal.token_count)||0;
  var budget=Number(goal.token_budget)||0;
  var parts=[pct.toFixed(1)+'%'];
  if(budget>0)parts.push(count+'/'+budget+' tok');
  if(goal.has_checkpoint)parts.push('checkpoint '+(goal.checkpoint_token||0));
  if(goal.last_active_at)parts.push('活跃于 '+formatTimeValue(goal.last_active_at));
  return parts.join(' / ');
}

function shortGoalID(id){
  id=String(id||'-');
  return id.length>8?id.substring(0,8):id;
}

function formatTimeValue(v){
  if(!v)return'-';
  var d=new Date(v);
  if(isNaN(d.getTime()))return String(v);
  return formatClock(d.getTime());
}

function renderQuickActions(){
  var host=document.getElementById('taskLauncher');if(!host)return;
  var existing=host.querySelectorAll('.starter-chip.quick-cmd');
  for(var e=0;e<existing.length;e++)existing[e].remove();
  var cmds=statusData&&statusData.commands?statusData.commands:[];
  var map={};
  for(var i=0;i<cmds.length;i++){map[cmds[i].name]=cmds[i];}
  var list=preferredCommands();
  var shown=0;
  for(var j=0;j<list.length;j++){
    var cmd=map[list[j]];
    if(!cmd)continue;
    var b=document.createElement('button');
    b.className='starter-chip quick-cmd';
    b.textContent=cmd.name;
    b.title=cmd.description||cmd.name;
    b.onclick=(function(v){return function(){fillCmd(v);};})(cmd.name);
    host.appendChild(b);
    shown++;
  }
}

function openSessionList(){
  if(isNarrowLayout()){
    setMobileView('sessions');
  }else{
    var search=document.getElementById('sessionSearch');
    if(search){search.focus();search.select();}
    scrollActiveSessionIntoView();
    setInfo('左侧是会话列表，可搜索或切换');
  }
  clearSessionConfirm=false;
  renderSessionBar();
}

function resetClearSessionConfirm(){
  clearSessionConfirm=false;
  if(clearSessionTimer){clearTimeout(clearSessionTimer);clearSessionTimer=null;}
  renderSessionBar();
}

function requestClearCurrentSession(){
  if(running||exited)return;
  var s=curS();
  var local=M?M.querySelectorAll('.mb').length:sessionMsgCount(s);
  var remote=serverMsgCount(sid);
  if(!local&&!remote){setInfo('当前会话已经是空的');renderSessionBar();return;}
  if(!clearSessionConfirm){
    clearSessionConfirm=true;
    if(clearSessionTimer)clearTimeout(clearSessionTimer);
    clearSessionTimer=setTimeout(resetClearSessionConfirm,5000);
    setInfo('再次点击确认清空当前会话');
    renderSessionBar();
    return;
  }
  resetClearSessionConfirm();
  var btn=document.getElementById('sessionClearBtn');
  if(btn)btn.dataset.busy='1';
  setR(true);
  setInfo('正在清空当前会话...');
  var x=new XMLHttpRequest();x.open('POST','/api/start',true);x.setRequestHeader('Content-Type','application/json');
  x.onload=function(){
    if(btn)delete btn.dataset.busy;
    if(x.status!==200){setConnectionState('error','HTTP '+x.status);addErr('清空会话失败：HTTP '+x.status);setR(false);renderSessionBar();return;}
    try{var r=JSON.parse(x.responseText);if(r.session_id&&r.session_id!==sid)sid=r.session_id;if(r.request_id)startPoll(r.request_id);setInfo('正在清空当前会话...');}
    catch(e){addErr('清空会话响应解析失败');setR(false);renderSessionBar();}
  };
  x.onerror=function(){if(btn)delete btn.dataset.busy;setConnectionState('offline','离线');addErr('清空会话失败：网络错误');setR(false);renderSessionBar();};
  x.send(JSON.stringify({message:'/clear',session_id:sid}));
}

function shouldCompactQuickbar(){return false;}
function updateQuickbarState(){}
function shouldCompactStarter(){
  var s=curS();
  var hasChat=M&&M.querySelector('.mb');
  return !!(hasChat||(s&&sessionMsgCount(s)>0)||serverMsgCount(sid)>0);
}

function updateStarterState(){
  var host=document.getElementById('taskLauncher');if(!host)return;
  host.classList.toggle('compact',shouldCompactStarter());
}

function toggleQuickbar(){}
function renderCommands(){
  var host=document.getElementById('cmdList');if(!host)return;
  var cmds=statusData&&statusData.commands?statusData.commands:[];
  var searchEl=document.getElementById('cmdSearch');
  var q=searchEl?searchEl.value.toLowerCase().trim():'';
  var filtered=[];
  for(var f=0;f<cmds.length;f++){
    var item=cmds[f]||{};
    var cat=(item.category||'general').toString();
    if(cmdFilter!=='all'&&cat!==cmdFilter)continue;
    if(q){
      var hay=[item.name,item.description,item.type,item.category,item.argument_hint,item.when_to_use].join(' ').toLowerCase();
      if(hay.indexOf(q)<0)continue;
    }
    filtered.push(item);
  }
  setText('cmdCount',filtered.length+'/'+cmds.length);
  host.innerHTML='';
  if(!filtered.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent=cmds.length?'没有匹配当前筛选的命令':'暂无加载的命令';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<filtered.length;i++){
    var cmd=filtered[i]||{};
    var row=document.createElement('div');
    row.className='cmd-row';

    var top=document.createElement('div');
    top.className='cmd-top';
    var name=document.createElement('div');
    name.className='cmd-name';
    name.textContent=cmd.name||'';
    top.appendChild(name);

    var type=document.createElement('div');
    type.className='cmd-type';
    type.textContent=commandTypeLabel(cmd.type||'');
    top.appendChild(type);
    var cat=document.createElement('div');
    cat.className='cmd-cat';
    cat.textContent=commandCategoryLabel(cmd.category||'general');
    top.appendChild(cat);
    row.appendChild(top);

    if(cmd.description){
      var desc=document.createElement('div');
      desc.className='cmd-desc';
      desc.textContent=cmd.description;
      row.appendChild(desc);
    }
    if(cmd.argument_hint){
      var hint=document.createElement('div');
      hint.className='cmd-desc';
      hint.textContent='参数：'+cmd.argument_hint;
      row.appendChild(hint);
    }
    if(cmd.when_to_use){
      var usage=document.createElement('div');
      usage.className='cmd-desc';
      usage.textContent=cmd.when_to_use;
      row.appendChild(usage);
    }

    var actions=document.createElement('div');
    actions.className='cmd-actions';
    var fillBtn=document.createElement('button');
    fillBtn.className='mini';
    fillBtn.textContent='填入';
    fillBtn.onclick=(function(v){return function(){fillCmd(v);};})(cmd.name||'');
    actions.appendChild(fillBtn);

    var runBtn=document.createElement('button');
    runBtn.className='mini primary';
    runBtn.textContent='准备';
    runBtn.onclick=(function(v){return function(){runCmd(v);};})(cmd.name||'');
    actions.appendChild(runBtn);

    row.appendChild(actions);
    host.appendChild(row);
  }
}
function renderCommandTabs(){
  var host=document.getElementById('cmdTabs');if(!host)return;
  var cmds=statusData&&statusData.commands?statusData.commands:[];
  var cats={all:cmds.length};
  for(var i=0;i<cmds.length;i++){
    var c=(cmds[i].category||'general').toString();
    cats[c]=(cats[c]||0)+1;
  }
  var order=['all','general','code','debug','system','git'];
  host.innerHTML='';
  for(var j=0;j<order.length;j++){
    var name=order[j];
    if(cats[name]==null)continue;
    var b=document.createElement('button');
    b.className='cmd-tab'+(cmdFilter===name?' active':'');
    b.textContent=commandCategoryLabel(name)+' '+cats[name];
    b.onclick=(function(v){return function(){cmdFilter=v;renderCommandTabs();renderCommands();};})(name);
    host.appendChild(b);
  }
}
function fillCmd(text){
  if(!I||!text||exited)return;
  I.value=text;
  setDraftSource(text.charAt(0)==='/'?'命令':'手动草稿',text,'检查后点击发送，不会自动执行。',false);
  I.focus();
  setInfo('已准备 '+text);
}
function runCmd(text){if(!text||exited)return;fillCmd(text);setInfo('已准备命令，确认后发送');}

function loadS(){
  xhrJSON('GET','/api/sessions',null,function(data){
    sess={};serverSessions={};
    if(data&&data.length){
      for(var i=0;i<data.length;i++){
        var item=data[i]||{};
        var id=String(item.id||'');
        if(!id)continue;
        sess[id]={id:id,title:item.title||id,msgs:[],count:item.count||0,updated_at:item.updated_at||0};
        serverSessions[id]=item.count||0;
      }
    }
    if(Object.keys(sess).length){
      sid=Object.keys(sess)[0];
      renderSL();
      loadSession(sid);
      return;
    }
    createRemoteSession();
  });
}
function saveS(){}
function curS(){return sess[sid]||null;}
function createRemoteSession(){
  resetClearSessionConfirm();
  xhrJSON('POST','/api/session/new',{title:'Web '+new Date().toLocaleTimeString()},function(data){
    if(!data||!data.id){addErr('创建会话失败');return;}
    var id=String(data.id);
    sess[id]={id:id,title:data.title||id,msgs:[],count:data.count||0,updated_at:data.updated_at||0};
    serverSessions[id]=data.count||0;
    sid=id;renderSL();restoreC();renderRuntime();if(I)I.focus();
  });
}
function loadSession(id){
  if(!id)return;
  xhrJSON('GET','/api/session?id='+encodeURIComponent(id),null,function(data){
    if(!data||!data.id){restoreC();return;}
    var msgs=[];
    if(data.messages){
      for(var i=0;i<data.messages.length;i++){
        var m=data.messages[i]||{};
        var role=m.role==='assistant'||m.role==='system'||m.role==='tool'?'assistant':'user';
        msgs.push({role:role,content:m.content||''});
      }
    }
    sess[data.id]={id:data.id,title:data.title||data.id,msgs:msgs,count:data.count||msgs.length,updated_at:data.updated_at||0};
    serverSessions[data.id]=data.count||msgs.length;
    sid=data.id;restoreC();renderSL();renderRuntime();
  });
}
function restoreC(){
  draftSource=null;commandIntentConfirmed=false;renderDraftSource();updateComposerIntent();
  toolCards={};changes=[];testSummaries=[];planSteps=[];changeSeq=0;stepSeq=0;activeGoal=null;stepDetailEditor=null;pendingGoalStepRun=null;currentGoalStepRun=null;stepRunReviews=[];stepRunSeq=0;selectedStepRunReviewID='';expandedStepRunReviewID='';loadStepRunReviews();renderChanges();renderTests();renderGoals();renderSteps();renderRunReviews();renderGoalStrip();
  M.innerHTML='';var s=curS();
  if(s&&s.msgs&&s.msgs.length){for(var i=0;i<s.msgs.length;i++){var m=s.msgs[i];if(m.role==='user')addBlk('user',m.content);else if(m.role==='assistant')addBlk('assistant',m.content);else if(m.role==='turn')addTB(m.content);}}
  else{showWelcome();}
  sd(true);updateQuickbarState();updateStarterState();renderRuntime();
}
function persistC(){
  var s=curS();if(!s)return;s.msgs=[];var ch=M.children;
  for(var i=0;i<ch.length;i++){var el=ch[i];
    if(el.classList.contains('mb')){var c=el.querySelector('.ct');var t=c?c.textContent:'';
      if(el.classList.contains('user'))s.msgs.push({role:'user',content:t});else s.msgs.push({role:'assistant',content:el.dataset.rawText||t});}
    else if(el.classList.contains('tb'))s.msgs.push({role:'turn',content:el.textContent.trim()});}
  renderSL();renderRuntime();
}
function renderSL(){
  var L=document.getElementById('sList');if(!L)return;L.innerHTML='';
  var keys=Object.keys(sess).sort(function(a,b){return (sess[b].updated_at||0)-(sess[a].updated_at||0);});
  for(var n=0;n<keys.length;n++){
    var k=keys[n];
    var s=sess[k];
    var searchEl=document.getElementById('sessionSearch');
    var q=searchEl?searchEl.value.toLowerCase().trim():'';
    if(q&&[(s.title||''),s.id].join(' ').toLowerCase().indexOf(q)<0)continue;
    var localCount=sessionMsgCount(s);
    var remoteCount=serverMsgCount(s.id);
    var d=document.createElement('div');
    d.className='si'+(s.id===sid?' active':'');
    var title=esc(s.title||s.id);
    var updated=s.updated_at?formatTimeValue(s.updated_at):'-';
    var active=s.id===sid?'<span class="si-pill">当前</span>':'';
    d.innerHTML='<div class="si-main"><span class="si-title">'+title+'</span>'+active+'</div><div class="si-meta">'+localCount+'/'+remoteCount+' 条消息 / '+esc(updated)+'</div>';
    d.title=s.title||s.id;
    d.onclick=(function(id){return function(){switchS(id)}})(s.id);
    L.appendChild(d);
  }
  setText('sessCount',keys.length);
  scrollActiveSessionIntoView();
}
function scrollActiveSessionIntoView(){
  var L=document.getElementById('sList');if(!L)return;
  var active=L.querySelector('.si.active');if(!active)return;
  var listTop=L.scrollTop;
  var listBottom=listTop+L.clientHeight;
  var itemTop=active.offsetTop;
  var itemBottom=itemTop+active.offsetHeight;
  if(itemTop<listTop+8||itemBottom>listBottom-8){
    active.scrollIntoView({block:'nearest'});
  }
}
function clearSessionSearch(){
  var el=document.getElementById('sessionSearch');if(el)el.value='';
  var rec=document.getElementById('sessionRecs');if(rec)rec.innerHTML='';
  renderSL();
}
function recommendSessions(){
  var el=document.getElementById('sessionSearch');
  var q=el?el.value.trim():'';
  xhrJSON('GET','/api/session/recommend?q='+encodeURIComponent(q)+'&current_session_id='+encodeURIComponent(sid)+'&limit=5',null,function(data){
    renderSessionRecommendations(data||[]);
  });
}
function renderSessionRecommendations(list){
  var host=document.getElementById('sessionRecs');if(!host)return;
  host.innerHTML='';
  if(!list.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无推荐';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<list.length;i++){
    var rec=list[i]||{};
    var row=document.createElement('div');
    row.className='rec-row';
    row.onclick=(function(id){return function(){switchS(id);};})(String(rec.id||''));
    var title=document.createElement('div');
    title.className='rec-title';
    title.textContent=rec.title||rec.id||'-';
    row.appendChild(title);
    var meta=document.createElement('div');
    meta.className='rec-meta';
    meta.textContent=(Number(rec.score)||0).toFixed(1)+' / '+(rec.reason||'相关')+' / '+(rec.count||0)+' 条消息';
    row.appendChild(meta);
    host.appendChild(row);
  }
}
function switchS(id){resetClearSessionConfirm();persistC();sid=id;totalTok=0;eventLatestPos=0;resetEventTimeline();loadSession(id);if(I)I.focus();}
function newSess(){totalTok=0;eventLatestPos=0;resetEventTimeline();createRemoteSession();}
function setR(v){
  running=v;
  if(exited){
    sB.style.display='';xB.style.display='none';sB.disabled=true;if(I)I.disabled=true;return;
  }
  sB.disabled=false;if(I)I.disabled=false;
  sB.style.display=v?'none':'';xB.style.display=v?'':'none';
  if(v){
    setConnectionState('running','运行中');
  }else{
    var conn=document.getElementById('connState');
    if(!conn||(!conn.classList.contains('error')&&!conn.classList.contains('offline')))setConnectionState('online','在线');
  }
  if(!v){finishThinkingDock();curBlock=null;streamBuf='';}
  updateComposerIntent();
  renderSessionBar();
}
function scrollMetrics(){
  if(!M)return {atTop:true,atBottom:true,canScroll:false};
  var max=Math.max(0,M.scrollHeight-M.clientHeight);
  var top=Math.max(0,M.scrollTop);
  return {atTop:top<40,atBottom:(max-top)<88,canScroll:max>120};
}
function nearBottom(){return scrollMetrics().atBottom;}
function setUpdatePill(show){
  var el=document.getElementById('newUpdates');if(!el)return;
  el.classList.toggle('show',!!show);
  if(show)el.textContent='新内容，回到底部';
}
function updateScrollTools(){
  var m=scrollMetrics();
  lastScrollMetrics=m;
  var el=document.getElementById('scrollTools');
  if(el)el.classList.toggle('show',m.canScroll&&!m.atTop);
  if(m.atBottom)setUpdatePill(false);
}
function onMsgScroll(){userPinnedBottom=nearBottom();if(userPinnedBottom)setUpdatePill(false);updateScrollTools();}
function sd(force){
  if(!M)return;
  if(force||userPinnedBottom||nearBottom()){
    M.scrollTop=M.scrollHeight;userPinnedBottom=true;setUpdatePill(false);
  }else{
    setUpdatePill(true);
  }
  updateScrollTools();
}
function jumpToLatest(){sd(true);updateScrollTools();if(I&&!exited)I.focus();}
function jumpToTop(){if(!M)return;M.scrollTop=0;userPinnedBottom=false;setUpdatePill(false);updateScrollTools();}
function qs(el){if(I&&!exited)fillCmd(el.textContent||'');}
function hk(e){if(e.key==='Enter'&&!e.shiftKey){e.preventDefault();doSend();}}

function doStop(){
  if(curBlock)endBlk();
  if(pollTimer){clearInterval(pollTimer);pollTimer=null;}
  if(curReq){
    var x=new XMLHttpRequest();x.open('POST','/api/abort',true);x.setRequestHeader('Content-Type','application/json');
    x.send(JSON.stringify({request_id:curReq}));curReq=null;
  }
  finishCurrentStepRunReview('canceled','用户停止');
  setR(false);setInfo('已停止');renderRunHint();
}

function doSend(){
  if(!I||exited)return;var text=I.value.trim();if(!text||running)return;
  var intent=composerIntent();
  if(intent.kind==='command'&&intent.confirm&&!commandIntentConfirmed){
    renderCommandConfirm(intent);
    setInfo('请先确认这个命令再发送');
    return;
  }
  var stepRun=pendingGoalStepRun;
  setR(true);I.value='';commandIntentConfirmed=false;clearDraftSource();setInfo('正在发送...');
  var wel=document.getElementById('wel');if(wel)wel.remove();
  addBlk('user',text,true);streamBuf='';
  if(text.charAt(0)==='/')curBlock=null;else curBlock=createAsstBlk();

  var x=new XMLHttpRequest();x.open('POST','/api/start',true);x.setRequestHeader('Content-Type','application/json');
  x.onload=function(){
    if(x.status!==200){setConnectionState('error','HTTP '+x.status);addErr('启动失败：'+x.status);if(stepRun)failPendingStepRunReview(stepRun,'启动失败：HTTP '+x.status);setR(false);return;}
    try{var r=JSON.parse(x.responseText);if(r.session_id&&r.session_id!==sid){sid=r.session_id;}curReq=r.request_id;if(stepRun)beginStepRunReview(stepRun,r.request_id);pendingGoalStepRun=null;renderSteps();startPoll(r.request_id);setInfo(stepRun?'步骤执行中...':'运行中...');renderRunHint();}
    catch(e){addErr('解析失败');setR(false);}
  };
  x.onerror=function(){setConnectionState('offline','离线');addErr('网络错误');setR(false);};
  var payload={message:text,session_id:sid};
  if(stepRun&&stepRun.goal_id&&stepRun.step_id){
    payload.goal_id=stepRun.goal_id;
    payload.goal_step_id=stepRun.step_id;
    payload.source=stepRun.source||'goal_step';
  }
  x.send(JSON.stringify(payload));
}

function startPoll(reqID){
  var after=0;
  pollTimer=setInterval(function(){
    var x=new XMLHttpRequest();
    x.open('GET','/api/poll?request_id='+encodeURIComponent(reqID)+'&after='+after,true);
    x.onload=function(){
      if(x.status!==200){setConnectionState('error','HTTP '+x.status);return;}
      setConnectionState(running?'running':'online',running?'运行中':'在线');
      try{
        var r=JSON.parse(x.responseText);
        if(r.events&&r.events.length){for(var i=0;i<r.events.length;i++)handleEv(r.events[i]);sd();}
        after=r.next||after;
        if(r.done){
          clearInterval(pollTimer);pollTimer=null;curReq=null;
          if(curBlock)endBlk();finishThinkingDock();persistC();refreshSessions();setR(false);setInfo('完成');
          finishCurrentStepRunReview(null,'');
        }
      }catch(e){}
    };
    x.send();
  },300);
}

function handleEv(d){
  if(!d||!d.event)return;
	switch(d.event){
    case 'status':applyStatusEvent(d.data);break;
    case 'clear':clearChat();break;
    case 'delta':if(!curBlock)curBlock=createAsstBlk();appendS(d.data);break;
    case 'content_done':if(d.data){if(!curBlock)curBlock=createAsstBlk();streamBuf=d.data;renderS();}break;
    case 'tool':addTC(d.data);break;
    case 'tool_result':addTR(d.data);break;
    case 'permission':addPerm(d.data);break;
    case 'permission_resolved':resolvePerm(d.data);break;
    case 'error':finishCurrentStepRunReview('failed',typeof d.data==='string'?d.data:JSON.stringify(d.data));addErr(typeof d.data==='string'?d.data:JSON.stringify(d.data));break;
    case 'turn_start':var td=d.data;if(td&&td.turn)addTB(td.turn);else addTB(d.data);break;
    case 'turn_done':addFlow('done','轮次完成');break;
    case 'step_update':recordStep(d.data);break;
    case 'budget':addBud(d.data);break;
    case 'compact':addComp(d.data);break;
    case 'abort':finishCurrentStepRunReview('canceled',d.data||'命令已中止');addComp(d.data||'命令已中止');break;
    case 'exit':handleExit(d.data);break;
    case 'thinking':appendThk(d.data);break;
    case 'usage':updU(d.data);break;
    case 'goal_update':handleGoalUpdate(d.data);break;
  }
}

function setInfo(t){var el=document.getElementById('sInfo');if(el)el.textContent=t;renderWelcome();renderRunHint();}

function clearChat(){M.innerHTML='';draftSource=null;commandIntentConfirmed=false;clearSessionConfirm=false;if(sid){serverSessions[sid]=0;var s=curS();if(s)s.count=0;}renderDraftSource();updateComposerIntent();streamBuf='';curBlock=null;toolCards={};changes=[];testSummaries=[];planSteps=[];changeSeq=0;stepSeq=0;activeGoal=null;stepDetailEditor=null;pendingGoalStepRun=null;currentGoalStepRun=null;stepRunReviews=[];stepRunSeq=0;selectedStepRunReviewID='';expandedStepRunReviewID='';persistStepRunReviews();renderChanges();renderTests();renderGoals();renderSteps();renderRunReviews();renderGoalStrip();showWelcome();persistC();sd(true);renderSessionBar();updateQuickbarState();updateStarterState();}
function handleExit(msg){
  if(curBlock)endBlk();
  addComp(msg||'会话已关闭');
  exited=true;
  setR(false);
  if(I)I.placeholder='会话已关闭';
  setInfo('会话已关闭');
  setTimeout(function(){try{window.close();}catch(e){}},500);
}

function handleGoalUpdate(data){
  if(!data||typeof data!=='object')return;
  activeGoal={
    id:String(data.id||''),
    description:String(data.description||''),
    session_id:String(data.session_id||sid||''),
    status:String(data.status||'active'),
    token_progress:Number(data.token_progress)||0,
    token_count:Number(data.token_count)||0,
    token_budget:Number(data.token_budget)||0,
    steps:Array.isArray(data.steps)?data.steps:[],
    updated_at:data.updated_at||Date.now()
  };
  updateCurrentStepRunFromGoal(activeGoal);
  recordStep({status:activeGoal.status==='failed'?'failed':(activeGoal.status==='complete'?'complete':'running'),title:'Goal '+statusLabel(activeGoal.status)+': '+activeGoal.description,timestamp_ms:Date.now()});
  renderGoals();
  renderSteps();
  renderRunReviews();
  renderGoalStrip();
  if(activeGoal.status==='complete'||activeGoal.status==='failed'||activeGoal.status==='paused'||activeGoal.status==='budget_limited')addGoalNote(activeGoal);
}

function addGoalNote(goal){
  if(!goal||!goal.id)return;
  var el=document.createElement('div');
  el.className='goal-note';
  var title=document.createElement('div');
  title.className='g-title';
  var state=document.createElement('span');
  state.className='g-state';
  state.textContent=statusLabel(goal.status||'goal');
  title.appendChild(state);
  var id=document.createElement('span');
  id.className='g-id';
  id.textContent=shortGoalID(goal.id);
  title.appendChild(id);
  el.appendChild(title);
  var desc=document.createElement('div');
  desc.className='g-desc';
  desc.textContent=goal.description||'Goal 已更新';
  el.appendChild(desc);
  M.appendChild(el);
  sd();
}

function createMsgHead(role,state){
  var head=document.createElement('div');
  head.className='msg-head';
  var r=document.createElement('span');
  r.className='msg-role';
  r.textContent=role==='user'?'你':'Alaric';
  head.appendChild(r);
  var st=document.createElement('span');
  st.className='msg-state';
  st.textContent=state||'完成';
  head.appendChild(st);
  return head;
}

function updateMsgState(block,state,done){
  if(!block)return;
  var st=block.querySelector('.msg-state');
  if(st)st.textContent=state||'完成';
  block.classList.toggle('streaming',!done);
  block.classList.toggle('done',!!done);
}

function createAsstBlk(){
  var b=document.createElement('div');
  b.className='mb asst streaming';
  b.appendChild(createMsgHead('assistant','生成中'));
  var ct=document.createElement('div');
  ct.className='ct';
  ct.innerHTML='<span class="cursor"></span>';
  b.appendChild(ct);
  M.appendChild(b);
  return b;
}
function appendS(t){if(!curBlock)return;streamBuf+=t;curBlock.dataset.rawText=streamBuf;var c=curBlock.querySelector('.ct');if(c)c.innerHTML=md(streamBuf)+'<span class="cursor"></span>';updatePlanExtractAction(curBlock,streamBuf,false);}
function renderS(){if(!curBlock)return;curBlock.dataset.rawText=streamBuf;var c=curBlock.querySelector('.ct');if(c)c.innerHTML=md(streamBuf);updatePlanExtractAction(curBlock,streamBuf,false);}
function endBlk(){if(!curBlock)return;curBlock.dataset.rawText=streamBuf;var c=curBlock.querySelector('.ct');if(c)c.innerHTML=md(streamBuf);updatePlanExtractAction(curBlock,streamBuf,true);updateMsgState(curBlock,'完成',true);curBlock=null;streamBuf='';}

function addBlk(role,txt,forceScroll){
  var d=document.createElement('div');
  d.className='mb '+role;
  var content=String(txt||'');
  d.appendChild(createMsgHead(role,role==='user'?'已发送':'完成'));
  var ct=document.createElement('div');
  ct.className='ct';
  if(role==='user'){
    ct.innerHTML=esc(content);
    d.appendChild(ct);
    d.classList.add('done');
  }else{
    d.dataset.rawText=content;
    ct.innerHTML=md(content);
    d.appendChild(ct);
    d.classList.add('done');
    updatePlanExtractAction(d,content,true);
  }
  M.appendChild(d);renderRuntime();sd(!!forceScroll);
}
function addErr(msg){
  setConnectionState('error','error');
  var raw=String(msg||'');
  var friendly=runtimeErrorInfo(raw);
  var el=document.createElement('div');
  el.className='eb';
  var title=document.createElement('div');
  title.className='eb-title';
  title.textContent=friendly.title;
  el.appendChild(title);
  var body=document.createElement('div');
  body.className='eb-body';
  body.textContent=friendly.body;
  el.appendChild(body);
  if(friendly.detail){
    var detail=document.createElement('div');
    detail.className='eb-detail';
    detail.textContent=friendly.detail;
    el.appendChild(detail);
  }
  M.appendChild(el);
  sd();
}

function runtimeErrorInfo(msg){
  var text=clientSafeText(String(msg||'').trim());
  var lower=text.toLowerCase();
  if(lower.indexOf('401')>=0||lower.indexOf('authentication fails')>=0||lower.indexOf('authentication failed')>=0||lower.indexOf('unauthorized')>=0||text.indexOf('认证失败')>=0){
    return {
      title:'认证失败',
      body:'服务商拒绝了请求。请检查当前进程继承到的服务商 API Key，然后重启 Web 服务。',
      detail:text
    };
  }
  if(lower.indexOf('network')>=0||lower.indexOf('timeout')>=0||lower.indexOf('econn')>=0){
    return {
      title:'网络错误',
      body:'Web 客户端未能完成请求。请检查本地网络后重试。',
      detail:text
    };
  }
  return {
    title:'运行错误',
    body:text||'发生了未预期的运行错误。',
    detail:''
  };
}

function clientSafeText(text){
  return String(text||'')
    .replace(/\bsk-[A-Za-z0-9_-]{8,}\b/g,'sk-<redacted>')
    .replace(/\bbearer\s+[a-z0-9._~+/-]+=*/ig,'bearer <redacted>')
    .replace(/\b([a-z0-9_.-]*(?:api[_-]?key|secret|token|password)[a-z0-9_.-]*)\b\s*[:=]\s*("[^"]*"|'[^']*'|[^\s,;]+)/ig,'$1=<redacted>');
}

function addPerm(data){
  finishThinkingDock();
  endBlk();
  var reqID=data&&data.request_id?String(data.request_id):curReq;
  var permID=data&&data.id?String(data.id):'';
  var tool=data&&data.tool_name?String(data.tool_name):'tool';
  var reason=data&&data.reason?String(data.reason):'';
  var preview=data&&data.preview?String(data.preview):'';
  var input=data&&data.input?data.input:null;
  var diff=data&&data.diff?data.diff:null;

  var c=document.createElement('div');
  c.className='tc call perm';
  c.dataset.permissionId=permID;
  c.dataset.requestId=reqID||'';

  var hd=document.createElement('div');
  hd.className='tc-hd';
  hd.innerHTML='<span class="sp"></span><span class="nm">权限</span><span class="dt">'+esc(tool)+'</span><span class="tool-state running">待处理</span><span class="ch">&#x25B6;</span>';

  var bd=document.createElement('div');
  bd.className='tc-bd';

  var title=document.createElement('div');
  title.innerHTML='<strong>'+esc(tool)+' 需要批准</strong>';
  bd.appendChild(title);

  if(reason){
    var reasonEl=document.createElement('div');
    reasonEl.className='perm-res';
    reasonEl.textContent='原因：'+reason;
    bd.appendChild(reasonEl);
  }

  if(diff&&diff.lines&&diff.lines.length){
    bd.appendChild(renderPermDiff(diff));
  }else{
    var previewEl=document.createElement('pre');
    previewEl.textContent=preview || (input ? JSON.stringify(input,null,2) : '');
    bd.appendChild(previewEl);
  }

  var actions=document.createElement('div');
  actions.className='perm-actions';

  var allowBtn=document.createElement('button');
  allowBtn.textContent='允许';
  allowBtn.onclick=function(){sendPerm(reqID,permID,'allow',c,allowBtn);};
  actions.appendChild(allowBtn);

  var allowSessionBtn=document.createElement('button');
  allowSessionBtn.textContent='本会话允许';
  allowSessionBtn.onclick=function(){sendPerm(reqID,permID,'allow_session',c,allowSessionBtn);};
  actions.appendChild(allowSessionBtn);

  var denyBtn=document.createElement('button');
  denyBtn.textContent='拒绝';
  denyBtn.className='deny';
  denyBtn.onclick=function(){sendPerm(reqID,permID,'deny',c,denyBtn);};
  actions.appendChild(denyBtn);

  bd.appendChild(actions);
  c.appendChild(hd);
  c.appendChild(bd);
  M.appendChild(c);
  sd();
}

function resolvePerm(data){
  if(!data||typeof data!=='object')return;
  var id=String(data.id||'');
  var card=null;
  var cards=M?M.querySelectorAll('.perm'):[];
  for(var i=0;i<cards.length;i++){
    if(String(cards[i].dataset.permissionId||'')===id){card=cards[i];break;}
  }
  if(!card)return;
  var action=String(data.action||'deny');
  var status=String(data.status||'resolved');
  var allowed=!!data.allowed||action==='allow'||action==='allow_session';
  card.classList.add('resolved');
  card.classList.toggle('allowed',allowed);
  card.classList.toggle('denied',!allowed&&status!=='canceled');
  card.classList.toggle('canceled',status==='canceled');
  var buttons=card.querySelectorAll('button');
  for(var j=0;j<buttons.length;j++)buttons[j].disabled=true;
  var state=card.querySelector('.tool-state');
  if(state){
    state.className='tool-state '+(allowed?'done':'error');
    state.textContent=status==='canceled'?'已取消':(allowed?'已允许':'已拒绝');
  }
  var res=card.querySelector('.perm-result');
  if(!res){
    res=document.createElement('div');
    res.className='perm-res perm-result';
    var body=card.querySelector('.tc-bd');
    if(body)body.appendChild(res);
  }
  var text=status==='canceled'?'已取消':(action==='allow_session'?'本会话已允许':(allowed?'已允许':'已拒绝'));
  var reason=clientSafeText(data.reason||'');
  res.textContent=reason?text+': '+reason:text;
}

function renderPermDiff(diff){
  var wrap=document.createElement('div');
  wrap.className='perm-diff';
  var meta=document.createElement('div');
  meta.className='perm-meta';
  var bits=[];
  if(diff.kind)bits.push(String(diff.kind));
  if(diff.file)bits.push(String(diff.file));
  if(diff.summary)bits.push(String(diff.summary));
  if(diff.truncated)bits.push('已截断');
  meta.textContent=bits.join(' · ');
  wrap.appendChild(meta);
  var body=document.createElement('pre');
  body.className='perm-diff-body';
  for(var i=0;i<diff.lines.length;i++){
    var line=diff.lines[i]||{};
    var type=String(line.type||'context');
    var span=document.createElement('span');
    span.className='perm-line '+type;
    var prefix=type==='add'?'+':(type==='remove'?'-':' ');
    span.textContent=prefix+' '+(line.text==null?'':String(line.text));
    body.appendChild(span);
  }
  wrap.appendChild(body);
  return wrap;
}

function sendPerm(reqID,permID,action,card,btn){
  if(!reqID||!permID)return;
  var buttons=card.querySelectorAll('button');
  for(var i=0;i<buttons.length;i++)buttons[i].disabled=true;
  var x=new XMLHttpRequest();
  x.open('POST','/api/permission',true);
  x.setRequestHeader('Content-Type','application/json');
  x.onload=function(){
    if(x.status!==200){
      addErr('权限请求失败：'+x.status);
      for(var i=0;i<buttons.length;i++)buttons[i].disabled=false;
      return;
    }
    resolvePerm({id:permID,status:'resolved',action:action,allowed:action!=='deny'});
  };
  x.onerror=function(){
    addErr('权限请求网络错误');
    for(var i=0;i<buttons.length;i++)buttons[i].disabled=false;
  };
  x.send(JSON.stringify({request_id:reqID,permission_id:permID,action:action}));
}

function addTC(data){
  finishThinkingDock();
  endBlk();
  if(!data||typeof data!=='object')data={};
  var name=String(data.name||'tool');
  var input=data.input&&typeof data.input==='object'?data.input:{};
  var id=String(data.id||('tool_'+Date.now()+'_'+Math.random().toString(16).slice(2)));
  var target=String(data.target||toolTarget(name,input));
  var start=Number(data.timestamp_ms)||Date.now();
  var c=buildToolCard(id,name,target,input,start);
  toolCards[id]=c;
  M.appendChild(c);
  if(data.step)recordStep(data.step);
  sd();
}

function addTR(data){
  if(!data||typeof data!=='object')data={};
  var callId=String(data.callId||data.call_id||data.id||'');
  var name=String(data.name||'tool');
  var content=data.content==null?'':String(data.content);
  var isErr=!!data.isError;
  var target=String(data.target||data.file||name);
  var doneAt=Number(data.timestamp_ms)||Date.now();
  var c=callId?toolCards[callId]:null;
  if(!c)c=findRunningTool(name);
  if(!c){
    c=buildToolCard(callId||('tool_result_'+Date.now()),name,target,{},doneAt);
    M.appendChild(c);
  }
  finishToolCard(c,{name:name,target:target,content:content,isError:isErr,doneAt:doneAt});
  if(!isErr&&data.diff)recordChange(data.diff,c,name,doneAt);
  if(data.test_summary)recordTestSummary(data.test_summary,c,doneAt);
  if(data.step)recordStep(data.step);
  if(isErr)addFlow('error','工具失败：'+name);
  sd();
}

function buildToolCard(id,name,target,input,startMs){
  var c=document.createElement('div');
  c.className='tc call';
  c.dataset.callId=id;
  c.dataset.startMs=String(startMs||Date.now());
  c.dataset.toolName=name;

  var hd=document.createElement('div');
  hd.className='tc-hd';
  hd.onclick=function(){c.classList.toggle('open');};

  var icon=document.createElement('span');
  icon.className='tool-icon sp';
  hd.appendChild(icon);

  var nm=document.createElement('span');
  nm.className='nm';
  nm.textContent=name;
  hd.appendChild(nm);

  var dt=document.createElement('span');
  dt.className='dt';
  dt.textContent=target||name;
  dt.title=target||name;
  hd.appendChild(dt);

  var dur=document.createElement('span');
  dur.className='tool-duration';
  dur.textContent='0ms';
  hd.appendChild(dur);

  var state=document.createElement('span');
  state.className='tool-state running';
  state.textContent='运行中';
  hd.appendChild(state);

  var ch=document.createElement('span');
  ch.className='ch';
  ch.innerHTML='&#x25B6;';
  hd.appendChild(ch);

  var bd=document.createElement('div');
  bd.className='tc-bd';
  bd.appendChild(toolMeta([
    ['工具',name],
    ['目标',target||name],
    ['Call ID',id||'-'],
    ['状态','运行中']
  ]));
  bd.appendChild(toolSection('输入',toolInputText(input),'input'));

  c.appendChild(hd);
  c.appendChild(bd);
  return c;
}

function finishToolCard(c,result){
  var isErr=!!result.isError;
  c.classList.add('result');
  if(isErr)c.classList.add('err');else c.classList.remove('err');
  var state=c.querySelector('.tool-state');
  if(state){
    state.className='tool-state '+(isErr?'error':'done');
    state.textContent=isErr?'失败':'完成';
  }
  var icon=c.querySelector('.tool-icon');
  if(icon){
    icon.className='tool-icon';
    icon.textContent=isErr?'X':'V';
  }
  var target=c.querySelector('.dt');
  if(target&&result.target&&result.target!=='tool'){
    target.textContent=result.target;
    target.title=result.target;
  }
  var dur=c.querySelector('.tool-duration');
  if(dur){
    var start=Number(c.dataset.startMs)||result.doneAt;
    dur.textContent=fmtDuration(Math.max(0,result.doneAt-start));
  }
  var statusValue=c.querySelector('.tool-meta [data-meta="状态"]');
  if(statusValue)statusValue.textContent=isErr?'失败':'完成';
  var bd=c.querySelector('.tc-bd');
  if(bd&&!bd.querySelector('.tool-section.output')){
    bd.appendChild(toolSection(isErr?'错误':'输出',toolOutputText(result.content),'output'));
  }
}

function recordChange(diff,card,toolName,doneAt){
  if(!diff||!diff.file)return;
  var existing=-1;
  for(var i=0;i<changes.length;i++){
    if(changes[i].file===diff.file)existing=i;
  }
  var item={
    id:'chg_'+(++changeSeq),
    file:String(diff.file),
    kind:String(diff.kind||toolName||'change'),
    summary:String(diff.summary||'文件已变更'),
    lines:diff.lines||[],
    truncated:!!diff.truncated,
    tool:String(toolName||diff.kind||'tool'),
    callId:card&&card.dataset?card.dataset.callId:'',
    time:doneAt||Date.now()
  };
  if(existing>=0)changes.splice(existing,1);
  changes.unshift(item);
  attachChangeToCurrentStepRun(item);
  renderChanges();
  if(commandCenterOpen)renderCommandCenter();
}

function recordTestSummary(summary,card,doneAt){
  if(!summary||typeof summary!=='object')return;
  var ts=doneAt||Date.now();
  var item={
    command:String(summary.command||'go test'),
    status:String(summary.status||'unknown'),
    packages:summary.packages||[],
    failures:summary.failures||[],
    callId:card&&card.dataset?card.dataset.callId:'',
    time:ts
  };
  testSummaries.unshift(item);
  if(testSummaries.length>12)testSummaries=testSummaries.slice(0,12);
  attachTestToCurrentStepRun(item);
  renderTests();
  renderGitReview();
  renderWelcome();
}

function renderChanges(){
  var host=document.getElementById('chgList');if(!host)return;
  renderGitReview();
  setText('toolChangeCount',changes.length+' 项');
  host.innerHTML='';
  if(!changes.length){
    var empty=document.createElement('div');
    empty.className='empty';
    empty.textContent='暂无工具变更';
    host.appendChild(empty);
    return;
  }
  for(var i=0;i<changes.length;i++){
    var chg=changes[i];
    var row=document.createElement('div');
    row.className='chg-row';
    row.title='查看工具事件';
    row.onclick=(function(callId){return function(){focusToolCard(callId);};})(chg.callId);

    var top=document.createElement('div');
    top.className='chg-top';
    var kind=document.createElement('span');
    kind.className='chg-kind '+chg.kind;
    kind.textContent=chg.kind;
    top.appendChild(kind);
    var file=document.createElement('div');
    file.className='chg-file';
    file.textContent=chg.file;
    file.title=chg.file;
    top.appendChild(file);
    row.appendChild(top);

    var meta=document.createElement('div');
    meta.className='chg-meta';
    meta.textContent=chg.tool+' / '+formatClock(chg.time)+(chg.truncated?' / 已截断':'');
    row.appendChild(meta);

    var summary=document.createElement('div');
    summary.className='chg-summary';
    summary.textContent=chg.summary;
    row.appendChild(summary);

    if(chg.lines&&chg.lines.length){
      row.appendChild(changePreview(chg.lines));
    }
    host.appendChild(row);
  }
}

function changePreview(lines){
  var wrap=document.createElement('div');
  wrap.className='chg-mini';
  var limit=Math.min(lines.length,6);
  for(var i=0;i<limit;i++){
    var line=lines[i]||{};
    var type=String(line.type||'context');
    var sp=document.createElement('span');
    sp.className='chg-mini-line '+type;
    var prefix=type==='add'?'+':(type==='remove'?'-':' ');
    sp.textContent=prefix+' '+(line.text==null?'':String(line.text));
    wrap.appendChild(sp);
  }
  if(lines.length>limit){
    var more=document.createElement('span');
    more.className='chg-mini-line context';
    more.textContent='... 还有 '+(lines.length-limit)+' 行';
    wrap.appendChild(more);
  }
  return wrap;
}

function focusToolCard(callId){
  if(!callId)return;
  var card=toolCards[callId]||M.querySelector('[data-call-id="'+cssEscape(callId)+'"]');
  if(!card)return;
  card.classList.add('open','focus');
  card.scrollIntoView({block:'center',behavior:'smooth'});
  setTimeout(function(){card.classList.remove('focus');},1800);
}

function formatClock(ms){
  var d=new Date(Number(ms)||Date.now());
  var h=String(d.getHours()).padStart(2,'0');
  var m=String(d.getMinutes()).padStart(2,'0');
  var s=String(d.getSeconds()).padStart(2,'0');
  return h+':'+m+':'+s;
}

function cssEscape(s){
  if(window.CSS&&CSS.escape)return CSS.escape(s);
  return String(s).replace(/"/g,'\\"');
}

function findRunningTool(name){
  var cards=M.querySelectorAll('.tc.call');
  for(var i=cards.length-1;i>=0;i--){
    var c=cards[i];
    if(c.classList.contains('result'))continue;
    if(!name||c.dataset.toolName===name)return c;
  }
  return null;
}

function toolMeta(rows){
  var wrap=document.createElement('div');
  wrap.className='tool-meta';
  for(var i=0;i<rows.length;i++){
    var item=document.createElement('div');
    item.className='mi';
    var k=document.createElement('div');
    k.className='mk';
    k.textContent=rows[i][0];
    var v=document.createElement('div');
    v.className='mv';
    v.textContent=rows[i][1]||'-';
    v.title=rows[i][1]||'-';
    v.setAttribute('data-meta',rows[i][0]);
    item.appendChild(k);
    item.appendChild(v);
    wrap.appendChild(item);
  }
  return wrap;
}

function toolSection(title,text,kind){
  var raw=text==null?'':String(text);
  var display=raw;
  if(display.length>12000)display=display.substring(0,12000)+'\n... 浏览器视图中已截断输出';
  var sec=document.createElement('div');
  sec.className='tool-section '+(kind||'');
  var hd=document.createElement('div');
  hd.className='tool-section-hd';
  var label=document.createElement('span');
  label.textContent=title;
  hd.appendChild(label);
  var actions=document.createElement('div');
  actions.className='tool-actions';
  var copy=document.createElement('button');
  copy.className='tool-copy';
  copy.type='button';
  copy.textContent='复制';
  copy.onclick=function(e){e.stopPropagation();cpText(display,copy);};
  actions.appendChild(copy);
  var more=null;
  if(display.length>900||display.split('\n').length>18){
    more=document.createElement('button');
    more.className='tool-more';
    more.type='button';
    more.textContent='展开';
    actions.appendChild(more);
  }
  hd.appendChild(actions);
  var pre=document.createElement('pre');
  pre.className='tool-pre'+(more?' collapsed':'');
  pre.textContent=display||'(空)';
  if(more){
    more.onclick=function(e){
      e.stopPropagation();
      var collapsed=pre.classList.toggle('collapsed');
      more.textContent=collapsed?'展开':'折叠';
    };
  }
  sec.appendChild(hd);
  sec.appendChild(pre);
  return sec;
}

function toolInputText(input){
  if(!input||!Object.keys(input).length)return'(无参数)';
  try{return JSON.stringify(input,null,2);}catch(e){return String(input);}
}

function toolOutputText(text){return text?String(text):'(无输出)';}

function toolTarget(name,input){
  input=input||{};
  var keys=['file_path','path','command','pattern','query','url'];
  for(var i=0;i<keys.length;i++){
    var v=input[keys[i]];
    if(v!=null&&String(v).trim()){
      var s=String(v);
      return s.length>120?s.substring(0,117)+'...':s;
    }
  }
  return name||'tool';
}

function fmtDuration(ms){
  ms=Number(ms)||0;
  if(ms<1000)return ms+'ms';
  if(ms<60000)return (ms/1000).toFixed(ms<10000?1:0)+'s';
  return Math.floor(ms/60000)+'m '+Math.floor((ms%60000)/1000)+'s';
}

function addFlow(kind,text){
  if(kind==='running'||kind==='done'||kind==='usage')return;
  var el=document.createElement('div');
  el.className='ev '+(kind||'');
  var sp=document.createElement('span');
  sp.textContent=text||'事件';
  el.appendChild(sp);
  M.appendChild(el);
}

function addTB(n){finishThinkingDock();var el=document.getElementById('bTurn');if(el)el.textContent='轮次 '+n;}
function addBud(msg){var el=document.createElement('div');el.className='eb';el.textContent='预算：'+msg;M.appendChild(el);sd();}
function addComp(msg){var el=document.createElement('div');el.className='eb';el.style.borderColor='var(--purple)';el.style.color='var(--purple)';el.textContent=msg;M.appendChild(el);sd();}

function appendThk(delta){
  if(delta==null)return;
  var b=currentThinkingDock();
  var bd=b.querySelector('.thinking-body');
  bd.textContent+=String(delta);
  updateThinkingDock(b);
  sd();
}

function currentThinkingDock(){
  var host=curBlock;
  if(!host&&running)host=createAsstBlk();
  if(!host)host=lastAssistantBlock();
  if(!host)host=createAsstBlk();
  var b=host.querySelector('.thinking-dock:not(.done)');
  if(!b){
    b=document.createElement('div');
    b.className='thinking-dock';
    b.innerHTML='<button class="thinking-head" type="button" onclick="this.parentElement.classList.toggle(\'open\')"><span class="thinking-dot"></span><span class="thinking-label">思考中</span><span class="thinking-size">0 字</span></button><div class="thinking-body"></div>';
    host.insertBefore(b,host.firstChild);
  }
  return b;
}

function lastAssistantBlock(){
  if(!M)return null;
  var list=M.querySelectorAll('.mb.asst');
  return list.length?list[list.length-1]:null;
}

function updateThinkingDock(b){
  if(!b)return;
  var bd=b.querySelector('.thinking-body');
  var size=b.querySelector('.thinking-size');
  if(size)size.textContent=((bd&&bd.textContent)||'').length+' 字';
}

function finishThinkingDock(){
  if(!M)return;
  var bl=M.querySelectorAll('.thinking-dock:not(.done),.thk:not(.done)');
  for(var i=0;i<bl.length;i++){
    bl[i].classList.add('done');
    var label=bl[i].querySelector('.thinking-label');
    if(label)label.textContent='思考';
    var old=bl[i].querySelector('.thk-hd span:first-child');
    if(old)old.textContent='思考';
  }
}

function updU(d){
  if(!d)return;var t=(d.input||0)+(d.output||0);totalTok+=t;
  var el=document.getElementById('bToken');if(el)el.textContent=totalTok+' tok';
  finishThinkingDock();
}

function md(text){
  if(!text)return'';var h=esc(text);
  h=h.replace(/\x60\x60\x60(\w*)\n([\s\S]*?)\x60\x60\x60/g,function(_,lang,code){return'<div class="code-block"><span class="lang">'+(lang||'text')+'</span><button class="cpb" onclick="cpC(this)">复制</button><pre><code>'+code+'</code></pre></div>';});
  h=h.replace(/^### (.+)$/gm,'<h3>$1</h3>');h=h.replace(/^## (.+)$/gm,'<h2>$1</h2>');h=h.replace(/^# (.+)$/gm,'<h1>$1</h1>');
  h=h.replace(/^&gt; (.+)$/gm,'<blockquote>$1</blockquote>');h=h.replace(/((?:^- .+(?:\n|$))+)/gm,function(block){var items=block.trim().split(/\n/).map(function(line){return'<li>'+line.replace(/^- /,'')+'</li>';}).join('');return'<ul>'+items+'</ul>';});
  h=h.replace(/\*\*(.+?)\*\*/g,'<strong>$1</strong>');h=h.replace(/\*(.+?)\*/g,'<em>$1</em>');
  h=h.replace(/\x60([^\x60]+)\x60/g,'<code class="ic">$1</code>');
  h=h.replace(/\n\n/g,'</p><p>');h=h.replace(/\n/g,'<br>');h='<p>'+h+'</p>';return h;
}

function cpC(btn){var code=btn.parentElement.querySelector('code').textContent;
  cpText(code,btn);
}

function cpText(text,btn,restoreLabel){
  restoreLabel=restoreLabel||'复制';
  function done(){if(btn){btn.textContent='已复制';setTimeout(function(){btn.textContent=restoreLabel;},1500);}}
  if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(text).then(done).catch(function(){fallbackCopyText(text);done();});}
  else{fallbackCopyText(text);done();}
}

function fallbackCopyText(text){
  var ta=document.createElement('textarea');ta.value=text;document.body.appendChild(ta);ta.select();document.execCommand('copy');document.body.removeChild(ta);
}

var openTabs={};var activeTab=null;
function openTab(filename,content,lang){
  if(openTabs[filename]){activateTab(filename);return;}
  if(!lang){lang=detectLang(filename);}
  openTabs[filename]={content:content||'',lang:lang,saved:!!content};
  renderTabs();activateTab(filename);
}
function closeTab(filename){
  delete openTabs[filename];
  var keys=Object.keys(openTabs);
  if(activeTab===filename){activeTab=keys.length>0?keys[0]:null;}
  renderTabs();if(activeTab)activateTab(activeTab);
}
function activateTab(filename){
  activeTab=filename;var t=openTabs[filename];if(!t)return;
  if(window.alaricEditor){window.alaricEditor.setValue(t.content||'');monaco.editor.setModelLanguage(window.alaricEditor.getModel(),t.lang);}
  renderTabs();
}
function renderTabs(){
  var bar=document.getElementById('tabBar');if(!bar)return;
  bar.innerHTML='';
  Object.keys(openTabs).forEach(function(f){
    var tab=document.createElement('span');tab.className='tab'+(f===activeTab?' active':'');
    var label=document.createElement('span');label.textContent=f;
    var close=document.createElement('span');close.className='close-btn';close.textContent='×';
    close.onclick=function(e){e.stopPropagation();closeTab(f);};
    tab.appendChild(label);tab.appendChild(close);
    tab.onclick=function(){activateTab(f);};
    bar.appendChild(tab);
  });
}
function detectLang(filename){
  var ext=(filename||'').split('.').pop().toLowerCase();
  var map={go:'go',ts:'typescript',tsx:'typescript',js:'javascript',py:'python',rs:'rust',java:'java',cpp:'cpp',c:'c',html:'html',css:'css',json:'json',yaml:'yaml',md:'markdown',sql:'sql',sh:'shell',xml:'xml',toml:'plaintext'};
  return map[ext]||'plaintext';
}
function initMonacoEditor(){
  var container=document.getElementById('editor');if(!container)return;
  if(typeof require==='undefined'){setTimeout(initMonacoEditor,200);return;}
  require.config({paths:{vs:'https://cdn.jsdelivr.net/npm/monaco-editor@0.52.2/min/vs'}});
  require(['vs/editor/editor.main'],function(){
    var inp=document.getElementById('inp');
    window.alaricEditor=monaco.editor.create(container,{
      value:'',language:'plaintext',theme:'vs-dark',
      fontSize:13,fontFamily:'var(--mono),Consolas,monospace',
      minimap:{enabled:false},lineNumbers:'on',scrollBeyondLastLine:false,
      automaticLayout:true,wordWrap:'on',renderLineHighlight:'none',
      overviewRulerBorder:false,hideCursorInOverviewRuler:true,
      scrollbar:{vertical:'hidden',horizontal:'hidden'}
    });
    // Sync editor content to hidden textarea
    window.alaricEditor.onDidChangeModelContent(function(){
      var val=window.alaricEditor.getValue();inp.value=val;onComposerInput();
    });
    // Hook send: Ctrl+Enter from editor
    window.alaricEditor.addAction({id:'alaric-send',label:'Send to Z9',
      keybindings:[monaco.KeyMod.CtrlCmd|monaco.KeyCode.Enter],
      run:function(){if(typeof send==='function')send();}
    });
    // Set initial height
    container.style.height='200px';
    // Expose get/set for backward compat
    window.getEditorValue=function(){return window.alaricEditor.getValue();};
    window.setEditorValue=function(v){window.alaricEditor.setValue(v);inp.value=v;};
  });
}
function openDiffView(filename,original,modified){
  var d=document.createElement('div');d.id='diffModal';
  d.style='position:fixed;top:0;left:0;right:0;bottom:0;background:rgba(0,0,0,.8);z-index:9998;display:flex;flex-direction:column';
  d.innerHTML='<div style=\"display:flex;align-items:center;justify-content:space-between;padding:8px 16px;background:var(--bg2);border-bottom:1px solid var(--border)\"><span style=\"font-family:var(--mono);font-size:13px;color:var(--text)\">'+esc(filename)+'</span><button onclick=\"document.getElementById(\\'diffModal\\').remove()\" style=\"border:1px solid var(--border);background:var(--bg3);color:var(--text);border-radius:5px;padding:4px 12px;cursor:pointer;font-size:12px\">Close (Esc)</button></div><div id=\"diffEditor\" style=\"flex:1\"></div>';
  document.body.appendChild(d);
  d.addEventListener('keydown',function(e){if(e.key==='Escape')d.remove();});
  if(typeof require!=='undefined'&&typeof monaco!=='undefined'){
    require(['vs/editor/editor.main'],function(){
      var origModel=monaco.editor.createModel(original,'plaintext');
      var modModel=monaco.editor.createModel(modified,'plaintext');
      var diffEditor=monaco.editor.createDiffEditor(document.getElementById('diffEditor'),{
        theme:'vs-dark',fontSize:13,fontFamily:'var(--mono),Consolas,monospace',
        minimap:{enabled:false},automaticLayout:true,readOnly:true,
        renderSideBySide:true,originalEditable:false
      });
      diffEditor.setModel({original:origModel,modified:modModel});
    });
  }
}

function toggleTerminal(){
  var existing=document.getElementById('termPanel');
  if(existing){existing.remove();return;}
  var term=document.createElement('div');term.id='termPanel';
  term.style='position:fixed;bottom:0;left:0;right:0;height:300px;background:#000;z-index:9990;border-top:2px solid var(--border)';
  term.innerHTML='<div style="display:flex;justify-content:space-between;padding:4px 12px;background:var(--bg2);border-bottom:1px solid var(--border);font-size:11px;color:var(--text2)"><span>Terminal</span><button onclick="document.getElementById('termPanel').remove()" style="border:1px solid var(--border);background:var(--bg3);color:var(--text);border-radius:4px;padding:2px 8px;cursor:pointer">Close</button></div><div id="termBody" style="height:calc(100% - 28px)"></div>';
  document.body.appendChild(term);
  if(typeof Terminal!=='undefined'){
    var t=new Terminal({theme:{background:'#0d1117',foreground:'#c9d1d9'},fontSize:13,fontFamily:'var(--mono),monospace',rows:15});
    t.open(document.getElementById('termBody'));
    t.write('Alaric Terminal - connected via bash tool

$ ');
    window.alaricTerminal=t;
  }
}
function esc(s){if(s==null)return'';var d=document.createElement('div');d.textContent=String(s);return d.innerHTML;}
var _origFetch=window.fetch;window.fetch=function(u,o){o=o||{};o.headers=o.headers||{};var t=window.ALARIC_API_TOKEN;if(t&&!o.headers['Authorization']){o.headers['Authorization']='Bearer '+t}return _origFetch(u,o)};

function showKeyboardHelp(){
  var d=document.createElement('div');d.id='kbdHelp';
  d.style='position:fixed;top:0;left:0;right:0;bottom:0;background:rgba(0,0,0,.7);z-index:9999;display:flex;align-items:center;justify-content:center';
  d.onclick=function(e){if(e.target===d)d.remove();};
  d.innerHTML='<div style="background:var(--bg2);border:1px solid var(--border);border-radius:12px;padding:24px 32px;max-width:440px;width:90%;box-shadow:0 8px 32px rgba(0,0,0,.5)"><h3 style="margin:0 0 16px;font-size:16px">键盘快捷键</h3><table style="width:100%;font-size:13px;line-height:2.2"><tr><td style="color:var(--text2);padding-right:16px">Ctrl+K</td><td>命令面板</td></tr><tr><td style="color:var(--text2)">Ctrl+N</td><td>新建会话</td></tr><tr><td style="color:var(--text2)">Ctrl+I</td><td>切换检查器</td></tr><tr><td style="color:var(--text2)">?</td><td>显示此帮助</td></tr><tr><td style="color:var(--text2)">Esc</td><td>关闭面板</td></tr></table><p style="margin:12px 0 0;color:var(--text2);font-size:11px">按 Esc 关闭</p></div>';
  document.body.appendChild(d);
}
</script>
</body>
</html>`

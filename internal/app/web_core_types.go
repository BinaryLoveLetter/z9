package app

import (
	"context"
	"io/fs"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/types"
)

type webServer struct {
	app                  *App
	cfg                  *config.Config
	frontendFS           func() fs.FS
	startEditorCommand   func(name string, args ...string) error
	authSessionStore     *webAuthSessionStore
	settings             *WebSettings
	startedAt            time.Time
	newHarness           webHarnessFactory
	newBrowser           webVisionBrowserFactory
	runRelease           webReleaseRunnerFactory
	runValidation        webValidationRunnerFactory
	releaseJobsMu        sync.Mutex
	releaseJobs          map[string]*webReleaseJob
	sessions             sync.Map
	requests             sync.Map
	logsMu               sync.Mutex
	logs                 []webRuntimeLogEntry
	historyMu            sync.Mutex
	history              webHistorySummary
	historyLoaded        bool
	workspaceMu          sync.Mutex
	workspaceSearchMu    sync.Mutex
	workspaceSearchCache webWorkspaceSearchCacheEntry
	workspaceFileMu      sync.Mutex
	workspaceTreeCacheMu sync.Mutex
	workspaceTreeCache   webWorkspaceTreeCacheEntry
	workspaceFileCache   webWorkspaceFileCacheEntry
	statusMu             sync.Mutex
	statusCache          webStatusCacheEntry
	gitSummaryMu         sync.Mutex
	gitSummaryCache      webGitSummaryCacheEntry
	sessionEventsMu      sync.Mutex
	sessionEventsCache   webSessionEventsCacheEntry
}

type webSession struct {
	mu               sync.Mutex
	messages         []types.Message
	permissionAllows map[string]struct{}
	lastAccessAt     time.Time
}

type pollRequest struct {
	events        []map[string]any
	permissions   map[string]*webPermissionRequest
	done          atomic.Bool
	mu            sync.Mutex
	cancelFn      context.CancelFunc
	sessionID     string
	requestID     string
	runID         string
	metadata      map[string]any
	notifyCh      chan struct{} // SSE notification
	eventRecorder func(map[string]any)
	lastPollAt    time.Time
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

type webStartRequest struct {
	Message    string          `json:"message"`
	SessionID  string          `json:"session_id"`
	GoalID     string          `json:"goal_id,omitempty"`
	GoalStepID string          `json:"goal_step_id,omitempty"`
	Source     string          `json:"source,omitempty"`
	Images     []webStartImage `json:"images,omitempty"`

	startMetadata map[string]any
}

type webStartImage struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

type webStartResponse struct {
	RequestID string `json:"request_id"`
	RunID     string `json:"run_id"`
	SessionID string `json:"session_id"`
}

type webHarnessRunner interface {
	Run(context.Context, []types.Message) ([]types.Message, error)
	Events() <-chan harness.Event
	CloseEvents()
	SetPermissionRequester(types.PermissionRequester)
	SetResearchObservationBudget(limit int)
}

type webHarnessFactory func(sessionID *string, maxTurns int, threadID string) (webHarnessRunner, *types.Session, error)

type webToolCallState struct {
	Name  string
	Input map[string]any
}

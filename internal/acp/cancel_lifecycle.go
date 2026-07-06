package acp

import (
	"errors"
	"strings"
)

type ACPCancelLifecycleRequest struct {
	SessionID                     string
	AdapterRunID                  string
	Source                        string
	Cancelled                     bool
	ActiveRun                     bool
	PendingResponse               bool
	PendingUpdateCount            int
	PendingPermissionRequestCount int
}

type ACPCancelLifecycleReport struct {
	Mode                            string   `json:"mode"`
	SessionID                       string   `json:"sessionId,omitempty"`
	AdapterRunID                    string   `json:"adapterRunId,omitempty"`
	Source                          string   `json:"source"`
	Readiness                       string   `json:"readiness"`
	Ready                           bool     `json:"ready"`
	SafeSummary                     string   `json:"safeSummary"`
	BlockedReasons                  []string `json:"blockedReasons"`
	CancelLifecycleReady            bool     `json:"cancelLifecycleReady"`
	CancelRequestRecorded           bool     `json:"cancelRequestRecorded"`
	ActiveRunCancellationRecorded   bool     `json:"activeRunCancellationRecorded"`
	PendingResponseBridge           bool     `json:"pendingResponseBridge"`
	PendingUpdateFlushReady         bool     `json:"pendingUpdateFlushReady"`
	CancelledStopReasonBridge       bool     `json:"cancelledStopReasonBridge"`
	CancelPendingPermissionRequests bool     `json:"cancelPendingPermissionRequests"`
	PendingUpdateCount              int      `json:"pendingUpdateCount"`
	PendingPermissionRequestCount   int      `json:"pendingPermissionRequestCount"`
	CancelLifecycleSummaryCount     int      `json:"cancelLifecycleSummaryCount"`
	InvokesAbortEndpoint            bool     `json:"invokesAbortEndpoint"`
	SendsProcessSignal              bool     `json:"sendsProcessSignal"`
	ExecutesRunCancellation         bool     `json:"executesRunCancellation"`
	Redacted                        bool     `json:"redacted"`
	ExecutesPrompt                  bool     `json:"executesPrompt"`
	ExecutesTools                   bool     `json:"executesTools"`
	WritesFiles                     bool     `json:"writesFiles"`
	StoresPromptContent             bool     `json:"storesPromptContent"`
	StoresMessageBody               bool     `json:"storesMessageBody"`
	StoresEventData                 bool     `json:"storesEventData"`
	StoresAuditInput                bool     `json:"storesAuditInput"`
	StoresRunnerInput               bool     `json:"storesRunnerInput"`
	StoresPermissionRequestPayload  bool     `json:"storesPermissionRequestPayload"`
	StoresPermissionOptionNames     bool     `json:"storesPermissionOptionNames"`
	StoresCancelRequestPayload      bool     `json:"storesCancelRequestPayload"`
	StoresToolOutput                bool     `json:"storesToolOutput"`
	StoresRawInput                  bool     `json:"storesRawInput"`
	StoresRawOutput                 bool     `json:"storesRawOutput"`
	StoresUsageCost                 bool     `json:"storesUsageCost"`
	StoresDiffContent               bool     `json:"storesDiffContent"`
	StoresFileContent               bool     `json:"storesFileContent"`
	StoresStdoutStderr              bool     `json:"storesStdoutStderr"`
}

type ACPCancelLifecycleBridge struct{}

type cancelLifecycleSnapshot struct {
	CancelLifecycleMode               string
	CancelLifecycleReady              bool
	CancelRequestRecorded             bool
	ActiveRunCancellationRecorded     bool
	PendingUpdateFlushReady           bool
	CancelledStopReasonBridge         bool
	CancelPendingPermissionRequests   bool
	CancelLifecycleBlockedReasonCount int
	CancelLifecycleSummaryCount       int
	InvokesAbortEndpoint              bool
	SendsProcessSignal                bool
	ExecutesRunCancellation           bool
	StoresCancelRequestPayload        bool
}

func NewACPCancelLifecycleBridge() ACPCancelLifecycleBridge {
	return ACPCancelLifecycleBridge{}
}

func (g ACPCancelLifecycleBridge) Evaluate(request ACPCancelLifecycleRequest) (ACPCancelLifecycleReport, error) {
	if request.PendingUpdateCount < 0 {
		return ACPCancelLifecycleReport{}, errors.New("pending update count cannot be negative")
	}
	if request.PendingPermissionRequestCount < 0 {
		return ACPCancelLifecycleReport{}, errors.New("pending permission request count cannot be negative")
	}
	source := sanitizeStatusText(request.Source)
	if source == "" {
		source = MethodSessionCancel
	}
	summaryCount := 0
	if request.Cancelled {
		summaryCount = 1
	}
	return ACPCancelLifecycleReport{
		Mode:                            "non_executing_cancel_lifecycle_bridge",
		SessionID:                       sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                    sanitizeUpdateIdentifier(request.AdapterRunID),
		Source:                          source,
		Readiness:                       "skeleton_ready",
		Ready:                           true,
		SafeSummary:                     "cancel lifecycle skeleton ready",
		BlockedReasons:                  []string{},
		CancelLifecycleReady:            true,
		CancelRequestRecorded:           request.Cancelled,
		ActiveRunCancellationRecorded:   request.ActiveRun && request.Cancelled,
		PendingResponseBridge:           request.PendingResponse,
		PendingUpdateFlushReady:         true,
		CancelledStopReasonBridge:       true,
		CancelPendingPermissionRequests: true,
		PendingUpdateCount:              request.PendingUpdateCount,
		PendingPermissionRequestCount:   request.PendingPermissionRequestCount,
		CancelLifecycleSummaryCount:     summaryCount,
		InvokesAbortEndpoint:            false,
		SendsProcessSignal:              false,
		ExecutesRunCancellation:         false,
		Redacted:                        true,
		ExecutesPrompt:                  false,
		ExecutesTools:                   false,
		WritesFiles:                     false,
		StoresPromptContent:             false,
		StoresMessageBody:               false,
		StoresEventData:                 false,
		StoresAuditInput:                false,
		StoresRunnerInput:               false,
		StoresPermissionRequestPayload:  false,
		StoresPermissionOptionNames:     false,
		StoresCancelRequestPayload:      false,
		StoresToolOutput:                false,
		StoresRawInput:                  false,
		StoresRawOutput:                 false,
		StoresUsageCost:                 false,
		StoresDiffContent:               false,
		StoresFileContent:               false,
		StoresStdoutStderr:              false,
	}, nil
}

func (s *Server) NewCancelLifecycleReport(request ACPCancelLifecycleRequest) (ACPCancelLifecycleReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID == "" {
		return ACPCancelLifecycleReport{}, errors.New("sessionId is required")
	}
	s.mu.Lock()
	session, ok := s.sessions[sessionID]
	run, hasRun := s.activeRuns[sessionID]
	var runID string
	var pendingResponse bool
	var pendingUpdateCount int
	var pendingRequestCount int
	var runCancelled bool
	if hasRun {
		runID = run.ID
		pendingResponse = run.PendingResponse
		pendingUpdateCount = len(run.PendingUpdates)
		pendingRequestCount = run.PendingRequestCount
		runCancelled = run.Cancelled
	}
	s.mu.Unlock()
	if !ok {
		return ACPCancelLifecycleReport{}, errors.New("sessionId is unknown")
	}
	if requestedRunID := sanitizeUpdateIdentifier(request.AdapterRunID); requestedRunID != "" {
		if !hasRun || runID != requestedRunID {
			return ACPCancelLifecycleReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	if hasRun {
		request.AdapterRunID = runID
		request.ActiveRun = true
		request.PendingResponse = pendingResponse
		request.PendingUpdateCount = pendingUpdateCount
		request.PendingPermissionRequestCount = pendingRequestCount
		request.Cancelled = session.Cancelled || runCancelled
	} else {
		request.Cancelled = session.Cancelled
	}
	request.SessionID = sessionID
	return NewACPCancelLifecycleBridge().Evaluate(request)
}

func newCancelLifecycleSnapshot(cancelled bool, pendingUpdateCount, pendingRequestCount int) cancelLifecycleSnapshot {
	report, err := NewACPCancelLifecycleBridge().Evaluate(ACPCancelLifecycleRequest{
		SessionID:                     "cancel-lifecycle-snapshot",
		AdapterRunID:                  "cancel-lifecycle-run",
		Source:                        MethodSessionCancel,
		Cancelled:                     cancelled,
		ActiveRun:                     true,
		PendingResponse:               true,
		PendingUpdateCount:            pendingUpdateCount,
		PendingPermissionRequestCount: pendingRequestCount,
	})
	if err != nil {
		return cancelLifecycleSnapshot{
			CancelLifecycleMode:               "non_executing_cancel_lifecycle_bridge",
			CancelLifecycleReady:              false,
			PendingUpdateFlushReady:           true,
			CancelledStopReasonBridge:         true,
			CancelPendingPermissionRequests:   true,
			CancelLifecycleBlockedReasonCount: 1,
			InvokesAbortEndpoint:              false,
			SendsProcessSignal:                false,
			ExecutesRunCancellation:           false,
			StoresCancelRequestPayload:        false,
		}
	}
	return cancelLifecycleSnapshot{
		CancelLifecycleMode:               report.Mode,
		CancelLifecycleReady:              report.CancelLifecycleReady,
		CancelRequestRecorded:             report.CancelRequestRecorded,
		ActiveRunCancellationRecorded:     report.ActiveRunCancellationRecorded,
		PendingUpdateFlushReady:           report.PendingUpdateFlushReady,
		CancelledStopReasonBridge:         report.CancelledStopReasonBridge,
		CancelPendingPermissionRequests:   report.CancelPendingPermissionRequests,
		CancelLifecycleBlockedReasonCount: len(report.BlockedReasons),
		CancelLifecycleSummaryCount:       report.CancelLifecycleSummaryCount,
		InvokesAbortEndpoint:              report.InvokesAbortEndpoint,
		SendsProcessSignal:                report.SendsProcessSignal,
		ExecutesRunCancellation:           report.ExecutesRunCancellation,
		StoresCancelRequestPayload:        report.StoresCancelRequestPayload,
	}
}

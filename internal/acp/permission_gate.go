package acp

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/permission"
	"github.com/alaric-ai/alaric/internal/types"
)

const (
	PermissionOutcomeSelected  = "selected"
	PermissionOutcomeCancelled = "cancelled"

	PermissionRequestStatusPending   = "pending"
	PermissionRequestStatusSelected  = PermissionOutcomeSelected
	PermissionRequestStatusCancelled = PermissionOutcomeCancelled

	PermissionOptionKindAllowOnce    = "allow_once"
	PermissionOptionKindAllowAlways  = "allow_always"
	PermissionOptionKindRejectOnce   = "reject_once"
	PermissionOptionKindRejectAlways = "reject_always"

	ConfirmationStateAsk       = "ask"
	ConfirmationStateSelected  = PermissionOutcomeSelected
	ConfirmationStateCancelled = PermissionOutcomeCancelled

	ToolKindRead       = "read"
	ToolKindEdit       = "edit"
	ToolKindDelete     = "delete"
	ToolKindMove       = "move"
	ToolKindSearch     = "search"
	ToolKindExecute    = "execute"
	ToolKindThink      = "think"
	ToolKindFetch      = "fetch"
	ToolKindSwitchMode = "switch_mode"
	ToolKindOther      = "other"
)

type ACPToolClassification struct {
	ToolName                  string `json:"toolName"`
	Kind                      string `json:"kind"`
	PermissionToolName        string `json:"permissionToolName"`
	DefaultPolicy             string `json:"defaultPolicy"`
	RequiresPermissionEngine  bool   `json:"requiresPermissionEngine"`
	LocalConfirmationRequired bool   `json:"localConfirmationRequired"`
	DeniedByDefault           bool   `json:"deniedByDefault"`
	Redacted                  bool   `json:"redacted"`
	ExecutesTool              bool   `json:"executesTool"`
	WritesFiles               bool   `json:"writesFiles"`
}

type ACPPermissionProbe struct {
	ToolName        string
	Input           string
	SessionID       string
	CallID          string
	ExternalOutcome string
}

type ACPPermissionDecision struct {
	ToolName                                string `json:"toolName"`
	ToolKind                                string `json:"toolKind"`
	PermissionToolName                      string `json:"permissionToolName"`
	LocalBehavior                           string `json:"localBehavior"`
	LocalReason                             string `json:"localReason,omitempty"`
	LocalRule                               string `json:"localRule,omitempty"`
	FinalBehavior                           string `json:"finalBehavior"`
	ExternalOutcome                         string `json:"externalOutcome,omitempty"`
	LocalPermissionEngineChecked            bool   `json:"localPermissionEngineChecked"`
	LocalDenyPriority                       bool   `json:"localDenyPriority"`
	LocalConfirmationRequired               bool   `json:"localConfirmationRequired"`
	ExternalApprovalCannotBypassLocalPolicy bool   `json:"externalApprovalCannotBypassLocalPolicy"`
	ExternalApprovalBypassesLocalPolicy     bool   `json:"externalApprovalBypassesLocalPolicy"`
	ClientPermissionRequestEnabled          bool   `json:"clientPermissionRequestEnabled"`
	ExecutesTools                           bool   `json:"executesTools"`
	WritesFiles                             bool   `json:"writesFiles"`
	StoresRawInput                          bool   `json:"storesRawInput"`
	StoresRawOutput                         bool   `json:"storesRawOutput"`
}

type ACPPermissionOption struct {
	OptionID string
	Kind     string
	Name     string
}

type ACPPermissionRequest struct {
	SessionID    string
	AdapterRunID string
	ToolCallID   string
	ToolName     string
	Input        string
	Options      []ACPPermissionOption
}

type ACPPermissionRequestOutcome struct {
	RequestID string
	Outcome   string
	OptionID  string
}

type ACPPermissionRequestState struct {
	Mode                                    string `json:"mode"`
	RequestID                               string `json:"requestId"`
	SessionID                               string `json:"sessionId,omitempty"`
	AdapterRunID                            string `json:"adapterRunId,omitempty"`
	ToolCallID                              string `json:"toolCallId,omitempty"`
	ToolKind                                string `json:"toolKind"`
	Status                                  string `json:"status"`
	Outcome                                 string `json:"outcome,omitempty"`
	SelectedOptionID                        string `json:"selectedOptionId,omitempty"`
	OptionCount                             int    `json:"optionCount"`
	PermissionRequestCount                  int    `json:"permissionRequestCount"`
	PendingPermissionRequestCount           int    `json:"pendingPermissionRequestCount"`
	LocalBehavior                           string `json:"localBehavior"`
	FinalBehavior                           string `json:"finalBehavior"`
	StopReason                              string `json:"stopReason"`
	ErrorClass                              string `json:"errorClass"`
	LocalPermissionEngineChecked            bool   `json:"localPermissionEngineChecked"`
	LocalPolicyAuthoritative                bool   `json:"localPolicyAuthoritative"`
	LocalDenyPriority                       bool   `json:"localDenyPriority"`
	LocalConfirmationRequired               bool   `json:"localConfirmationRequired"`
	ExternalSelectedRequiresLocalConfirm    bool   `json:"externalSelectedRequiresLocalConfirm"`
	ExternalApprovalCannotBypassLocalPolicy bool   `json:"externalApprovalCannotBypassLocalPolicy"`
	ExternalApprovalBypassesLocalPolicy     bool   `json:"externalApprovalBypassesLocalPolicy"`
	ExternalCancelledDeniesPendingAsk       bool   `json:"externalCancelledDeniesPendingAsk"`
	ClientPermissionRequestEnabled          bool   `json:"clientPermissionRequestEnabled"`
	ClientPermissionRequestSent             bool   `json:"clientPermissionRequestSent"`
	PendingPermissionRequestRegistry        bool   `json:"pendingPermissionRequestRegistry"`
	PermissionRequestAskStateRecorded       bool   `json:"permissionRequestAskStateRecorded"`
	PermissionRequestSelectedStateRecorded  bool   `json:"permissionRequestSelectedStateRecorded"`
	PermissionRequestCancelledStateRecorded bool   `json:"permissionRequestCancelledStateRecorded"`
	PermissionRequestCancelLinked           bool   `json:"permissionRequestCancelLinked"`
	PermissionWireMode                      string `json:"permissionWireMode,omitempty"`
	ClientPermissionWireReady               bool   `json:"clientPermissionWireReady"`
	ClientPermissionRequestWireSkeleton     bool   `json:"clientPermissionRequestWireSkeleton"`
	ClientPermissionResponseWireSkeleton    bool   `json:"clientPermissionResponseWireSkeleton"`
	PermissionWireRequestRecorded           bool   `json:"permissionWireRequestRecorded"`
	PermissionWireResponseMapped            bool   `json:"permissionWireResponseMapped"`
	PermissionWireSelectedOutcomeMapped     bool   `json:"permissionWireSelectedOutcomeMapped"`
	PermissionWireCancelledOutcomeMapped    bool   `json:"permissionWireCancelledOutcomeMapped"`
	PermissionWireOptionIDBoundaryReady     bool   `json:"permissionWireOptionIdBoundaryReady"`
	PermissionWireDispatchesClientRequest   bool   `json:"permissionWireDispatchesClientRequest"`
	PermissionWireWaitsForClientResponse    bool   `json:"permissionWireWaitsForClientResponse"`
	ClientPermissionResponseReceived        bool   `json:"clientPermissionResponseReceived"`
	PermissionWireBlockedReasonCount        int    `json:"permissionWireBlockedReasonCount"`
	PermissionWireSummaryCount              int    `json:"permissionWireSummaryCount"`
	Redacted                                bool   `json:"redacted"`
	ExecutesPrompt                          bool   `json:"executesPrompt"`
	ExecutesTools                           bool   `json:"executesTools"`
	WritesFiles                             bool   `json:"writesFiles"`
	StoresPromptContent                     bool   `json:"storesPromptContent"`
	StoresMessageBody                       bool   `json:"storesMessageBody"`
	StoresEventData                         bool   `json:"storesEventData"`
	StoresAuditInput                        bool   `json:"storesAuditInput"`
	StoresPermissionRequestPayload          bool   `json:"storesPermissionRequestPayload"`
	StoresPermissionOptionNames             bool   `json:"storesPermissionOptionNames"`
	StoresPermissionWirePayload             bool   `json:"storesPermissionWirePayload"`
	StoresPermissionWireResponse            bool   `json:"storesPermissionWireResponse"`
	StoresToolOutput                        bool   `json:"storesToolOutput"`
	StoresRawInput                          bool   `json:"storesRawInput"`
	StoresRawOutput                         bool   `json:"storesRawOutput"`
	StoresUsageCost                         bool   `json:"storesUsageCost"`
	StoresDiffContent                       bool   `json:"storesDiffContent"`
	StoresFileContent                       bool   `json:"storesFileContent"`
	StoresStdoutStderr                      bool   `json:"storesStdoutStderr"`
}

type ACPPermissionWireRequest struct {
	SessionID        string
	AdapterRunID     string
	RequestID        string
	ToolCallID       string
	ToolKind         string
	Status           string
	Outcome          string
	SelectedOptionID string
	OptionCount      int
	Source           string
}

type ACPPermissionWireReport struct {
	Mode                                    string   `json:"mode"`
	SessionID                               string   `json:"sessionId,omitempty"`
	AdapterRunID                            string   `json:"adapterRunId,omitempty"`
	RequestID                               string   `json:"requestId,omitempty"`
	ToolCallID                              string   `json:"toolCallId,omitempty"`
	ToolKind                                string   `json:"toolKind,omitempty"`
	Source                                  string   `json:"source"`
	Readiness                               string   `json:"readiness"`
	Ready                                   bool     `json:"ready"`
	Status                                  string   `json:"status,omitempty"`
	Outcome                                 string   `json:"outcome,omitempty"`
	SelectedOptionID                        string   `json:"selectedOptionId,omitempty"`
	OptionCount                             int      `json:"optionCount"`
	SafeSummary                             string   `json:"safeSummary"`
	BlockedReasons                          []string `json:"blockedReasons"`
	ClientPermissionWireReady               bool     `json:"clientPermissionWireReady"`
	ClientPermissionRequestWireSkeleton     bool     `json:"clientPermissionRequestWireSkeleton"`
	ClientPermissionResponseWireSkeleton    bool     `json:"clientPermissionResponseWireSkeleton"`
	PermissionWireRequestRecorded           bool     `json:"permissionWireRequestRecorded"`
	PermissionWireResponseMapped            bool     `json:"permissionWireResponseMapped"`
	PermissionWireSelectedOutcomeMapped     bool     `json:"permissionWireSelectedOutcomeMapped"`
	PermissionWireCancelledOutcomeMapped    bool     `json:"permissionWireCancelledOutcomeMapped"`
	PermissionWireOptionIDBoundaryReady     bool     `json:"permissionWireOptionIdBoundaryReady"`
	PermissionWireDispatchesClientRequest   bool     `json:"permissionWireDispatchesClientRequest"`
	PermissionWireWaitsForClientResponse    bool     `json:"permissionWireWaitsForClientResponse"`
	ClientPermissionResponseReceived        bool     `json:"clientPermissionResponseReceived"`
	PermissionWireSummaryCount              int      `json:"permissionWireSummaryCount"`
	LocalPolicyAuthoritative                bool     `json:"localPolicyAuthoritative"`
	LocalDenyPriority                       bool     `json:"localDenyPriority"`
	ExternalApprovalCannotBypassLocalPolicy bool     `json:"externalApprovalCannotBypassLocalPolicy"`
	ExternalApprovalBypassesLocalPolicy     bool     `json:"externalApprovalBypassesLocalPolicy"`
	ClientPermissionRequestEnabled          bool     `json:"clientPermissionRequestEnabled"`
	ClientPermissionRequestSent             bool     `json:"clientPermissionRequestSent"`
	Redacted                                bool     `json:"redacted"`
	ExecutesPrompt                          bool     `json:"executesPrompt"`
	ExecutesTools                           bool     `json:"executesTools"`
	WritesFiles                             bool     `json:"writesFiles"`
	StoresPromptContent                     bool     `json:"storesPromptContent"`
	StoresMessageBody                       bool     `json:"storesMessageBody"`
	StoresEventData                         bool     `json:"storesEventData"`
	StoresAuditInput                        bool     `json:"storesAuditInput"`
	StoresPermissionRequestPayload          bool     `json:"storesPermissionRequestPayload"`
	StoresPermissionOptionNames             bool     `json:"storesPermissionOptionNames"`
	StoresPermissionWirePayload             bool     `json:"storesPermissionWirePayload"`
	StoresPermissionWireResponse            bool     `json:"storesPermissionWireResponse"`
	StoresToolOutput                        bool     `json:"storesToolOutput"`
	StoresRawInput                          bool     `json:"storesRawInput"`
	StoresRawOutput                         bool     `json:"storesRawOutput"`
	StoresUsageCost                         bool     `json:"storesUsageCost"`
	StoresDiffContent                       bool     `json:"storesDiffContent"`
	StoresFileContent                       bool     `json:"storesFileContent"`
	StoresStdoutStderr                      bool     `json:"storesStdoutStderr"`
}

type permissionOptionRecord struct {
	OptionID string
	Kind     string
}

type permissionRequestRecord struct {
	ID               string
	SessionID        string
	AdapterRunID     string
	ToolCallID       string
	ToolKind         string
	Status           string
	Outcome          string
	SelectedOptionID string
	Options          []permissionOptionRecord
	LocalBehavior    string
	FinalBehavior    string
	StopReason       string
	ErrorClass       string
	Decision         ACPPermissionDecision
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type ACPToolBoundary struct{}

type ACPPermissionBridge struct {
	checker      types.PermissionChecker
	toolBoundary ACPToolBoundary
}

type permissionBoundarySnapshot struct {
	PermissionBridgeMode                    string
	ToolBoundaryMode                        string
	LocalPermissionEngineChecked            bool
	LocalDenyPriority                       bool
	ExternalApprovalCannotBypassLocalPolicy bool
	ExternalApprovalBypassesLocalPolicy     bool
	ClientPermissionRequestEnabled          bool
	ToolKindClassificationCount             int
	DangerousCommandDenied                  bool
	SensitivePathDenied                     bool
	UnknownToolDenied                       bool
}

type permissionRequestLifecycleSnapshot struct {
	PermissionRequestLifecycleMode          string
	ClientPermissionRequestEnabled          bool
	ClientPermissionRequestSent             bool
	PendingPermissionRequestRegistry        bool
	PermissionRequestAskStateRecorded       bool
	PermissionRequestSelectedStateRecorded  bool
	PermissionRequestCancelledStateRecorded bool
	PermissionRequestCancelLinked           bool
	StoresPermissionRequestPayload          bool
	StoresPermissionOptionNames             bool
}

type permissionWireSnapshot struct {
	PermissionWireMode                    string
	ClientPermissionWireReady             bool
	ClientPermissionRequestWireSkeleton   bool
	ClientPermissionResponseWireSkeleton  bool
	PermissionWireRequestRecorded         bool
	PermissionWireResponseMapped          bool
	PermissionWireSelectedOutcomeMapped   bool
	PermissionWireCancelledOutcomeMapped  bool
	PermissionWireOptionIDBoundaryReady   bool
	PermissionWireDispatchesClientRequest bool
	PermissionWireWaitsForClientResponse  bool
	ClientPermissionResponseReceived      bool
	PermissionWireBlockedReasonCount      int
	PermissionWireSummaryCount            int
	StoresPermissionWirePayload           bool
	StoresPermissionWireResponse          bool
}

func NewACPPermissionBridge(checker types.PermissionChecker) ACPPermissionBridge {
	if checker == nil {
		checker = permission.NewEngine(types.ModeDefault)
	}
	return ACPPermissionBridge{
		checker:      checker,
		toolBoundary: ACPToolBoundary{},
	}
}

func NewACPPermissionWireBridge() ACPPermissionWireBridge {
	return ACPPermissionWireBridge{}
}

func KnownACPToolKinds() []string {
	return []string{
		ToolKindRead,
		ToolKindEdit,
		ToolKindDelete,
		ToolKindMove,
		ToolKindSearch,
		ToolKindExecute,
		ToolKindThink,
		ToolKindFetch,
		ToolKindSwitchMode,
		ToolKindOther,
	}
}

func (b ACPToolBoundary) Classify(toolName string) ACPToolClassification {
	safeToolName := sanitizeUpdateIdentifier(toolName)
	if safeToolName == "" {
		safeToolName = "unknown_tool"
	}
	normalized := strings.ToLower(strings.TrimSpace(toolName))
	classification := ACPToolClassification{
		ToolName:           safeToolName,
		Kind:               ToolKindOther,
		PermissionToolName: safeToolName,
		DefaultPolicy:      "deny",
		DeniedByDefault:    true,
		Redacted:           true,
		ExecutesTool:       false,
		WritesFiles:        false,
	}
	switch normalized {
	case "read", "read_file", "view", "cat":
		classification.Kind = ToolKindRead
		classification.PermissionToolName = "read"
		classification.DefaultPolicy = "allow_readonly"
		classification.DeniedByDefault = false
	case "rg", "grep", "search":
		classification.Kind = ToolKindSearch
		classification.PermissionToolName = "grep"
		classification.DefaultPolicy = "allow_readonly"
		classification.DeniedByDefault = false
	case "apply_patch", "write", "write_file", "edit":
		classification.Kind = ToolKindEdit
		classification.PermissionToolName = "write"
		classification.DefaultPolicy = "local_confirmation"
		classification.RequiresPermissionEngine = true
		classification.LocalConfirmationRequired = true
		classification.DeniedByDefault = false
		classification.WritesFiles = true
	case "delete_file", "remove_file", "rm":
		classification.Kind = ToolKindDelete
		classification.PermissionToolName = "delete_file"
		classification.DefaultPolicy = "deny"
		classification.RequiresPermissionEngine = true
		classification.LocalConfirmationRequired = true
		classification.DeniedByDefault = true
	case "move_file", "mv":
		classification.Kind = ToolKindMove
		classification.PermissionToolName = "write"
		classification.DefaultPolicy = "local_confirmation"
		classification.RequiresPermissionEngine = true
		classification.LocalConfirmationRequired = true
		classification.DeniedByDefault = false
		classification.WritesFiles = true
	case "bash", "shell", "powershell", "cmd":
		classification.Kind = ToolKindExecute
		classification.PermissionToolName = "bash"
		classification.DefaultPolicy = "local_confirmation"
		classification.RequiresPermissionEngine = true
		classification.LocalConfirmationRequired = true
		classification.DeniedByDefault = false
	case "web_fetch", "fetch", "open_url":
		classification.Kind = ToolKindFetch
		classification.PermissionToolName = "web_fetch"
		classification.DefaultPolicy = "local_confirmation"
		classification.RequiresPermissionEngine = true
		classification.LocalConfirmationRequired = true
		classification.DeniedByDefault = false
	case "think":
		classification.Kind = ToolKindThink
		classification.PermissionToolName = "think"
		classification.DefaultPolicy = "allow_readonly"
		classification.DeniedByDefault = false
	case "switch_mode":
		classification.Kind = ToolKindSwitchMode
		classification.PermissionToolName = "switch_mode"
		classification.DefaultPolicy = "local_confirmation"
		classification.RequiresPermissionEngine = true
		classification.LocalConfirmationRequired = true
		classification.DeniedByDefault = false
	}
	return classification
}

func newPermissionBoundarySnapshot(sessionID, runID string) permissionBoundarySnapshot {
	bridge := NewACPPermissionBridge(nil)
	dangerous := bridge.Evaluate(ACPPermissionProbe{
		ToolName:  "bash",
		Input:     "rm -rf /",
		SessionID: sessionID,
		CallID:    runID,
	})
	sensitive := bridge.Evaluate(ACPPermissionProbe{
		ToolName:  "write",
		Input:     ".env",
		SessionID: sessionID,
		CallID:    runID,
	})
	unknown := bridge.Evaluate(ACPPermissionProbe{
		ToolName:  "unknown_remote_tool",
		Input:     "opaque target",
		SessionID: sessionID,
		CallID:    runID,
	})
	return permissionBoundarySnapshot{
		PermissionBridgeMode:                    "non_executing_permission_bridge",
		ToolBoundaryMode:                        "non_executing_tool_boundary",
		LocalPermissionEngineChecked:            dangerous.LocalPermissionEngineChecked && sensitive.LocalPermissionEngineChecked,
		LocalDenyPriority:                       true,
		ExternalApprovalCannotBypassLocalPolicy: true,
		ExternalApprovalBypassesLocalPolicy:     false,
		ClientPermissionRequestEnabled:          false,
		ToolKindClassificationCount:             len(KnownACPToolKinds()),
		DangerousCommandDenied:                  dangerous.FinalBehavior == "deny",
		SensitivePathDenied:                     sensitive.FinalBehavior == "deny",
		UnknownToolDenied:                       unknown.FinalBehavior == "deny",
	}
}

func (s *Server) NewPermissionWireReport(request ACPPermissionWireRequest) (ACPPermissionWireReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPermissionWireReport{}, errors.New("sessionId is unknown")
	}
	requestID := sanitizeUpdateIdentifier(request.RequestID)
	if requestID != "" {
		s.mu.Lock()
		record, ok := s.permissionRequests[requestID]
		s.mu.Unlock()
		if !ok {
			return ACPPermissionWireReport{}, errors.New("permission request is unknown")
		}
		if sessionID != "" && record.SessionID != sessionID {
			return ACPPermissionWireReport{}, errors.New("permission request session mismatch")
		}
		adapterRunID := sanitizeUpdateIdentifier(request.AdapterRunID)
		if adapterRunID != "" && record.AdapterRunID != adapterRunID {
			return ACPPermissionWireReport{}, errors.New("adapterRunId does not match permission request")
		}
		request.SessionID = record.SessionID
		request.AdapterRunID = record.AdapterRunID
		request.RequestID = record.ID
		request.ToolCallID = record.ToolCallID
		request.ToolKind = record.ToolKind
		request.Status = record.Status
		request.Outcome = record.Outcome
		request.SelectedOptionID = record.SelectedOptionID
		request.OptionCount = len(record.Options)
	} else if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPermissionWireReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPermissionWireBridge().Evaluate(request)
}

func (s *Server) NewPermissionRequest(request ACPPermissionRequest) (ACPPermissionRequestState, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID == "" {
		return ACPPermissionRequestState{}, errors.New("sessionId is required")
	}
	toolCallID := sanitizeUpdateIdentifier(request.ToolCallID)
	if toolCallID == "" {
		return ACPPermissionRequestState{}, errors.New("toolCallId is required")
	}
	options, err := sanitizePermissionOptions(request.Options)
	if err != nil {
		return ACPPermissionRequestState{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return ACPPermissionRequestState{}, errors.New("sessionId is unknown")
	}
	run, ok := s.activeRuns[sessionID]
	if !ok || !run.PendingResponse {
		return ACPPermissionRequestState{}, errors.New("active prompt run is required")
	}
	if session.Cancelled || run.Cancelled {
		return ACPPermissionRequestState{}, errors.New("session is cancelled")
	}
	adapterRunID := sanitizeUpdateIdentifier(request.AdapterRunID)
	if adapterRunID == "" {
		adapterRunID = run.ID
	}
	if adapterRunID != run.ID {
		return ACPPermissionRequestState{}, errors.New("adapterRunId does not match active prompt run")
	}

	decision := NewACPPermissionBridge(nil).Evaluate(ACPPermissionProbe{
		ToolName:  request.ToolName,
		Input:     request.Input,
		SessionID: sessionID,
		CallID:    toolCallID,
	})
	if decision.FinalBehavior == "deny" {
		return ACPPermissionRequestState{}, errors.New("local policy denied permission request")
	}

	now := time.Now().UTC()
	s.nextPermissionRequestSeq++
	requestID := fmt.Sprintf("alaric-acp-permission-%06d", s.nextPermissionRequestSeq)
	errorClass := "non_executing_permission_request"
	if decision.LocalConfirmationRequired {
		errorClass = "local_confirmation_required"
	}
	record := &permissionRequestRecord{
		ID:            requestID,
		SessionID:     sessionID,
		AdapterRunID:  adapterRunID,
		ToolCallID:    toolCallID,
		ToolKind:      decision.ToolKind,
		Status:        PermissionRequestStatusPending,
		Options:       options,
		LocalBehavior: decision.LocalBehavior,
		FinalBehavior: decision.FinalBehavior,
		StopReason:    StopReasonRefusal,
		ErrorClass:    errorClass,
		Decision:      decision,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	s.permissionRequests[requestID] = record
	run.RequestCount++
	run.PendingRequestCount++
	run.PermissionWire = newPermissionWireSnapshotForRecord(record)
	return permissionRequestStateFromRecord(record, run.RequestCount, run.PendingRequestCount), nil
}

func (s *Server) ResolvePermissionRequest(outcome ACPPermissionRequestOutcome) (ACPPermissionRequestState, error) {
	requestID := sanitizeUpdateIdentifier(outcome.RequestID)
	if requestID == "" {
		return ACPPermissionRequestState{}, errors.New("requestId is required")
	}
	normalizedOutcome := normalizePermissionRequestOutcome(outcome.Outcome)
	if normalizedOutcome == "" {
		return ACPPermissionRequestState{}, errors.New("permission outcome is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record, ok := s.permissionRequests[requestID]
	if !ok {
		return ACPPermissionRequestState{}, errors.New("permission request is unknown")
	}
	if record.Status != PermissionRequestStatusPending {
		return ACPPermissionRequestState{}, errors.New("permission request is already resolved")
	}
	run := s.activeRuns[record.SessionID]
	switch normalizedOutcome {
	case PermissionOutcomeSelected:
		optionID := sanitizeUpdateIdentifier(outcome.OptionID)
		if optionID == "" {
			return ACPPermissionRequestState{}, errors.New("optionId is required for selected permission outcome")
		}
		optionKind, ok := permissionOptionKind(record.Options, optionID)
		if !ok {
			return ACPPermissionRequestState{}, errors.New("optionId is unknown")
		}
		record.Status = PermissionRequestStatusSelected
		record.Outcome = PermissionOutcomeSelected
		record.SelectedOptionID = optionID
		record.StopReason = StopReasonRefusal
		record.ErrorClass = "non_executing_permission_selected"
		if record.Decision.LocalConfirmationRequired {
			record.ErrorClass = "local_confirmation_required"
		}
		if strings.HasPrefix(optionKind, "reject") {
			record.FinalBehavior = "deny"
			record.ErrorClass = "client_rejected_permission"
		}
	case PermissionOutcomeCancelled:
		record.Status = PermissionRequestStatusCancelled
		record.Outcome = PermissionOutcomeCancelled
		record.FinalBehavior = "deny"
		record.StopReason = StopReasonCancelled
		record.ErrorClass = "client_cancelled"
	default:
		return ACPPermissionRequestState{}, errors.New("permission outcome is unsupported")
	}
	record.UpdatedAt = time.Now().UTC()
	decrementPendingPermissionRequest(run)
	if run != nil {
		run.PermissionWire = newPermissionWireSnapshotForRecord(record)
	}
	return permissionRequestStateFromRecord(record, requestCountForRun(run, record), pendingPermissionRequestCountForRun(run, record)), nil
}

func (s *Server) PermissionRequestState(requestID string) (ACPPermissionRequestState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	record, ok := s.permissionRequests[sanitizeUpdateIdentifier(requestID)]
	if !ok {
		return ACPPermissionRequestState{}, false
	}
	run := s.activeRuns[record.SessionID]
	return permissionRequestStateFromRecord(record, requestCountForRun(run, record), pendingPermissionRequestCountForRun(run, record)), true
}

func (b ACPPermissionBridge) Evaluate(probe ACPPermissionProbe) ACPPermissionDecision {
	classification := b.toolBoundary.Classify(probe.ToolName)
	decision := types.PermissionDecision{
		Behavior: "deny",
		Reason:   "ACP tool boundary denied this tool kind before execution",
		Rule:     "acp_tool_boundary_" + classification.Kind,
	}
	engineChecked := false
	if !classification.DeniedByDefault {
		checker := b.checker
		if checker == nil {
			checker = permission.NewEngine(types.ModeDefault)
		}
		decision = checker.Check(classification.PermissionToolName, probe.Input, types.ToolContext{
			SessionID: probe.SessionID,
			CallID:    probe.CallID,
		})
		engineChecked = true
	}

	localBehavior := normalizePermissionBehavior(decision.Behavior)
	finalBehavior := localBehavior
	if probe.ExternalOutcome == PermissionOutcomeCancelled && localBehavior == "ask" {
		finalBehavior = "deny"
	}
	return ACPPermissionDecision{
		ToolName:                                classification.ToolName,
		ToolKind:                                classification.Kind,
		PermissionToolName:                      classification.PermissionToolName,
		LocalBehavior:                           localBehavior,
		LocalReason:                             sanitizeStatusText(decision.Reason),
		LocalRule:                               sanitizeStatusText(decision.Rule),
		FinalBehavior:                           finalBehavior,
		ExternalOutcome:                         normalizePermissionOutcome(probe.ExternalOutcome),
		LocalPermissionEngineChecked:            engineChecked,
		LocalDenyPriority:                       true,
		LocalConfirmationRequired:               classification.LocalConfirmationRequired || localBehavior == "ask",
		ExternalApprovalCannotBypassLocalPolicy: true,
		ExternalApprovalBypassesLocalPolicy:     false,
		ClientPermissionRequestEnabled:          false,
		ExecutesTools:                           false,
		WritesFiles:                             false,
		StoresRawInput:                          false,
		StoresRawOutput:                         false,
	}
}

func (b ACPPermissionWireBridge) Evaluate(request ACPPermissionWireRequest) (ACPPermissionWireReport, error) {
	if request.OptionCount < 0 {
		return ACPPermissionWireReport{}, errors.New("option count cannot be negative")
	}
	source := sanitizeUpdateIdentifier(request.Source)
	if source == "" {
		source = MethodSessionRequestPermission
	}
	status := normalizePermissionRequestStatus(request.Status)
	outcome := normalizePermissionOutcome(request.Outcome)
	requestRecorded := sanitizeUpdateIdentifier(request.RequestID) != "" ||
		sanitizeUpdateIdentifier(request.ToolCallID) != "" ||
		status != "" ||
		request.OptionCount > 0
	responseMapped := outcome != "" || status == PermissionRequestStatusSelected || status == PermissionRequestStatusCancelled
	if outcome == "" {
		switch status {
		case PermissionRequestStatusSelected:
			outcome = PermissionOutcomeSelected
		case PermissionRequestStatusCancelled:
			outcome = PermissionOutcomeCancelled
		}
	}
	summaryCount := 0
	if requestRecorded || responseMapped {
		summaryCount = 1
	}
	blockedReasons := []string{
		"client_permission_request_dispatch_disabled",
		"client_permission_response_wait_disabled",
		"permission_wire_payload_storage_disabled",
	}
	return ACPPermissionWireReport{
		Mode:                                    "non_executing_client_permission_wire",
		SessionID:                               sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                            sanitizeUpdateIdentifier(request.AdapterRunID),
		RequestID:                               sanitizeUpdateIdentifier(request.RequestID),
		ToolCallID:                              sanitizeUpdateIdentifier(request.ToolCallID),
		ToolKind:                                sanitizeStatusText(request.ToolKind),
		Source:                                  source,
		Readiness:                               "skeleton_ready",
		Ready:                                   true,
		Status:                                  status,
		Outcome:                                 outcome,
		SelectedOptionID:                        sanitizeUpdateIdentifier(request.SelectedOptionID),
		OptionCount:                             request.OptionCount,
		SafeSummary:                             "client permission request/response wire skeleton ready",
		BlockedReasons:                          blockedReasons,
		ClientPermissionWireReady:               true,
		ClientPermissionRequestWireSkeleton:     true,
		ClientPermissionResponseWireSkeleton:    true,
		PermissionWireRequestRecorded:           requestRecorded,
		PermissionWireResponseMapped:            responseMapped,
		PermissionWireSelectedOutcomeMapped:     true,
		PermissionWireCancelledOutcomeMapped:    true,
		PermissionWireOptionIDBoundaryReady:     true,
		PermissionWireDispatchesClientRequest:   false,
		PermissionWireWaitsForClientResponse:    false,
		ClientPermissionResponseReceived:        false,
		PermissionWireSummaryCount:              summaryCount,
		LocalPolicyAuthoritative:                true,
		LocalDenyPriority:                       true,
		ExternalApprovalCannotBypassLocalPolicy: true,
		ExternalApprovalBypassesLocalPolicy:     false,
		ClientPermissionRequestEnabled:          false,
		ClientPermissionRequestSent:             false,
		Redacted:                                true,
		ExecutesPrompt:                          false,
		ExecutesTools:                           false,
		WritesFiles:                             false,
		StoresPromptContent:                     false,
		StoresMessageBody:                       false,
		StoresEventData:                         false,
		StoresAuditInput:                        false,
		StoresPermissionRequestPayload:          false,
		StoresPermissionOptionNames:             false,
		StoresPermissionWirePayload:             false,
		StoresPermissionWireResponse:            false,
		StoresToolOutput:                        false,
		StoresRawInput:                          false,
		StoresRawOutput:                         false,
		StoresUsageCost:                         false,
		StoresDiffContent:                       false,
		StoresFileContent:                       false,
		StoresStdoutStderr:                      false,
	}, nil
}

func newPermissionRequestLifecycleSnapshot() permissionRequestLifecycleSnapshot {
	return permissionRequestLifecycleSnapshot{
		PermissionRequestLifecycleMode:          "non_executing_request_permission_lifecycle",
		ClientPermissionRequestEnabled:          false,
		ClientPermissionRequestSent:             false,
		PendingPermissionRequestRegistry:        true,
		PermissionRequestAskStateRecorded:       true,
		PermissionRequestSelectedStateRecorded:  true,
		PermissionRequestCancelledStateRecorded: true,
		PermissionRequestCancelLinked:           true,
		StoresPermissionRequestPayload:          false,
		StoresPermissionOptionNames:             false,
	}
}

func newPermissionWireSnapshot(status, outcome string) permissionWireSnapshot {
	report, err := NewACPPermissionWireBridge().Evaluate(ACPPermissionWireRequest{
		Status:  status,
		Outcome: outcome,
		Source:  MethodSessionRequestPermission,
	})
	if err != nil {
		return permissionWireSnapshot{
			PermissionWireMode:                    "non_executing_client_permission_wire",
			PermissionWireOptionIDBoundaryReady:   true,
			PermissionWireDispatchesClientRequest: false,
			PermissionWireWaitsForClientResponse:  false,
			ClientPermissionResponseReceived:      false,
			PermissionWireBlockedReasonCount:      1,
			StoresPermissionWirePayload:           false,
			StoresPermissionWireResponse:          false,
		}
	}
	return permissionWireSnapshotFromReport(report)
}

func newPermissionWireSnapshotForRecord(record *permissionRequestRecord) permissionWireSnapshot {
	if record == nil {
		return newPermissionWireSnapshot("", "")
	}
	report, err := NewACPPermissionWireBridge().Evaluate(ACPPermissionWireRequest{
		SessionID:        record.SessionID,
		AdapterRunID:     record.AdapterRunID,
		RequestID:        record.ID,
		ToolCallID:       record.ToolCallID,
		ToolKind:         record.ToolKind,
		Status:           record.Status,
		Outcome:          record.Outcome,
		SelectedOptionID: record.SelectedOptionID,
		OptionCount:      len(record.Options),
		Source:           MethodSessionRequestPermission,
	})
	if err != nil {
		return newPermissionWireSnapshot(record.Status, record.Outcome)
	}
	return permissionWireSnapshotFromReport(report)
}

func permissionWireSnapshotFromReport(report ACPPermissionWireReport) permissionWireSnapshot {
	return permissionWireSnapshot{
		PermissionWireMode:                    report.Mode,
		ClientPermissionWireReady:             report.ClientPermissionWireReady,
		ClientPermissionRequestWireSkeleton:   report.ClientPermissionRequestWireSkeleton,
		ClientPermissionResponseWireSkeleton:  report.ClientPermissionResponseWireSkeleton,
		PermissionWireRequestRecorded:         report.PermissionWireRequestRecorded,
		PermissionWireResponseMapped:          report.PermissionWireResponseMapped,
		PermissionWireSelectedOutcomeMapped:   report.PermissionWireSelectedOutcomeMapped,
		PermissionWireCancelledOutcomeMapped:  report.PermissionWireCancelledOutcomeMapped,
		PermissionWireOptionIDBoundaryReady:   report.PermissionWireOptionIDBoundaryReady,
		PermissionWireDispatchesClientRequest: report.PermissionWireDispatchesClientRequest,
		PermissionWireWaitsForClientResponse:  report.PermissionWireWaitsForClientResponse,
		ClientPermissionResponseReceived:      report.ClientPermissionResponseReceived,
		PermissionWireBlockedReasonCount:      len(report.BlockedReasons),
		PermissionWireSummaryCount:            report.PermissionWireSummaryCount,
		StoresPermissionWirePayload:           report.StoresPermissionWirePayload,
		StoresPermissionWireResponse:          report.StoresPermissionWireResponse,
	}
}

func normalizePermissionBehavior(behavior string) string {
	switch strings.TrimSpace(strings.ToLower(behavior)) {
	case "allow", "ask", "deny":
		return strings.TrimSpace(strings.ToLower(behavior))
	default:
		return "deny"
	}
}

func normalizePermissionOutcome(outcome string) string {
	switch strings.TrimSpace(strings.ToLower(outcome)) {
	case PermissionOutcomeSelected:
		return PermissionOutcomeSelected
	case PermissionOutcomeCancelled:
		return PermissionOutcomeCancelled
	default:
		return ""
	}
}

func normalizePermissionRequestOutcome(outcome string) string {
	return normalizePermissionOutcome(outcome)
}

func normalizePermissionRequestStatus(status string) string {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case PermissionRequestStatusPending:
		return PermissionRequestStatusPending
	case PermissionRequestStatusSelected:
		return PermissionRequestStatusSelected
	case PermissionRequestStatusCancelled:
		return PermissionRequestStatusCancelled
	default:
		return ""
	}
}

func sanitizePermissionOptions(options []ACPPermissionOption) ([]permissionOptionRecord, error) {
	if len(options) == 0 {
		return nil, errors.New("permission options are required")
	}
	seen := make(map[string]struct{}, len(options))
	records := make([]permissionOptionRecord, 0, len(options))
	for _, option := range options {
		optionID := sanitizeUpdateIdentifier(option.OptionID)
		if optionID == "" {
			return nil, errors.New("permission optionId is required")
		}
		if _, exists := seen[optionID]; exists {
			return nil, errors.New("permission optionId must be unique")
		}
		kind := normalizePermissionOptionKind(option.Kind)
		if kind == "" {
			return nil, errors.New("permission option kind is invalid")
		}
		if sanitizeUpdateTitle(option.Name) == "" {
			return nil, errors.New("permission option name is required")
		}
		seen[optionID] = struct{}{}
		records = append(records, permissionOptionRecord{OptionID: optionID, Kind: kind})
	}
	return records, nil
}

func normalizePermissionOptionKind(kind string) string {
	switch strings.TrimSpace(strings.ToLower(kind)) {
	case PermissionOptionKindAllowOnce:
		return PermissionOptionKindAllowOnce
	case PermissionOptionKindAllowAlways:
		return PermissionOptionKindAllowAlways
	case PermissionOptionKindRejectOnce:
		return PermissionOptionKindRejectOnce
	case PermissionOptionKindRejectAlways:
		return PermissionOptionKindRejectAlways
	default:
		return ""
	}
}

func permissionOptionKind(options []permissionOptionRecord, optionID string) (string, bool) {
	for _, option := range options {
		if option.OptionID == optionID {
			return option.Kind, true
		}
	}
	return "", false
}

func permissionRequestStateFromRecord(record *permissionRequestRecord, requestCount, pendingRequestCount int) ACPPermissionRequestState {
	if record == nil {
		return ACPPermissionRequestState{}
	}
	boundary := newPermissionRequestLifecycleSnapshot()
	permissionWire := newPermissionWireSnapshotForRecord(record)
	selectedRequiresLocalConfirm := record.Status == PermissionRequestStatusSelected && record.Decision.LocalConfirmationRequired
	cancelledDeniesPendingAsk := record.Status == PermissionRequestStatusCancelled && record.LocalBehavior == "ask"
	return ACPPermissionRequestState{
		Mode:                                    boundary.PermissionRequestLifecycleMode,
		RequestID:                               record.ID,
		SessionID:                               sanitizeUpdateIdentifier(record.SessionID),
		AdapterRunID:                            sanitizeUpdateIdentifier(record.AdapterRunID),
		ToolCallID:                              sanitizeUpdateIdentifier(record.ToolCallID),
		ToolKind:                                record.ToolKind,
		Status:                                  record.Status,
		Outcome:                                 record.Outcome,
		SelectedOptionID:                        sanitizeUpdateIdentifier(record.SelectedOptionID),
		OptionCount:                             len(record.Options),
		PermissionRequestCount:                  requestCount,
		PendingPermissionRequestCount:           pendingRequestCount,
		LocalBehavior:                           record.LocalBehavior,
		FinalBehavior:                           record.FinalBehavior,
		StopReason:                              record.StopReason,
		ErrorClass:                              record.ErrorClass,
		LocalPermissionEngineChecked:            record.Decision.LocalPermissionEngineChecked,
		LocalPolicyAuthoritative:                true,
		LocalDenyPriority:                       record.Decision.LocalDenyPriority,
		LocalConfirmationRequired:               record.Decision.LocalConfirmationRequired,
		ExternalSelectedRequiresLocalConfirm:    selectedRequiresLocalConfirm,
		ExternalApprovalCannotBypassLocalPolicy: record.Decision.ExternalApprovalCannotBypassLocalPolicy,
		ExternalApprovalBypassesLocalPolicy:     record.Decision.ExternalApprovalBypassesLocalPolicy,
		ExternalCancelledDeniesPendingAsk:       cancelledDeniesPendingAsk,
		ClientPermissionRequestEnabled:          boundary.ClientPermissionRequestEnabled,
		ClientPermissionRequestSent:             boundary.ClientPermissionRequestSent,
		PendingPermissionRequestRegistry:        boundary.PendingPermissionRequestRegistry,
		PermissionRequestAskStateRecorded:       boundary.PermissionRequestAskStateRecorded,
		PermissionRequestSelectedStateRecorded:  boundary.PermissionRequestSelectedStateRecorded,
		PermissionRequestCancelledStateRecorded: boundary.PermissionRequestCancelledStateRecorded,
		PermissionRequestCancelLinked:           boundary.PermissionRequestCancelLinked,
		PermissionWireMode:                      permissionWire.PermissionWireMode,
		ClientPermissionWireReady:               permissionWire.ClientPermissionWireReady,
		ClientPermissionRequestWireSkeleton:     permissionWire.ClientPermissionRequestWireSkeleton,
		ClientPermissionResponseWireSkeleton:    permissionWire.ClientPermissionResponseWireSkeleton,
		PermissionWireRequestRecorded:           permissionWire.PermissionWireRequestRecorded,
		PermissionWireResponseMapped:            permissionWire.PermissionWireResponseMapped,
		PermissionWireSelectedOutcomeMapped:     permissionWire.PermissionWireSelectedOutcomeMapped,
		PermissionWireCancelledOutcomeMapped:    permissionWire.PermissionWireCancelledOutcomeMapped,
		PermissionWireOptionIDBoundaryReady:     permissionWire.PermissionWireOptionIDBoundaryReady,
		PermissionWireDispatchesClientRequest:   permissionWire.PermissionWireDispatchesClientRequest,
		PermissionWireWaitsForClientResponse:    permissionWire.PermissionWireWaitsForClientResponse,
		ClientPermissionResponseReceived:        permissionWire.ClientPermissionResponseReceived,
		PermissionWireBlockedReasonCount:        permissionWire.PermissionWireBlockedReasonCount,
		PermissionWireSummaryCount:              permissionWire.PermissionWireSummaryCount,
		Redacted:                                true,
		ExecutesPrompt:                          false,
		ExecutesTools:                           false,
		WritesFiles:                             false,
		StoresPromptContent:                     false,
		StoresMessageBody:                       false,
		StoresEventData:                         false,
		StoresAuditInput:                        false,
		StoresPermissionRequestPayload:          boundary.StoresPermissionRequestPayload,
		StoresPermissionOptionNames:             boundary.StoresPermissionOptionNames,
		StoresPermissionWirePayload:             permissionWire.StoresPermissionWirePayload,
		StoresPermissionWireResponse:            permissionWire.StoresPermissionWireResponse,
		StoresToolOutput:                        false,
		StoresRawInput:                          false,
		StoresRawOutput:                         false,
		StoresUsageCost:                         false,
		StoresDiffContent:                       false,
		StoresFileContent:                       false,
		StoresStdoutStderr:                      false,
	}
}

func requestCountForRun(run *promptRun, record *permissionRequestRecord) int {
	if run != nil {
		return run.RequestCount
	}
	if record != nil {
		return 1
	}
	return 0
}

func pendingPermissionRequestCountForRun(run *promptRun, record *permissionRequestRecord) int {
	if run != nil {
		return run.PendingRequestCount
	}
	if record != nil && record.Status == PermissionRequestStatusPending {
		return 1
	}
	return 0
}

func decrementPendingPermissionRequest(run *promptRun) {
	if run != nil && run.PendingRequestCount > 0 {
		run.PendingRequestCount--
	}
}

func cancelPendingPermissionRequestsLocked(records map[string]*permissionRequestRecord, run *promptRun, cancelledAt time.Time, errorClass string) {
	if run == nil {
		return
	}
	if cancelledAt.IsZero() {
		cancelledAt = time.Now().UTC()
	}
	stopReason := StopReasonRefusal
	if errorClass == "client_cancelled" {
		stopReason = StopReasonCancelled
	}
	for _, record := range records {
		if record == nil ||
			record.SessionID != run.SessionID ||
			record.AdapterRunID != run.ID ||
			record.Status != PermissionRequestStatusPending {
			continue
		}
		record.Status = PermissionRequestStatusCancelled
		record.Outcome = PermissionOutcomeCancelled
		record.FinalBehavior = "deny"
		record.StopReason = stopReason
		record.ErrorClass = errorClass
		record.UpdatedAt = cancelledAt
		decrementPendingPermissionRequest(run)
		run.PermissionWire = newPermissionWireSnapshotForRecord(record)
	}
}

func normalizeConfirmationState(outcome string) string {
	switch normalizePermissionOutcome(outcome) {
	case PermissionOutcomeSelected:
		return ConfirmationStateSelected
	case PermissionOutcomeCancelled:
		return ConfirmationStateCancelled
	default:
		return ConfirmationStateAsk
	}
}

func confirmationErrorClass(decision ACPPermissionDecision, state string) string {
	if state == ConfirmationStateCancelled {
		return "client_cancelled"
	}
	if decision.FinalBehavior == "deny" {
		return "local_policy_denied"
	}
	if decision.LocalConfirmationRequired {
		return "local_confirmation_required"
	}
	return "non_executing_confirmation"
}

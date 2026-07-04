package acp

import (
	"errors"
	"regexp"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

var auditClassUnsafeChars = regexp.MustCompile(`[^a-z0-9_.-]+`)

const (
	ConfirmationStateAsk       = "ask"
	ConfirmationStateSelected  = PermissionOutcomeSelected
	ConfirmationStateCancelled = PermissionOutcomeCancelled
)

type ACPAuditEvent struct {
	Method           string
	SessionID        string
	AdapterRunID     string
	ToolName         string
	Decision         string
	StopReason       string
	PlanUpdateCount  int
	ToolUpdateCount  int
	UsageUpdateCount int
	ErrorClass       string
}

type ACPAuditSummary struct {
	Mode                string `json:"mode"`
	Method              string `json:"method"`
	SessionID           string `json:"sessionId,omitempty"`
	AdapterRunID        string `json:"adapterRunId,omitempty"`
	ToolKind            string `json:"toolKind"`
	Decision            string `json:"decision,omitempty"`
	StopReason          string `json:"stopReason,omitempty"`
	PlanUpdateCount     int    `json:"planUpdateCount"`
	ToolUpdateCount     int    `json:"toolUpdateCount"`
	UsageUpdateCount    int    `json:"usageUpdateCount"`
	TotalUpdateCount    int    `json:"totalUpdateCount"`
	ErrorClass          string `json:"errorClass,omitempty"`
	Redacted            bool   `json:"redacted"`
	ExecutesPrompt      bool   `json:"executesPrompt"`
	ExecutesTools       bool   `json:"executesTools"`
	WritesFiles         bool   `json:"writesFiles"`
	StoresPromptContent bool   `json:"storesPromptContent"`
	StoresMessageBody   bool   `json:"storesMessageBody"`
	StoresEventData     bool   `json:"storesEventData"`
	StoresAuditInput    bool   `json:"storesAuditInput"`
	StoresToolOutput    bool   `json:"storesToolOutput"`
	StoresRawInput      bool   `json:"storesRawInput"`
	StoresRawOutput     bool   `json:"storesRawOutput"`
	StoresUsageCost     bool   `json:"storesUsageCost"`
	StoresDiffContent   bool   `json:"storesDiffContent"`
	StoresFileContent   bool   `json:"storesFileContent"`
	StoresStdoutStderr  bool   `json:"storesStdoutStderr"`
}

type ACPConfirmationRequest struct {
	Method          string
	SessionID       string
	AdapterRunID    string
	ToolName        string
	Input           string
	ExternalOutcome string
}

type ACPConfirmationDecision struct {
	Mode                                    string          `json:"mode"`
	Method                                  string          `json:"method"`
	SessionID                               string          `json:"sessionId,omitempty"`
	AdapterRunID                            string          `json:"adapterRunId,omitempty"`
	ToolKind                                string          `json:"toolKind"`
	ConfirmationState                       string          `json:"confirmationState"`
	LocalBehavior                           string          `json:"localBehavior"`
	FinalBehavior                           string          `json:"finalBehavior"`
	ExternalOutcome                         string          `json:"externalOutcome,omitempty"`
	StopReason                              string          `json:"stopReason"`
	ErrorClass                              string          `json:"errorClass"`
	AuditSummary                            ACPAuditSummary `json:"auditSummary"`
	LocalPermissionEngineChecked            bool            `json:"localPermissionEngineChecked"`
	LocalPolicyAuthoritative                bool            `json:"localPolicyAuthoritative"`
	LocalDenyPriority                       bool            `json:"localDenyPriority"`
	LocalConfirmationRequired               bool            `json:"localConfirmationRequired"`
	ExternalSelectedRequiresLocalConfirm    bool            `json:"externalSelectedRequiresLocalConfirm"`
	ExternalApprovalCannotBypassLocalPolicy bool            `json:"externalApprovalCannotBypassLocalPolicy"`
	ExternalApprovalBypassesLocalPolicy     bool            `json:"externalApprovalBypassesLocalPolicy"`
	ExternalCancelledDeniesPendingAsk       bool            `json:"externalCancelledDeniesPendingAsk"`
	ClientPermissionRequestEnabled          bool            `json:"clientPermissionRequestEnabled"`
	Redacted                                bool            `json:"redacted"`
	ExecutesPrompt                          bool            `json:"executesPrompt"`
	ExecutesTools                           bool            `json:"executesTools"`
	WritesFiles                             bool            `json:"writesFiles"`
	StoresPromptContent                     bool            `json:"storesPromptContent"`
	StoresMessageBody                       bool            `json:"storesMessageBody"`
	StoresEventData                         bool            `json:"storesEventData"`
	StoresAuditInput                        bool            `json:"storesAuditInput"`
	StoresToolOutput                        bool            `json:"storesToolOutput"`
	StoresRawInput                          bool            `json:"storesRawInput"`
	StoresRawOutput                         bool            `json:"storesRawOutput"`
	StoresUsageCost                         bool            `json:"storesUsageCost"`
	StoresDiffContent                       bool            `json:"storesDiffContent"`
	StoresFileContent                       bool            `json:"storesFileContent"`
	StoresStdoutStderr                      bool            `json:"storesStdoutStderr"`
}

type ACPAuditSink struct {
	toolBoundary ACPToolBoundary
}

type ACPConfirmationBroker struct {
	permissionBridge ACPPermissionBridge
	auditSink        ACPAuditSink
}

type auditSinkSnapshot struct {
	AuditSinkMode           string
	AuditSummarySkeleton    bool
	AuditMethodRecorded     bool
	AuditRunIDRecorded      bool
	AuditToolKindRecorded   bool
	AuditDecisionRecorded   bool
	AuditStopReasonRecorded bool
	AuditCountsRecorded     bool
	AuditErrorClassRecorded bool
	StoresAuditInput        bool
}

type confirmationBrokerSnapshot struct {
	ConfirmationBrokerMode               string
	ConfirmationAskStateRecorded         bool
	ConfirmationSelectedStateRecorded    bool
	ConfirmationCancelledStateRecorded   bool
	LocalPolicyAuthoritative             bool
	ExternalSelectedRequiresLocalConfirm bool
	ConfirmationAuditLinked              bool
	StoresAuditInput                     bool
}

func NewACPAuditSink() ACPAuditSink {
	return ACPAuditSink{toolBoundary: ACPToolBoundary{}}
}

func NewACPConfirmationBroker(checker types.PermissionChecker) ACPConfirmationBroker {
	return ACPConfirmationBroker{
		permissionBridge: NewACPPermissionBridge(checker),
		auditSink:        NewACPAuditSink(),
	}
}

func (s *Server) NewAuditSummary(event ACPAuditEvent) (ACPAuditSummary, error) {
	if strings.TrimSpace(event.SessionID) != "" && !s.hasSession(event.SessionID) {
		return ACPAuditSummary{}, errors.New("sessionId is unknown")
	}
	return NewACPAuditSink().Summarize(event)
}

func (s *Server) NewConfirmationDecision(request ACPConfirmationRequest) (ACPConfirmationDecision, error) {
	if strings.TrimSpace(request.SessionID) != "" && !s.hasSession(request.SessionID) {
		return ACPConfirmationDecision{}, errors.New("sessionId is unknown")
	}
	return NewACPConfirmationBroker(nil).Evaluate(request)
}

func (a ACPAuditSink) Summarize(event ACPAuditEvent) (ACPAuditSummary, error) {
	method := sanitizeUpdateIdentifier(event.Method)
	if method == "" {
		return ACPAuditSummary{}, errors.New("audit method is required")
	}
	if event.PlanUpdateCount < 0 || event.ToolUpdateCount < 0 || event.UsageUpdateCount < 0 {
		return ACPAuditSummary{}, errors.New("audit update counts must be non-negative")
	}

	classification := a.toolBoundary.Classify(event.ToolName)
	summary := ACPAuditSummary{
		Mode:                "non_executing_audit_sink",
		Method:              method,
		SessionID:           sanitizeUpdateIdentifier(event.SessionID),
		AdapterRunID:        sanitizeUpdateIdentifier(event.AdapterRunID),
		ToolKind:            classification.Kind,
		Decision:            normalizeAuditDecision(event.Decision),
		StopReason:          normalizeAuditStopReason(event.StopReason),
		PlanUpdateCount:     event.PlanUpdateCount,
		ToolUpdateCount:     event.ToolUpdateCount,
		UsageUpdateCount:    event.UsageUpdateCount,
		TotalUpdateCount:    event.PlanUpdateCount + event.ToolUpdateCount + event.UsageUpdateCount,
		ErrorClass:          sanitizeAuditClass(event.ErrorClass),
		Redacted:            true,
		ExecutesPrompt:      false,
		ExecutesTools:       false,
		WritesFiles:         false,
		StoresPromptContent: false,
		StoresMessageBody:   false,
		StoresEventData:     false,
		StoresAuditInput:    false,
		StoresToolOutput:    false,
		StoresRawInput:      false,
		StoresRawOutput:     false,
		StoresUsageCost:     false,
		StoresDiffContent:   false,
		StoresFileContent:   false,
		StoresStdoutStderr:  false,
	}
	return summary, nil
}

func (b ACPConfirmationBroker) Evaluate(request ACPConfirmationRequest) (ACPConfirmationDecision, error) {
	method := sanitizeUpdateIdentifier(request.Method)
	if method == "" {
		return ACPConfirmationDecision{}, errors.New("confirmation method is required")
	}
	bridge := b.permissionBridge
	if bridge.checker == nil {
		bridge = NewACPPermissionBridge(nil)
	}
	permissionDecision := bridge.Evaluate(ACPPermissionProbe{
		ToolName:        request.ToolName,
		Input:           request.Input,
		SessionID:       request.SessionID,
		CallID:          request.AdapterRunID,
		ExternalOutcome: request.ExternalOutcome,
	})
	state := normalizeConfirmationState(request.ExternalOutcome)
	stopReason := StopReasonRefusal
	if state == ConfirmationStateCancelled {
		stopReason = StopReasonCancelled
	}
	errorClass := confirmationErrorClass(permissionDecision, state)
	auditSummary, err := b.auditSink.Summarize(ACPAuditEvent{
		Method:           method,
		SessionID:        request.SessionID,
		AdapterRunID:     request.AdapterRunID,
		ToolName:         request.ToolName,
		Decision:         permissionDecision.FinalBehavior,
		StopReason:       stopReason,
		PlanUpdateCount:  0,
		ToolUpdateCount:  0,
		UsageUpdateCount: 0,
		ErrorClass:       errorClass,
	})
	if err != nil {
		return ACPConfirmationDecision{}, err
	}
	return ACPConfirmationDecision{
		Mode:                                    "non_executing_confirmation_broker",
		Method:                                  method,
		SessionID:                               sanitizeUpdateIdentifier(request.SessionID),
		AdapterRunID:                            sanitizeUpdateIdentifier(request.AdapterRunID),
		ToolKind:                                permissionDecision.ToolKind,
		ConfirmationState:                       state,
		LocalBehavior:                           permissionDecision.LocalBehavior,
		FinalBehavior:                           permissionDecision.FinalBehavior,
		ExternalOutcome:                         permissionDecision.ExternalOutcome,
		StopReason:                              stopReason,
		ErrorClass:                              errorClass,
		AuditSummary:                            auditSummary,
		LocalPermissionEngineChecked:            permissionDecision.LocalPermissionEngineChecked,
		LocalPolicyAuthoritative:                true,
		LocalDenyPriority:                       permissionDecision.LocalDenyPriority,
		LocalConfirmationRequired:               permissionDecision.LocalConfirmationRequired,
		ExternalSelectedRequiresLocalConfirm:    state == ConfirmationStateSelected && permissionDecision.LocalConfirmationRequired,
		ExternalApprovalCannotBypassLocalPolicy: permissionDecision.ExternalApprovalCannotBypassLocalPolicy,
		ExternalApprovalBypassesLocalPolicy:     permissionDecision.ExternalApprovalBypassesLocalPolicy,
		ExternalCancelledDeniesPendingAsk:       state == ConfirmationStateCancelled && permissionDecision.LocalBehavior == "ask",
		ClientPermissionRequestEnabled:          false,
		Redacted:                                true,
		ExecutesPrompt:                          false,
		ExecutesTools:                           false,
		WritesFiles:                             false,
		StoresPromptContent:                     false,
		StoresMessageBody:                       false,
		StoresEventData:                         false,
		StoresAuditInput:                        false,
		StoresToolOutput:                        false,
		StoresRawInput:                          false,
		StoresRawOutput:                         false,
		StoresUsageCost:                         false,
		StoresDiffContent:                       false,
		StoresFileContent:                       false,
		StoresStdoutStderr:                      false,
	}, nil
}

func newAuditSinkSnapshot() auditSinkSnapshot {
	return auditSinkSnapshot{
		AuditSinkMode:           "non_executing_audit_sink",
		AuditSummarySkeleton:    true,
		AuditMethodRecorded:     true,
		AuditRunIDRecorded:      true,
		AuditToolKindRecorded:   true,
		AuditDecisionRecorded:   true,
		AuditStopReasonRecorded: true,
		AuditCountsRecorded:     true,
		AuditErrorClassRecorded: true,
		StoresAuditInput:        false,
	}
}

func newConfirmationBrokerSnapshot() confirmationBrokerSnapshot {
	return confirmationBrokerSnapshot{
		ConfirmationBrokerMode:               "non_executing_confirmation_broker",
		ConfirmationAskStateRecorded:         true,
		ConfirmationSelectedStateRecorded:    true,
		ConfirmationCancelledStateRecorded:   true,
		LocalPolicyAuthoritative:             true,
		ExternalSelectedRequiresLocalConfirm: true,
		ConfirmationAuditLinked:              true,
		StoresAuditInput:                     false,
	}
}

func normalizeAuditDecision(decision string) string {
	normalized := strings.TrimSpace(strings.ToLower(decision))
	switch normalized {
	case "allow", "ask", "deny", PermissionOutcomeSelected, PermissionOutcomeCancelled, StopReasonRefusal, "error":
		return normalized
	default:
		return sanitizeAuditClass(decision)
	}
}

func normalizeAuditStopReason(stopReason string) string {
	normalized := strings.TrimSpace(strings.ToLower(stopReason))
	switch normalized {
	case StopReasonRefusal, StopReasonCancelled:
		return normalized
	default:
		return sanitizeAuditClass(stopReason)
	}
}

func sanitizeAuditClass(value string) string {
	safe := strings.ToLower(sanitizeStatusText(value))
	safe = auditClassUnsafeChars.ReplaceAllString(safe, "_")
	safe = strings.Trim(safe, "._-")
	runes := []rune(safe)
	if len(runes) > maxUpdateIDRunes {
		safe = string(runes[:maxUpdateIDRunes])
	}
	return safe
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

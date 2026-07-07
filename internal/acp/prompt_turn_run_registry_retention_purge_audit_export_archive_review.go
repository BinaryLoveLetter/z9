package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheck struct {
	Condition                                                         string `json:"condition"`
	RequiredState                                                     string `json:"requiredState"`
	ActualState                                                       string `json:"actualState"`
	Ready                                                             bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview"`
	BlockedReason                                                     string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMode                             string `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEvaluatesPurgeAuditExportArchive bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEvaluatesPurgeAuditExportArchive"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewKillSwitchDisengaged             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPolicyReady                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRemoteEndpointClosed             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewNoStorePolicyReady               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount               int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount                       int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSummaryCount                     int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPassesControl                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsModelRunner                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsToolRunner                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsModelRunner                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsToolRunner                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCompletesPrompt                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDispatchesClientResponse         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent                     bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload                    bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport
	Mode                                                              string                                                                `json:"mode"`
	SessionID                                                         string                                                                `json:"sessionId,omitempty"`
	AdapterRunID                                                      string                                                                `json:"adapterRunId,omitempty"`
	Source                                                            string                                                                `json:"source"`
	StopReason                                                        string                                                                `json:"stopReason"`
	Readiness                                                         string                                                                `json:"readiness"`
	Ready                                                             bool                                                                  `json:"ready"`
	SafeSummary                                                       string                                                                `json:"safeSummary"`
	BlockedReasons                                                    []string                                                              `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewChecks []ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewChecks"`
	RunRegistryRetentionPurgeAuditExportArchiveReadiness              string                                                                `json:"runRegistryRetentionPurgeAuditExportArchiveReadiness"`
	RunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount     int                                                                   `json:"runRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportArchiveCheckCount             int                                                                   `json:"runRegistryRetentionPurgeAuditExportArchiveCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportArchive")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportArchiveReadiness", "RunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportArchiveCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_archive", "prompt_turn_run_registry_retention_purge_audit_export_archive_review_archive_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPurgeAuditExportArchiveReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_review", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview", "prompt_turn_run_registry_retention_purge_audit_export_archive_review", "prompt turn run registry retention purge audit export archive review",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review_blocked", "prompt_turn_run_registry_retention_purge_audit_export_archive_review_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewChecks", 56,
		"PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview().Evaluate(request)
}

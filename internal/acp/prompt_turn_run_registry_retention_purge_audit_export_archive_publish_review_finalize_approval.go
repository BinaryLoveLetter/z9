package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheck struct {
	Condition                                                                                string `json:"condition"`
	RequiredState                                                                            string `json:"requiredState"`
	ActualState                                                                              string `json:"actualState"`
	Ready                                                                                    bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval"`
	BlockedReason                                                                            string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMode                                                  string `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady                                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton                                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed                                               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable                                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEvaluatesPurgeAuditExportArchivePublishReviewFinalize bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEvaluatesPurgeAuditExportArchivePublishReviewFinalize"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalKillSwitchDisengaged                                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPolicyReady                                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady                                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady                                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRemoteEndpointClosed                                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalNoStorePolicyReady                                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount                                    int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount                                            int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSummaryCount                                          int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter                                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner                                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPassesControl                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsModelRunner                                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsToolRunner                                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsModelRunner                                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsToolRunner                                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse                                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCompletesPrompt                                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDispatchesClientResponse                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry                                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry                                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention                                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent                                          bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload                                         bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport
	Mode                                                                                     string                                                                                       `json:"mode"`
	SessionID                                                                                string                                                                                       `json:"sessionId,omitempty"`
	AdapterRunID                                                                             string                                                                                       `json:"adapterRunId,omitempty"`
	Source                                                                                   string                                                                                       `json:"source"`
	StopReason                                                                               string                                                                                       `json:"stopReason"`
	Readiness                                                                                string                                                                                       `json:"readiness"`
	Ready                                                                                    bool                                                                                         `json:"ready"`
	SafeSummary                                                                              string                                                                                       `json:"safeSummary"`
	BlockedReasons                                                                           []string                                                                                     `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalChecks []ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalChecks"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReadiness                string                                                                                       `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReadiness"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount       int                                                                                          `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount               int                                                                                          `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReadiness", "RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_finalize_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPurgeAuditExportArchivePublishReviewFinalizeReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval", "prompt turn run registry retention purge audit export archive publish review finalize approval",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_blocked", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalChecks", 60,
		"PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval().Evaluate(request)
}

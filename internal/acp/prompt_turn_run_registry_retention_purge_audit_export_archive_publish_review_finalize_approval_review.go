package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheck struct {
	Condition                                                                                      string `json:"condition"`
	RequiredState                                                                                  string `json:"requiredState"`
	ActualState                                                                                    string `json:"actualState"`
	Ready                                                                                          bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview"`
	BlockedReason                                                                                  string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMode                                                          string `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady                                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSkeleton                                                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAllowed                                                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMethodCallable                                                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApproval bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEvaluatesPurgeAuditExportArchivePublishReviewFinalizeApproval"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSwitchEnabled                                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewKillSwitchDisengaged                                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPolicyReady                                                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEnvelopeReady                                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBoundaryReady                                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRecordReady                                                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRedactionReady                                                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRemoteEndpointClosed                                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewNoStorePolicyReady                                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlockedReasonCount                                            int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheckCount                                                    int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSummaryCount                                                  int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter                                                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewConsumesAdapterResult                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner                                                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPassesControl                                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsModelRunner                                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsToolRunner                                               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsModelRunner                                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsToolRunner                                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFlushesPendingResponse                                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCompletesPrompt                                               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDispatchesClientResponse                                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry                                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry                                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention                                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent                                                  bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload                                                 bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport
	Mode                                                                                           string                                                                                             `json:"mode"`
	SessionID                                                                                      string                                                                                             `json:"sessionId,omitempty"`
	AdapterRunID                                                                                   string                                                                                             `json:"adapterRunId,omitempty"`
	Source                                                                                         string                                                                                             `json:"source"`
	StopReason                                                                                     string                                                                                             `json:"stopReason"`
	Readiness                                                                                      string                                                                                             `json:"readiness"`
	Ready                                                                                          bool                                                                                               `json:"ready"`
	SafeSummary                                                                                    string                                                                                             `json:"safeSummary"`
	BlockedReasons                                                                                 []string                                                                                           `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewChecks []ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewChecks"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReadiness              string                                                                                             `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReadiness"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount     int                                                                                                `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount             int                                                                                                `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReadiness", "RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_approval_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPurgeAuditExportArchivePublishReviewFinalizeApprovalReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review", "prompt turn run registry retention purge audit export archive publish review finalize approval review",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_blocked", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewChecks", 61,
		"PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview().Evaluate(request)
}

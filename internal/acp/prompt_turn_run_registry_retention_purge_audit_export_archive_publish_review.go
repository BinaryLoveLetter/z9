package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheck struct {
	Condition                                                                string `json:"condition"`
	RequiredState                                                            string `json:"requiredState"`
	ActualState                                                              string `json:"actualState"`
	Ready                                                                    bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview"`
	BlockedReason                                                            string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMode                                    string `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady                                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton                                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEvaluatesPurgeAuditExportArchivePublish bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEvaluatesPurgeAuditExportArchivePublish"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewKillSwitchDisengaged                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPolicyReady                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRemoteEndpointClosed                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewNoStorePolicyReady                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount                      int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount                              int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSummaryCount                            int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPassesControl                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsModelRunner                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsToolRunner                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsModelRunner                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsToolRunner                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCompletesPrompt                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDispatchesClientResponse                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent                            bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload                           bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport
	Mode                                                                     string                                                                       `json:"mode"`
	SessionID                                                                string                                                                       `json:"sessionId,omitempty"`
	AdapterRunID                                                             string                                                                       `json:"adapterRunId,omitempty"`
	Source                                                                   string                                                                       `json:"source"`
	StopReason                                                               string                                                                       `json:"stopReason"`
	Readiness                                                                string                                                                       `json:"readiness"`
	Ready                                                                    bool                                                                         `json:"ready"`
	SafeSummary                                                              string                                                                       `json:"safeSummary"`
	BlockedReasons                                                           []string                                                                     `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewChecks []ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewChecks"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReadiness              string                                                                       `json:"runRegistryRetentionPurgeAuditExportArchivePublishReadiness"`
	RunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount     int                                                                          `json:"runRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportArchivePublishCheckCount             int                                                                          `json:"runRegistryRetentionPurgeAuditExportArchivePublishCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportArchivePublishReadiness", "RunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportArchivePublishCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_archive_publish_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPurgeAuditExportArchivePublishReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review", "prompt turn run registry retention purge audit export archive publish review",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_blocked", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewChecks", 58,
		"PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview().Evaluate(request)
}

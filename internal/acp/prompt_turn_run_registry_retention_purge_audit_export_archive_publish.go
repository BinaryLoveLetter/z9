package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheck struct {
	Condition                                                          string `json:"condition"`
	RequiredState                                                      string `json:"requiredState"`
	ActualState                                                        string `json:"actualState"`
	Ready                                                              bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish"`
	BlockedReason                                                      string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMode                                   string `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady                                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton                               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed                                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEvaluatesPurgeAuditExportArchiveReview bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEvaluatesPurgeAuditExportArchiveReview"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishKillSwitchDisengaged                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPolicyReady                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRemoteEndpointClosed                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishNoStorePolicyReady                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount                     int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount                             int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSummaryCount                           int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPassesControl                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsModelRunner                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsToolRunner                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsModelRunner                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsToolRunner                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCompletesPrompt                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDispatchesClientResponse               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent                           bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload                          bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport
	Mode                                                                string                                                                 `json:"mode"`
	SessionID                                                           string                                                                 `json:"sessionId,omitempty"`
	AdapterRunID                                                        string                                                                 `json:"adapterRunId,omitempty"`
	Source                                                              string                                                                 `json:"source"`
	StopReason                                                          string                                                                 `json:"stopReason"`
	Readiness                                                           string                                                                 `json:"readiness"`
	Ready                                                               bool                                                                   `json:"ready"`
	SafeSummary                                                         string                                                                 `json:"safeSummary"`
	BlockedReasons                                                      []string                                                               `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishChecks  []ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishChecks"`
	RunRegistryRetentionPurgeAuditExportArchiveReviewReadiness          string                                                                 `json:"runRegistryRetentionPurgeAuditExportArchiveReviewReadiness"`
	RunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount int                                                                    `json:"runRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount         int                                                                    `json:"runRegistryRetentionPurgeAuditExportArchiveReviewCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportArchiveReviewReadiness", "RunRegistryRetentionPurgeAuditExportArchiveReviewBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportArchiveReviewCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_review", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_archive_review_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPurgeAuditExportArchiveReviewReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish", "prompt turn run registry retention purge audit export archive publish",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_blocked", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishChecks", 57,
		"PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish().Evaluate(request)
}

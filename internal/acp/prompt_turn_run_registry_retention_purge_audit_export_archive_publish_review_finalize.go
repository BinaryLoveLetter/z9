package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheck struct {
	Condition                                                                        string `json:"condition"`
	RequiredState                                                                    string `json:"requiredState"`
	ActualState                                                                      string `json:"actualState"`
	Ready                                                                            bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize"`
	BlockedReason                                                                    string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMode                                          string `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady                                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton                                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed                                       bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable                                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEvaluatesPurgeAuditExportArchivePublishReview bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEvaluatesPurgeAuditExportArchivePublishReview"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeKillSwitchDisengaged                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePolicyReady                                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady                                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady                                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRemoteEndpointClosed                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeNoStorePolicyReady                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount                            int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount                                    int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSummaryCount                                  int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter                                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner                                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePassesControl                                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsModelRunner                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsToolRunner                               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsModelRunner                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsToolRunner                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCompletesPrompt                               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDispatchesClientResponse                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry                             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention                              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent                                  bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload                                 bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport
	Mode                                                                             string                                                                               `json:"mode"`
	SessionID                                                                        string                                                                               `json:"sessionId,omitempty"`
	AdapterRunID                                                                     string                                                                               `json:"adapterRunId,omitempty"`
	Source                                                                           string                                                                               `json:"source"`
	StopReason                                                                       string                                                                               `json:"stopReason"`
	Readiness                                                                        string                                                                               `json:"readiness"`
	Ready                                                                            bool                                                                                 `json:"ready"`
	SafeSummary                                                                      string                                                                               `json:"safeSummary"`
	BlockedReasons                                                                   []string                                                                             `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeChecks []ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeChecks"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewReadiness                string                                                                               `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewReadiness"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount       int                                                                                  `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount               int                                                                                  `json:"runRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportArchivePublishReviewReadiness", "RunRegistryRetentionPurgeAuditExportArchivePublishReviewBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportArchivePublishReviewCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_archive_publish_review_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePurgeAuditExportArchivePublishReviewReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize", "prompt turn run registry retention purge audit export archive publish review finalize",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_blocked", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeChecks", 59,
		"PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizePayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize().Evaluate(request)
}

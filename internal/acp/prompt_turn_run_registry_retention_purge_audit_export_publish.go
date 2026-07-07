package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishPayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishCheck struct {
	Condition                                                   string `json:"condition"`
	RequiredState                                               string `json:"requiredState"`
	ActualState                                                 string `json:"actualState"`
	Ready                                                       bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportPublish bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportPublish"`
	BlockedReason                                               string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishMode                            string `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady                           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton                        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishEvaluatesPurgeAuditExportReview bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishEvaluatesPurgeAuditExportReview"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishKillSwitchDisengaged            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishPolicyReady                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishPolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishRemoteEndpointClosed            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishNoStorePolicyReady              bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount              int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount                      int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishSummaryCount                    int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishPassesControl                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishPassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsModelRunner                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishCallsToolRunner                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsModelRunner               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishStartsToolRunner                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishCompletesPrompt                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishDispatchesClientResponse        bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent                    bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportPublishContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload                   bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport
	Mode                                                         string                                                          `json:"mode"`
	SessionID                                                    string                                                          `json:"sessionId,omitempty"`
	AdapterRunID                                                 string                                                          `json:"adapterRunId,omitempty"`
	Source                                                       string                                                          `json:"source"`
	StopReason                                                   string                                                          `json:"stopReason"`
	Readiness                                                    string                                                          `json:"readiness"`
	Ready                                                        bool                                                            `json:"ready"`
	SafeSummary                                                  string                                                          `json:"safeSummary"`
	BlockedReasons                                               []string                                                        `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportPublishChecks  []ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportPublishChecks"`
	RunRegistryRetentionPurgeAuditExportReviewReadiness          string                                                          `json:"runRegistryRetentionPurgeAuditExportReviewReadiness"`
	RunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount int                                                             `json:"runRegistryRetentionPurgeAuditExportReviewBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportReviewCheckCount         int                                                             `json:"runRegistryRetentionPurgeAuditExportReviewCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportPublishPayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish() ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportReview().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportReview")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportReviewReadiness", "RunRegistryRetentionPurgeAuditExportReviewBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportReviewCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_review", "prompt_turn_run_registry_retention_purge_audit_export_publish_review_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishPurgeAuditExportReviewReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_publish", "PromptTurnRunRegistryRetentionPurgeAuditExportPublish", "prompt_turn_run_registry_retention_purge_audit_export_publish", "prompt turn run registry retention purge audit export publish",
		"prompt_turn_run_registry_retention_purge_audit_export_publish_blocked", "prompt_turn_run_registry_retention_purge_audit_export_publish_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishChecks", 54,
		"PromptTurnRunRegistryRetentionPurgeAuditExportPublishSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishReady", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportPublishPayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish().Evaluate(request)
}

package acp

import (
	"errors"
	"strings"
)

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady                 bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady         bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady           bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady        bool
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePayloadStorageEnabled bool
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheck struct {
	Condition                                                   string `json:"condition"`
	RequiredState                                               string `json:"requiredState"`
	ActualState                                                 string `json:"actualState"`
	Ready                                                       bool   `json:"ready"`
	BlocksPromptTurnRunRegistryRetentionPurgeAuditExportArchive bool   `json:"blocksPromptTurnRunRegistryRetentionPurgeAuditExportArchive"`
	BlockedReason                                               string `json:"blockedReason,omitempty"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveMeta struct {
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMode                             string `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveMode,omitempty"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady                            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton                         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveSkeleton"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed                          bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveAllowed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveMethodCallable"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEvaluatesPurgeAuditExportPublish bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveEvaluatesPurgeAuditExportPublish"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveKillSwitchDisengaged             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveKillSwitchDisengaged"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePolicyReady                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady                      bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady                   bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRemoteEndpointClosed             bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveRemoteEndpointClosed"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveNoStorePolicyReady               bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveNoStorePolicyReady"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount               int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveBlockedReasonCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount                       int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveCheckCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSummaryCount                     int    `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveSummaryCount"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsAdapter"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveConsumesAdapterResult"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner                     bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchivePassesControl                    bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchivePassesControl"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsModelRunner                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsToolRunner                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveCallsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsModelRunner                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsModelRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsToolRunner                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveStartsToolRunner"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse           bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveFlushesPendingResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCompletesPrompt                  bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveCompletesPrompt"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDispatchesClientResponse         bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveDispatchesClientResponse"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveClosesRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry                bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveCleansRunRegistry"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention                 bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveAppliesRetention"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries            bool   `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveDeletesExpiredEntries"`
	EmitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent                     bool   `json:"emitsPromptTurnRunRegistryRetentionPurgeAuditExportArchiveContent"`
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload                    bool   `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport struct {
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport
	Mode                                                          string                                                          `json:"mode"`
	SessionID                                                     string                                                          `json:"sessionId,omitempty"`
	AdapterRunID                                                  string                                                          `json:"adapterRunId,omitempty"`
	Source                                                        string                                                          `json:"source"`
	StopReason                                                    string                                                          `json:"stopReason"`
	Readiness                                                     string                                                          `json:"readiness"`
	Ready                                                         bool                                                            `json:"ready"`
	SafeSummary                                                   string                                                          `json:"safeSummary"`
	BlockedReasons                                                []string                                                        `json:"blockedReasons"`
	PromptTurnRunRegistryRetentionPurgeAuditExportArchiveChecks   []ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheck `json:"promptTurnRunRegistryRetentionPurgeAuditExportArchiveChecks"`
	RunRegistryRetentionPurgeAuditExportPublishReadiness          string                                                          `json:"runRegistryRetentionPurgeAuditExportPublishReadiness"`
	RunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount int                                                             `json:"runRegistryRetentionPurgeAuditExportPublishBlockedReasonCount"`
	RunRegistryRetentionPurgeAuditExportPublishCheckCount         int                                                             `json:"runRegistryRetentionPurgeAuditExportPublishCheckCount"`
	ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveMeta
	StoresPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload bool `json:"storesPromptTurnRunRegistryRetentionPurgeAuditExportArchivePayload"`
}

type ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive struct{}

func NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive() ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive {
	return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive{}
}

func (g ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive) Evaluate(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport, error) {
	parent, err := NewACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish().Evaluate(acpRequestAs[ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest](request))
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport{}, err
	}
	parentInfo := acpParentInfoFromReport(parent, "PromptTurnRunRegistryRetentionPurgeAuditExportPublish")
	var report ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport
	err = buildACPRunRegistryReviewReport(&report, request, parentInfo,
		"RunRegistryRetentionPurgeAuditExportPublishReadiness", "RunRegistryRetentionPurgeAuditExportPublishBlockedReasonCount", "RunRegistryRetentionPurgeAuditExportPublishCheckCount",
		"prompt_turn_run_registry_retention_purge_audit_export_publish", "prompt_turn_run_registry_retention_purge_audit_export_archive_publish_not_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePurgeAuditExportPublishReady",
		"non_executing_prompt_turn_run_registry_retention_purge_audit_export_archive", "PromptTurnRunRegistryRetentionPurgeAuditExportArchive", "prompt_turn_run_registry_retention_purge_audit_export_archive", "prompt turn run registry retention purge audit export archive",
		"prompt_turn_run_registry_retention_purge_audit_export_archive_blocked", "prompt_turn_run_registry_retention_purge_audit_export_archive_ready", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveChecks", 55,
		"PromptTurnRunRegistryRetentionPurgeAuditExportArchiveSwitchEnabled", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveEnvelopeReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveBoundaryReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRecordReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchiveRedactionReady", "PromptTurnRunRegistryRetentionPurgeAuditExportArchivePayloadStorageEnabled")
	if err != nil {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport{}, err
	}
	return report, nil
}

func (s *Server) NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport(request ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest) (ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport, error) {
	sessionID := strings.TrimSpace(request.SessionID)
	if sessionID != "" && !s.hasSession(sessionID) {
		return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport{}, errors.New("sessionId is unknown")
	}
	if sessionID != "" && strings.TrimSpace(request.AdapterRunID) != "" {
		s.mu.Lock()
		run, ok := s.activeRuns[sessionID]
		s.mu.Unlock()
		if !ok || run.ID != sanitizeUpdateIdentifier(request.AdapterRunID) {
			return ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport{}, errors.New("adapterRunId does not match active prompt run")
		}
	}
	return NewACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive().Evaluate(request)
}

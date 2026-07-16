package app

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

const (
	webAuditExportSchemaVersion = 1
	webAuditTimelineLimit       = 80
	webAuditValidationLimit     = 20
	webAuditFileLimit           = 40
)

type webAuditExport struct {
	SchemaVersion      int                     `json:"schema_version"`
	SessionID          string                  `json:"session_id"`
	RunID              string                  `json:"run_id"`
	GeneratedAtMs      int64                   `json:"generated_at_ms"`
	Summary            webAuditSummary         `json:"summary"`
	DeliverySummary    webAuditDeliverySummary `json:"delivery_summary,omitempty"`
	MaintenanceSummary webAuditMaintenance     `json:"maintenance_summary,omitempty"`
	TaskRun            []webAuditTaskRun       `json:"task_run"`
	FinalReport        map[string]any          `json:"final_report,omitempty"`
	Timeline           []map[string]any        `json:"timeline,omitempty"`
	ValidationEvidence []map[string]any        `json:"validation_evidence,omitempty"`
	DiffSummary        []map[string]any        `json:"diff_summary,omitempty"`
	UnifiedDiff        []map[string]any        `json:"unified_diff,omitempty"`
	Security           webAuditSecurity        `json:"security"`
}

type webAuditSummary struct {
	Status           string `json:"status,omitempty"`
	Intent           string `json:"intent,omitempty"`
	ValidationStatus string `json:"validation_status,omitempty"`
	EvidenceStatus   string `json:"evidence_status,omitempty"`
	ChangedFiles     int    `json:"changed_files"`
	DiffFiles        int    `json:"diff_files"`
	TimelineItems    int    `json:"timeline_items"`
}

type webAuditDeliverySummary struct {
	OverallStatus               string   `json:"overall_status,omitempty"`
	PriorityOrder               []string `json:"priority_order,omitempty"`
	ValidationStatus            string   `json:"validation_status,omitempty"`
	EvidenceStatus              string   `json:"evidence_status,omitempty"`
	DiffFiles                   int      `json:"diff_files"`
	RunnerMode                  string   `json:"runner_mode,omitempty"`
	FallbackTo                  string   `json:"fallback_to,omitempty"`
	FallbackReason              string   `json:"fallback_reason,omitempty"`
	CloudStatus                 string   `json:"cloud_status,omitempty"`
	CloudReadinessGate          string   `json:"cloud_readiness_gate,omitempty"`
	CloudManifestStatus         string   `json:"cloud_manifest_status,omitempty"`
	CloudReviewStatus           string   `json:"cloud_review_status,omitempty"`
	CloudAdapterReadinessStatus string   `json:"cloud_adapter_readiness_status,omitempty"`
	CloudApprovalPreviewStatus  string   `json:"cloud_approval_preview_status,omitempty"`
	CloudRequestEnvelopeStatus  string   `json:"cloud_request_envelope_status,omitempty"`
	HandshakeStatus             string   `json:"handshake_status,omitempty"`
	HandshakeReason             string   `json:"handshake_reason,omitempty"`
	HandshakeNextAction         string   `json:"handshake_next_action,omitempty"`
	MissingEvidence             []string `json:"missing_evidence,omitempty"`
	RecommendedNextAction       string   `json:"recommended_next_action,omitempty"`
}

type webAuditTaskRun struct {
	Status      string `json:"status"`
	Message     string `json:"message,omitempty"`
	TimestampMs int64  `json:"timestamp_ms,omitempty"`
}

type webAuditMaintenance struct {
	Available bool             `json:"available"`
	Preview   map[string]any   `json:"preview,omitempty"`
	Recent    []map[string]any `json:"recent,omitempty"`
}

type webAuditSecurity struct {
	Redacted              bool                       `json:"redacted"`
	RawToolOutputIncluded bool                       `json:"raw_tool_output_included"`
	RawSecretIncluded     bool                       `json:"raw_secret_included"`
	Notes                 []string                   `json:"notes"`
	PermissionAudit       *webPermissionAuditSummary `json:"permission_audit,omitempty"`
}

func (s *webServer) handleAuditExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	runID := strings.TrimSpace(r.URL.Query().Get("run_id"))
	if sessionID == "" {
		webJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "session_id required"})
		return
	}
	if !validWebSessionID(sessionID) {
		webJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid session_id"})
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "db not available"})
		return
	}
	filter := types.SessionEventFilter{Limit: 500}
	if runID != "" {
		filter.ThreadID = runID
	}
	events, err := s.app.DB.ListSessionEvents(sessionID, filter)
	if err != nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	if events == nil {
		events = []types.SessionEvent{}
	}
	export := webAuditExportFromEvents(sessionID, runID, events)
	export.MaintenanceSummary = s.webAuditMaintenanceSummary()
	if audit := s.permissionAuditSummaryForSession(sessionID); audit.Enabled {
		export.Security.PermissionAudit = &audit
		export.Security.Notes = append(export.Security.Notes, "Permission audit includes recent session-scoped redacted decisions, replay checks and boundary coverage.")
	}
	webJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"export": export,
		"count":  len(events),
	})
}

func (s *webServer) webAuditMaintenanceSummary() webAuditMaintenance {
	out := webAuditMaintenance{Available: false, Recent: []map[string]any{}}
	if s == nil || s.app == nil || s.app.DB == nil {
		return out
	}
	out.Available = true
	if preview, err := s.app.DB.MaintenancePreview(db.MaintenanceOptions{}); err == nil {
		out.Preview = map[string]any{
			"retention_days":            preview.RetentionDays,
			"cutoff_unix":               preview.CutoffUnix,
			"low_value_event_types":     append([]string(nil), preview.LowValueEventTypes...),
			"old_low_value_events":      preview.OldLowValueEvents,
			"old_low_importance_memory": preview.OldLowImportanceMemory,
			"size_before_bytes":         preview.SizeBeforeBytes,
			"vacuum_available":          true,
		}
	}
	if entries, err := s.app.DB.GetChronicle("maintenance", 5); err == nil {
		for _, entry := range entries {
			item := map[string]any{}
			if content, ok := entry["content"].(string); ok {
				item["summary"] = webAuditSafeString(content, 220)
			}
			if createdAt, ok := webFinalReportInt64(entry["created_at"]); ok {
				item["created_at"] = createdAt
			}
			if importance, ok := webFinalReportInt(entry["importance"]); ok {
				item["importance"] = importance
			}
			if len(item) > 0 {
				out.Recent = append(out.Recent, item)
			}
		}
	}
	return out
}

func webAuditExportFromEvents(sessionID, runID string, events []types.SessionEvent) webAuditExport {
	out := webAuditExport{
		SchemaVersion: webAuditExportSchemaVersion,
		SessionID:     truncateForWebEvent(webRuntimeLogMessage(sessionID), 120),
		RunID:         truncateForWebEvent(webRuntimeLogMessage(runID), 120),
		GeneratedAtMs: time.Now().UnixMilli(),
		TaskRun:       []webAuditTaskRun{},
		Timeline:      []map[string]any{},
		Security: webAuditSecurity{
			Redacted:              true,
			RawToolOutputIncluded: false,
			RawSecretIncluded:     false,
			Notes: []string{
				"Only event summaries are exported.",
				"Raw tool output, full command output, credentials, cookies and bearer values are not included.",
			},
		},
	}
	for _, evt := range events {
		if runID != "" && strings.TrimSpace(evt.ThreadID) != "" && strings.TrimSpace(evt.ThreadID) != runID {
			continue
		}
		switch evt.Type {
		case types.SessionEventTaskRun:
			if item := webAuditTaskRunFromData(evt.Data); item.Status != "" {
				out.TaskRun = append(out.TaskRun, item)
			}
		case types.SessionEventRunReport:
			out.FinalReport = webAuditFinalReport(evt.Data)
		case types.SessionEventRunArtifact:
			if diff := webAuditDiffSummary(evt.Data); len(diff) > 0 {
				out.DiffSummary = append(out.DiffSummary, diff...)
			} else if validation := webAuditValidationEvidence(evt.Data); len(validation) > 0 {
				out.ValidationEvidence = append(out.ValidationEvidence, validation...)
			} else if unified := webAuditUnifiedDiff(evt.Data); len(unified) > 0 {
				out.UnifiedDiff = append(out.UnifiedDiff, unified...)
			} else {
				out.Timeline = append(out.Timeline, webAuditTimelineItems(evt.Data)...)
			}
		case types.SessionEventAgentToolBatch:
			if item := webAuditToolBatchTimelineItem(evt.Data); len(item) > 0 {
				out.Timeline = append(out.Timeline, item)
			}
		}
	}
	if len(out.Timeline) > webAuditTimelineLimit {
		out.Timeline = out.Timeline[:webAuditTimelineLimit]
	}
	out.Summary = webAuditSummaryFromExport(out)
	out.DeliverySummary = webAuditDeliverySummaryFromExport(out)
	return out
}

func webAuditTaskRunFromData(raw any) webAuditTaskRun {
	data := webAuditMap(raw)
	status := strings.TrimSpace(fmt.Sprint(data["status"]))
	if status == "" || status == "<nil>" {
		return webAuditTaskRun{}
	}
	item := webAuditTaskRun{Status: truncateForWebEvent(webRuntimeLogMessage(status), 60)}
	if msg := webAuditSafeString(data["message"], 220); msg != "" {
		item.Message = msg
	}
	if ts, ok := webFinalReportInt64(data["timestamp_ms"]); ok {
		item.TimestampMs = ts
	}
	return item
}

func webAuditFinalReport(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	copyAuditString(out, data, "status", 60)
	copyAuditString(out, data, "summary", 300)
	copyAuditString(out, data, "intent", 80)
	copyAuditString(out, data, "intent_label", 120)
	copyAuditInt64(out, data, "timestamp_ms")
	copyAuditInt64(out, data, "duration_ms")
	if retries, ok := webFinalReportInt(data["retry_count"]); ok && retries >= 0 {
		out["retry_count"] = retries
	}
	if validation := webAuditValidation(data["validation"]); len(validation) > 0 {
		out["validation"] = validation
	}
	if failure := webAuditValidationFailure(data["validation_failure"]); len(failure) > 0 {
		out["validation_failure"] = failure
	}
	if gate := webAuditEvidenceGate(data["evidence_gate"]); len(gate) > 0 {
		out["evidence_gate"] = gate
	}
	if assessment := webFinalReportResearchAssessment(map[string]any{"research_assessment": data["research_assessment"]}); len(assessment) > 0 {
		out["research_assessment"] = assessment
	}
	if policy := webPolicySnapshotFromAny(data["policy_snapshot"]); len(policy) > 0 {
		out["policy_snapshot"] = policy
	}
	if cloudRunner := webCloudRunnerPlanAuditFromAny(data["cloud_runner"]); len(cloudRunner) > 0 {
		out["cloud_runner"] = cloudRunner
	}
	if runnerPlan := webRunnerPlanFromAny(data["runner_plan"]); len(runnerPlan) > 0 {
		out["runner_plan"] = runnerPlan
	}
	if planReview := webAuditPlanReview(data["plan_review"]); len(planReview) > 0 {
		out["plan_review"] = planReview
	}
	if triggerEvent := webAuditTriggerEvent(data["trigger_event"]); len(triggerEvent) > 0 {
		out["trigger_event"] = triggerEvent
	}
	if files := webAuditChangedFiles(data["changed_files"]); len(files) > 0 {
		out["changed_files"] = files
	}
	if risks := webAuditStringList(data["remaining_risks"], webFinalReportRiskLimit, 220); len(risks) > 0 {
		out["remaining_risks"] = risks
	}
	if steps := webAuditStringList(data["next_steps"], webFinalReportRiskLimit, 220); len(steps) > 0 {
		out["next_steps"] = steps
	}
	return out
}

func webAuditValidation(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	copyAuditString(out, data, "status", 60)
	copyAuditString(out, data, "message", 220)
	if counts := webFinalReportCountsAny(data["counts"]); len(counts) > 0 {
		out["counts"] = counts
	}
	if results := webAuditValidationResults(data["results"]); len(results) > 0 {
		out["results"] = results
	}
	return out
}

func webAuditValidationResults(raw any) []map[string]any {
	items := webAuditMapList(raw)
	if len(items) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, min(len(items), webAuditValidationLimit))
	for _, item := range items {
		if len(out) >= webAuditValidationLimit {
			break
		}
		safe := map[string]any{}
		for _, key := range []string{"id", "title", "status", "command", "summary"} {
			copyAuditString(safe, item, key, 220)
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditValidationFailure(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"id", "title", "command", "summary"} {
		copyAuditString(out, data, key, 220)
	}
	return out
}

func webAuditPlanReview(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	copyAuditString(out, data, "status", 60)
	if n, ok := webFinalReportInt(data["planned_validation_count"]); ok {
		out["planned_validation_count"] = n
	}
	if items := webAuditPlanReviewItems(data["items"]); len(items) > 0 {
		out["items"] = items
	}
	if policy := webAuditPlanReviewPolicy(data["retry_policy"]); len(policy) > 0 {
		out["retry_policy"] = policy
	}
	return out
}

func webAuditPlanReviewItems(raw any) []map[string]any {
	items := webAuditMapList(raw)
	out := make([]map[string]any, 0, min(len(items), webAuditValidationLimit))
	for _, item := range items {
		if len(out) >= webAuditValidationLimit {
			break
		}
		safe := map[string]any{}
		for _, key := range []string{"id", "status", "summary", "cause", "next_action"} {
			copyAuditString(safe, item, key, 220)
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditPlanReviewPolicy(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"decision", "cause", "source_item", "reason", "next_action"} {
		copyAuditString(out, data, key, 220)
	}
	if allowed, ok := data["auto_retry_allowed"].(bool); ok {
		out["auto_retry_allowed"] = allowed
	}
	return out
}

func webAuditEvidenceGate(raw any) map[string]any {
	switch gate := raw.(type) {
	case webEvidenceGateResult:
		return map[string]any{
			"status":  gate.Status,
			"missing": append([]string(nil), gate.Missing...),
			"items":   webAuditEvidenceGateItems(gate.Items),
		}
	default:
		data := webAuditMap(raw)
		if len(data) == 0 {
			return nil
		}
		out := map[string]any{}
		copyAuditString(out, data, "status", 60)
		if missing := webAuditStringList(data["missing"], webAuditValidationLimit, 120); len(missing) > 0 {
			out["missing"] = missing
		}
		if items := webAuditEvidenceGateItemsFromAny(data["items"]); len(items) > 0 {
			out["items"] = items
		}
		return out
	}
}

func webAuditEvidenceGateItems(items []webEvidenceGateItem) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{
			"id":      webAuditSafeString(item.ID, 120),
			"status":  webAuditSafeString(item.Status, 60),
			"message": webAuditSafeString(item.Message, 180),
		})
	}
	return out
}

func webAuditEvidenceGateItemsFromAny(raw any) []map[string]any {
	items := webAuditMapList(raw)
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		safe := map[string]any{}
		for _, key := range []string{"id", "status", "message"} {
			copyAuditString(safe, item, key, 180)
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditChangedFiles(raw any) []map[string]any {
	items := webAuditMapList(raw)
	out := make([]map[string]any, 0, min(len(items), webAuditFileLimit))
	for _, item := range items {
		if len(out) >= webAuditFileLimit {
			break
		}
		path := webRunSafeArtifactPath(item["path"])
		if path == "" {
			continue
		}
		safe := map[string]any{"path": path}
		for _, key := range []string{"kind", "summary", "source"} {
			copyAuditString(safe, item, key, 220)
		}
		if truncated, ok := item["truncated"].(bool); ok {
			safe["truncated"] = truncated
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditTriggerEvent(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"id", "source", "event_type", "dedupe_key", "original_status", "original_status_reason"} {
		copyAuditString(out, data, key, 220)
	}
	if retry, ok := data["retry"].(bool); ok {
		out["retry"] = retry
	}
	if summary := webAuditPayloadSummary(data["payload_summary"]); len(summary) > 0 {
		out["payload_summary"] = summary
	}
	return out
}

func webAuditPayloadSummary(raw any) map[string]any {
	data := webAuditScrubTriggerPayloadSummary(webAuditMap(raw))
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{}
	for key, value := range data {
		safeKey := webAuditSafeString(key, 80)
		if safeKey == "" {
			continue
		}
		switch v := value.(type) {
		case string:
			out[safeKey] = webAuditSafeString(v, 220)
		case bool:
			out[safeKey] = v
		case int, int64, float64:
			out[safeKey] = v
		default:
			out[safeKey] = webAuditSafeString(v, 120)
		}
	}
	return out
}

func webAuditScrubTriggerPayloadSummary(data map[string]any) map[string]any {
	if len(data) == 0 {
		return nil
	}
	out := make(map[string]any, len(data))
	for key, value := range data {
		if webAuditSensitivePayloadKey(key) {
			out[key] = "<redacted>"
			continue
		}
		out[key] = value
	}
	return out
}

func webAuditSensitivePayloadKey(key string) bool {
	key = strings.ToLower(key)
	return strings.Contains(key, "key") ||
		strings.Contains(key, "secret") ||
		strings.Contains(key, "token") ||
		strings.Contains(key, "password") ||
		strings.Contains(key, "auth")
}

func webAuditTimelineItems(raw any) []map[string]any {
	data := webAuditMap(raw)
	if strings.TrimSpace(fmt.Sprint(data["artifact_type"])) != "timeline" {
		return nil
	}
	items := webAuditMapList(data["items"])
	out := make([]map[string]any, 0, min(len(items), webAuditTimelineLimit))
	for _, item := range items {
		if len(out) >= webAuditTimelineLimit {
			break
		}
		safe := map[string]any{}
		for _, key := range []string{"kind", "name", "status", "target", "summary", "call_id", "test_status", "test_command"} {
			copyAuditString(safe, item, key, 220)
		}
		if isErr, ok := item["is_error"].(bool); ok {
			safe["is_error"] = isErr
		}
		copyAuditInt64(safe, item, "timestamp_ms")
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditToolBatchTimelineItem(raw any) map[string]any {
	data := webAuditMap(raw)
	if len(data) == 0 {
		return nil
	}
	out := map[string]any{"kind": "tool_batch"}
	for _, key := range []string{"summary", "status", "primary_error_cause"} {
		copyAuditString(out, data, key, 220)
	}
	for _, key := range []string{
		"tool_call_count",
		"read_only_tool_call_count",
		"mutating_tool_call_count",
		"validation_tool_call_count",
		"unknown_tool_call_count",
		"error_count",
		"truncated_calls",
	} {
		if n, ok := webFinalReportInt(data[key]); ok {
			out[key] = n
		}
	}
	if len(out) == 1 {
		return nil
	}
	return out
}

func webAuditDiffSummary(raw any) []map[string]any {
	data := webAuditMap(raw)
	if strings.TrimSpace(fmt.Sprint(data["artifact_type"])) != "diff_summary" {
		return nil
	}
	files := webAuditMapList(data["files"])
	out := make([]map[string]any, 0, min(len(files), webAuditFileLimit))
	for _, file := range files {
		if len(out) >= webAuditFileLimit {
			break
		}
		path := webRunSafeArtifactPath(file["path"])
		if path == "" {
			continue
		}
		safe := map[string]any{"path": path}
		for _, key := range []string{"kind", "summary", "source", "blocked_reason"} {
			copyAuditString(safe, file, key, 220)
		}
		if truncated, ok := file["truncated"].(bool); ok {
			safe["truncated"] = truncated
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditValidationEvidence(raw any) []map[string]any {
	data := webAuditMap(raw)
	if strings.TrimSpace(fmt.Sprint(data["artifact_type"])) != "validation_evidence" {
		return nil
	}
	out := map[string]any{}
	for _, key := range []string{"status", "summary", "next_action"} {
		copyAuditString(out, data, key, webRunValidationEvidenceTextLimit)
	}
	for _, key := range []string{"recommended", "executed", "skipped"} {
		if items := webAuditValidationEvidenceItems(data[key]); len(items) > 0 {
			out[key] = items
		}
	}
	if len(out) == 0 {
		return nil
	}
	return []map[string]any{out}
}

func webAuditValidationEvidenceItems(raw any) []map[string]any {
	items := webAuditMapList(raw)
	out := make([]map[string]any, 0, min(len(items), webRunValidationEvidenceItemLimit))
	for _, item := range items {
		if len(out) >= webRunValidationEvidenceItemLimit {
			break
		}
		safe := map[string]any{}
		for _, key := range []string{"id", "title", "status", "command", "summary", "reason", "source"} {
			copyAuditString(safe, item, key, webRunValidationEvidenceTextLimit)
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditUnifiedDiff(raw any) []map[string]any {
	data := webAuditMap(raw)
	if strings.TrimSpace(fmt.Sprint(data["artifact_type"])) != "unified_diff" {
		return nil
	}
	files := webAuditMapList(data["files"])
	out := make([]map[string]any, 0, min(len(files), webAuditFileLimit))
	for _, file := range files {
		if len(out) >= webAuditFileLimit {
			break
		}
		path := webRunSafeArtifactPath(file["path"])
		if path == "" {
			continue
		}
		safe := map[string]any{"path": path}
		for _, key := range []string{"source", "blocked_reason"} {
			copyAuditString(safe, file, key, 220)
		}
		if added, ok := webFinalReportInt(file["added"]); ok && added > 0 {
			safe["added"] = added
		}
		if removed, ok := webFinalReportInt(file["removed"]); ok && removed > 0 {
			safe["removed"] = removed
		}
		if truncated, ok := file["truncated"].(bool); ok {
			safe["truncated"] = truncated
		}
		if lines := webAuditUnifiedDiffLines(file["lines"]); len(lines) > 0 {
			safe["lines"] = lines
		}
		if len(safe) > 0 {
			out = append(out, safe)
		}
	}
	return out
}

func webAuditUnifiedDiffLines(raw any) []map[string]any {
	items := webAuditMapList(raw)
	out := make([]map[string]any, 0, min(len(items), webRunUnifiedDiffLineLimit))
	for _, item := range items {
		if len(out) >= webRunUnifiedDiffLineLimit {
			break
		}
		kind := strings.ToLower(strings.TrimSpace(fmt.Sprint(item["type"])))
		switch kind {
		case "context", "add", "remove", "meta":
		default:
			continue
		}
		text := webAuditSafeString(item["text"], webRunUnifiedDiffLineTextLimit)
		if text == "" {
			continue
		}
		out = append(out, map[string]any{
			"type": kind,
			"text": text,
		})
	}
	return out
}

func webAuditSummaryFromExport(export webAuditExport) webAuditSummary {
	summary := webAuditSummary{
		ChangedFiles:  len(webAuditChangedFiles(export.FinalReport["changed_files"])),
		DiffFiles:     len(export.DiffSummary),
		TimelineItems: len(export.Timeline),
	}
	if export.FinalReport != nil {
		summary.Status = webAuditSafeString(export.FinalReport["status"], 60)
		summary.Intent = webAuditSafeString(export.FinalReport["intent"], 80)
		if validation := webAuditMap(export.FinalReport["validation"]); len(validation) > 0 {
			summary.ValidationStatus = webAuditSafeString(validation["status"], 60)
		}
		if gate := webAuditMap(export.FinalReport["evidence_gate"]); len(gate) > 0 {
			summary.EvidenceStatus = webAuditSafeString(gate["status"], 60)
		}
	}
	return summary
}

func webAuditDeliverySummaryFromExport(export webAuditExport) webAuditDeliverySummary {
	summary := webAuditDeliverySummary{
		PriorityOrder: webAuditDeliveryPriorityOrder(),
		DiffFiles:     len(export.DiffSummary),
	}
	if export.FinalReport == nil {
		summary.OverallStatus = "review"
		summary.RecommendedNextAction = "补充 final report 后再交付。"
		return summary
	}
	reportStatus := webAuditSafeString(export.FinalReport["status"], 60)
	if validation := webAuditMap(export.FinalReport["validation"]); len(validation) > 0 {
		summary.ValidationStatus = webAuditSafeString(validation["status"], 60)
	}
	if gate := webAuditMap(export.FinalReport["evidence_gate"]); len(gate) > 0 {
		summary.EvidenceStatus = webAuditSafeString(gate["status"], 60)
		summary.MissingEvidence = webAuditStringList(gate["missing"], webAuditValidationLimit, 120)
	}
	if runnerPlan := webAuditMap(export.FinalReport["runner_plan"]); len(runnerPlan) > 0 {
		summary.RunnerMode = webAuditSafeString(runnerPlan["execution_mode"], 80)
		summary.FallbackTo = webAuditSafeString(runnerPlan["fallback_to"], 80)
		summary.FallbackReason = webAuditSafeString(runnerPlan["fallback_reason"], 120)
	}
	if cloudRunner := webAuditMap(export.FinalReport["cloud_runner"]); len(cloudRunner) > 0 {
		summary.CloudStatus = webAuditSafeString(cloudRunner["status"], 80)
		summary.CloudReadinessGate = webAuditSafeString(cloudRunner["readiness_gate"], 80)
		summary.CloudManifestStatus = webAuditSafeString(cloudRunner["package_manifest_status"], 80)
		if decision := webAuditMap(cloudRunner["review_decision"]); len(decision) > 0 {
			summary.CloudReviewStatus = webAuditSafeString(decision["status"], 80)
		}
		if readiness := webAuditMap(cloudRunner["adapter_readiness"]); len(readiness) > 0 {
			summary.CloudAdapterReadinessStatus = webAuditSafeString(readiness["status"], 80)
		}
		if approval := webAuditMap(cloudRunner["approval_preview"]); len(approval) > 0 {
			summary.CloudApprovalPreviewStatus = webAuditSafeString(approval["status"], 80)
		}
		if envelope := webAuditMap(cloudRunner["provider_request_envelope"]); len(envelope) > 0 {
			summary.CloudRequestEnvelopeStatus = webAuditSafeString(envelope["status"], 80)
		}
		summary.HandshakeStatus = webAuditSafeString(cloudRunner["handshake_status"], 80)
		summary.HandshakeReason = webAuditSafeString(cloudRunner["handshake_reason"], 120)
		summary.HandshakeNextAction = webAuditSafeString(cloudRunner["handshake_next_action"], 220)
	}
	summary.OverallStatus = webAuditDeliveryOverallStatus(reportStatus, summary.ValidationStatus, summary.MissingEvidence)
	summary.RecommendedNextAction = webAuditDeliveryNextAction(reportStatus, summary.ValidationStatus, summary.MissingEvidence)
	return summary
}

func webAuditDeliveryPriorityOrder() []string {
	return []string{
		"overall_status",
		"blockers",
		"validation",
		"evidence",
		"runner",
		"cloud",
		"handshake",
		"recommended_next_action",
	}
}

func webAuditDeliveryOverallStatus(reportStatus, validationStatus string, missingEvidence []string) string {
	reportStatus = strings.ToLower(strings.TrimSpace(reportStatus))
	validationStatus = strings.ToLower(strings.TrimSpace(validationStatus))
	if len(missingEvidence) > 0 || validationStatus == "failed" || reportStatus == "failed" || reportStatus == "aborted" || reportStatus == "error" {
		return "blocked"
	}
	if reportStatus == "done" && (validationStatus == "" || validationStatus == "passed") {
		return "ready"
	}
	return "review"
}

func webAuditDeliveryNextAction(reportStatus, validationStatus string, missingEvidence []string) string {
	reportStatus = strings.ToLower(strings.TrimSpace(reportStatus))
	validationStatus = strings.ToLower(strings.TrimSpace(validationStatus))
	if len(missingEvidence) > 0 {
		return "补齐缺失任务证据后再交付。"
	}
	switch validationStatus {
	case "failed":
		return "修复失败验证项后重新运行验证。"
	case "not_run", "skipped":
		return "补充人工或自动验证后再交付。"
	}
	if reportStatus != "" && reportStatus != "done" {
		return "根据错误事件修复后重新运行任务。"
	}
	return "进入人工复核或后续交付流程。"
}

func webAuditStringList(raw any, limit int, maxChars int) []string {
	if limit <= 0 {
		limit = webAuditValidationLimit
	}
	items := []any{}
	switch v := raw.(type) {
	case []string:
		for _, item := range v {
			items = append(items, item)
		}
	case []any:
		items = v
	default:
		return nil
	}
	out := make([]string, 0, min(len(items), limit))
	for _, item := range items {
		if len(out) >= limit {
			break
		}
		if text := webAuditSafeString(item, maxChars); text != "" {
			out = append(out, text)
		}
	}
	return out
}

func webAuditMap(raw any) map[string]any {
	switch v := raw.(type) {
	case map[string]any:
		return v
	default:
		return nil
	}
}

func webAuditMapList(raw any) []map[string]any {
	switch v := raw.(type) {
	case []map[string]any:
		return v
	case []any:
		out := make([]map[string]any, 0, len(v))
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func copyAuditString(out map[string]any, data map[string]any, key string, limit int) {
	if out == nil || data == nil {
		return
	}
	if text := webAuditSafeString(data[key], limit); text != "" {
		out[key] = text
	}
}

func copyAuditInt64(out map[string]any, data map[string]any, key string) {
	if out == nil || data == nil {
		return
	}
	if ts, ok := webFinalReportInt64(data[key]); ok && ts > 0 {
		out[key] = ts
	}
}

func webAuditSafeString(raw any, limit int) string {
	text := strings.TrimSpace(fmt.Sprint(raw))
	if text == "" || text == "<nil>" {
		return ""
	}
	text = vault.ScrubSecrets(text)
	text = webRuntimeLogMessage(text)
	return truncateForWebEvent(text, limit)
}

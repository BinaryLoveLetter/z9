package db

import (
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestMaintenancePreviewAndRunCleansOnlyOldLowValueData(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "maintenance", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	old := time.Now().Add(-45 * 24 * time.Hour)
	recent := time.Now()
	appendMaintenanceEvent(t, database, session.ID, types.SessionEventAgentToolResult, old)
	appendMaintenanceEvent(t, database, session.ID, types.SessionEventAgentToolBatch, old)
	appendMaintenanceEvent(t, database, session.ID, types.SessionEventUsage, old)
	appendMaintenanceEvent(t, database, session.ID, types.SessionEventAgentMessage, old)
	appendMaintenanceEvent(t, database, session.ID, types.SessionEventAgentToolResult, recent)
	insertMaintenanceUsage(t, database, session.ID, old)
	insertMaintenanceUsage(t, database, session.ID, recent)
	if err := database.WriteChronicle("old low", "memory", "", 1); err != nil {
		t.Fatalf("WriteChronicle old low: %v", err)
	}
	if err := database.WriteChronicle("old important", "memory", "", 3); err != nil {
		t.Fatalf("WriteChronicle old important: %v", err)
	}
	backdateResult, err := database.Conn().Exec(`UPDATE chronicle SET created_at = ? WHERE content IN (?, ?)`, old.Unix(), "old low", "old important")
	if err != nil {
		t.Fatalf("backdate chronicle: %v", err)
	}
	if rows, err := backdateResult.RowsAffected(); err != nil || rows != 2 {
		t.Fatalf("backdate chronicle rows affected = %d, err=%v", rows, err)
	}
	if err := database.WriteChronicle("recent low", "memory", "", 1); err != nil {
		t.Fatalf("WriteChronicle recent low: %v", err)
	}

	preview, err := database.MaintenancePreview(MaintenanceOptions{RetentionDays: 30})
	if err != nil {
		t.Fatalf("MaintenancePreview failed: %v", err)
	}
	if preview.OldLowValueEvents != 2 || preview.OldLowImportanceMemory != 1 || preview.OldUsageLogs != 1 {
		t.Fatalf("unexpected preview: %#v", preview)
	}
	if strings.Contains(strings.Join(preview.LowValueEventTypes, ","), string(types.SessionEventAgentMessage)) {
		t.Fatalf("agent messages must not be low-value cleanup targets: %#v", preview.LowValueEventTypes)
	}
	if strings.Contains(strings.Join(preview.LowValueEventTypes, ","), string(types.SessionEventAgentToolBatch)) {
		t.Fatalf("tool batch summaries must not be low-value cleanup targets: %#v", preview.LowValueEventTypes)
	}

	result, err := database.RunMaintenance(MaintenanceOptions{RetentionDays: 30})
	if err != nil {
		t.Fatalf("RunMaintenance failed: %v", err)
	}
	if result.DeletedEvents != 2 || result.DeletedMemory != 1 || result.DeletedUsageLogs != 1 {
		t.Fatalf("unexpected cleanup result: %#v", result)
	}

	events, err := database.ListSessionEvents(session.ID, types.SessionEventFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListSessionEvents failed: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected old agent message, old tool batch, and recent tool result to remain, got %#v", events)
	}
	sawOldToolBatch := false
	for _, event := range events {
		if event.Type == types.SessionEventAgentToolResult && event.CreatedAt.Before(time.Now().Add(-30*24*time.Hour)) {
			t.Fatalf("old low-value event should have been deleted: %#v", event)
		}
		if event.Type == types.SessionEventAgentToolBatch && event.CreatedAt.Before(time.Now().Add(-30*24*time.Hour)) {
			sawOldToolBatch = true
		}
	}
	if !sawOldToolBatch {
		t.Fatalf("old tool batch summary should remain for replay, got %#v", events)
	}
	memories, err := database.GetChronicle("memory", 10)
	if err != nil {
		t.Fatalf("GetChronicle failed: %v", err)
	}
	if len(memories) != 2 {
		t.Fatalf("expected important old and recent low memory to remain, got %#v", memories)
	}
	for _, memory := range memories {
		if memory["content"] == "old low" {
			t.Fatalf("old low importance memory should have been deleted: %#v", memories)
		}
	}
	var usageLogs int
	if err := database.Conn().QueryRow(`SELECT COUNT(*) FROM usage_logs`).Scan(&usageLogs); err != nil {
		t.Fatalf("count usage logs: %v", err)
	}
	if usageLogs != 1 {
		t.Fatalf("expected recent usage log to remain, got %d", usageLogs)
	}
}

func TestMaintenanceRunCanVacuum(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	got, err := database.RunMaintenance(MaintenanceOptions{RetentionDays: 30, Vacuum: true})
	if err != nil {
		t.Fatalf("RunMaintenance vacuum failed: %v", err)
	}
	if !got.VacuumRequested || !got.Vacuumed {
		t.Fatalf("expected vacuum metadata: %#v", got)
	}
}

func appendMaintenanceEvent(t *testing.T, database *DB, sessionID string, eventType types.SessionEventType, createdAt time.Time) {
	t.Helper()
	if _, err := database.AppendSessionEvent(&types.SessionEvent{
		SessionID: sessionID,
		Type:      eventType,
		Data:      map[string]any{"summary": string(eventType)},
		CreatedAt: createdAt,
	}); err != nil {
		t.Fatalf("AppendSessionEvent %s failed: %v", eventType, err)
	}
}

func insertMaintenanceUsage(t *testing.T, database *DB, sessionID string, createdAt time.Time) {
	t.Helper()
	if _, err := database.Conn().Exec(
		`INSERT INTO usage_logs (session_id, model, input_tokens, output_tokens, cache_read, cache_create, cost, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sessionID, "test-model", 100, 20, 10, 5, 0.01, createdAt.Unix(),
	); err != nil {
		t.Fatalf("insert usage log: %v", err)
	}
}

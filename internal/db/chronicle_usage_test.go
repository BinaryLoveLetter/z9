package db

import (
	"testing"
)

func TestChroniclePersistsMemoryEntries(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	if err := database.WriteChronicle("style: keep concise", "memory", "manual", 3); err != nil {
		t.Fatalf("WriteChronicle failed: %v", err)
	}
	if err := database.WriteChronicle("workflow: run focused tests", "memory", "manual", 5); err != nil {
		t.Fatalf("WriteChronicle failed: %v", err)
	}

	got, err := database.GetChronicle("memory", 10)
	if err != nil {
		t.Fatalf("GetChronicle failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 chronicle entries, got %#v", got)
	}
	if got[0]["content"] != "workflow: run focused tests" {
		t.Fatalf("entries should be sorted by importance first, got %#v", got)
	}
	if got[0]["category"] != "memory" || got[0]["source_session"] != "manual" {
		t.Fatalf("unexpected chronicle metadata: %#v", got[0])
	}
}

func TestUsageSummaryCalculatesCacheRates(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	session, err := database.CreateSession(nil, "S1", "")
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if err := database.RecordUsage(session.ID, "m1", 100, 20, 40, 10, 0.12); err != nil {
		t.Fatalf("RecordUsage m1 failed: %v", err)
	}
	if err := database.RecordUsage(session.ID, "m2", 50, 10, 0, 0, 0.03); err != nil {
		t.Fatalf("RecordUsage m2 failed: %v", err)
	}

	sessionUsage, _, month := database.GetUsageSummary(session.ID)
	if sessionUsage.Calls != 2 || sessionUsage.InputTokens != 150 || sessionUsage.CacheReadTokens != 40 || sessionUsage.CacheCreationTokens != 10 {
		t.Fatalf("session usage = %#v", sessionUsage)
	}
	if sessionUsage.CacheHitRate != 40.0/150.0 {
		t.Fatalf("cache hit rate = %v", sessionUsage.CacheHitRate)
	}
	if sessionUsage.CacheReusableRate != 50.0/150.0 {
		t.Fatalf("cache reusable rate = %v", sessionUsage.CacheReusableRate)
	}
	if month.ByModel["m1"] != 0.12 || month.ByModel["m2"] != 0.03 {
		t.Fatalf("by model = %#v", month.ByModel)
	}
}

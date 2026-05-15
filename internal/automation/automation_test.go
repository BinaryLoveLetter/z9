package automation

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewStore(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if store == nil {
		t.Fatal("expected non-nil store")
	}
	// Should create the JSON file
	if _, err := os.Stat(filepath.Join(dir, "automations.json")); err != nil {
		t.Errorf("automations.json not created: %v", err)
	}
}

func TestStore_UpsertListDelete(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	// Insert
	a1 := Automation{Name: "Daily health check", CronExpr: "0 9 * * *", GoalPrompt: "Check code health", Enabled: true}
	if err := store.Upsert(a1); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// List — read back to get auto-generated ID
	items, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 automation, got %d", len(items))
	}
	a1 = items[0] // capture with generated ID
	if a1.ID == "" {
		t.Error("expected auto-generated ID")
	}
	if a1.Name != "Daily health check" {
		t.Errorf("expected name, got %q", a1.Name)
	}

	// Update
	a1.Name = "Updated check"
	a1.GoalBudget = 50000
	if err := store.Upsert(a1); err != nil {
		t.Fatalf("Upsert update: %v", err)
	}
	items, _ = store.List()
	if len(items) != 1 {
		t.Fatalf("still expected 1, got %d", len(items))
	}
	if items[0].Name != "Updated check" {
		t.Errorf("expected updated name, got %q", items[0].Name)
	}

	// Delete
	if err := store.Delete(a1.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	items, _ = store.List()
	if len(items) != 0 {
		t.Errorf("expected 0 after delete, got %d", len(items))
	}
}

func TestStore_Toggle(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	a := Automation{Name: "Test", CronExpr: "* * * * *", Enabled: true}
	if err := store.Upsert(a); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	items, _ := store.List()
	a = items[0] // get generated ID

	if err := store.Toggle(a.ID, false); err != nil {
		t.Fatalf("Toggle off: %v", err)
	}
	items, _ = store.List()
	if len(items) == 0 || items[0].Enabled {
		t.Error("expected disabled")
	}

	if err := store.Toggle(a.ID, true); err != nil {
		t.Fatalf("Toggle on: %v", err)
	}
	items, _ = store.List()
	if len(items) == 0 || !items[0].Enabled {
		t.Error("expected enabled")
	}

	// Toggle non-existent
	if err := store.Toggle("nonexistent", true); err == nil {
		t.Error("expected error for non-existent toggle")
	}
}

func TestStore_RecordRun(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	a := Automation{Name: "Test", CronExpr: "* * * * *", Enabled: true}
	if err := store.Upsert(a); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	items, _ := store.List()
	aID := items[0].ID

	store.RecordRun(aID, nil)
	items, _ = store.List()
	if items[0].RunCount != 1 {
		t.Errorf("expected run_count=1, got %d", items[0].RunCount)
	}
	if items[0].LastRunAt == "" {
		t.Error("expected last_run_at set")
	}
	if items[0].LastRunErr != "" {
		t.Errorf("expected no error, got %q", items[0].LastRunErr)
	}

	store.RecordRun(aID, errTest)
	items, _ = store.List()
	if items[0].RunCount != 2 {
		t.Errorf("expected run_count=2, got %d", items[0].RunCount)
	}
	if items[0].LastRunErr != "test error" {
		t.Errorf("expected error recorded, got %q", items[0].LastRunErr)
	}
}

var errTest = &testError{"test error"}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

// ============================================================================
// Cron matching
// ============================================================================

func TestMatchCron_EveryMinute(t *testing.T) {
	// * * * * * should match any time
	now := time.Date(2026, 5, 16, 12, 30, 0, 0, time.UTC)
	if !MatchCron("* * * * *", now) {
		t.Error("* * * * * should match any time")
	}
}

func TestMatchCron_SpecificHour(t *testing.T) {
	match := time.Date(2026, 5, 16, 9, 0, 0, 0, time.UTC)
	noMatch := time.Date(2026, 5, 16, 10, 0, 0, 0, time.UTC)

	if !MatchCron("0 9 * * *", match) {
		t.Error("0 9 * * * should match 9:00")
	}
	if MatchCron("0 9 * * *", noMatch) {
		t.Error("0 9 * * * should NOT match 10:00")
	}
}

func TestMatchCron_Weekday(t *testing.T) {
	// Monday = 1 in Go
	monday := time.Date(2026, 5, 11, 8, 0, 0, 0, time.UTC) // Monday
	sunday := time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)  // Sunday

	if !MatchCron("0 8 * * 1-5", monday) {
		t.Error("weekday cron should match Monday")
	}
	if MatchCron("0 8 * * 1-5", sunday) {
		t.Error("weekday cron should NOT match Sunday")
	}
}

func TestMatchCron_Step(t *testing.T) {
	// */5 * * * * should match minutes that are multiples of 5
	at5 := time.Date(2026, 5, 16, 12, 5, 0, 0, time.UTC)
	at7 := time.Date(2026, 5, 16, 12, 7, 0, 0, time.UTC)
	at10 := time.Date(2026, 5, 16, 12, 10, 0, 0, time.UTC)

	if !MatchCron("*/5 * * * *", at5) {
		t.Error("*/5 should match minute 5")
	}
	if MatchCron("*/5 * * * *", at7) {
		t.Error("*/5 should NOT match minute 7")
	}
	if !MatchCron("*/5 * * * *", at10) {
		t.Error("*/5 should match minute 10")
	}
}

func TestMatchCron_List(t *testing.T) {
	// 0,30 * * * * should match minutes 0 and 30
	at0 := time.Date(2026, 5, 16, 12, 0, 0, 0, time.UTC)
	at15 := time.Date(2026, 5, 16, 12, 15, 0, 0, time.UTC)
	at30 := time.Date(2026, 5, 16, 12, 30, 0, 0, time.UTC)

	if !MatchCron("0,30 * * * *", at0) {
		t.Error("0,30 should match minute 0")
	}
	if MatchCron("0,30 * * * *", at15) {
		t.Error("0,30 should NOT match minute 15")
	}
	if !MatchCron("0,30 * * * *", at30) {
		t.Error("0,30 should match minute 30")
	}
}

func TestMatchCron_Empty(t *testing.T) {
	now := time.Now()
	if MatchCron("", now) {
		t.Error("empty cron should not match")
	}
}

// ============================================================================
// Cron loop (integration)
// ============================================================================

func TestStartCronLoop_Basic(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	called := make(chan Automation, 1)
	enqueue := func(a Automation) error {
		called <- a
		return nil
	}

	// Add an automation that matches every minute
	a := Automation{Name: "Test", CronExpr: "* * * * *", GoalPrompt: "do stuff", Enabled: true}
	if err := store.Upsert(a); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	stop := StartCronLoop(store, enqueue)
	defer stop()

	// Wait for at most 90s for the ticker to fire
	select {
	case result := <-called:
		if result.Name != "Test" {
			t.Errorf("expected Test automation, got %q", result.Name)
		}
	case <-time.After(90 * time.Second):
		t.Error("cron loop did not fire within 90s")
	}
}

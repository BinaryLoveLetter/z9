// Package automation provides scheduled task triggers and webhook-driven automation.
// Automations are stored as JSON in .alaric/automations.json and evaluated by a
// background loop that matches cron expressions and enqueues corresponding goals.
package automation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/safego"
)

// Automation represents a scheduled or webhook-triggered task.
type Automation struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CronExpr   string `json:"cron_expr,omitempty"`   // "0 9 * * *" = daily at 9am
	GoalPrompt string `json:"goal_prompt"`           // the task description
	GoalBudget int64  `json:"goal_budget,omitempty"` // token budget
	Enabled    bool   `json:"enabled"`
	LastRunAt  string `json:"last_run_at,omitempty"`
	LastRunErr string `json:"last_run_err,omitempty"`
	RunCount   int    `json:"run_count"`
	CreatedAt  string `json:"created_at"`
}

// Store persists automations as a JSON file.
type Store struct {
	mu   sync.Mutex
	path string
}

// NewStore creates or opens the automation store at the given directory.
func NewStore(dataDir string) (*Store, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("dataDir required")
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, fmt.Errorf("create automation dir: %w", err)
	}
	p := filepath.Join(dataDir, "automations.json")
	if _, err := os.Stat(p); os.IsNotExist(err) {
		if err := os.WriteFile(p, []byte("[]"), 0600); err != nil {
			return nil, fmt.Errorf("init automations file: %w", err)
		}
	}
	return &Store{path: p}, nil
}

// List returns all automations.
func (s *Store) List() ([]Automation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}
	var items []Automation
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse automations: %w", err)
	}
	if items == nil {
		items = []Automation{}
	}
	return items, nil
}

// Save replaces all automations.
func (s *Store) Save(items []Automation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0600)
}

// Upsert adds or updates an automation.
func (s *Store) Upsert(a Automation) error {
	items, err := s.List()
	if err != nil {
		return err
	}
	if a.ID == "" {
		a.ID = fmt.Sprintf("auto-%d", time.Now().UnixNano())
	}
	if a.CreatedAt == "" {
		a.CreatedAt = time.Now().Format(time.RFC3339)
	}
	found := false
	for i, item := range items {
		if item.ID == a.ID {
			// Preserve run history
			a.LastRunAt = item.LastRunAt
			a.LastRunErr = item.LastRunErr
			a.RunCount = item.RunCount
			a.CreatedAt = item.CreatedAt
			items[i] = a
			found = true
			break
		}
	}
	if !found {
		items = append(items, a)
	}
	return s.Save(items)
}

// Delete removes an automation by ID.
func (s *Store) Delete(id string) error {
	items, err := s.List()
	if err != nil {
		return err
	}
	filtered := items[:0]
	for _, item := range items {
		if item.ID != id {
			filtered = append(filtered, item)
		}
	}
	return s.Save(filtered)
}

// Toggle enables or disables an automation.
func (s *Store) Toggle(id string, enabled bool) error {
	items, err := s.List()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.ID == id {
			items[i].Enabled = enabled
			return s.Save(items)
		}
	}
	return fmt.Errorf("automation %q not found", id)
}

// RecordRun records the result of an automation run.
func (s *Store) RecordRun(id string, err error) {
	items, listErr := s.List()
	if listErr != nil {
		return
	}
	for i, item := range items {
		if item.ID == id {
			items[i].LastRunAt = time.Now().Format(time.RFC3339)
			items[i].RunCount++
			if err != nil {
				items[i].LastRunErr = err.Error()
			} else {
				items[i].LastRunErr = ""
			}
			_ = s.Save(items)
			return
		}
	}
}

// ============================================================================
// Cron evaluator
// ============================================================================

// MatchCron checks whether the current time matches a cron expression.
// Supports simple 5-field cron: minute hour dayOfMonth month dayOfWeek
func MatchCron(expr string, now time.Time) bool {
	if expr == "" {
		return false
	}
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return false
	}
	return matchField(fields[0], now.Minute(), 0, 59) &&
		matchField(fields[1], now.Hour(), 0, 23) &&
		matchField(fields[2], now.Day(), 1, 31) &&
		matchField(fields[3], int(now.Month()), 1, 12) &&
		matchField(fields[4], int(now.Weekday()), 0, 6)
}

func matchField(expr string, actual, min, max int) bool {
	if expr == "*" {
		return true
	}
	// Step values: */5
	if strings.HasPrefix(expr, "*/") {
		step, err := strconv.Atoi(expr[2:])
		if err != nil || step == 0 {
			return false
		}
		return actual%step == 0
	}
	// Range: 1-5
	if strings.Contains(expr, "-") {
		parts := strings.SplitN(expr, "-", 2)
		lo, err1 := strconv.Atoi(parts[0])
		hi, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return false
		}
		return actual >= lo && actual <= hi
	}
	// Comma-separated: 1,3,5
	if strings.Contains(expr, ",") {
		for _, part := range strings.Split(expr, ",") {
			part = strings.TrimSpace(part)
			if part == fmt.Sprintf("%d", actual) {
				return true
			}
		}
		return false
	}
	// Exact match
	n, err := strconv.Atoi(expr)
	if err != nil {
		return false
	}
	return n == actual
}

// ============================================================================
// Scheduler loop
// ============================================================================

// EnqueueCallback is called when a cron-matched automation should be enqueued.
// It receives the automation and should create/enqueue a Goal.
type EnqueueCallback func(a Automation) error

// StartCronLoop starts a background goroutine that evaluates automations
// every minute and calls enqueue for any that match their cron expression.
// Returns a stop function.
func StartCronLoop(store *Store, enqueue EnqueueCallback) (stop func()) {
	return startCronLoop(store, enqueue, 1*time.Minute)
}

func startCronLoop(store *Store, enqueue EnqueueCallback, interval time.Duration) (stop func()) {
	if interval <= 0 {
		interval = 1 * time.Minute
	}
	ticker := time.NewTicker(interval)
	done := make(chan struct{})
	// Track last enqueued minute to prevent duplicate enqueues within the same window
	lastEnqueued := map[string]int64{} // automation ID → unix minute
	safego.Go("automation.cron_loop", func() {
		for {
			select {
			case <-ticker.C:
				items, err := store.List()
				if err != nil {
					continue
				}
				now := time.Now()
				thisMinute := now.Unix() / 60
				for _, item := range items {
					if !item.Enabled || item.CronExpr == "" {
						continue
					}
					if MatchCron(item.CronExpr, now) {
						// Dedup: skip if already enqueued this minute
						if lastEnqueued[item.ID] >= thisMinute {
							continue
						}
						lastEnqueued[item.ID] = thisMinute
						a := item
						safego.Go("automation.enqueue", func() {
							if err := enqueue(a); err != nil {
								store.RecordRun(a.ID, fmt.Errorf("enqueue failed: %w", err))
							}
							// Completion is recorded by runScheduledGoal
						})
					}
				}
			case <-done:
				ticker.Stop()
				return
			}
		}
	})
	return func() { close(done) }
}

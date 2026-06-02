package app

import (
	"net/http"
	"strconv"

	"github.com/alaric-ai/alaric/internal/types"
)

type triggerHistorySummary struct {
	Total      int    `json:"total"`
	Received   int    `json:"received"`
	Ready      int    `json:"ready"`
	Converted  int    `json:"converted"`
	Skipped    int    `json:"skipped"`
	Failed     int    `json:"failed"`
	NextAction string `json:"next_action"`
}

func (s *webServer) handleTriggerHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		webJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s == nil || s.app == nil || s.app.DB == nil {
		webJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "db not available"})
		return
	}
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	events, err := s.app.DB.ListTriggerEvents(limit)
	if err != nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	counts, err := s.app.DB.CountTriggerEventsByStatus()
	if err != nil {
		webJSON(w, http.StatusOK, map[string]any{"ok": false, "error": webFriendlyError(err)})
		return
	}
	summary := buildTriggerHistorySummary(counts)
	webJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"summary": summary,
		"events":  events,
	})
}

func buildTriggerHistorySummary(counts map[types.TriggerEventStatus]int) triggerHistorySummary {
	summary := triggerHistorySummary{
		Received:  counts[types.TriggerEventReceived],
		Ready:     counts[types.TriggerEventReady],
		Converted: counts[types.TriggerEventConverted],
		Skipped:   counts[types.TriggerEventSkipped],
		Failed:    counts[types.TriggerEventFailed],
	}
	summary.Total = summary.Received + summary.Ready + summary.Converted + summary.Skipped + summary.Failed
	switch {
	case summary.Failed > 0:
		summary.NextAction = "review_failed_triggers"
	case summary.Received+summary.Ready > 0:
		summary.NextAction = "review_pending_triggers"
	default:
		summary.NextAction = "wait_for_next_trigger"
	}
	return summary
}

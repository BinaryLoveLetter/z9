package app

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/alaric-ai/alaric/internal/db"
)

func (s *webServer) handleMaintenance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s == nil || s.app == nil || s.app.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db not available"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		summary, err := s.app.DB.MaintenancePreview(db.MaintenanceOptions{RetentionDays: webMaintenanceRetentionDays(r)})
		if err != nil {
			webJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": webFriendlyError(err)})
			return
		}
		webJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": "preview", "summary": summary})
	case http.MethodPost:
		var req struct {
			RetentionDays int  `json:"retention_days"`
			Vacuum        bool `json:"vacuum"`
			Confirm       bool `json:"confirm"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			webHTTPError(w, err, http.StatusBadRequest)
			return
		}
		opts := db.MaintenanceOptions{RetentionDays: req.RetentionDays, Vacuum: req.Vacuum}
		if !req.Confirm {
			summary, err := s.app.DB.MaintenancePreview(opts)
			if err != nil {
				webJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": webFriendlyError(err)})
				return
			}
			webJSON(w, http.StatusOK, map[string]any{
				"ok":               true,
				"mode":             "preview",
				"requires_confirm": true,
				"summary":          summary,
			})
			return
		}
		summary, err := s.app.DB.RunMaintenance(opts)
		if err != nil {
			webJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": webFriendlyError(err)})
			return
		}
		webJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": "run", "summary": summary})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func webMaintenanceRetentionDays(r *http.Request) int {
	if r == nil {
		return 0
	}
	value, err := strconv.Atoi(r.URL.Query().Get("retention_days"))
	if err != nil || value <= 0 {
		return 0
	}
	return value
}

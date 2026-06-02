package app

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// webJSON sends a JSON response (legacy, use webJSONEnvelope for new endpoints)
func webJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Warn("web.response.encode_failed", "error", err)
	}
}

// webJSONEnvelope sends a unified JSON response with {ok, data} envelope
// Reference: Claude Code unified response format
func webJSONEnvelope(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	envelope := map[string]any{
		"ok":   status >= 200 && status < 300,
		"data": data,
	}
	if err := json.NewEncoder(w).Encode(envelope); err != nil {
		slog.Warn("web.response.encode_failed", "error", err)
	}
}

// webJSONError sends an error response with {ok: false, error} envelope
func webJSONError(w http.ResponseWriter, status int, errMsg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	envelope := map[string]any{
		"ok":    false,
		"error": errMsg,
	}
	if err := json.NewEncoder(w).Encode(envelope); err != nil {
		slog.Warn("web.response.encode_failed", "error", err)
	}
}

func webHTTPError(w http.ResponseWriter, err error, status int) {
	webJSONError(w, status, webFriendlyError(err))
}

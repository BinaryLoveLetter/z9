package app

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func webJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Warn("web.response.encode_failed", "error", err)
	}
}

func webHTTPError(w http.ResponseWriter, err error, status int) {
	http.Error(w, webFriendlyError(err), status)
}

package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func (h *Handler) SetVIESOfflineDebug(w http.ResponseWriter, r *http.Request) {
	enabledRaw := r.URL.Query().Get("enabled")
	switch enabledRaw {
	case "":
		// Get current state
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"forcedOffline": h.validationService.IsVIESForcedOffline(),
		})
		return
	case "true":
		h.validationService.SetVIESForcedOffline(true)
	case "false":
		h.validationService.SetVIESForcedOffline(false)
	default:
		http.Error(w, "enabled query must be true or false", http.StatusBadRequest)
		return
	}
	log.Printf("[ADMIN] VIES forced offline set to %t", h.validationService.IsVIESForcedOffline())

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"forcedOffline": h.validationService.IsVIESForcedOffline(),
	})
}

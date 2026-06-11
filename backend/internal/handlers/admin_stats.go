package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/yezholov/vat-validatior/backend/internal/analytics"
)

type AdminStatsHandler struct {
	aggregator *analytics.Aggregator
}

func NewAdminStatsHandler(aggregator *analytics.Aggregator) *AdminStatsHandler {
	return &AdminStatsHandler{aggregator: aggregator}
}

func (h *AdminStatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.aggregator == nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rangeRaw := r.URL.Query().Get("range")
	parsed := analytics.ParseRange(rangeRaw)

	result, err := h.aggregator.Aggregate(r.Context(), time.Now(), parsed)
	if err != nil {
		log.Printf("[ADMIN] stats aggregate error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("[ADMIN] stats encode error: %v", err)
	}
}

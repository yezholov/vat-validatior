package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/yezholov/vat-validatior/backend/internal/analytics"
	"github.com/yezholov/vat-validatior/backend/internal/models"
	"github.com/yezholov/vat-validatior/backend/internal/service"
	"github.com/yezholov/vat-validatior/backend/internal/storage"
)

const sessionIDHeader = "X-Session-ID"

type Handler struct {
	cache             *storage.RedisStore
	validationService *service.ValidationService
	asynqClient       *asynq.Client
	queueName         string
	analytics         *analytics.Collector
}

func NewHandler(
	cache *storage.RedisStore,
	validationService *service.ValidationService,
	asynqClient *asynq.Client,
	queueName string,
	analyticsCollector *analytics.Collector,
) *Handler {
	return &Handler{
		cache:             cache,
		validationService: validationService,
		asynqClient:       asynqClient,
		queueName:         queueName,
		analytics:         analyticsCollector,
	}
}

func (h *Handler) ValidateVAT(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	sessionID, err := getOrCreateSessionID(r.Header.Get(sessionIDHeader))
	if err != nil {
		h.recordValidateAnalytics(r, start, "", false, false)
		http.Error(w, "Invalid X-Session-ID header", http.StatusBadRequest)
		return
	}
	w.Header().Set(sessionIDHeader, sessionID)

	var req models.VATRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.recordValidateAnalytics(r, start, sessionID, false, false)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	vatResp, fullVAT, outcome, err := h.validationService.ValidateAndPersist(r.Context(), req.VATNumber)
	if err != nil {
		if errors.Is(err, service.ErrInvalidVAT) {
			h.recordValidateAnalytics(r, start, sessionID, false, false)
			http.Error(w, "Invalid VAT number format", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrCountryOffline) {
			if stateErr := h.cache.MarkVIESOutage(r.Context()); stateErr != nil {
				log.Printf("[API] Failed to mark VIES outage: %v", stateErr)
			} else {
				log.Printf("[ADMIN] VIES state set to outage (country offline from /validate) vat=%s", req.VATNumber)
			}
			countryCode := ""
			if len(fullVAT) >= 2 {
				countryCode = fullVAT[:2]
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(models.CountryOfflineResponse{
				Error:   "COUNTRY_OFFLINE",
				Message: fmt.Sprintf("%s tax node is temporarily down. Try again later or queue the request for email delivery.", countryCode),
			})
			h.recordValidateAnalytics(r, start, sessionID, false, false)
			return
		}
		if errors.Is(err, service.ErrVIESUnavailable) {
			if stateErr := h.cache.MarkVIESOutage(r.Context()); stateErr != nil {
				log.Printf("[API] Failed to mark VIES outage: %v", stateErr)
			} else {
				log.Printf("[ADMIN] VIES state set to outage (from /validate) vat=%s", req.VATNumber)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(models.VIESUnavailableResponse{
				Error:        "VIES_UNAVAILABLE",
				SuggestQueue: true,
			})
			h.recordValidateAnalytics(r, start, sessionID, false, false)
			return
		}
		log.Printf("[API] Validation flow error: %v", err)
		h.recordValidateAnalytics(r, start, sessionID, false, false)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if outcome.VIESContacted {
		if nextState, stateErr := h.cache.MarkVIESSuccess(r.Context(), 3); stateErr != nil {
			log.Printf("[API] Failed to mark VIES success: %v", stateErr)
		} else {
			log.Printf("[ADMIN] VIES success observed (from /validate) vat=%s next_state=%s", fullVAT, nextState)
		}
	}

	if err := h.cache.AddSessionVATHistory(r.Context(), sessionID, fullVAT); err != nil {
		log.Printf("[API] Session history write error: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vatResp)
	h.recordValidateAnalytics(r, start, sessionID, true, outcome.CacheHit)
}

func (h *Handler) recordValidateAnalytics(r *http.Request, start time.Time, sessionID string, success bool, cacheHit bool) {
	if h.analytics == nil {
		return
	}

	h.analytics.RecordAsync(r.Context(), analytics.Event{
		SessionID:  sessionID,
		Source:     analytics.SourceHTTP,
		Success:    success,
		CacheHit:   cacheHit,
		DurationMs: time.Since(start).Milliseconds(),
	})
}

func (h *Handler) GetSessionHistory(w http.ResponseWriter, r *http.Request) {
	sessionID := strings.TrimSpace(r.Header.Get(sessionIDHeader))
	if sessionID == "" {
		http.Error(w, "Missing X-Session-ID header", http.StatusBadRequest)
		return
	}

	parsedSessionID, err := uuid.Parse(sessionID)
	if err != nil {
		http.Error(w, "Invalid X-Session-ID header", http.StatusBadRequest)
		return
	}

	history, err := h.cache.GetSessionVATDetails(r.Context(), parsedSessionID.String())
	if err != nil {
		log.Printf("[API] Session history read error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set(sessionIDHeader, parsedSessionID.String())
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.SessionHistoryResponse{
		History: history,
	})
}

func getOrCreateSessionID(headerValue string) (string, error) {
	trimmed := strings.TrimSpace(headerValue)
	if trimmed == "" {
		return uuid.NewString(), nil
	}

	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return "", err
	}

	return parsed.String(), nil
}

package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"time"

	"github.com/hibiken/asynq"
	"github.com/yezholov/vat-validatior/backend/internal/models"
	"github.com/yezholov/vat-validatior/backend/internal/queue"
	"github.com/yezholov/vat-validatior/backend/internal/service"
	"github.com/yezholov/vat-validatior/backend/internal/storage"
)

func (h *Handler) QueueVATValidation(w http.ResponseWriter, r *http.Request) {
	if h.asynqClient == nil {
		http.Error(w, "Queue is not configured", http.StatusInternalServerError)
		return
	}

	var req models.QueueVATRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if _, _, _, err := service.NormalizeAndSplitVAT(req.VATNumber); err != nil {
		http.Error(w, "Invalid VAT number format", http.StatusBadRequest)
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		http.Error(w, "Invalid email", http.StatusBadRequest)
		return
	}

	viesState, stateErr := h.cache.GetVIESState(r.Context())
	if stateErr != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if viesState == storage.VIESStateHealthy {
		log.Printf("[QUEUE] Queue blocked because VIES is healthy vat=%s", req.VATNumber)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(models.QueueBlockedResponse{
			Error: "QUEUE_DISABLED_WHILE_VIES_HEALTHY",
		})
		return
	}
	if viesState != storage.VIESStateHealthy {
		probeErr := h.validationService.ProbeVIESAvailability(r.Context(), req.VATNumber)
		if probeErr == nil {
			nextState, markErr := h.cache.MarkVIESSuccess(r.Context(), 3)
			if markErr != nil {
				log.Printf("[QUEUE] Failed to mark VIES success: %v", markErr)
			}
			log.Printf("[ADMIN] VIES probe success (from /vat/queue) vat=%s next_state=%s", req.VATNumber, nextState)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(models.QueueBlockedResponse{
				Error: "QUEUE_DISABLED_WHILE_VIES_HEALTHY",
			})
			return
		}
		if errors.Is(probeErr, service.ErrVIESUnavailable) {
			if markErr := h.cache.MarkVIESOutage(r.Context()); markErr != nil {
				log.Printf("[QUEUE] Failed to mark VIES outage: %v", markErr)
			} else {
				log.Printf("[QUEUE] VIES probe unavailable (from /vat/queue) vat=%s state=outage", req.VATNumber)
			}
		} else if errors.Is(probeErr, service.ErrInvalidVAT) {
			http.Error(w, "Invalid VAT number format", http.StatusBadRequest)
			return
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	task, err := queue.NewVATValidationTask(queue.VATValidateTaskPayload{
		VATNumber: req.VATNumber,
		Email:     req.Email,
	})
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	taskID := queue.BuildDeterministicTaskID(req.Email, req.VATNumber)
	_, err = h.asynqClient.Enqueue(task,
		asynq.TaskID(taskID),
		asynq.Queue(h.queueName),
		asynq.MaxRetry(16),
		asynq.Timeout(30*time.Second),
	)
	if err != nil && !errors.Is(err, asynq.ErrTaskIDConflict) {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		log.Printf("[QUEUE] Queue dedupe hit task_id=%s vat=%s email=%s", taskID, req.VATNumber, req.Email)
	} else {
		log.Printf("[QUEUE] Enqueued vat validation task task_id=%s vat=%s email=%s", taskID, req.VATNumber, req.Email)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(models.QueueResponse{
		Message: "Added to queue",
	})
}

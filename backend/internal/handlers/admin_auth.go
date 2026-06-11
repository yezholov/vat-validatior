package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/yezholov/vat-validatior/backend/internal/middleware"
	"github.com/yezholov/vat-validatior/backend/internal/models"
	"github.com/yezholov/vat-validatior/backend/internal/queue"
	"github.com/yezholov/vat-validatior/backend/internal/storage"
)

const (
	adminMagicTTL   = 15 * time.Minute
	adminSessionTTL = 60 * time.Minute
)

type taskEnqueuer interface {
	Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
}

type AdminAuthHandler struct {
	redisStore      *storage.RedisStore
	asynqClient     taskEnqueuer
	queueName       string
	allowedEmails   map[string]struct{}
	frontendBaseURL string
	productionMode  bool
}

func NewAdminAuthHandler(
	redisStore *storage.RedisStore,
	asynqClient taskEnqueuer,
	queueName string,
	allowedEmails map[string]struct{},
	frontendBaseURL string,
	productionMode bool,
) *AdminAuthHandler {
	return &AdminAuthHandler{
		redisStore:      redisStore,
		asynqClient:     asynqClient,
		queueName:       queueName,
		allowedEmails:   allowedEmails,
		frontendBaseURL: strings.TrimRight(frontendBaseURL, "/"),
		productionMode:  productionMode,
	}
}

func (h *AdminAuthHandler) RequestMagicLink(w http.ResponseWriter, r *http.Request) {
	var req models.AdminAuthRequestPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(models.AdminAuthAcceptedResponse{Message: "Accepted"})
		return
	}

	if _, ok := h.allowedEmails[email]; ok {
		magicUUID, err := h.resolveMagicUUIDForEmail(r.Context(), email)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if err := h.redisStore.SetAdminMagic(r.Context(), email, magicUUID, adminMagicTTL); err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		pass := derivePassFromUUID(magicUUID)
		link := buildAdminLoginLink(h.frontendBaseURL, email, pass)
		task, err := queue.NewAdminMagicLinkTask(queue.AdminMagicLinkPayload{
			Email: email,
			Link:  link,
		})
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if _, err := h.asynqClient.Enqueue(task, asynq.Queue(h.queueName)); err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(models.AdminAuthAcceptedResponse{
		Message: "Accepted",
	})
}

func (h *AdminAuthHandler) VerifyMagicLink(w http.ResponseWriter, r *http.Request) {
	var req models.AdminAuthVerifyPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	pass := strings.TrimSpace(req.Pass)

	entry, err := h.redisStore.GetAdminMagic(r.Context(), email)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if entry == nil || derivePassFromUUID(entry.UUID) != pass {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.redisStore.SetAdminSession(r.Context(), entry.UUID, email, adminSessionTTL); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    entry.UUID,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.shouldUseSecureCookie(r),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(adminSessionTTL.Seconds()),
	})

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(models.AdminAuthVerifyResponse{Email: email})
}

func (h *AdminAuthHandler) AdminMe(w http.ResponseWriter, r *http.Request) {
	email, ok := middleware.AdminEmailFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(models.AdminAuthVerifyResponse{Email: email})
}

func (h *AdminAuthHandler) shouldUseSecureCookie(r *http.Request) bool {
	if h.productionMode {
		return true
	}
	return r.TLS != nil
}

func (h *AdminAuthHandler) resolveMagicUUIDForEmail(ctx context.Context, email string) (string, error) {
	entry, err := h.redisStore.GetAdminMagic(ctx, email)
	if err != nil {
		return "", err
	}
	if entry != nil && entry.UUID != "" {
		return entry.UUID, nil
	}

	sessionUUID, err := h.redisStore.FindAdminSessionUUIDByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if sessionUUID != "" {
		return sessionUUID, nil
	}

	u, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func derivePassFromUUID(uuidValue string) string {
	if len(uuidValue) <= 7 {
		return uuidValue
	}
	return uuidValue[len(uuidValue)-7:]
}

func buildAdminLoginLink(frontendBaseURL, email, pass string) string {
	values := url.Values{}
	values.Set("email", email)
	values.Set("pass", pass)
	return fmt.Sprintf("%s/admin/login?%s", frontendBaseURL, values.Encode())
}

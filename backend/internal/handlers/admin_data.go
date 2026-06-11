package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/yezholov/vat-validatior/backend/internal/models"
	"github.com/yezholov/vat-validatior/backend/internal/service"
)

const (
	defaultAdminPage  = 1
	defaultAdminLimit = 50
	maxAdminLimit     = 200
)

// AdminDataStore is implemented by PostgresStore for read-only admin endpoints (no VIES/analytics).
type AdminDataStore interface {
	ListAuditRequests(ctx context.Context, limit, offset int) ([]models.AdminRequestItem, int64, error)
	ListAdminCompanies(ctx context.Context, limit, offset int) ([]models.AdminCompanyItem, int64, error)
	GetLatestValidByVAT(ctx context.Context, fullVAT string) (*models.AdminLatestValidRow, error)
	GetVATEntityTimeline(ctx context.Context, fullVAT string) ([]models.VATEntityHistoryItem, error)
}

type AdminDataHandler struct {
	store AdminDataStore
}

func NewAdminDataHandler(store AdminDataStore) *AdminDataHandler {
	return &AdminDataHandler{store: store}
}

// ParseAdminPagination parses page/limit query params (exported for tests).
func ParseAdminPagination(r *http.Request) (page, limit int) {
	page = defaultAdminPage
	limit = defaultAdminLimit

	if p := strings.TrimSpace(r.URL.Query().Get("page")); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v >= 1 {
			page = v
		}
	}
	if l := strings.TrimSpace(r.URL.Query().Get("limit")); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}
	if limit < 1 {
		limit = defaultAdminLimit
	}
	if limit > maxAdminLimit {
		limit = maxAdminLimit
	}
	return page, limit
}

func (h *AdminDataHandler) ListRequests(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.store == nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	page, limit := ParseAdminPagination(r)
	offset := (page - 1) * limit

	items, total, err := h.store.ListAuditRequests(r.Context(), limit, offset)
	if err != nil {
		log.Printf("[ADMIN] ListAuditRequests error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []models.AdminRequestItem{}
	}

	resp := models.AdminRequestsPage{
		Page:  page,
		Limit: limit,
		Total: total,
		Items: items,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("[ADMIN] encode requests response error: %v", err)
	}
}

func (h *AdminDataHandler) ListCompanies(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.store == nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	page, limit := ParseAdminPagination(r)
	offset := (page - 1) * limit

	items, total, err := h.store.ListAdminCompanies(r.Context(), limit, offset)
	if err != nil {
		log.Printf("[ADMIN] ListAdminCompanies error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []models.AdminCompanyItem{}
	}

	resp := models.AdminCompaniesPage{
		Page:  page,
		Limit: limit,
		Total: total,
		Items: items,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("[ADMIN] encode companies response error: %v", err)
	}
}

func (h *AdminDataHandler) GetCompanyDetail(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.store == nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rawVAT := strings.TrimSpace(r.PathValue("vatNumber"))
	fullVAT, _, _, err := service.NormalizeAndSplitVAT(rawVAT)
	if err != nil {
		http.Error(w, "Invalid VAT number format", http.StatusBadRequest)
		return
	}

	latest, err := h.store.GetLatestValidByVAT(r.Context(), fullVAT)
	if err != nil {
		log.Printf("[ADMIN] GetLatestValidByVAT error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if latest == nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	history, err := h.store.GetVATEntityTimeline(r.Context(), fullVAT)
	if err != nil {
		log.Printf("[ADMIN] GetVATEntityTimeline error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	resp := models.VATResponse{
		VATNumber:   fullVAT,
		IsValid:     true,
		Name:        latest.EntityName,
		Address:     latest.EntityAddress,
		RequestDate: latest.LastConfirmedAt,
		History:     history,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("[ADMIN] encode company detail error: %v", err)
	}
}

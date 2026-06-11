package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yezholov/vat-validatior/backend/internal/models"
)

type fakeAdminDataStore struct {
	items        []models.AdminRequestItem
	total        int64
	listErr      error
	latest       *models.AdminLatestValidRow
	timeline     []models.VATEntityHistoryItem
	getLatestErr error
	timelineErr  error
}

func (f *fakeAdminDataStore) ListAuditRequests(_ context.Context, _, _ int) ([]models.AdminRequestItem, int64, error) {
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	return f.items, f.total, nil
}

func (f *fakeAdminDataStore) ListAdminCompanies(context.Context, int, int) ([]models.AdminCompanyItem, int64, error) {
	return nil, 0, nil
}

func (f *fakeAdminDataStore) GetLatestValidByVAT(context.Context, string) (*models.AdminLatestValidRow, error) {
	return f.latest, f.getLatestErr
}

func (f *fakeAdminDataStore) GetVATEntityTimeline(context.Context, string) ([]models.VATEntityHistoryItem, error) {
	return f.timeline, f.timelineErr
}

func TestParseAdminPagination_Defaults(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/admin/requests", nil)
	page, limit := ParseAdminPagination(req)
	if page != 1 || limit != 50 {
		t.Fatalf("expected page=1 limit=50, got %d %d", page, limit)
	}
}

func TestParseAdminPagination_PageLimitClamp(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/admin/requests?page=3&limit=999", nil)
	page, limit := ParseAdminPagination(req)
	if page != 3 || limit != 200 {
		t.Fatalf("expected page=3 limit=200 (clamped), got %d %d", page, limit)
	}
}

func TestParseAdminPagination_InvalidPageIgnored(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/admin/requests?page=0&limit=10", nil)
	page, limit := ParseAdminPagination(req)
	if page != 1 || limit != 10 {
		t.Fatalf("expected page=1 limit=10, got %d %d", page, limit)
	}
}

func TestAdminDataHandler_ListRequests_JSONShape(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	store := &fakeAdminDataStore{
		items: []models.AdminRequestItem{
			{
				ID:          id,
				VATNumber:   "DE123456789",
				Name:        "Co",
				Address:     "Berlin",
				Valid:       true,
				RequestDate: ts,
				CreatedAt:   ts,
			},
		},
		total: 99,
	}
	h := NewAdminDataHandler(store)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/requests?page=1&limit=10", nil)

	h.ListRequests(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	var got models.AdminRequestsPage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Total != 99 || got.Page != 1 || got.Limit != 10 || len(got.Items) != 1 {
		t.Fatalf("unexpected envelope: %#v", got)
	}
	if got.Items[0].VATNumber != "DE123456789" {
		t.Fatalf("unexpected item: %#v", got.Items[0])
	}
}

func TestAdminDataHandler_GetCompanyDetail_InvalidVAT(t *testing.T) {
	t.Parallel()

	h := NewAdminDataHandler(&fakeAdminDataStore{})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/companies/NOT-A-VAT", nil)
	req.SetPathValue("vatNumber", "NOT-A-VAT")

	h.GetCompanyDetail(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAdminDataHandler_GetCompanyDetail_NotFound(t *testing.T) {
	t.Parallel()

	h := NewAdminDataHandler(&fakeAdminDataStore{latest: nil})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/companies/DE123456789", nil)
	req.SetPathValue("vatNumber", "DE123456789")

	h.GetCompanyDetail(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAdminDataHandler_GetCompanyDetail_OK(t *testing.T) {
	t.Parallel()

	ts := time.Date(2026, 5, 3, 14, 30, 0, 0, time.UTC)
	store := &fakeAdminDataStore{
		latest: &models.AdminLatestValidRow{
			EntityName:      "Example GmbH",
			EntityAddress:   "Berlin",
			LastConfirmedAt: ts,
		},
		timeline: []models.VATEntityHistoryItem{
			{Date: ts.Add(-time.Hour), Name: "Old", Address: "Hamburg"},
		},
	}
	h := NewAdminDataHandler(store)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/companies/de123456789", nil)
	req.SetPathValue("vatNumber", "de123456789")

	h.GetCompanyDetail(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	var got models.VATResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.VATNumber != "DE123456789" || !got.IsValid || got.Name != "Example GmbH" || len(got.History) != 1 {
		t.Fatalf("unexpected response: %#v", got)
	}
}

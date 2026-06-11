package models

import (
	"time"

	"github.com/google/uuid"
)

type VATRequest struct {
	VATNumber string `json:"vatNumber"`
}

type QueueVATRequest struct {
	VATNumber string `json:"vatNumber"`
	Email     string `json:"email"`
}

type VATResponse struct {
	VATNumber   string                 `json:"vatNumber"`
	IsValid     bool                   `json:"valid"`
	Name        string                 `json:"name"`
	Address     string                 `json:"address"`
	RequestDate time.Time              `json:"requestDate"`
	History     []VATEntityHistoryItem `json:"history,omitempty"`
}

type VATEntityHistoryItem struct {
	Date    time.Time `json:"date"`
	Name    string    `json:"name"`
	Address string    `json:"address"`
}

type VATValidationRecord struct {
	FullVAT         string
	EntityName      string
	EntityAddress   string
	IsValid         bool
	LastConfirmedAt time.Time
	RawResponse     []byte
}

type SessionHistoryResponse struct {
	History []VATResponse `json:"history"`
}

type QueueResponse struct {
	Message string `json:"message"`
}

type VIESUnavailableResponse struct {
	Error        string `json:"error"`
	SuggestQueue bool   `json:"suggest_queue"`
}

type CountryOfflineResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type QueueBlockedResponse struct {
	Error string `json:"error"`
}

type AdminAuthRequestPayload struct {
	Email string `json:"email"`
}

type AdminAuthVerifyPayload struct {
	Email string `json:"email"`
	Pass  string `json:"pass"`
}

type AdminAuthAcceptedResponse struct {
	Message string `json:"message"`
}

type AdminAuthVerifyResponse struct {
	Email string `json:"email"`
}

type AdminMagicEntry struct {
	UUID string `json:"uuid"`
}

// AdminRequestItem is one row from vat_audit_log for GET /admin/requests.
type AdminRequestItem struct {
	ID          uuid.UUID `json:"id"`
	VATNumber   string    `json:"vatNumber"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	Valid       bool      `json:"valid"`
	RequestDate time.Time `json:"requestDate"`
	CreatedAt   time.Time `json:"createdAt"`
}

type AdminRequestsPage struct {
	Page  int                `json:"page"`
	Limit int                `json:"limit"`
	Total int64              `json:"total"`
	Items []AdminRequestItem `json:"items"`
}

// AdminCompanyItem is one aggregated valid company for GET /admin/companies.
type AdminCompanyItem struct {
	VATNumber      string    `json:"vatNumber"`
	Name           string    `json:"name"`
	Address        string    `json:"address"`
	FirstSeen      time.Time `json:"firstSeen"`
	LastValidation time.Time `json:"lastValidation"`
}

type AdminCompaniesPage struct {
	Page  int                `json:"page"`
	Limit int                `json:"limit"`
	Total int64              `json:"total"`
	Items []AdminCompanyItem `json:"items"`
}

// AdminLatestValidRow is the latest successful audit row for a VAT (DB scan target).
type AdminLatestValidRow struct {
	EntityName      string
	EntityAddress   string
	LastConfirmedAt time.Time
}

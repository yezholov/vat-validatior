package service

import (
	"testing"
	"time"

	"github.com/yezholov/vat-validatior/backend/internal/models"
)

func TestNormalizeAndSplitVAT_ValidSamples(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input       string
		wantCountry string
		wantNumber  string
	}{
		{name: "lithuania 12 digits", input: "lt100007339412", wantCountry: "LT", wantNumber: "100007339412"},
		{name: "germany", input: "DE123456789", wantCountry: "DE", wantNumber: "123456789"},
		{name: "netherlands", input: "NL123456789B01", wantCountry: "NL", wantNumber: "123456789B01"},
		{name: "austria with spaces", input: "  ATU12345678  ", wantCountry: "AT", wantNumber: "U12345678"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			full, cc, num, err := NormalizeAndSplitVAT(tt.input)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if cc != tt.wantCountry {
				t.Fatalf("country mismatch: got %s want %s", cc, tt.wantCountry)
			}
			if num != tt.wantNumber {
				t.Fatalf("number mismatch: got %s want %s", num, tt.wantNumber)
			}
			if full != tt.wantCountry+tt.wantNumber {
				t.Fatalf("full vat mismatch: got %s want %s", full, tt.wantCountry+tt.wantNumber)
			}
		})
	}
}

func TestNormalizeAndSplitVAT_InvalidSamples(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "too short", input: "D1"},
		{name: "bad country chars", input: "1E123456789"},
		{name: "unsupported country", input: "US123456789"},
		{name: "regex mismatch germany", input: "DE12345"},
		{name: "non alphanumeric body", input: "LT12345-678"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, _, err := NormalizeAndSplitVAT(tt.input)
			if err == nil {
				t.Fatalf("expected error for input %q", tt.input)
			}
		})
	}
}

func TestIsCacheHitUsable(t *testing.T) {
	t.Parallel()

	withHistory := &models.VATResponse{
		VATNumber: "DE123456789",
		History: []models.VATEntityHistoryItem{
			{
				Date:    time.Now().UTC(),
				Name:    "Entity A",
				Address: "Address A",
			},
		},
	}
	if !isCacheHitUsable(withHistory) {
		t.Fatalf("expected cache hit with history to be usable")
	}

	legacyWithoutHistory := &models.VATResponse{
		VATNumber: "DE123456789",
		Name:      "Entity A",
		Address:   "Address A",
	}
	if isCacheHitUsable(legacyWithoutHistory) {
		t.Fatalf("expected cache hit without history to be treated as miss")
	}

	if isCacheHitUsable(nil) {
		t.Fatalf("expected nil cache value to be treated as miss")
	}
}

func TestShouldBypassVIES(t *testing.T) {
	t.Parallel()

	if !shouldBypassVIES("LT000000001") {
		t.Fatalf("expected LT seeded VAT to bypass VIES")
	}
	if !shouldBypassVIES("PL0000000001") {
		t.Fatalf("expected PL seeded VAT to bypass VIES")
	}
	if shouldBypassVIES("DE123456789") {
		t.Fatalf("expected regular VAT not to bypass VIES")
	}
}

func TestValidationOutcome_CacheHitDefaultsFalse(t *testing.T) {
	t.Parallel()

	var outcome ValidationOutcome
	if outcome.CacheHit {
		t.Fatalf("expected cache hit flag to default to false")
	}

	cacheHitOutcome := ValidationOutcome{CacheHit: true}
	if !cacheHitOutcome.CacheHit {
		t.Fatalf("expected explicit cache hit flag to be true")
	}
}

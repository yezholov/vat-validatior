package service

import (
	"errors"
	"testing"
)

func TestErrCountryOffline_WrapsVIESUnavailable(t *testing.T) {
	t.Parallel()

	if !errors.Is(ErrCountryOffline, ErrVIESUnavailable) {
		t.Fatalf("ErrCountryOffline must satisfy errors.Is(ErrVIESUnavailable)")
	}
}

func TestIsRetryable_CountryOffline(t *testing.T) {
	t.Parallel()

	if !IsRetryable(ErrCountryOffline) {
		t.Fatalf("ErrCountryOffline must be retryable")
	}
	if !IsRetryable(ErrVIESUnavailable) {
		t.Fatalf("ErrVIESUnavailable must be retryable")
	}
	if IsRetryable(ErrInvalidVAT) {
		t.Fatalf("ErrInvalidVAT must not be retryable")
	}
	if IsRetryable(ErrInternal) {
		t.Fatalf("ErrInternal must not be retryable")
	}
}

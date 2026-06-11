package vies

import (
	"errors"
	"testing"
)

func TestClassifyWrappedError_MSUnavailable(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"actionSucceed":false,"errorWrappers":[{"error":"MS_UNAVAILABLE"}]}`)
	err := classifyWrappedError(raw)
	if err == nil {
		t.Fatalf("expected wrapped error")
	}
	if !errors.Is(err, ErrMSUnavailable) {
		t.Fatalf("expected ErrMSUnavailable, got %v", err)
	}
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("ErrMSUnavailable must also satisfy ErrUnavailable, got %v", err)
	}
}

func TestClassifyWrappedError_ActionSucceedFalseOtherCode(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"actionSucceed":false,"errorWrappers":[{"error":"SOME_OTHER"}]}`)
	err := classifyWrappedError(raw)
	if err == nil {
		t.Fatalf("expected wrapped error")
	}
	if errors.Is(err, ErrUnavailable) {
		t.Fatalf("did not expect ErrUnavailable for non-MS code")
	}
}

func TestClassifyWrappedError_IgnoresNormalPayload(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"countryCode":"LT","vatNumber":"123456789","valid":true}`)
	if err := classifyWrappedError(raw); err != nil {
		t.Fatalf("expected nil for normal payload, got %v", err)
	}
}

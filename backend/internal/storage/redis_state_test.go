package storage

import (
	"context"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/yezholov/vat-validatior/backend/internal/models"
)

func newTestStore(t *testing.T) (*RedisStore, func()) {
	t.Helper()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	cleanup := func() {
		_ = client.Close()
		mr.Close()
	}

	return NewRedisStore(client, time.Hour), cleanup
}

func TestVIESState_OutageAndRecoveryThreshold(t *testing.T) {
	t.Parallel()

	store, cleanup := newTestStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.MarkVIESOutage(ctx); err != nil {
		t.Fatalf("mark outage failed: %v", err)
	}

	state, err := store.GetVIESState(ctx)
	if err != nil {
		t.Fatalf("get state failed: %v", err)
	}
	if state != VIESStateOutage {
		t.Fatalf("expected outage state, got %s", state)
	}

	for i := 0; i < 2; i++ {
		next, err := store.MarkVIESSuccess(ctx, 3)
		if err != nil {
			t.Fatalf("mark success #%d failed: %v", i+1, err)
		}
		if next != VIESStateOutage {
			t.Fatalf("expected outage before threshold, got %s", next)
		}
	}

	next, err := store.MarkVIESSuccess(ctx, 3)
	if err != nil {
		t.Fatalf("mark success #3 failed: %v", err)
	}
	if next != VIESStateHealthy {
		t.Fatalf("expected healthy on threshold, got %s", next)
	}
}

func TestVIESState_UnknownInitially(t *testing.T) {
	t.Parallel()

	store, cleanup := newTestStore(t)
	defer cleanup()
	ctx := context.Background()

	state, err := store.GetVIESState(ctx)
	if err != nil {
		t.Fatalf("get state failed: %v", err)
	}
	if state != "" {
		t.Fatalf("expected empty unknown state, got %s", state)
	}
}

func TestVATCache_RoundTripWithChronologicalHistory(t *testing.T) {
	t.Parallel()

	store, cleanup := newTestStore(t)
	defer cleanup()
	ctx := context.Background()

	requestDate := time.Now().UTC().Truncate(time.Second)
	payload := &models.VATResponse{
		VATNumber:   "DE123456789",
		IsValid:     true,
		Name:        "New Entity GmbH",
		Address:     "Berlin",
		RequestDate: requestDate,
		History: []models.VATEntityHistoryItem{
			{
				Date:    requestDate.Add(-48 * time.Hour),
				Name:    "Old Entity GmbH",
				Address: "Hamburg",
			},
			{
				Date:    requestDate.Add(-24 * time.Hour),
				Name:    "New Entity GmbH",
				Address: "Berlin",
			},
		},
	}

	if err := store.SetVAT(ctx, payload.VATNumber, payload); err != nil {
		t.Fatalf("set vat cache failed: %v", err)
	}

	got, err := store.GetVAT(ctx, payload.VATNumber)
	if err != nil {
		t.Fatalf("get vat cache failed: %v", err)
	}
	if got == nil {
		t.Fatalf("expected cached value")
	}

	if len(got.History) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(got.History))
	}
	if got.History[0].Name != "Old Entity GmbH" || got.History[1].Name != "New Entity GmbH" {
		t.Fatalf("expected preserved chronological history, got %#v", got.History)
	}
}

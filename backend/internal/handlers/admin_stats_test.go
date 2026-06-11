package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/yezholov/vat-validatior/backend/internal/analytics"
)

func TestAdminStatsHandler_GetStats_InvalidRangeFallsBackTo24h(t *testing.T) {
	t.Parallel()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	h := NewAdminStatsHandler(analytics.NewAggregator(client))

	req := httptest.NewRequest(http.MethodGet, "/admin/stats?range=not-a-range", nil).WithContext(context.Background())
	rec := httptest.NewRecorder()
	h.GetStats(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	var got analytics.Result
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Range != "24h" {
		t.Fatalf("expected range 24h, got %q", got.Range)
	}
	if len(got.Chart) != 24 {
		t.Fatalf("expected 24 chart points, got %d", len(got.Chart))
	}
}

func TestAdminStatsHandler_GetStats_EncodesTotalsAndChart(t *testing.T) {
	t.Parallel()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	ctx := context.Background()
	anchor := time.Now().UTC().Truncate(time.Minute)
	windowEnd := anchor
	windowStart := windowEnd.Add(-24*time.Hour + time.Minute)
	lastBucketStart := windowStart.Add(23 * 60 * time.Minute)
	seedTime := lastBucketStart.Add(5 * time.Minute)
	sk := analytics.StatsKeyForMinute(seedTime)
	if err := client.HSet(ctx, sk, "total_req", "2", "success_req", "2", "cache_hits", "1", "success_duration_ms", "10").Err(); err != nil {
		t.Fatalf("hset: %v", err)
	}

	h := NewAdminStatsHandler(analytics.NewAggregator(client))
	req := httptest.NewRequest(http.MethodGet, "/admin/stats?range=24h", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	h.GetStats(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var got analytics.Result
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Totals.Requests != 2 || got.Totals.Success != 2 || got.Totals.AvgDurationMs != 5 {
		t.Fatalf("unexpected totals: %#v", got.Totals)
	}
	if len(got.Chart) != 24 || got.Chart[23].Requests != 2 {
		t.Fatalf("unexpected chart tail: %#v", got.Chart[23])
	}
}

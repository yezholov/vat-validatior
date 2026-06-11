package analytics

import (
	"context"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestAggregator_Aggregate24h_LastBucketAndAvg(t *testing.T) {
	t.Parallel()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	ctx := context.Background()
	agg := NewAggregator(client)

	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	windowEnd := now.UTC().Truncate(time.Minute)
	windowStart := windowEnd.Add(-24*time.Hour + time.Minute)
	lastBucketStart := windowStart.Add(23 * 60 * time.Minute)
	seedTime := lastBucketStart.Add(30 * time.Minute)

	sk := StatsKeyForMinute(seedTime)
	if err := client.HSet(ctx, sk,
		"total_req", "10",
		"success_req", "4",
		"cache_hits", "3",
		"success_duration_ms", "100",
	).Err(); err != nil {
		t.Fatalf("hset: %v", err)
	}

	res, err := agg.Aggregate(ctx, now, Range24h)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if res.Range != string(Range24h) || res.BucketSize != "1h" {
		t.Fatalf("unexpected meta: %#v", res)
	}
	if len(res.Chart) != 24 {
		t.Fatalf("expected 24 chart points, got %d", len(res.Chart))
	}
	last := res.Chart[23]
	if last.Requests != 10 || last.Success != 4 || last.Cached != 3 {
		t.Fatalf("unexpected last bucket: %#v", last)
	}
	if res.Totals.Requests != 10 || res.Totals.Success != 4 || res.Totals.Cached != 3 {
		t.Fatalf("unexpected totals: %#v", res.Totals)
	}
	if res.Totals.AvgDurationMs != 25 {
		t.Fatalf("expected avg 25, got %d", res.Totals.AvgDurationMs)
	}
}

func TestAggregator_Aggregate24h_UniqueSessionsMerged(t *testing.T) {
	t.Parallel()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	ctx := context.Background()
	agg := NewAggregator(client)

	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	windowEnd := now.UTC().Truncate(time.Minute)
	windowStart := windowEnd.Add(-24*time.Hour + time.Minute)
	lastBucketStart := windowStart.Add(23 * 60 * time.Minute)
	t1 := lastBucketStart.Add(10 * time.Minute)
	t2 := lastBucketStart.Add(11 * time.Minute)

	if err := client.PFAdd(ctx, UsersKeyForMinute(t1), "session-a").Err(); err != nil {
		t.Fatalf("pfadd: %v", err)
	}
	if err := client.PFAdd(ctx, UsersKeyForMinute(t2), "session-b").Err(); err != nil {
		t.Fatalf("pfadd: %v", err)
	}

	res, err := agg.Aggregate(ctx, now, Range24h)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if res.Totals.UniqueSessions != 2 {
		t.Fatalf("expected 2 unique sessions, got %d", res.Totals.UniqueSessions)
	}
}

func TestAggregator_Aggregate7d_LastDailyBucket(t *testing.T) {
	t.Parallel()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	ctx := context.Background()
	agg := NewAggregator(client)

	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	windowEnd := now.UTC().Truncate(time.Minute)
	windowStart := windowEnd.Add(-7*24*time.Hour + time.Minute)
	lastBucketStart := windowStart.Add(6 * 1440 * time.Minute)
	seedTime := lastBucketStart.Add(800 * time.Minute)

	sk := StatsKeyForMinute(seedTime)
	if err := client.HSet(ctx, sk, "total_req", "9", "success_req", "5", "cache_hits", "2").Err(); err != nil {
		t.Fatalf("hset: %v", err)
	}

	res, err := agg.Aggregate(ctx, now, Range7d)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if len(res.Chart) != 7 || res.BucketSize != "1d" {
		t.Fatalf("unexpected chart meta: len=%d bucket=%s", len(res.Chart), res.BucketSize)
	}
	last := res.Chart[6]
	if last.Requests != 9 || last.Success != 5 || last.Cached != 2 {
		t.Fatalf("unexpected last daily bucket: %#v", last)
	}
}

func TestAggregator_EmptyRedis_NoErrors(t *testing.T) {
	t.Parallel()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	agg := NewAggregator(client)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)

	res, err := agg.Aggregate(context.Background(), now, Range24h)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if res.Totals.Requests != 0 || res.Totals.UniqueSessions != 0 {
		t.Fatalf("expected zeros, got %#v", res.Totals)
	}
}

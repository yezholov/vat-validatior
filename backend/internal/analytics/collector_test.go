package analytics

import (
	"context"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newCollectorTestDeps(t *testing.T) (*Collector, *redis.Client, func()) {
	t.Helper()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cleanup := func() {
		_ = client.Close()
		mr.Close()
	}

	return NewCollector(client), client, cleanup
}

func TestRecordHTTPSuccessWithCacheHit(t *testing.T) {
	t.Parallel()

	collector, client, cleanup := newCollectorTestDeps(t)
	defer cleanup()
	ctx := context.Background()

	if err := collector.Record(ctx, Event{
		SessionID:  "session-1",
		Source:     SourceHTTP,
		Success:    true,
		CacheHit:   true,
		DurationMs: 42,
	}); err != nil {
		t.Fatalf("record failed: %v", err)
	}

	statsKey, usersKey := currentAnalyticsKeys()
	assertHashField(t, client, statsKey, "total_req", "1")
	assertHashField(t, client, statsKey, "success_req", "1")
	assertHashField(t, client, statsKey, "cache_hits", "1")
	assertHashField(t, client, statsKey, "success_duration_ms", "42")
	assertPFCount(t, client, usersKey, 1)
	assertPositiveTTL(t, client, statsKey)
	assertPositiveTTL(t, client, usersKey)
}

func TestRecordHTTPSuccessWithoutCacheHit(t *testing.T) {
	t.Parallel()

	collector, client, cleanup := newCollectorTestDeps(t)
	defer cleanup()
	ctx := context.Background()

	if err := collector.Record(ctx, Event{
		SessionID:  "session-1",
		Source:     SourceHTTP,
		Success:    true,
		CacheHit:   false,
		DurationMs: 10,
	}); err != nil {
		t.Fatalf("record failed: %v", err)
	}

	statsKey, _ := currentAnalyticsKeys()
	assertHashField(t, client, statsKey, "total_req", "1")
	assertHashField(t, client, statsKey, "success_req", "1")
	assertHashFieldMissing(t, client, statsKey, "cache_hits")
	assertHashField(t, client, statsKey, "success_duration_ms", "10")
}

func TestRecordHTTPFailureOnlyIncrementsTotal(t *testing.T) {
	t.Parallel()

	collector, client, cleanup := newCollectorTestDeps(t)
	defer cleanup()
	ctx := context.Background()

	if err := collector.Record(ctx, Event{
		SessionID:  "session-1",
		Source:     SourceHTTP,
		Success:    false,
		CacheHit:   false,
		DurationMs: 5,
	}); err != nil {
		t.Fatalf("record failed: %v", err)
	}

	statsKey, _ := currentAnalyticsKeys()
	assertHashField(t, client, statsKey, "total_req", "1")
	assertHashFieldMissing(t, client, statsKey, "success_req")
	assertHashFieldMissing(t, client, statsKey, "cache_hits")
	assertHashFieldMissing(t, client, statsKey, "success_duration_ms")
}

func TestRecordWorkerSuccessSkipsDuration(t *testing.T) {
	t.Parallel()

	collector, client, cleanup := newCollectorTestDeps(t)
	defer cleanup()
	ctx := context.Background()

	if err := collector.Record(ctx, Event{
		SessionID:  "admin@example.com",
		Source:     SourceWorker,
		Success:    true,
		CacheHit:   false,
		DurationMs: 0,
	}); err != nil {
		t.Fatalf("record failed: %v", err)
	}

	statsKey, usersKey := currentAnalyticsKeys()
	assertHashField(t, client, statsKey, "total_req", "1")
	assertHashField(t, client, statsKey, "success_req", "1")
	assertHashFieldMissing(t, client, statsKey, "success_duration_ms")
	assertPFCount(t, client, usersKey, 1)
}

func currentAnalyticsKeys() (string, string) {
	t := time.Now().UTC()
	return StatsKeyForMinute(t), UsersKeyForMinute(t)
}

func assertHashField(t *testing.T, client *redis.Client, key, field, want string) {
	t.Helper()

	got, err := client.HGet(context.Background(), key, field).Result()
	if err != nil {
		t.Fatalf("failed to read %s/%s: %v", key, field, err)
	}
	if got != want {
		t.Fatalf("expected %s/%s=%s, got %s", key, field, want, got)
	}
}

func assertHashFieldMissing(t *testing.T, client *redis.Client, key, field string) {
	t.Helper()

	exists, err := client.HExists(context.Background(), key, field).Result()
	if err != nil {
		t.Fatalf("failed to check %s/%s: %v", key, field, err)
	}
	if exists {
		t.Fatalf("expected %s/%s to be missing", key, field)
	}
}

func assertPFCount(t *testing.T, client *redis.Client, key string, want int64) {
	t.Helper()

	got, err := client.PFCount(context.Background(), key).Result()
	if err != nil {
		t.Fatalf("failed to pfcount %s: %v", key, err)
	}
	if got != want {
		t.Fatalf("expected pfcount %s=%d, got %d", key, want, got)
	}
}

func assertPositiveTTL(t *testing.T, client *redis.Client, key string) {
	t.Helper()

	ttl, err := client.TTL(context.Background(), key).Result()
	if err != nil {
		t.Fatalf("failed to read ttl for %s: %v", key, err)
	}
	if ttl <= 0 {
		t.Fatalf("expected positive ttl for %s, got %s", key, ttl)
	}
}

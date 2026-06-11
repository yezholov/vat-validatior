package analytics

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	SourceHTTP   = "http"
	SourceWorker = "worker"

	statsKeyPrefix = "stats:"
	usersKeyPrefix = "users:"
	analyticsTTL   = 30 * 24 * time.Hour

	// MinuteFormat is the UTC suffix for stats:/users: keys (must match Redis analytics writes).
	MinuteFormat = "2006-01-02:15:04"
)

// StatsKeyForMinute returns the Redis hash key for the given UTC minute bucket.
func StatsKeyForMinute(t time.Time) string {
	return statsKeyPrefix + t.UTC().Format(MinuteFormat)
}

// UsersKeyForMinute returns the Redis HyperLogLog key for the given UTC minute bucket.
func UsersKeyForMinute(t time.Time) string {
	return usersKeyPrefix + t.UTC().Format(MinuteFormat)
}

type Event struct {
	SessionID  string
	Source     string
	Success    bool
	CacheHit   bool
	DurationMs int64
}

type Collector struct {
	redisClient *redis.Client
}

func NewCollector(redisClient *redis.Client) *Collector {
	return &Collector{redisClient: redisClient}
}

func (c *Collector) Record(ctx context.Context, event Event) error {
	if c == nil || c.redisClient == nil {
		return nil
	}

	now := time.Now().UTC()
	statsKey := StatsKeyForMinute(now)
	usersKey := UsersKeyForMinute(now)

	pipe := c.redisClient.TxPipeline()
	pipe.HIncrBy(ctx, statsKey, "total_req", 1)
	if event.Success {
		pipe.HIncrBy(ctx, statsKey, "success_req", 1)
	}
	if event.CacheHit {
		pipe.HIncrBy(ctx, statsKey, "cache_hits", 1)
	}
	if event.Success && event.DurationMs > 0 {
		pipe.HIncrBy(ctx, statsKey, "success_duration_ms", event.DurationMs)
	}
	pipe.Expire(ctx, statsKey, analyticsTTL)

	if event.SessionID != "" {
		pipe.PFAdd(ctx, usersKey, event.SessionID)
		pipe.Expire(ctx, usersKey, analyticsTTL)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to record analytics event: %w", err)
	}
	return nil
}

func (c *Collector) RecordAsync(ctx context.Context, event Event) {
	if c == nil {
		return
	}

	go func() {
		recordCtx := context.WithoutCancel(ctx)
		if err := c.Record(recordCtx, event); err != nil {
			log.Printf("[ANALYTICS] Record error source=%s success=%t cache_hit=%t err=%v", event.Source, event.Success, event.CacheHit, err)
		}
	}()
}

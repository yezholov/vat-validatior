package analytics

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const pipelineChunkHMGET = 720

// Range selects the aggregation window for admin stats.
type Range string

const (
	Range24h Range = "24h"
	Range7d  Range = "7d"
	Range14d Range = "14d"
	Range30d Range = "30d"
)

// ParseRange returns the canonical range or defaults to Range24h.
func ParseRange(s string) Range {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case string(Range24h):
		return Range24h
	case string(Range7d):
		return Range7d
	case string(Range14d):
		return Range14d
	case string(Range30d):
		return Range30d
	default:
		return Range24h
	}
}

func (r Range) duration() time.Duration {
	switch r {
	case Range24h:
		return 24 * time.Hour
	case Range7d:
		return 7 * 24 * time.Hour
	case Range14d:
		return 14 * 24 * time.Hour
	case Range30d:
		return 30 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

func (r Range) bucketCount() int {
	switch r {
	case Range24h:
		return 24
	case Range7d:
		return 7
	case Range14d:
		return 14
	case Range30d:
		return 30
	default:
		return 24
	}
}

func (r Range) minutesPerBucket() int {
	switch r {
	case Range24h:
		return 60
	case Range7d, Range14d, Range30d:
		return 24 * 60
	default:
		return 60
	}
}

func (r Range) bucketSizeLabel() string {
	switch r {
	case Range24h:
		return "1h"
	case Range7d, Range14d, Range30d:
		return "1d"
	default:
		return "1h"
	}
}

// BucketPoint is one chart row (bucket start / aggregates).
type BucketPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Requests  int64     `json:"requests"`
	Success   int64     `json:"success"`
	Cached    int64     `json:"cached"`
}

// Totals holds sums over the whole requested window.
type Totals struct {
	Requests       int64 `json:"requests"`
	Success        int64 `json:"success"`
	Cached         int64 `json:"cached"`
	AvgDurationMs  int64 `json:"avg_duration_ms"`
	UniqueSessions int64 `json:"unique_sessions"`
}

// Result is the full admin stats payload.
type Result struct {
	Range      string        `json:"range"`
	BucketSize string        `json:"bucket_size"`
	Totals     Totals        `json:"totals"`
	Chart      []BucketPoint `json:"chart"`
}

// Aggregator reads minute-level Redis keys and rolls them into buckets.
type Aggregator struct {
	redis *redis.Client
}

func NewAggregator(rdb *redis.Client) *Aggregator {
	return &Aggregator{redis: rdb}
}

// Aggregate builds totals and chart for the rolling window ending at now (UTC minute aligned).
func (a *Aggregator) Aggregate(ctx context.Context, now time.Time, r Range) (Result, error) {
	var out Result
	if a == nil || a.redis == nil {
		return out, fmt.Errorf("aggregator not configured")
	}

	windowEnd := now.UTC().Truncate(time.Minute)
	rangeDur := r.duration()
	windowStart := windowEnd.Add(-rangeDur + time.Minute)

	bucketCount := r.bucketCount()
	minutesPerBucket := r.minutesPerBucket()

	out.Range = string(r)
	out.BucketSize = r.bucketSizeLabel()
	out.Chart = make([]BucketPoint, bucketCount)

	var totalReq, totalSucc, totalCached, totalDurMs int64

	for b := 0; b < bucketCount; b++ {
		bucketStart := windowStart.Add(time.Duration(b*minutesPerBucket) * time.Minute)
		req, succ, cached, durSum, err := a.sumBucket(ctx, bucketStart, minutesPerBucket)
		if err != nil {
			return out, err
		}
		out.Chart[b] = BucketPoint{
			Timestamp: bucketStart.UTC().Truncate(time.Second),
			Requests:  req,
			Success:   succ,
			Cached:    cached,
		}
		totalReq += req
		totalSucc += succ
		totalCached += cached
		totalDurMs += durSum
	}

	var avg int64
	if totalSucc > 0 {
		avg = totalDurMs / totalSucc
	}

	unique, err := a.uniqueSessionsInWindow(ctx, windowStart, windowEnd)
	if err != nil {
		return out, err
	}

	out.Totals = Totals{
		Requests:       totalReq,
		Success:        totalSucc,
		Cached:         totalCached,
		AvgDurationMs:  avg,
		UniqueSessions: unique,
	}

	return out, nil
}

func (a *Aggregator) sumBucket(ctx context.Context, bucketStart time.Time, minuteCount int) (req, succ, cached, durSum int64, err error) {
	for offset := 0; offset < minuteCount; offset += pipelineChunkHMGET {
		n := pipelineChunkHMGET
		if offset+n > minuteCount {
			n = minuteCount - offset
		}
		keys := make([]string, n)
		for i := 0; i < n; i++ {
			t := bucketStart.Add(time.Duration(offset+i) * time.Minute)
			keys[i] = StatsKeyForMinute(t)
		}
		r1, s1, c1, d1, err := a.sumStatsKeys(ctx, keys)
		if err != nil {
			return 0, 0, 0, 0, err
		}
		req += r1
		succ += s1
		cached += c1
		durSum += d1
	}
	return req, succ, cached, durSum, nil
}

func (a *Aggregator) sumStatsKeys(ctx context.Context, keys []string) (req, succ, cached, durSum int64, err error) {
	if len(keys) == 0 {
		return 0, 0, 0, 0, nil
	}

	pipe := a.redis.Pipeline()
	cmds := make([]*redis.MapStringStringCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.HGetAll(ctx, key)
	}
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return 0, 0, 0, 0, fmt.Errorf("redis pipeline exec: %w", err)
	}

	for _, cmd := range cmds {
		m, err := cmd.Result()
		if err != nil {
			return 0, 0, 0, 0, fmt.Errorf("hgetall: %w", err)
		}
		req += hashFieldInt64(m, "total_req")
		succ += hashFieldInt64(m, "success_req")
		cached += hashFieldInt64(m, "cache_hits")
		durSum += hashFieldInt64(m, "success_duration_ms")
	}
	return req, succ, cached, durSum, nil
}

func hashFieldInt64(m map[string]string, field string) int64 {
	v, ok := m[field]
	if !ok || v == "" {
		return 0
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func (a *Aggregator) uniqueSessionsInWindow(ctx context.Context, windowStart, windowEnd time.Time) (int64, error) {
	if windowEnd.Before(windowStart) {
		return 0, nil
	}

	n := int(windowEnd.Sub(windowStart)/time.Minute) + 1
	keys := make([]string, 0, n)
	for t := windowStart; !t.After(windowEnd); t = t.Add(time.Minute) {
		keys = append(keys, UsersKeyForMinute(t))
	}
	if len(keys) == 0 {
		return 0, nil
	}

	const mergeChunk = 500
	tmpKey := fmt.Sprintf("users:merge:%s", uuid.NewString())
	defer func() { _ = a.redis.Del(ctx, tmpKey).Err() }()

	first := true
	for i := 0; i < len(keys); i += mergeChunk {
		j := i + mergeChunk
		if j > len(keys) {
			j = len(keys)
		}
		chunk := keys[i:j]
		if len(chunk) == 0 {
			continue
		}
		if first {
			if err := a.redis.PFMerge(ctx, tmpKey, chunk...).Err(); err != nil {
				return 0, fmt.Errorf("pfmerge (initial): %w", err)
			}
			first = false
			continue
		}
		args := append([]string{tmpKey, tmpKey}, chunk...)
		if err := a.redis.PFMerge(ctx, args[0], args[1:]...).Err(); err != nil {
			return 0, fmt.Errorf("pfmerge (accumulate): %w", err)
		}
	}

	cnt, err := a.redis.PFCount(ctx, tmpKey).Result()
	if err != nil {
		return 0, fmt.Errorf("pfcount merged: %w", err)
	}
	return cnt, nil
}

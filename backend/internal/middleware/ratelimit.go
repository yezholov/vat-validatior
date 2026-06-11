package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const sessionIDHeader = "X-Session-ID"

type RateLimiter struct {
	redisClient *redis.Client
	limit       int64
	window      time.Duration
}

func NewRateLimiter(redisClient *redis.Client, limit int64, window time.Duration) *RateLimiter {
	return &RateLimiter{
		redisClient: redisClient,
		limit:       limit,
		window:      window,
	}
}

func (r *RateLimiter) Wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		key := r.buildKey(req)

		count, err := r.redisClient.Incr(req.Context(), key).Result()
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if count == 1 {
			_ = r.redisClient.Expire(req.Context(), key, r.window).Err()
		}
		if count > r.limit {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}

		next(w, req)
	}
}

func (r *RateLimiter) buildKey(req *http.Request) string {
	sessionID := strings.TrimSpace(req.Header.Get(sessionIDHeader))
	if sessionID != "" {
		return fmt.Sprintf("rl:global:session:%s:%d", sessionID, time.Now().Unix()/60)
	}

	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		host = req.RemoteAddr
	}

	return fmt.Sprintf("rl:global:ip:%s:%d", host, time.Now().Unix()/60)
}

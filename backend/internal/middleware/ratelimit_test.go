package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newRateLimiter(t *testing.T, limit int64) (*RateLimiter, func()) {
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

	return NewRateLimiter(client, limit, time.Minute), cleanup
}

func TestRateLimiter_BlocksAfterLimit(t *testing.T) {
	t.Parallel()

	rl, cleanup := newRateLimiter(t, 2)
	defer cleanup()

	h := rl.Wrap(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req1 := httptest.NewRequest(http.MethodPost, "/validate", nil)
	req1.RemoteAddr = "127.0.0.1:1234"
	rec1 := httptest.NewRecorder()
	h(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected first request OK, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/validate", nil)
	req2.RemoteAddr = "127.0.0.1:1234"
	rec2 := httptest.NewRecorder()
	h(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected second request OK, got %d", rec2.Code)
	}

	req3 := httptest.NewRequest(http.MethodPost, "/validate", nil)
	req3.RemoteAddr = "127.0.0.1:1234"
	rec3 := httptest.NewRecorder()
	h(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected third request to be rate-limited, got %d", rec3.Code)
	}
}

func TestRateLimiter_UsesSessionHeaderBucket(t *testing.T) {
	t.Parallel()

	rl, cleanup := newRateLimiter(t, 1)
	defer cleanup()

	h := rl.Wrap(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req1 := httptest.NewRequest(http.MethodPost, "/validate", nil)
	req1.RemoteAddr = "127.0.0.1:1234"
	req1.Header.Set(sessionIDHeader, "session-1")
	rec1 := httptest.NewRecorder()
	h(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected first request OK, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/validate", nil)
	req2.RemoteAddr = "127.0.0.2:5678"
	req2.Header.Set(sessionIDHeader, "session-1")
	rec2 := httptest.NewRecorder()
	h(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second request with same session to be limited, got %d", rec2.Code)
	}
}

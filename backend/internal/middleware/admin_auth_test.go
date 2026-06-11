package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/yezholov/vat-validatior/backend/internal/storage"
)

func newAdminAuthMiddlewareDeps(t *testing.T) (*storage.RedisStore, *miniredis.Miniredis, func()) {
	t.Helper()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	store := storage.NewRedisStore(client, time.Hour)

	cleanup := func() {
		_ = client.Close()
		mr.Close()
	}
	return store, mr, cleanup
}

func TestAdminAuthMiddleware_UnauthorizedWhenMissingCookie(t *testing.T) {
	t.Parallel()

	store, _, cleanup := newAdminAuthMiddlewareDeps(t)
	defer cleanup()

	mw := NewAdminAuthMiddleware(store, 60*time.Minute)
	handler := mw.Wrap(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/me", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestAdminAuthMiddleware_ValidSessionAndTTLRefresh(t *testing.T) {
	t.Parallel()

	store, mr, cleanup := newAdminAuthMiddlewareDeps(t)
	defer cleanup()

	if err := store.SetAdminSession(context.Background(), "session-123", "admin@example.com", 1*time.Minute); err != nil {
		t.Fatalf("failed to set admin session: %v", err)
	}

	mw := NewAdminAuthMiddleware(store, 60*time.Minute)
	handler := mw.Wrap(func(w http.ResponseWriter, r *http.Request) {
		email, ok := AdminEmailFromContext(r.Context())
		if !ok {
			t.Fatalf("expected admin email in context")
		}
		if email != "admin@example.com" {
			t.Fatalf("expected admin@example.com, got %s", email)
		}
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/me", nil)
	req.AddCookie(&http.Cookie{Name: adminSessionCookieName, Value: "session-123"})
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	ttl := mr.TTL("admin_session:session-123")
	if ttl <= 59*time.Minute {
		t.Fatalf("expected refreshed ttl near 60m, got %s", ttl)
	}
}

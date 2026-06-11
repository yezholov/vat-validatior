package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/yezholov/vat-validatior/backend/internal/storage"
)

const adminSessionCookieName = "admin_session"

type adminContextKey string

const adminEmailContextKey adminContextKey = "adminEmail"

type AdminAuthMiddleware struct {
	redisStore *storage.RedisStore
	ttl        time.Duration
}

func NewAdminAuthMiddleware(redisStore *storage.RedisStore, ttl time.Duration) *AdminAuthMiddleware {
	return &AdminAuthMiddleware{
		redisStore: redisStore,
		ttl:        ttl,
	}
}

func (m *AdminAuthMiddleware) Wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(adminSessionCookieName)
		if err != nil || cookie.Value == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		email, err := m.redisStore.GetAdminSession(r.Context(), cookie.Value)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if email == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if err := m.redisStore.RefreshAdminSessionTTL(r.Context(), cookie.Value, m.ttl); err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), adminEmailContextKey, email)
		next(w, r.WithContext(ctx))
	}
}

func AdminEmailFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(adminEmailContextKey).(string)
	if !ok || value == "" {
		return "", false
	}
	return value, true
}

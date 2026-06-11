package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/yezholov/vat-validatior/backend/internal/models"
	"github.com/yezholov/vat-validatior/backend/internal/storage"
)

type fakeEnqueuer struct {
	called bool
}

func (f *fakeEnqueuer) Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	f.called = true
	return nil, nil
}

func newAdminAuthTestDeps(t *testing.T) (*storage.RedisStore, *fakeEnqueuer, *miniredis.Miniredis, func()) {
	t.Helper()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})
	store := storage.NewRedisStore(client, time.Hour)
	enqueuer := &fakeEnqueuer{}

	cleanup := func() {
		_ = client.Close()
		mr.Close()
	}
	return store, enqueuer, mr, cleanup
}

func TestRequestMagicLink_NoEnumerationForUnknownEmail(t *testing.T) {
	t.Parallel()

	store, enqueuer, mr, cleanup := newAdminAuthTestDeps(t)
	defer cleanup()

	handler := NewAdminAuthHandler(
		store,
		enqueuer,
		"vat_validation",
		map[string]struct{}{"admin@example.com": {}},
		"http://localhost",
		false,
	)

	req := httptest.NewRequest(http.MethodPost, "/admin/auth/request", strings.NewReader(`{"email":"unknown@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.RequestMagicLink(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}
	if enqueuer.called {
		t.Fatalf("expected enqueue not to be called for unknown email")
	}
	if mr.Exists("admin_magic:unknown@example.com") {
		t.Fatalf("expected no magic key for unknown email")
	}
}

func TestRequestAndVerifyMagicLink_SetsSessionCookie(t *testing.T) {
	t.Parallel()

	store, enqueuer, mr, cleanup := newAdminAuthTestDeps(t)
	defer cleanup()

	const adminEmail = "admin@example.com"
	handler := NewAdminAuthHandler(
		store,
		enqueuer,
		"vat_validation",
		map[string]struct{}{adminEmail: {}},
		"http://localhost",
		false,
	)

	req1 := httptest.NewRequest(http.MethodPost, "/admin/auth/request", strings.NewReader(`{"email":"admin@example.com"}`))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	handler.RequestMagicLink(rec1, req1)

	if rec1.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec1.Code)
	}
	if !enqueuer.called {
		t.Fatalf("expected enqueue to be called")
	}

	entry, err := store.GetAdminMagic(context.Background(), adminEmail)
	if err != nil {
		t.Fatalf("failed to read admin magic entry: %v", err)
	}
	if entry == nil || entry.UUID == "" {
		t.Fatalf("expected generated magic entry")
	}

	verifyBody := `{"email":"admin@example.com","pass":"` + derivePassFromUUID(entry.UUID) + `"}`
	req2 := httptest.NewRequest(http.MethodPost, "/admin/auth/verify", strings.NewReader(verifyBody))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	handler.VerifyMagicLink(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec2.Code)
	}

	var resp models.AdminAuthVerifyResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Email != adminEmail {
		t.Fatalf("expected email %s, got %s", adminEmail, resp.Email)
	}

	cookies := rec2.Result().Cookies()
	var sessionCookieFound bool
	for _, c := range cookies {
		if c.Name == "admin_session" && c.Value == entry.UUID {
			sessionCookieFound = true
		}
	}
	if !sessionCookieFound {
		t.Fatalf("expected admin_session cookie with uuid value")
	}

	sessionEmail, err := store.GetAdminSession(context.Background(), entry.UUID)
	if err != nil {
		t.Fatalf("failed to read admin session: %v", err)
	}
	if sessionEmail != adminEmail {
		t.Fatalf("expected session email %s, got %s", adminEmail, sessionEmail)
	}

	if !mr.Exists("admin_magic:" + adminEmail) {
		t.Fatalf("expected magic key to remain after verify")
	}
}

func TestVerifyMagicLink_UnauthorizedOnWrongPass(t *testing.T) {
	t.Parallel()

	store, enqueuer, _, cleanup := newAdminAuthTestDeps(t)
	defer cleanup()

	handler := NewAdminAuthHandler(
		store,
		enqueuer,
		"vat_validation",
		map[string]struct{}{"admin@example.com": {}},
		"http://localhost",
		false,
	)

	if err := store.SetAdminMagic(context.Background(), "admin@example.com", "12345678-1234-1234-1234-abcdef123456", 15*time.Minute); err != nil {
		t.Fatalf("failed to set admin magic entry: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/admin/auth/verify", strings.NewReader(`{"email":"admin@example.com","pass":"wrong"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.VerifyMagicLink(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRequestMagicLink_ReusesExistingAdminMagicUUID(t *testing.T) {
	t.Parallel()

	store, enqueuer, _, cleanup := newAdminAuthTestDeps(t)
	defer cleanup()

	const adminEmail = "admin@example.com"
	const existingUUID = "11111111-2222-3333-4444-abcdef123456"

	if err := store.SetAdminMagic(context.Background(), adminEmail, existingUUID, 15*time.Minute); err != nil {
		t.Fatalf("failed to set existing admin magic: %v", err)
	}

	handler := NewAdminAuthHandler(
		store,
		enqueuer,
		"vat_validation",
		map[string]struct{}{adminEmail: {}},
		"http://localhost",
		false,
	)

	req := httptest.NewRequest(http.MethodPost, "/admin/auth/request", strings.NewReader(`{"email":"admin@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.RequestMagicLink(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}
	if !enqueuer.called {
		t.Fatalf("expected enqueue to be called")
	}

	entry, err := store.GetAdminMagic(context.Background(), adminEmail)
	if err != nil {
		t.Fatalf("failed to read admin magic entry: %v", err)
	}
	if entry == nil {
		t.Fatalf("expected admin magic entry")
	}
	if entry.UUID != existingUUID {
		t.Fatalf("expected UUID %s to be reused, got %s", existingUUID, entry.UUID)
	}
}

func TestRequestMagicLink_ReusesExistingAdminSessionUUIDWhenNoMagic(t *testing.T) {
	t.Parallel()

	store, enqueuer, mr, cleanup := newAdminAuthTestDeps(t)
	defer cleanup()

	const adminEmail = "admin@example.com"
	const sessionUUID = "aaaaaaaa-bbbb-cccc-dddd-abcdef123456"

	if err := store.SetAdminSession(context.Background(), sessionUUID, adminEmail, 60*time.Minute); err != nil {
		t.Fatalf("failed to set admin session: %v", err)
	}

	handler := NewAdminAuthHandler(
		store,
		enqueuer,
		"vat_validation",
		map[string]struct{}{adminEmail: {}},
		"http://localhost",
		false,
	)

	req := httptest.NewRequest(http.MethodPost, "/admin/auth/request", strings.NewReader(`{"email":"admin@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.RequestMagicLink(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}
	if !enqueuer.called {
		t.Fatalf("expected enqueue to be called")
	}

	if !mr.Exists("admin_magic:" + adminEmail) {
		t.Fatalf("expected admin magic key to be created")
	}

	entry, err := store.GetAdminMagic(context.Background(), adminEmail)
	if err != nil {
		t.Fatalf("failed to read admin magic entry: %v", err)
	}
	if entry == nil {
		t.Fatalf("expected admin magic entry")
	}
	if entry.UUID != sessionUUID {
		t.Fatalf("expected UUID %s from existing session, got %s", sessionUUID, entry.UUID)
	}
}

func TestDerivePassFromUUID_UsesLastSevenChars(t *testing.T) {
	t.Parallel()

	got := derivePassFromUUID("12345678-1234-1234-1234-abcdef123456")
	if got != "f123456" {
		t.Fatalf("expected f123456, got %s", got)
	}
}

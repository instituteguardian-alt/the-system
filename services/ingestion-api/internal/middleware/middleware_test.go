package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func mustUUID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("uuid: %v", err)
	}
	return id
}

func TestAuthRejectsMissingToken(t *testing.T) {
	v := NewStaticTokenValidator(nil)
	h := Auth(v)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not run")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestAuthInjectsActor(t *testing.T) {
	tenant := uuid.New()
	actor := Actor{ID: uuid.New(), TenantID: tenant, Roles: []string{RoleOperator}}
	v := NewStaticTokenValidator(map[string]Actor{"tok": actor})
	var seen Actor
	h := Auth(v)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, ok := ActorFromContext(r.Context())
		if !ok {
			t.Fatal("no actor in context")
		}
		seen = a
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d", rec.Code)
	}
	if seen.ID != actor.ID || seen.TenantID != tenant {
		t.Fatalf("actor mismatch: %+v", seen)
	}
}

func TestRBACAllowsRole(t *testing.T) {
	actor := Actor{ID: uuid.New(), TenantID: uuid.New(), Roles: []string{RoleAdmin}}
	ctx := withActor(context.Background(), actor)
	r := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
	h := RBAC(RBACPolicy{http.MethodPost: {RoleAdmin}})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
}

func TestRBACDeniesMissingRole(t *testing.T) {
	actor := Actor{ID: uuid.New(), TenantID: uuid.New(), Roles: []string{RoleOperator}}
	ctx := withActor(context.Background(), actor)
	r := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
	h := RBAC(RBACPolicy{http.MethodPost: {RoleAdmin}})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not run")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d", rec.Code)
	}
}

func TestRBACMethodNotAllowed(t *testing.T) {
	actor := Actor{ID: uuid.New(), TenantID: uuid.New(), Roles: []string{RoleAdmin}}
	ctx := withActor(context.Background(), actor)
	r := httptest.NewRequest(http.MethodDelete, "/", nil).WithContext(ctx)
	h := RBAC(RBACPolicy{http.MethodPost: {RoleAdmin}})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not run")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", rec.Code)
	}
}

func TestTenantScopeRejectsCrossTenant(t *testing.T) {
	actor := Actor{ID: uuid.New(), TenantID: mustUUID(t, "11111111-1111-4111-8111-111111111111"), Roles: []string{RoleOperator}}
	ctx := withActor(context.Background(), actor)
	r := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	r.Header.Set("X-Tenant-Id", "22222222-2222-4222-8222-222222222222")
	h := TenantScope("")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not run")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d", rec.Code)
	}
}

func TestTenantScopeAllowsSameTenant(t *testing.T) {
	tenant := uuid.New()
	actor := Actor{ID: uuid.New(), TenantID: tenant, Roles: []string{RoleOperator}}
	ctx := withActor(context.Background(), actor)
	r := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	r.Header.Set("X-Tenant-Id", tenant.String())
	h := TenantScope("")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
}

func TestRateLimitAllowsThenBlocks(t *testing.T) {
	b := NewTokenBucket(2, 0.0001)
	actor := Actor{ID: uuid.New(), TenantID: uuid.New()}
	ctx := withActor(context.Background(), actor)
	h := RateLimit(b)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: want 200, got %d", i, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("want 429, got %d", rec.Code)
	}
}

func TestTokenBucketRefills(t *testing.T) {
	now := time.Unix(0, 0)
	b := NewTokenBucket(1, 1.0)
	b.now = func() time.Time { return now }

	ok, _, _ := b.allow("k")
	if !ok {
		t.Fatal("first should pass")
	}
	ok, _, retry := b.allow("k")
	if ok {
		t.Fatal("second should block")
	}
	if retry <= 0 {
		t.Fatalf("expected positive retry, got %v", retry)
	}
	now = now.Add(2 * time.Second)
	ok, _, _ = b.allow("k")
	if !ok {
		t.Fatal("should pass after refill")
	}
}

func TestFlowControlRejectsOverLimit(t *testing.T) {
	f := NewFlowController(1)
	block := make(chan struct{})
	started := make(chan struct{})
	h := f.Middleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-block
		w.WriteHeader(http.StatusOK)
	}))

	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	}()
	<-started
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
	close(block)
}

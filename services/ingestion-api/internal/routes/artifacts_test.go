package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/myapp/ingestion-api/internal/middleware"
)

type memStore struct {
	objects map[string][]byte
}

func newMemStore() *memStore { return &memStore{objects: map[string][]byte{}} }

func (m *memStore) Put(_ context.Context, key string, data []byte, _ string) error {
	cp := make([]byte, len(data))
	copy(cp, data)
	m.objects[key] = cp
	return nil
}
func (m *memStore) Delete(_ context.Context, key string) error {
	delete(m.objects, key)
	return nil
}

type rejectScanner struct{}

func (rejectScanner) Scan(_ []byte) (bool, string, error) { return false, "malware", nil }

func ctxWithActor(tenant uuid.UUID) context.Context {
	return middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin})
}

func TestArtifactUploadAndGet(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	store := newMemStore()
	h := &ArtifactHandler{Pool: pool, Store: store}

	data := []byte("hello artifact")
	req := httptest.NewRequest(http.MethodPost, "/v1/artifacts?endpoint_id="+endpoint.String(), bytes.NewReader(data))
	req = req.WithContext(ctxWithActor(tenant))
	rec := httptest.NewRecorder()
	h.Upload(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	artID := resp["artifact_id"].(string)
	if _, ok := store.objects["artifacts/"+tenant.String()+"/"+artID]; !ok {
		t.Fatalf("object not stored, have %v", store.objects)
	}
}

func TestArtifactRejectedByScanner(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	h := &ArtifactHandler{Pool: pool, Store: newMemStore(), Scanner: rejectScanner{}}
	req := httptest.NewRequest(http.MethodPost, "/v1/artifacts?endpoint_id="+endpoint.String(), bytes.NewReader([]byte("x")))
	req = req.WithContext(ctxWithActor(tenant))
	rec := httptest.NewRecorder()
	h.Upload(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d", rec.Code)
	}
}

func seedEndpoint(t *testing.T, pool interface {
	QueryRow(ctx context.Context, sql string, args ...any) interface {
		Scan(dest ...any) error
	}
}, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	// Fall back to a plain pool since interface shims get unwieldy; the caller
	// passes *pgxpool.Pool in practice.
	type rowScanner = interface{ Scan(dest ...any) error }
	_ = rowScanner(nil)

	// direct assertion is clearer than a shim
	type poolLike interface {
		QueryRow(ctx context.Context, sql string, args ...any) rowScanner
	}
	pl, ok := pool.(poolLike)
	if !ok {
		t.Fatalf("seedEndpoint needs a pool-like; got %T", pool)
	}
	var id uuid.UUID
	row := pl.QueryRow(context.Background(), `
		INSERT INTO endpoints (tenant_id, status, epoch, policy_version, last_client_seq,
		                       device_model, os_version, public_key_b64, enrolled_at)
		VALUES ($1,'active',1,0,0,'Test','1','x',now()) RETURNING id`, tenant)
	if err := row.Scan(&id); err != nil {
		t.Fatalf("seed endpoint: %v", err)
	}
	_ = time.Now()
	return id
}

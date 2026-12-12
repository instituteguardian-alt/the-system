package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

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
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	row := pool.QueryRow(context.Background(), `
		INSERT INTO endpoints (id, tenant_id, status, epoch, policy_version, last_client_seq,
                                       device_model, os_version, public_key_b64, enrolled_at)
                VALUES ($1, $2, 'active', 1, 0, 0, 'Test', '1', 'x', now()) RETURNING id`,
                uuid.New(), tenant)
	if err := row.Scan(&id); err != nil {
		t.Fatalf("seed endpoint: %v", err)
	}
	return id
}

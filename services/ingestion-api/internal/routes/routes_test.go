package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

// fakeVerifier is a no-op AttestationVerifier for tests.
type fakeVerifier struct{}

func (fakeVerifier) Verify(_ context.Context, _ uuid.UUID, _ string) error { return nil }

func poolOrSkip(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	// Migrations are owned by triage-worker / infra/migrations (see cmd/api/main.go).
	// Verify the schema is present, not apply it.
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM information_schema.tables
		  WHERE table_schema = 'public' AND table_name IN ('tenants','outbox','audit_logs')`).Scan(&n); err != nil {
		t.Fatalf("schema check: %v", err)
	}
	if n != 3 {
		t.Fatalf("schema not migrated: expected tenants/outbox/audit_logs, found %d/3 tables", n)
	}
	return pool
}

func withActor(r *http.Request, tenant uuid.UUID) *http.Request {
	return r.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
}

func TestEnrollmentCreatesEndpoint(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	h := &EnrollmentHandler{Pool: pool, Verifier: fakeVerifier{}}

	body, _ := json.Marshal(EnrollmentRequest{
		TenantID: tenant, Attestation: "att", PublicKeyB64: "pk", DeviceModel: "Pixel", OSVersion: "14",
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/enrollments", bytes.NewReader(body))
	h.Create(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp EnrollmentResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.EndpointID == uuid.Nil || resp.Epoch < 1 {
		t.Fatalf("bad response: %+v", resp)
	}
}

func TestEnrollmentRejectsUnknownTenant(t *testing.T) {
	pool := poolOrSkip(t)
	h := &EnrollmentHandler{Pool: pool, Verifier: fakeVerifier{}}
	body, _ := json.Marshal(EnrollmentRequest{
		TenantID: uuid.New(), Attestation: "att", PublicKeyB64: "pk",
	})
	rec := httptest.NewRecorder()
	h.Create(rec, httptest.NewRequest(http.MethodPost, "/v1/enrollments", bytes.NewReader(body)))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}

func TestTelemetryAcceptsAndRejectsCrossTenant(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	h := &EnrollmentHandler{Pool: pool, Verifier: fakeVerifier{}}
	rec := httptest.NewRecorder()
	body, _ := json.Marshal(EnrollmentRequest{TenantID: tenant, Attestation: "x", PublicKeyB64: "x"})
	h.Create(rec, httptest.NewRequest(http.MethodPost, "/v1/enrollments", bytes.NewReader(body)))
	var enr EnrollmentResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &enr)

	tel := &TelemetryHandler{Pool: pool, MaxSkew: 5 * time.Minute}
	now := time.Now().UTC()
	ev := map[string]any{
		"event_id": uuid.New(), "tenant_id": tenant, "endpoint_id": enr.EndpointID,
		"channel": "session", "schema_version": 1, "captured_at": now,
		"ingested_at": now, "client_seq": 1,
		"payload": map[string]any{"source": "signal", "kind": "message", "content": "hi"},
	}
	batch := TelemetryBatchRequest{BatchID: uuid.New().String(), Events: []json.RawMessage{mustRaw(t, ev)}}
	body, _ = json.Marshal(batch)
	req := httptest.NewRequest(http.MethodPost, "/v1/telemetry", bytes.NewReader(body))
	req = withActor(req, tenant)
	rec = httptest.NewRecorder()
	tel.Ingest(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp TelemetryBatchResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Accepted) != 1 {
		t.Fatalf("expected 1 accepted, got %+v", resp)
	}

	// Cross-tenant must be rejected.
	ev["tenant_id"] = uuid.New()
	ev["event_id"] = uuid.New()
	batch = TelemetryBatchRequest{BatchID: uuid.New().String(), Events: []json.RawMessage{mustRaw(t, ev)}}
	body, _ = json.Marshal(batch)
	req = httptest.NewRequest(http.MethodPost, "/v1/telemetry", bytes.NewReader(body))
	req = withActor(req, tenant)
	rec = httptest.NewRecorder()
	tel.Ingest(rec, req)
	var resp2 TelemetryBatchResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp2)
	if len(resp2.Rejected) != 1 || resp2.Rejected[0].Status != 403 {
		t.Fatalf("expected 403 rejection, got %+v", resp2)
	}
}

func TestTelemetryIdempotentBatch(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	h := &EnrollmentHandler{Pool: pool, Verifier: fakeVerifier{}}
	rec := httptest.NewRecorder()
	body, _ := json.Marshal(EnrollmentRequest{TenantID: tenant, Attestation: "x", PublicKeyB64: "x"})
	h.Create(rec, httptest.NewRequest(http.MethodPost, "/v1/enrollments", bytes.NewReader(body)))
	var enr EnrollmentResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &enr)

	store := newMemIdem()
	tel := &TelemetryHandler{Pool: pool, Idem: store, MaxSkew: 5 * time.Minute}
	now := time.Now().UTC()
	ev := map[string]any{
		"event_id": uuid.New(), "tenant_id": tenant, "endpoint_id": enr.EndpointID,
		"channel": "session", "schema_version": 1, "captured_at": now,
		"ingested_at": now, "client_seq": 1,
		"payload": map[string]any{"source": "signal", "kind": "message", "content": "hi"},
	}
	batchID := uuid.New().String()
	batch := TelemetryBatchRequest{BatchID: batchID, Events: []json.RawMessage{mustRaw(t, ev)}}
	body, _ = json.Marshal(batch)

	do := func() TelemetryBatchResponse {
		req := httptest.NewRequest(http.MethodPost, "/v1/telemetry", bytes.NewReader(body))
		req = withActor(req, tenant)
		rec := httptest.NewRecorder()
		tel.Ingest(rec, req)
		var resp TelemetryBatchResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp
	}
	r1 := do()
	if len(r1.Accepted) != 1 || r1.DuplicateBatch {
		t.Fatalf("first: %+v", r1)
	}
	r2 := do()
	if !r2.DuplicateBatch {
		t.Fatalf("expected duplicate, got %+v", r2)
	}
}

func mustRaw(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func seedTenant(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO tenants (id, name, status) VALUES ($1, $2, 'active') RETURNING id`,
		uuid.New(), "t-"+uuid.NewString()).Scan(&id); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	return id
}

type memIdem struct {
	m map[string]uuid.UUID
}

func newMemIdem() *memIdem { return &memIdem{m: map[string]uuid.UUID{}} }

func (m *memIdem) Lookup(_ context.Context, key string) (uuid.UUID, bool, error) {
	id, ok := m.m[key]
	return id, ok, nil
}

func (m *memIdem) Store(_ context.Context, key string, id uuid.UUID, _ time.Duration) error {
	m.m[key] = id
	return nil
}

// seedPolicy inserts a policies row with the given actions_enabled flag.
// CreateIntent reads (body->>'actions_enabled')::boolean, ordered by version DESC.
func seedPolicy(t *testing.T, pool *pgxpool.Pool, tenant uuid.UUID, actionsEnabled bool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	body := `{"actions_enabled": ` + boolJSON(actionsEnabled) + `}`
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO policies (id, tenant_id, version, body, signature_b64, issued_by)
		VALUES ($1, $2, 1, $3::jsonb, 'c2VlZC1zaWduYXR1cmU=', $4)
		RETURNING id`,
		uuid.New(), tenant, body, tenant).Scan(&id); err != nil {
		t.Fatalf("seed policy: %v", err)
	}
	return id
}

func boolJSON(b bool) string {
	if b { return "true" }
	return "false"
}

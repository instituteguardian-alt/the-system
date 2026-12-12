package dispatch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/delivery-orchestrator/internal/planner"
)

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
	return pool
}

func seedIntent(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	var tenant, endpoint uuid.UUID
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO tenants (id, name,status) VALUES ($1, $2, 'active') RETURNING id`,
		uuid.New(), "d-"+uuid.NewString()).Scan(&tenant); err != nil {
		t.Fatalf("tenant: %v", err)
	}
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO endpoints (id, tenant_id,status,epoch,policy_version,last_client_seq,
					       device_model,os_version,public_key_b64,enrolled_at)
				VALUES ($1, $2, 'active', 1, 0, 0, 'T', '1', 'x', now()) RETURNING id`,
				uuid.New(), tenant).Scan(&endpoint); err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	var intent uuid.UUID
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO delivery_intents (intent_id,tenant_id,endpoint_id,actor_id,state,created_at)
		VALUES ($1,$2,$3,$4,'planned',now()) RETURNING intent_id`,
		uuid.New(), tenant, endpoint, uuid.New()).Scan(&intent); err != nil {
		t.Fatalf("intent: %v", err)
	}
	return intent
}

func TestDispatchHTTPSuccess(t *testing.T) {
	pool := poolOrSkip(t)
	intent := seedIntent(t, pool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	d := New(pool)
	if err := d.Dispatch(context.Background(), intent, planner.Vector{Kind: "http", HandleURL: srv.URL}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	var outcome string
	_ = pool.QueryRow(context.Background(),
		`SELECT outcome FROM delivery_attempts WHERE intent_id = $1`, intent).Scan(&outcome)
	if outcome != "success" {
		t.Fatalf("want success, got %q", outcome)
	}
}

func TestDispatchHTTPFailureRecorded(t *testing.T) {
	pool := poolOrSkip(t)
	intent := seedIntent(t, pool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := New(pool)
	_ = d.Dispatch(context.Background(), intent, planner.Vector{Kind: "http", HandleURL: srv.URL})
	var outcome string
	_ = pool.QueryRow(context.Background(),
		`SELECT outcome FROM delivery_attempts WHERE intent_id = $1`, intent).Scan(&outcome)
	if outcome != "failed" {
		t.Fatalf("want failed, got %q", outcome)
	}
}

func TestDispatchUnsupportedVector(t *testing.T) {
	pool := poolOrSkip(t)
	intent := seedIntent(t, pool)
	d := New(pool)
	err := d.Dispatch(context.Background(), intent, planner.Vector{Kind: "baseband"})
	if err == nil {
		t.Fatal("expected unsupported error")
	}
	var outcome string
	_ = pool.QueryRow(context.Background(),
		`SELECT outcome FROM delivery_attempts WHERE intent_id = $1`, intent).Scan(&outcome)
	if outcome != "unsupported" {
		t.Fatalf("want unsupported, got %q", outcome)
	}
}

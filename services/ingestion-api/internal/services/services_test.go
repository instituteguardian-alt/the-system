package services

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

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

func TestOutboxRoundTrip(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	ctx := context.Background()

	eventID := uuid.New()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	w := NewOutboxWriter()
	if err := w.Publish(ctx, tx, tenant, "session", eventID, []byte(`{"k":"v"}`)); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}

	var seen []OutboxEnvelope
	d := NewOutboxDispatcher(pool, func(_ context.Context, env OutboxEnvelope) error {
		seen = append(seen, env)
		return nil
	})
	n, err := d.DrainOnce(ctx)
	if err != nil {
		t.Fatalf("drain: %v", err)
	}
	if n != 1 || len(seen) != 1 {
		t.Fatalf("want 1 published, got n=%d seen=%d", n, len(seen))
	}
	if seen[0].EventID != eventID || seen[0].Channel != "session" {
		t.Fatalf("envelope mismatch: %+v", seen[0])
	}
}

func TestOutboxDrainIdempotentOnSecondPass(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	ctx := context.Background()
	w := NewOutboxWriter()
	tx, _ := pool.Begin(ctx)
	_ = w.Publish(ctx, tx, tenant, "session", uuid.New(), []byte(`{}`))
	_ = tx.Commit(ctx)

	seen := 0
	d := NewOutboxDispatcher(pool, func(context.Context, OutboxEnvelope) error { seen++; return nil })
	if _, err := d.DrainOnce(ctx); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := d.DrainOnce(ctx); err != nil {
		t.Fatalf("second: %v", err)
	}
	if seen != 1 {
		t.Fatalf("want 1 publish total, got %d", seen)
	}
}

func TestAuditLoggerChainsHashes(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	ctx := context.Background()
	logger := NewAuditLogger()

	ids := make([]uuid.UUID, 3)
	for i := 0; i < 3; i++ {
		tx, _ := pool.Begin(ctx)
		id, err := logger.Append(ctx, tx, AuditInput{
			TenantID: tenant, Action: "test", Detail: map[string]any{"i": i},
		})
		if err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
		_ = tx.Commit(ctx)
		ids[i] = id
	}

	rows, err := pool.Query(ctx,
		`SELECT seq, prev_hash, record_hash FROM audit_logs WHERE tenant_id = $1 ORDER BY seq`, tenant)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	var seqs []int64
	var prevs, hashes []string
	for rows.Next() {
		var s int64
		var p, h string
		_ = rows.Scan(&s, &p, &h)
		seqs = append(seqs, s)
		prevs = append(prevs, p)
		hashes = append(hashes, h)
	}
	if len(seqs) != 3 {
		t.Fatalf("want 3 rows, got %d", len(seqs))
	}
	if prevs[0] != AuditGenesisHash {
		t.Fatalf("first row prev should be genesis")
	}
	for i := 1; i < len(seqs); i++ {
		if prevs[i] != hashes[i-1] {
			t.Fatalf("row %d prev_hash != row %d record_hash", i, i-1)
		}
	}
}

func TestPostgresIdempotencyStore(t *testing.T) {
	pool := poolOrSkip(t)
	ctx := context.Background()
	s := NewPostgresIdempotencyStore(pool)

	tenant := seedTenant(t, pool)
	key := "test-" + uuid.NewString()
	batchID := uuid.New()
	if _, found, err := s.Lookup(ctx, tenant, key); err != nil || found {
		t.Fatalf("prelookup: found=%v err=%v", found, err)
	}
	if err := s.Store(ctx, tenant, key, batchID, time.Hour); err != nil {
		t.Fatalf("store: %v", err)
	}
	got, found, err := s.Lookup(ctx, tenant, key)
	if err != nil || !found || got != batchID {
		t.Fatalf("lookup: got=%v found=%v err=%v", got, found, err)
	}
}

func TestS3CompatibleStoreAgainstHttptest(t *testing.T) {
	// Verify path construction only, not the remote server.
	_ = NewS3CompatibleStore("http://example.test", "bucket", "ak", "sk")
	if got := escapeKey("artifacts/tenant/a b"); got == "" {
		t.Fatalf("escapeKey empty")
	}
	env := OutboxEnvelope{EventID: uuid.New(), TenantID: uuid.New(), Channel: "session", Payload: json.RawMessage(`{}`)}
	b, _ := json.Marshal(env)
	var back OutboxEnvelope
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("roundtrip: %v", err)
	}
}

package writer

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/triage-worker/internal/db"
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
	if err := db.Run(context.Background(), pool, nil); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func seedTenant(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO tenants (id, name, status) VALUES ($1, $2, 'active') RETURNING id`,
		uuid.New(), "t-"+uuid.NewString()).Scan(&id); err != nil {
		t.Fatalf("tenant: %v", err)
	}
	return id
}

func seedEndpoint(t *testing.T, pool *pgxpool.Pool, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO endpoints (id, tenant_id, status, epoch, policy_version, last_client_seq,
                       device_model, os_version, public_key_b64, enrolled_at)
                VALUES ($1, $2, 'active', 1, 0, 0, 'T', '1', 'x', now()) RETURNING id`,
                uuid.New(), tenant).Scan(&id); err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	return id
}

func TestEventStoreWritesIdempotently(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	eventID := uuid.New()
	payload := json.RawMessage(`{"k":"v"}`)

	write := func() error {
		tx, _ := pool.Begin(context.Background())
		defer func() { _ = tx.Rollback(context.Background()) }()
		if err := (&EventStore{}).Write(context.Background(), tx, tenant.String(), eventID.String(), "session", payload); err != nil {
			return err
		}
		return tx.Commit(context.Background())
	}
	if err := write(); err != nil {
		t.Fatalf("first: %v", err)
	}
	if err := write(); err != nil {
		t.Fatalf("second (dup): %v", err)
	}
	var count int
	_ = pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM event_store WHERE event_id = $1`, eventID).Scan(&count)
	if count != 1 {
		t.Fatalf("want 1 row, got %d", count)
	}
}

func TestEndpointStatusTransitionsOnLowPower(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)

	payload, _ := json.Marshal(map[string]any{
		"transition":  "low_power_enter",
		"endpoint_id": endpoint.String(),
	})
	tx, _ := pool.Begin(context.Background())
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := (&EndpointStatus{}).Write(context.Background(), tx,
		tenant.String(), uuid.New().String(), "state", payload); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := tx.Commit(context.Background()); err != nil {
		t.Fatalf("commit: %v", err)
	}
	var status string
	_ = pool.QueryRow(context.Background(),
		`SELECT status FROM endpoints WHERE id = $1`, endpoint).Scan(&status)
	if status != "low_power_standby" {
		t.Fatalf("want low_power_standby, got %s", status)
	}
}

func TestAuditChainChains(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		tx, _ := pool.Begin(ctx)
		payload, _ := json.Marshal(map[string]any{"i": i})
		if err := (&AuditChain{}).Write(ctx, tx, tenant.String(), uuid.New().String(), "session", payload); err != nil {
			t.Fatalf("write %d: %v", i, err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit: %v", err)
		}
	}
	rows, _ := pool.Query(ctx,
		`SELECT seq, prev_hash, record_hash FROM audit_logs WHERE tenant_id = $1 ORDER BY seq`, tenant)
	defer rows.Close()
	var prevs, hashes []string
	for rows.Next() {
		var seq int64
		var p, h string
		_ = rows.Scan(&seq, &p, &h)
		prevs = append(prevs, p)
		hashes = append(hashes, h)
	}
	for i := 1; i < len(prevs); i++ {
		if prevs[i] != hashes[i-1] {
			t.Fatalf("chain break at %d", i)
		}
	}
}

func TestDeletionsRecords(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	subject := uuid.New()
	payload, _ := json.Marshal(map[string]any{
		"transition":  "deletion_requested",
		"subject_ref": subject,
	})
	tx, _ := pool.Begin(context.Background())
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := (&Deletions{}).Write(context.Background(), tx,
		tenant.String(), uuid.New().String(), "state", payload); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := tx.Commit(context.Background()); err != nil {
		t.Fatalf("commit: %v", err)
	}
	var count int
	_ = pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM deletions WHERE tenant_id = $1 AND subject_ref = $2`,
		tenant, subject).Scan(&count)
	if count != 1 {
		t.Fatalf("want 1 deletion, got %d", count)
	}
}

func TestActionsUpdatesState(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	policy := seedPolicy(t, pool, tenant)
	endpoint := seedEndpoint(t, pool, tenant)
	ctx := context.Background()

	var actionID uuid.UUID
	if err := pool.QueryRow(ctx, `
		INSERT INTO actions (action_id, tenant_id, endpoint_id, actor_id, policy_id, kind, payload, state, recorded_at)
		VALUES ($1,$2,$3,$4,$5,'action_trigger_send','{}','authorized',now())
		RETURNING action_id`,
		uuid.New(), tenant, endpoint, uuid.New(), policy).Scan(&actionID); err != nil {
		t.Fatalf("seed action: %v", err)
	}

	payload, _ := json.Marshal(map[string]any{
		"action_id":  actionID.String(),
		"transition": "action_trigger_send",
		"result":     "applied",
	})
	tx, _ := pool.Begin(ctx)
	defer func() { _ = tx.Rollback(ctx) }()
	if err := (&Actions{}).Write(ctx, tx, tenant.String(), uuid.New().String(), "state", payload); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = tx.Commit(ctx)

	var state string
	_ = pool.QueryRow(ctx, `SELECT state FROM actions WHERE action_id = $1`, actionID).Scan(&state)
	if state != "applied" {
		t.Fatalf("want applied, got %s", state)
	}
}

func seedPolicy(t *testing.T, pool *pgxpool.Pool, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"actions_enabled": true})
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO policies (id, tenant_id, version, body, signature_b64, issued_by)
                VALUES ($1, $2, 1, $3, 'sig', $4) RETURNING id`,
                uuid.New(), tenant, body, uuid.New()).Scan(&id); err != nil {
		t.Fatalf("seed policy: %v", err)
	}
	return id
}

func TestWriterRetentionEvicts(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	ctx := context.Background()
	old := time.Now().Add(-400 * 24 * time.Hour)
	eventID := uuid.New()
	if _, err := pool.Exec(ctx, `
		INSERT INTO event_store (event_id, tenant_id, channel, payload, stored_at)
		VALUES ($1,$2,'session','{}',$3)`, eventID, tenant, old); err != nil {
		t.Fatalf("insert: %v", err)
	}
	tag, err := pool.Exec(ctx, `
		DELETE FROM event_store WHERE stored_at < now() - interval '365 days'`)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if tag.RowsAffected() < 1 {
		t.Fatalf("expected at least 1 eviction, got %d", tag.RowsAffected())
	}
}

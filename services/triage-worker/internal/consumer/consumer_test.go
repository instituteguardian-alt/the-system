package consumer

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
		t.Fatalf("seed tenant: %v", err)
	}
	return id
}

func insertOutbox(t *testing.T, pool *pgxpool.Pool, tenant uuid.UUID, eventID uuid.UUID, body map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO outbox (outbox_id, tenant_id, channel, event_id, payload, created_at)
		VALUES ($1,$2,$3,$4,$5,now())`,
		uuid.New(), tenant, "session", eventID, raw); err != nil {
		t.Fatalf("insert outbox: %v", err)
	}
}

func TestTelemetryConsumerDrainsOutbox(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	eventID := uuid.New()
	insertOutbox(t, pool, tenant, eventID, map[string]any{
		"event_id":       eventID,
		"tenant_id":      tenant,
		"channel":        "session",
		"schema_version": 1,
		"captured_at":    time.Now().UTC().Format(time.RFC3339),
		"payload":        json.RawMessage(`{"source":"signal","kind":"message"}`),
	})

	c := NewTelemetryConsumer(pool, nil)
	c.Batch = 50
	if err := c.DrainOnce(context.Background()); err != nil {
		t.Fatalf("drain: %v", err)
	}

	var published *time.Time
	if err := pool.QueryRow(context.Background(),
		`SELECT published_at FROM outbox WHERE event_id = $1`, eventID).Scan(&published); err != nil {
		t.Fatalf("query published: %v", err)
	}
	if published == nil {
		t.Fatal("expected published_at to be set")
	}
}

func TestOutboxConsumerEvicts(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	eventID := uuid.New()
	insertOutbox(t, pool, tenant, eventID, map[string]any{
		"event_id": eventID, "tenant_id": tenant, "channel": "session",
		"payload": json.RawMessage(`{}`),
	})
	if _, err := pool.Exec(context.Background(),
		`UPDATE outbox SET published_at = now() - interval '10 days' WHERE event_id = $1`,
		eventID); err != nil {
		t.Fatalf("age: %v", err)
	}
	c := NewOutboxConsumer(pool, nil)
	n, err := c.Evict(context.Background())
	if err != nil {
		t.Fatalf("evict: %v", err)
	}
	if n < 1 {
		t.Fatalf("expected at least 1 evicted, got %d", n)
	}
}

package processor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestChainAgainstDBDedups(t *testing.T) {
	pool := poolOrSkip(t)
	ctx := context.Background()
	var tenantID uuid.UUID
	if err := pool.QueryRow(ctx,
		`INSERT INTO tenants (id, name, status) VALUES ($1, $2, 'active') RETURNING id`,
		uuid.New(), "t-"+uuid.NewString()).Scan(&tenantID); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	eventID := uuid.New()
	raw, _ := json.Marshal(map[string]any{
		"event_id": eventID, "tenant_id": tenantID, "schema_version": 1,
		"channel": "session", "captured_at": "2026-12-12T10:00:00.000Z",
		"payload": map[string]any{"source": "signal", "kind": "message", "content": "hi"},
	})

	c := NewChain()
	if err := func() error {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := c.Process(ctx, tx, Input{
			TenantID: tenantID.String(), Channel: "session", Payload: raw,
		}); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}(); err != nil {
		t.Fatalf("first process: %v", err)
	}

	// Second run must not error (dedup is silent).
	if err := func() error {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := c.Process(ctx, tx, Input{
			TenantID: tenantID.String(), Channel: "session", Payload: raw,
		}); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}(); err != nil {
		t.Fatalf("second process: %v", err)
	}
}

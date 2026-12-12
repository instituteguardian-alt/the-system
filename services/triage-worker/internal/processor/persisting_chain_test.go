package processor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestPersistingChainWritesEventAndAudit(t *testing.T) {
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

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if err := PersistingChain().Process(ctx, tx, Input{
		TenantID: tenantID.String(), EventID: eventID.String(),
		Channel: "session", Payload: raw,
	}); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("process: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}

	var events, audits int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM event_store WHERE event_id = $1`, eventID).Scan(&events)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id = $1`, tenantID).Scan(&audits)
	if events != 1 {
		t.Fatalf("event_store: want 1, got %d", events)
	}
	if audits < 1 {
		t.Fatalf("audit_logs: want >=1, got %d", audits)
	}
}

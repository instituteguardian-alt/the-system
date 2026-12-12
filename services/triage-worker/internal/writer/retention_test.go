package writer

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRetentionCutoffComputedFromStoredAt(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	ctx := context.Background()

	fresh := uuid.New()
	old := uuid.New()

	if _, err := pool.Exec(ctx, `
		INSERT INTO event_store (event_id, tenant_id, channel, payload, stored_at)
		VALUES ($1,$2,'session','{}',now()), ($3,$2,'session','{}',now() - interval '400 days')`,
		fresh, tenant, old); err != nil {
		t.Fatalf("insert: %v", err)
	}

	cutoff := time.Now().Add(-365 * 24 * time.Hour)
	tag, err := pool.Exec(ctx, `DELETE FROM event_store WHERE stored_at < $1`, cutoff)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("want exactly 1 deletion, got %d", tag.RowsAffected())
	}

	var oldCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM event_store WHERE event_id = $1`, old).Scan(&oldCount)
	if oldCount != 0 {
		t.Fatal("old row should be gone")
	}
	var freshCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM event_store WHERE event_id = $1`, fresh).Scan(&freshCount)
	if freshCount != 1 {
		t.Fatal("fresh row should remain")
	}
}

package writer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type EventStore struct{}

func (e *EventStore) Write(ctx context.Context, tx pgx.Tx, tenantID, eventID, channel string, payload json.RawMessage) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO event_store (event_id, tenant_id, channel, payload, stored_at)
		VALUES ($1,$2,$3,$4,now())
		ON CONFLICT (event_id) DO NOTHING`,
		eventID, tenantID, channel, payload); err != nil {
		return fmt.Errorf("event_store: %w", err)
	}
	return nil
}

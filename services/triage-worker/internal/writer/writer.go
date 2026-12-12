package writer

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

// Writer persists a processed event into the durable event store. Runs inside
// the same transaction as the consumer's outbox update so publishing and
// persistence commit atomically (I6).
type Writer interface {
	Write(ctx context.Context, tx pgx.Tx, tenantID, eventID, channel string, payload json.RawMessage) error
}

package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Deduplicator struct{}

func (d *Deduplicator) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	var env struct {
		EventID    string `json:"event_id"`
		EndpointID string `json:"endpoint_id"`
		ClientSeq  int64  `json:"client_seq"`
	}
	if err := json.Unmarshal(in.Payload, &env); err != nil {
		return fmt.Errorf("dedup: unmarshal: %w", err)
	}
	if env.EventID == "" {
		return nil
	}
	var exists bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM telemetry_events WHERE event_id = $1)`,
		env.EventID).Scan(&exists); err != nil {
		return fmt.Errorf("dedup: query: %w", err)
	}
	if exists {
		return nil
	}
	if env.EndpointID != "" && env.ClientSeq > 0 {
		var lastSeq int64
		err := tx.QueryRow(ctx,
			`SELECT last_client_seq FROM endpoints WHERE id = $1`,
			env.EndpointID).Scan(&lastSeq)
		if err == nil && env.ClientSeq < lastSeq {
			// Already superseded by a later sequence; drop silently.
			return nil
		}
	}
	return nil
}

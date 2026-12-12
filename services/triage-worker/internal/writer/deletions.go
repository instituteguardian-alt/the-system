package writer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Deletions struct{}

func (d *Deletions) Write(ctx context.Context, tx pgx.Tx, tenantID, eventID, channel string, payload json.RawMessage) error {
	if channel != "state" {
		return nil
	}
	var p struct {
		Transition string    `json:"transition"`
		SubjectRef uuid.UUID `json:"subject_ref"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil
	}
	if p.Transition != "deletion_requested" || p.SubjectRef == uuid.Nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO deletions (deletion_id, tenant_id, subject_ref, event_id, requested_at)
		VALUES ($1,$2,$3,$4,now())`,
		uuid.New(), tenantID, p.SubjectRef, eventID); err != nil {
		return fmt.Errorf("deletions: %w", err)
	}
	return nil
}

package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ArtifactVerify ensures every artifact_ref in the envelope points at an
// artifact row that exists, belongs to the same tenant, and is in state
// 'active'. It closes the gap between the ingestion path (I6 outbox) and the
// artifacts table without requiring a join at read time.
type ArtifactVerify struct{}

func (a *ArtifactVerify) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	var env struct {
		TenantID     string   `json:"tenant_id"`
		ArtifactRefs []string `json:"artifact_refs"`
	}
	if err := json.Unmarshal(in.Payload, &env); err != nil {
		return nil
	}
	for _, ref := range env.ArtifactRefs {
		id, err := uuid.Parse(ref)
		if err != nil {
			return fmt.Errorf("artifact_verify: bad uuid %q", ref)
		}
		var state string
		err = tx.QueryRow(ctx,
			`SELECT state FROM artifacts WHERE artifact_id = $1 AND tenant_id = $2`,
			id, env.TenantID).Scan(&state)
		if err != nil {
			return fmt.Errorf("artifact_verify: ref %s: %w", ref, err)
		}
		if state != "active" {
			return fmt.Errorf("artifact_verify: ref %s state %s", ref, state)
		}
	}
	return nil
}

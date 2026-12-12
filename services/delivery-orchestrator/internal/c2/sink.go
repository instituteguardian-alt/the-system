// Package c2 records failure feedback from agents and exposes aggregates for
// iteration. It is the server side of the C2 feedback loop.
package c2

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Feedback struct {
	TenantID      uuid.UUID `json:"tenant_id"`
	EndpointID    uuid.UUID `json:"endpoint_id"`
	IntentID      uuid.UUID `json:"intent_id"`
	Taxonomy      string    `json:"taxonomy"`
	Stage         string    `json:"stage"`
	FailureCode   uint32    `json:"failure_code"`
	FailureReason string    `json:"failure_reason"`
}

type Sink struct {
	Pool *pgxpool.Pool
}

func (s *Sink) Record(ctx context.Context, f Feedback) error {
	body, err := json.Marshal(f)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `
		INSERT INTO c2_feedback
			(feedback_id, tenant_id, endpoint_id, intent_id, taxonomy, stage, failure_code, failure_reason, detail, recorded_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,now())`,
		uuid.New(), f.TenantID, f.EndpointID, f.IntentID, f.Taxonomy, f.Stage,
		f.FailureCode, f.FailureReason, body)
	return err
}

type Aggregate struct {
	Taxonomy string `json:"taxonomy"`
	Count    int64  `json:"count"`
}

func (s *Sink) Aggregate(ctx context.Context, tenantID uuid.UUID, sinceHours int) ([]Aggregate, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT taxonomy, COUNT(*) FROM c2_feedback
		 WHERE tenant_id = $1
		   AND recorded_at > now() - make_interval(hours => $2)
		 GROUP BY taxonomy
		 ORDER BY COUNT(*) DESC`, tenantID, sinceHours)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Aggregate
	for rows.Next() {
		var a Aggregate
		if err := rows.Scan(&a.Taxonomy, &a.Count); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

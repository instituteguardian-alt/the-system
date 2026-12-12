package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MeshPivot struct {
	PivotID      uuid.UUID
	TenantID     uuid.UUID
	SourceID     uuid.UUID
	TargetID     uuid.UUID
	Transport    string
	ObservedAt   time.Time
}

type MeshPivotRecorder struct {
	Pool *pgxpool.Pool
}

func NewMeshPivotRecorder(pool *pgxpool.Pool) *MeshPivotRecorder {
	return &MeshPivotRecorder{Pool: pool}
}

func (r *MeshPivotRecorder) Record(ctx context.Context, tenantID, source, target uuid.UUID, transport string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO mesh_pivots (pivot_id, tenant_id, source_endpoint_id, target_endpoint_id, transport, observed_at)
		VALUES ($1,$2,$3,$4,$5,now())
		RETURNING pivot_id`,
		uuid.New(), tenantID, source, target, transport).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("record pivot: %w", err)
	}
	return id, nil
}

func (r *MeshPivotRecorder) ListForEndpoint(ctx context.Context, tenantID, endpointID uuid.UUID) ([]MeshPivot, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT pivot_id, tenant_id, source_endpoint_id, target_endpoint_id, transport, observed_at
		  FROM mesh_pivots
		 WHERE tenant_id = $1 AND (source_endpoint_id = $2 OR target_endpoint_id = $2)
		 ORDER BY observed_at DESC
		 LIMIT 500`, tenantID, endpointID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MeshPivot{}
	for rows.Next() {
		var p MeshPivot
		if err := rows.Scan(&p.PivotID, &p.TenantID, &p.SourceID, &p.TargetID, &p.Transport, &p.ObservedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

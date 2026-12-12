package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresIdempotencyStore struct {
	Pool *pgxpool.Pool
}

func NewPostgresIdempotencyStore(pool *pgxpool.Pool) *PostgresIdempotencyStore {
	return &PostgresIdempotencyStore{Pool: pool}
}

func (s *PostgresIdempotencyStore) Lookup(ctx context.Context, tenantID uuid.UUID, key string) (uuid.UUID, bool, error) {
	var batchID uuid.UUID
	err := s.Pool.QueryRow(ctx,
		`SELECT batch_id FROM idempotency_keys
		  WHERE tenant_id = $1 AND key = $2 AND expires_at > now()`, tenantID, key).Scan(&batchID)
	if err != nil {
		if isNoRows(err) {
			return uuid.Nil, false, nil
		}
		return uuid.Nil, false, fmt.Errorf("lookup: %w", err)
	}
	return batchID, true, nil
}

func (s *PostgresIdempotencyStore) Store(ctx context.Context, tenantID uuid.UUID, key string, batchID uuid.UUID, ttl time.Duration) error {
	expires := time.Now().Add(ttl)
	_, err := s.Pool.Exec(ctx, `
		INSERT INTO idempotency_keys (tenant_id, key, batch_id, created_at, expires_at)
		VALUES ($1,$2,$3,now(),$4)
		ON CONFLICT (tenant_id, key) DO UPDATE
		  SET expires_at = GREATEST(idempotency_keys.expires_at, EXCLUDED.expires_at)`,
		tenantID, key, batchID, expires)
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}

func (s *PostgresIdempotencyStore) EvictExpired(ctx context.Context) (int64, error) {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM idempotency_keys WHERE expires_at <= now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}


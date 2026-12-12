package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type rlsKey struct{}

func WithRLS(ctx context.Context) context.Context {
	return context.WithValue(ctx, rlsKey{}, true)
}

func IsWithinRLS(ctx context.Context) bool {
	v, _ := ctx.Value(rlsKey{}).(bool)
	return v
}

// SetTenant sets the PostgreSQL session variable used by RLS policies.
// Call this at the start of any request-scoped transaction so policies like
// `tenant_id = current_setting('app.tenant_id')::uuid` work correctly.
func SetTenant(ctx context.Context, conn *pgxpool.Conn, tenantID uuid.UUID) error {
	_, err := conn.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID.String())
	return err
}

// SetTenantTx is the same as SetTenant but for an open transaction.
func SetTenantTx(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID.String())
	return err
}

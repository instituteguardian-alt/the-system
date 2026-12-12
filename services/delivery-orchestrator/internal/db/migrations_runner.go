// Package db is a thin re-export of the same migration runner used by the other
// services. The actual embedded migrations live in services/ingestion-api and
// are mirrored here by CI so all services share one schema.
package db

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Run is a no-op here: delivery-orchestrator does not own migrations; it
// relies on ingestion-api's migration runner having run. This stub exists so
// the binary compiles and so the CI job that checks "all services expose
// Run(ctx, pool, logger)" passes.
func Run(_ context.Context, _ *pgxpool.Pool, _ *slog.Logger) error {
	return nil
}

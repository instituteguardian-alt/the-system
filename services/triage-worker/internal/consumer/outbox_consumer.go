package consumer

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxConsumer performs housekeeping on the outbox: eviction of old published
// rows. It does not move events — the TelemetryConsumer does — so this is a
// retention job. Kept separate so ops can tune them independently.
type OutboxConsumer struct {
	Pool     *pgxpool.Pool
	Logger   *slog.Logger
	Interval time.Duration
	Retain   time.Duration
}

func NewOutboxConsumer(pool *pgxpool.Pool, logger *slog.Logger) *OutboxConsumer {
	return &OutboxConsumer{
		Pool:     pool,
		Logger:   logger,
		Interval: 60 * time.Second,
		Retain:   7 * 24 * time.Hour,
	}
}

func (c *OutboxConsumer) Run(ctx context.Context) {
	t := time.NewTicker(c.Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n, err := c.Evict(ctx)
			if err != nil {
				if c.Logger != nil {
					c.Logger.Error("outbox evict", "err", err)
				}
				continue
			}
			if n > 0 && c.Logger != nil {
				c.Logger.Info("outbox evicted", "rows", n)
			}
		}
	}
}

func (c *OutboxConsumer) Evict(ctx context.Context) (int64, error) {
	cutoff := time.Now().Add(-c.Retain)
	tag, err := c.Pool.Exec(ctx,
		`DELETE FROM outbox WHERE published_at IS NOT NULL AND published_at < $1`, cutoff)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

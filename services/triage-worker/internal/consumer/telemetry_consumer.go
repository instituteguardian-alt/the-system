package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/triage-worker/internal/processor"
)

type TelemetryConsumer struct {
	Pool     *pgxpool.Pool
	Logger   *slog.Logger
	Interval time.Duration
	Batch    int
	Proc     *processor.Chain
}

func NewTelemetryConsumer(pool *pgxpool.Pool, logger *slog.Logger) *TelemetryConsumer {
	return &TelemetryConsumer{
		Pool:     pool,
		Logger:   logger,
		Interval: 1 * time.Second,
		Batch:    200,
		Proc:     processor.PersistingChain(),
	}
}

type outboxRow struct {
	OutboxID  string
	TenantID  string
	EventID   string
	Channel   string
	Payload   []byte
	CreatedAt time.Time
}

func (c *TelemetryConsumer) Run(ctx context.Context) {
	t := time.NewTicker(c.Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := c.DrainOnce(ctx); err != nil && c.Logger != nil {
				c.Logger.Error("telemetry consumer", "err", err)
			}
		}
	}
}

func (c *TelemetryConsumer) DrainOnce(ctx context.Context) error {
	tx, err := c.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT outbox_id::text, tenant_id::text, event_id::text, channel, payload, created_at
		  FROM outbox
		 WHERE published_at IS NULL
		 ORDER BY created_at
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`, c.Batch)
	if err != nil {
		return err
	}
	var batch []outboxRow
	for rows.Next() {
		var r outboxRow
		if err := rows.Scan(&r.OutboxID, &r.TenantID, &r.EventID, &r.Channel, &r.Payload, &r.CreatedAt); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, r := range batch {
		var env struct {
			EventID  string          `json:"event_id"`
			TenantID string          `json:"tenant_id"`
			Channel  string          `json:"channel"`
			Payload  json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(r.Payload, &env); err != nil {
			if c.Logger != nil {
				c.Logger.Warn("bad outbox payload; moving to dead_letter", "outbox", r.OutboxID, "err", err)
			}
			// Poison message: do not leave pending forever
			_, _ = tx.Exec(ctx, `
				UPDATE outbox SET published_at = now(), state = 'dead_letter',
				       last_error = $2, updated_at = now()
				 WHERE outbox_id = $1::uuid`, r.OutboxID, err.Error())
			continue
		}
		if err := c.Proc.Process(ctx, tx, processor.Input{
			TenantID: env.TenantID,
			EventID:  env.EventID,
			Channel:  env.Channel,
			Payload:  env.Payload,
		}); err != nil {
			if c.Logger != nil {
				c.Logger.Warn("process", "outbox", r.OutboxID, "err", err)
			}
			continue
		}
		if _, err := tx.Exec(ctx,
			`UPDATE outbox SET published_at = now() WHERE outbox_id = $1::uuid`, r.OutboxID); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

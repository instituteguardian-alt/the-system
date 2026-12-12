package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxWriter satisfies routes.OutboxWriter and writes into the outbox table.
type OutboxWriter struct{}

func NewOutboxWriter() *OutboxWriter {
	return &OutboxWriter{}
}

func (o *OutboxWriter) Publish(
	ctx context.Context,
	tx pgx.Tx,
	tenantID uuid.UUID,
	channel string,
	eventID uuid.UUID,
	payload []byte,
) error {
	body, err := json.Marshal(OutboxEnvelope{
		EventID:  eventID,
		TenantID: tenantID,
		Channel:  channel,
		Payload:  payload,
	})
	if err != nil {
		return fmt.Errorf("outbox marshal: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO outbox (outbox_id, tenant_id, channel, event_id, payload, created_at)
		VALUES ($1,$2,$3,$4,$5,now())`,
		uuid.New(), tenantID, channel, eventID, body)
	return err
}

type OutboxEnvelope struct {
	EventID  uuid.UUID       `json:"event_id"`
	TenantID uuid.UUID       `json:"tenant_id"`
	Channel  string          `json:"channel"`
	Payload  json.RawMessage `json:"payload"`
}

// OutboxDispatcher drains unpublished outbox rows in bounded batches.
type OutboxDispatcher struct {
	Pool       *pgxpool.Pool
	PublishFn  func(ctx context.Context, env OutboxEnvelope) error
	BatchLimit int
}

func NewOutboxDispatcher(pool *pgxpool.Pool, publishFn func(context.Context, OutboxEnvelope) error) *OutboxDispatcher {
	return &OutboxDispatcher{Pool: pool, PublishFn: publishFn, BatchLimit: 100}
}

type OutboxRow struct {
	OutboxID uuid.UUID
	TenantID uuid.UUID
	Channel  string
	EventID  uuid.UUID
	Payload  []byte
}

func (d *OutboxDispatcher) DrainOnce(ctx context.Context) (int, error) {
	if d.BatchLimit <= 0 {
		d.BatchLimit = 100
	}
	tx, err := d.Pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT outbox_id, tenant_id, channel, event_id, payload
		  FROM outbox WHERE published_at IS NULL
		 ORDER BY created_at ASC
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`, d.BatchLimit)
	if err != nil {
		return 0, fmt.Errorf("select: %w", err)
	}

	var batch []OutboxRow
	for rows.Next() {
		var r OutboxRow
		if err := rows.Scan(&r.OutboxID, &r.TenantID, &r.Channel, &r.EventID, &r.Payload); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan: %w", err)
		}
		batch = append(batch, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("rows: %w", err)
	}

	for _, r := range batch {
		var env OutboxEnvelope
		if err := json.Unmarshal(r.Payload, &env); err != nil {
			return 0, fmt.Errorf("unmarshal outbox %s: %w", r.OutboxID, err)
		}
		if d.PublishFn != nil {
			if err := d.PublishFn(ctx, env); err != nil {
				return 0, fmt.Errorf("publish %s: %w", r.OutboxID, err)
			}
		}
		if _, err := tx.Exec(ctx,
			`UPDATE outbox SET published_at = now() WHERE outbox_id = $1`, r.OutboxID); err != nil {
			return 0, fmt.Errorf("mark: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return len(batch), nil
}

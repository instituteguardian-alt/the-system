package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OutboxPayload struct {
	EventID   uuid.UUID       `json:"event_id"`
	TenantID  uuid.UUID       `json:"tenant_id"`
	Channel   string          `json:"channel"`
	Payload   json.RawMessage `json:"payload"`
	Published bool            `json:"published"`
}

type QueuePublisher struct{}

func NewQueuePublisher() *QueuePublisher {
	return &QueuePublisher{}
}

// Publish writes into the outbox table within the caller's transaction. The
// actual broker publish is done by triage-worker's outbox_consumer.
func (q *QueuePublisher) Publish(
	ctx context.Context,
	tx pgx.Tx,
	tenantID uuid.UUID,
	channel string,
	eventID uuid.UUID,
	payload []byte,
) error {
	body, err := json.Marshal(OutboxPayload{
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
		uuid.New(), tenantID, channel, eventID, body,
	)
	if err != nil {
		return fmt.Errorf("outbox insert: %w", err)
	}
	return nil
}

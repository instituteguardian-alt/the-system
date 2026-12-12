package writer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type EndpointStatus struct{}

func (e *EndpointStatus) Write(ctx context.Context, tx pgx.Tx, tenantID, eventID, channel string, payload json.RawMessage) error {
	if channel != "state" {
		return nil
	}
	var p struct {
		EndpointID string `json:"endpoint_id"`
		Transition string `json:"transition"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil
	}
	if p.EndpointID == "" || p.Transition == "" {
		return nil
	}
	statusFor := map[string]string{
		"low_power_enter": "low_power_standby",
		"low_power_exit":  "active",
		"provisioned":     "enrolled",
		"enrolled":        "active",
	}
	status, ok := statusFor[p.Transition]
	if !ok {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE endpoints SET status = $1, epoch = epoch + 1, updated_at = now()
		 WHERE id = $2 AND tenant_id = $3 AND status <> $1`,
		status, p.EndpointID, tenantID); err != nil {
		return fmt.Errorf("endpoint_status: %w", err)
	}
	return nil
}

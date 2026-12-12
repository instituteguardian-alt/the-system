package writer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Actions struct{}

func (a *Actions) Write(ctx context.Context, tx pgx.Tx, tenantID, eventID, channel string, payload json.RawMessage) error {
	if channel != "state" {
		return nil
	}
	var p struct {
		Transition string    `json:"transition"`
		ActionID   string    `json:"action_id"`
		PolicyID   string    `json:"policy_id"`
		ActorID    string    `json:"actor_id"`
		Result     string    `json:"result"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil
	}
	if p.ActionID == "" || p.Transition == "" {
		return nil
	}
	valid := map[string]bool{
		"action_message_mutate": true, "action_file_inject": true,
		"action_trigger_send": true,
	}
	if !valid[p.Transition] {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE actions SET state = $1
		 WHERE action_id = $2 AND tenant_id = $3`,
		p.Result, p.ActionID, tenantID); err != nil {
		return fmt.Errorf("actions: %w", err)
	}
	return nil
}

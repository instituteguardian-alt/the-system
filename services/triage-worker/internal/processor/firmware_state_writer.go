package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// FirmwareStateWriter consumes firmware channel events (D5) and records the
// per-endpoint firmware state transitions. This is the server-side sink for
// the firmware modules; it does not run firmware, it records attestations.
type FirmwareStateWriter struct{}

func (f *FirmwareStateWriter) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	if in.Channel != "firmware" {
		return nil
	}
	var p struct {
		EndpointID string `json:"endpoint_id"`
		Transition string `json:"transition"`
		Target     string `json:"target"`
		Result     string `json:"result"`
	}
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil
	}
	if p.EndpointID == "" || p.Transition == "" {
		return nil
	}
	validTransitions := map[string]bool{
		"firmware_attest": true, "provisioned": true,
		"enrolled": true, "rotation_applied": true,
	}
	if !validTransitions[p.Transition] {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO firmware_state (state_id, tenant_id, endpoint_id, transition, target, result, observed_at)
		VALUES (gen_random_uuid(),$1,$2,$3,$4,$5,now())`,
		in.TenantID, p.EndpointID, p.Transition, p.Target, p.Result)
	if err != nil {
		return fmt.Errorf("firmware_state: %w", err)
	}
	return nil
}

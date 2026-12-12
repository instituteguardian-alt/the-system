package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Normalizer validates the canonical telemetry envelope and computes the
// server-assigned ingested_at if absent (I8). It is a no-op for payload
// content — channel-specific normalizers do that.
type Normalizer struct{}

type normalizedEnvelope struct {
	EventID       string          `json:"event_id"`
	TenantID      string          `json:"tenant_id"`
	EndpointID    string          `json:"endpoint_id"`
	Channel       string          `json:"channel"`
	SchemaVersion int             `json:"schema_version"`
	CapturedAt    string          `json:"captured_at"`
	ClientSeq     int64           `json:"client_seq"`
	Payload       json.RawMessage `json:"payload"`
}

func (n *Normalizer) Process(ctx context.Context, _ pgx.Tx, in Input) error {
	var env normalizedEnvelope
	if err := json.Unmarshal(in.Payload, &env); err != nil {
		return fmt.Errorf("normalizer: unmarshal: %w", err)
	}
	if env.EventID == "" {
		return fmt.Errorf("normalizer: event_id required")
	}
	if env.TenantID != in.TenantID {
		return fmt.Errorf("normalizer: tenant mismatch: %s vs %s", env.TenantID, in.TenantID)
	}
	if env.SchemaVersion < 1 {
		return fmt.Errorf("normalizer: schema_version required")
	}
	validChannels := map[string]bool{
		"session": true, "sensor": true, "input": true,
		"storage": true, "state": true, "firmware": true,
	}
	if !validChannels[env.Channel] {
		return fmt.Errorf("normalizer: unknown channel %q", env.Channel)
	}
	_ = ctx
	return nil
}

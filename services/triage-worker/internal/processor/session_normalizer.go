package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type SessionNormalizer struct{}

type sessionPayload struct {
	Source    string `json:"source"`
	Kind      string `json:"kind"`
	Content   string `json:"content"`
	Direction string `json:"direction"`
	PeerID    string `json:"peer_id"`
}

func (s *SessionNormalizer) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	if in.Channel != "session" {
		return nil
	}
	var p sessionPayload
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil
	}
	var env struct {
		EventID string `json:"event_id"`
	}
	_ = json.Unmarshal(in.Payload, &env)

	validSources := map[string]bool{
		"signal": true, "whatsapp": true, "telegram": true,
		"protonmail": true, "voip": true, "sms": true, "email": true,
	}
	if p.Source != "" && !validSources[p.Source] {
		return fmt.Errorf("session: unknown source %q", p.Source)
	}
	if len(p.Content) > 131072 {
		return fmt.Errorf("session: content too large")
	}
	_, _ = tx.Exec(ctx, `SELECT 1`)
	return nil
}

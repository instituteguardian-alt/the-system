package processor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type Retention struct{}

func (r *Retention) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	var env struct {
		CapturedAt string `json:"captured_at"`
	}
	if err := json.Unmarshal(in.Payload, &env); err != nil {
		return nil
	}
	if env.CapturedAt == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, env.CapturedAt)
	if err != nil {
		return nil
	}
	// Reject captures older than 365 days — they are almost certainly replay
	// or mis-set clocks, and retaining them risks legal exposure.
	if time.Since(t) > 365*24*time.Hour {
		return fmt.Errorf("retention: capture older than 365d")
	}
	return nil
}

package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type InputNormalizer struct{}

func (i *InputNormalizer) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	if in.Channel != "input" && in.Channel != "storage" {
		return nil
	}
	var p struct {
		Kind  string `json:"kind"`
		Label string `json:"label"`
		Count int64  `json:"count"`
	}
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil
	}
	if len(p.Label) > 512 {
		return fmt.Errorf("input: label too long")
	}
	if p.Count < 0 {
		return fmt.Errorf("input: negative count")
	}
	_, _ = tx.Exec(ctx, `SELECT 1`)
	return nil
}

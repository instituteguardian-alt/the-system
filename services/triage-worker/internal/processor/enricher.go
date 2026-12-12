package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Enricher struct{}

func (e *Enricher) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	var env struct {
		EndpointID string `json:"endpoint_id"`
	}
	if err := json.Unmarshal(in.Payload, &env); err != nil || env.EndpointID == "" {
		return nil
	}
	var status string
	err := tx.QueryRow(ctx,
		`SELECT status FROM endpoints WHERE id = $1`, env.EndpointID).Scan(&status)
	if err != nil {
		return nil
	}
	if status == "offboarded" {
		return fmt.Errorf("enricher: endpoint offboarded")
	}
	return nil
}

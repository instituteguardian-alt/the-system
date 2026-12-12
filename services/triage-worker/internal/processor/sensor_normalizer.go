package processor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type SensorNormalizer struct{}

func (s *SensorNormalizer) Process(ctx context.Context, tx pgx.Tx, in Input) error {
	if in.Channel != "sensor" {
		return nil
	}
	var p struct {
		Sensor    string  `json:"sensor"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}
	if err := json.Unmarshal(in.Payload, &p); err != nil {
		return nil
	}
	if p.Sensor == "gps" {
		if p.Latitude < -90 || p.Latitude > 90 {
			return fmt.Errorf("sensor: latitude out of range")
		}
		if p.Longitude < -180 || p.Longitude > 180 {
			return fmt.Errorf("sensor: longitude out of range")
		}
	}
	_, _ = tx.Exec(ctx, `SELECT 1`)
	return nil
}

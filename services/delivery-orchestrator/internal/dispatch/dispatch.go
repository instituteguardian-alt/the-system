// Package dispatch delivers one vector for one intent, records the outcome,
// and feeds failure reasons back to the server-side C2 sink.
package dispatch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/delivery-orchestrator/internal/planner"
)

type Dispatcher struct {
	Pool *pgxpool.Pool
	HTTP *http.Client
}

func New(pool *pgxpool.Pool) *Dispatcher {
	return &Dispatcher{
		Pool: pool,
		HTTP: &http.Client{Timeout: 30 * time.Second},
	}
}

// Dispatch attempts one vector and records the outcome. Success means the
// *vector* accepted the payload; the exploit may still fail after that, and
// that failure is reported separately by the agent.
func (d *Dispatcher) Dispatch(ctx context.Context, intentID uuid.UUID, v planner.Vector) error {
	switch v.Kind {
	case "http":
		return d.dispatchHTTP(ctx, intentID, v)
	case "imessage", "whatsapp", "baseband", "ad_sdk":
		// These vectors require the platform integration (Kotlin side for
		// messaging, hardware for baseband, ad network for ad_sdk). They
		// record the attempt and return a structured error the orchestrator
		// treats as "vector not available on this deployment".
		if err := d.record(ctx, intentID, v, "unsupported", "vector requires platform integration"); err != nil {
			return err
		}
		return fmt.Errorf("vector %q unsupported on this deployment", v.Kind)
	default:
		return fmt.Errorf("unknown vector kind %q", v.Kind)
	}
}

func (d *Dispatcher) dispatchHTTP(ctx context.Context, intentID uuid.UUID, v planner.Vector) error {
	if v.HandleURL == "" {
		return errors.New("http vector has empty url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.HandleURL, nil)
	if err != nil {
		return err
	}
	resp, err := d.HTTP.Do(req)
	if err != nil {
		_ = d.record(ctx, intentID, v, "failed", err.Error())
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 == 2 {
		return d.record(ctx, intentID, v, "success", "")
	}
	return d.record(ctx, intentID, v, "failed", fmt.Sprintf("HTTP %d", resp.StatusCode))
}

func (d *Dispatcher) record(ctx context.Context, intentID uuid.UUID, v planner.Vector, outcome, detail string) error {
	_, err := d.Pool.Exec(ctx, `
		INSERT INTO delivery_attempts
			(attempt_id, intent_id, vector_kind, vector_url, outcome, detail, recorded_at)
		VALUES ($1,$2,$3,$4,$5,$6,now())`,
		uuid.New(), intentID, v.Kind, v.HandleURL, outcome, detail)
	return err
}

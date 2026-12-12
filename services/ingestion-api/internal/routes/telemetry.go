package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

type TelemetryHandler struct {
	Pool       *pgxpool.Pool
	Idem       IdempotencyStore
	Outbox     OutboxWriter
	MaxSkew    time.Duration
	MaxBatch   int
}

type IdempotencyStore interface {
	Lookup(ctx context.Context, key string) (uuid.UUID, bool, error)
	Store(ctx context.Context, key string, batchID uuid.UUID, ttl time.Duration) error
}

type OutboxWriter interface {
	Publish(ctx interface{ Done() <-chan struct{} }, tx pgx.Tx, tenantID uuid.UUID, channel string, eventID uuid.UUID, payload []byte) error
}

type TelemetryBatchRequest struct {
	BatchID string            `json:"batch_id"`
	Events  []json.RawMessage `json:"events"`
}

type TelemetryBatchResponse struct {
	Accepted       []string `json:"accepted"`
	Rejected       []Rejected `json:"rejected"`
	ServerEpoch    int64    `json:"server_epoch"`
	DuplicateBatch bool     `json:"duplicate_batch,omitempty"`
}

type Rejected struct {
	EventID string `json:"event_id"`
	Status  int    `json:"status"`
	Reason  string `json:"reason"`
}

type telemetryEvent struct {
	EventID       uuid.UUID       `json:"event_id"`
	TenantID      uuid.UUID       `json:"tenant_id"`
	EndpointID    uuid.UUID       `json:"endpoint_id"`
	Channel       string          `json:"channel"`
	SchemaVersion int             `json:"schema_version"`
	CapturedAt    time.Time       `json:"captured_at"`
	IngestedAt    time.Time       `json:"ingested_at"`
	ClientSeq     int64           `json:"client_seq"`
	ActorID       *uuid.UUID      `json:"actor_id,omitempty"`
	Payload       json.RawMessage `json:"payload"`
	ArtifactRefs  []uuid.UUID     `json:"artifact_refs,omitempty"`
}

func (h *TelemetryHandler) Ingest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	var req TelemetryBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.BatchID == "" {
		writeError(w, http.StatusBadRequest, "batch_id required")
		return
	}
	if len(req.Events) == 0 {
		writeError(w, http.StatusBadRequest, "events required")
		return
	}
	if h.MaxBatch > 0 && len(req.Events) > h.MaxBatch {
		writeError(w, http.StatusRequestEntityTooLarge, "batch too large")
		return
	}

	if h.Idem != nil {
		if existing, found, err := h.Idem.Lookup(ctx, req.BatchID); err == nil && found {
			writeJSON(w, http.StatusOK, TelemetryBatchResponse{
				Accepted:       []string{},
				Rejected:       []Rejected{},
				ServerEpoch:    0,
				DuplicateBatch: true,
			})
			_ = existing
			return
		}
	}

	batchID := uuid.MustParse(req.BatchID)
	now := time.Now().UTC()

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	resp := TelemetryBatchResponse{Accepted: []string{}, Rejected: []Rejected{}}

	for _, raw := range req.Events {
		var ev telemetryEvent
		if err := json.Unmarshal(raw, &ev); err != nil {
			resp.Rejected = append(resp.Rejected, Rejected{
				EventID: "", Status: 400, Reason: "invalid event json",
			})
			continue
		}

		if ev.ArtifactRefs == nil {
			ev.ArtifactRefs = []uuid.UUID{}
		}

		if ev.EventID == uuid.Nil {
			resp.Rejected = append(resp.Rejected, Rejected{
				EventID: "", Status: 400, Reason: "event_id required",
			})
			continue
		}
		if ev.TenantID != actor.TenantID {
			resp.Rejected = append(resp.Rejected, Rejected{
				EventID: ev.EventID.String(), Status: 403, Reason: "tenant mismatch",
			})
			continue
		}
		if ev.SchemaVersion < 1 {
			resp.Rejected = append(resp.Rejected, Rejected{
				EventID: ev.EventID.String(), Status: 400, Reason: "schema_version required",
			})
			continue
		}

		// I8: reject client-claimed captured_at too far in the future.
		if h.MaxSkew > 0 && now.Sub(ev.CapturedAt) < -h.MaxSkew {
			resp.Rejected = append(resp.Rejected, Rejected{
				EventID: ev.EventID.String(), Status: 400, Reason: "clock skew",
			})
			continue
		}

		// Endpoint must belong to the actor's tenant and accept the sequence.
		var lastSeq int64
		var currentEpoch int64
		err := tx.QueryRow(ctx,
			`SELECT last_client_seq, epoch FROM endpoints
			  WHERE id = $1 AND tenant_id = $2 FOR UPDATE`,
			ev.EndpointID, actor.TenantID).Scan(&lastSeq, &currentEpoch)
		if errors.Is(err, pgx.ErrNoRows) {
			resp.Rejected = append(resp.Rejected, Rejected{
				EventID: ev.EventID.String(), Status: 404, Reason: "endpoint not found",
			})
			continue
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "endpoint lookup")
			return
		}

		if ev.ClientSeq > 0 && ev.ClientSeq <= lastSeq {
			// Duplicate or stale; acknowledge idempotently without re-inserting.
			resp.Accepted = append(resp.Accepted, ev.EventID.String())
			continue
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO telemetry_events
				(event_id, tenant_id, endpoint_id, channel, schema_version,
				 captured_at, ingested_at, client_seq, actor_id, payload, artifact_refs, batch_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			ON CONFLICT (event_id) DO NOTHING`,
			ev.EventID, ev.TenantID, ev.EndpointID, ev.Channel, ev.SchemaVersion,
			ev.CapturedAt, now, ev.ClientSeq, ev.ActorID, ev.Payload, ev.ArtifactRefs, batchID,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "insert event")
			return
		}

		if ev.ClientSeq > 0 {
			if _, err := tx.Exec(ctx,
				`UPDATE endpoints SET last_client_seq = $1, updated_at = now()
				  WHERE id = $2 AND tenant_id = $3 AND last_client_seq < $1`,
				ev.ClientSeq, ev.EndpointID, actor.TenantID); err != nil {
				writeError(w, http.StatusInternalServerError, "bump client_seq")
				return
			}
		}

		if h.Outbox != nil {
			if err := h.Outbox.Publish(ctx, tx, actor.TenantID, ev.Channel, ev.EventID, raw); err != nil {
				writeError(w, http.StatusInternalServerError, "outbox")
				return
			}
		}

		resp.Accepted = append(resp.Accepted, ev.EventID.String())
		resp.ServerEpoch = currentEpoch
	}

	if h.Idem != nil {
		if err := h.Idem.Store(ctx, req.BatchID, batchID, 7*24*time.Hour); err != nil {
			writeError(w, http.StatusInternalServerError, "idem store")
			return
		}
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

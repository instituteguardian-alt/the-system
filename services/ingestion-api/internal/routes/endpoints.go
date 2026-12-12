package routes

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

type EndpointHandler struct {
	Pool *pgxpool.Pool
}

type Endpoint struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	Status          string     `json:"status"`
	Epoch           int64      `json:"epoch"`
	PolicyVersion   int64      `json:"policy_version"`
	LastClientSeq   int64      `json:"last_client_seq"`
	DeviceModel     string     `json:"device_model"`
	OSVersion       string     `json:"os_version"`
	EnrolledAt      time.Time  `json:"enrolled_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	OffboardedAt    *time.Time `json:"offboarded_at,omitempty"`
}

func (h *EndpointHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	rows, err := h.Pool.Query(ctx, `
		SELECT id, tenant_id, status, epoch, policy_version, last_client_seq,
		       device_model, os_version, enrolled_at, updated_at, offboarded_at
		  FROM endpoints WHERE tenant_id = $1 ORDER BY enrolled_at DESC`, actor.TenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()

	out := []Endpoint{}
	for rows.Next() {
		var e Endpoint
		if err := rows.Scan(&e.ID, &e.TenantID, &e.Status, &e.Epoch, &e.PolicyVersion,
			&e.LastClientSeq, &e.DeviceModel, &e.OSVersion, &e.EnrolledAt, &e.UpdatedAt,
			&e.OffboardedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "rows")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"endpoints": out})
}

func (h *EndpointHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var e Endpoint
	err = h.Pool.QueryRow(ctx, `
		SELECT id, tenant_id, status, epoch, policy_version, last_client_seq,
		       device_model, os_version, enrolled_at, updated_at, offboarded_at
		  FROM endpoints WHERE id = $1 AND tenant_id = $2`, id, actor.TenantID).
		Scan(&e.ID, &e.TenantID, &e.Status, &e.Epoch, &e.PolicyVersion,
			&e.LastClientSeq, &e.DeviceModel, &e.OSVersion, &e.EnrolledAt, &e.UpdatedAt,
			&e.OffboardedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

type StatusUpdate struct {
	Status string `json:"status"`
}

var validStatuses = map[string]bool{
	"enrolled": true, "active": true, "low_power_standby": true,
	"suspended": true, "offboarded": true,
}

func (h *EndpointHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req StatusUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !validStatuses[req.Status] {
		writeError(w, http.StatusBadRequest, "invalid status")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prev string
	err = tx.QueryRow(ctx,
		`SELECT status FROM endpoints WHERE id = $1 AND tenant_id = $2 FOR UPDATE`,
		id, actor.TenantID).Scan(&prev)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "lookup")
		return
	}

	if _, err := tx.Exec(ctx, `
		UPDATE endpoints
		   SET status = $1,
		       epoch = epoch + 1,
		       updated_at = now(),
		       offboarded_at = CASE WHEN $1 = 'offboarded' THEN now() ELSE offboarded_at END
		 WHERE id = $2 AND tenant_id = $3`,
		req.Status, id, actor.TenantID); err != nil {
		writeError(w, http.StatusInternalServerError, "update")
		return
	}

	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000004"), id,
		map[string]any{"from": prev, "to": req.Status}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

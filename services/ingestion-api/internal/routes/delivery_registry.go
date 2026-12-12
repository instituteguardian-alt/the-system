package routes

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

// DeliveryRegistryHandler is the operator-facing registry CRUD. The agent
// reads the same table via DeliveryHandler.Registry (GET /v1/delivery/registry).
type DeliveryRegistryHandler struct {
	Pool *pgxpool.Pool
}

type RegistryEntry struct {
	EntryID      uuid.UUID `json:"entry_id"`
	Fingerprint  string    `json:"fingerprint"`
	ABIMajor     int       `json:"abi_major"`
	ABIMinor     int       `json:"abi_minor"`
	SOPath       string    `json:"so_path"`
	RegisteredAt time.Time `json:"registered_at"`
	RetiredAt    *time.Time `json:"retired_at,omitempty"`
}

func (h *DeliveryRegistryHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	var req RegistryEntry
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Fingerprint == "" || req.SOPath == "" || req.ABIMajor <= 0 {
		writeError(w, http.StatusBadRequest, "fingerprint, so_path, and abi_major>0 required")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	entryID := uuid.New()
	if _, err := tx.Exec(ctx, `
		INSERT INTO exploit_registry
			(entry_id, fingerprint, abi_major, abi_minor, so_path, registered_at)
		VALUES ($1,$2,$3,$4,$5,now())
		ON CONFLICT (fingerprint) DO UPDATE
			SET abi_major = EXCLUDED.abi_major,
			    abi_minor = EXCLUDED.abi_minor,
			    so_path = EXCLUDED.so_path,
			    registered_at = now(),
			    retired_at = NULL`,
		entryID, req.Fingerprint, req.ABIMajor, req.ABIMinor, req.SOPath); err != nil {
		writeError(w, http.StatusInternalServerError, "insert")
		return
	}

	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000030"), entryID,
		map[string]any{
			"kind":        "exploit_registry_register",
			"fingerprint": req.Fingerprint,
			"so_path":     req.SOPath,
		}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"entry_id":      entryID,
		"fingerprint":   req.Fingerprint,
		"abi_major":     req.ABIMajor,
		"abi_minor":     req.ABIMinor,
		"so_path":       req.SOPath,
		"registered_at": time.Now().UTC(),
	})
}

func (h *DeliveryRegistryHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	rows, err := h.Pool.Query(ctx, `
		SELECT entry_id, fingerprint, abi_major, abi_minor, so_path, registered_at, retired_at
		  FROM exploit_registry
		 WHERE retired_at IS NULL
		 ORDER BY registered_at DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()
	out := []RegistryEntry{}
	for rows.Next() {
		var e RegistryEntry
		if err := rows.Scan(&e.EntryID, &e.Fingerprint, &e.ABIMajor, &e.ABIMinor,
			&e.SOPath, &e.RegisteredAt, &e.RetiredAt); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		out = append(out, e)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *DeliveryRegistryHandler) Retire(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid entry id")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx,
		`UPDATE exploit_registry SET retired_at = now() WHERE entry_id = $1 AND retired_at IS NULL`,
		id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update")
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not found or already retired")
		return
	}
	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000031"), id,
		map[string]any{"kind": "exploit_registry_retire"}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Ensure pgx is referenced even if a future refactor removes the Query use.
var _ = pgx.ErrNoRows
// 3. Dashboard: kill-switch policy editor (per-tenant TTL)

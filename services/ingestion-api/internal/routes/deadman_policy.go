package routes

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

type DeadmanPolicyHandler struct {
	Pool *pgxpool.Pool
}

func (h *DeadmanPolicyHandler) Save(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var req struct {
		TTLSecs       int64 `json:"ttl_secs"`
		WipeOnExpiry  bool  `json:"wipe_on_expiry"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.TTLSecs < 60 || req.TTLSecs > 365*24*60*60 {
		writeError(w, http.StatusBadRequest, "ttl_secs out of range")
		return
	}
	if _, err := h.Pool.Exec(ctx, `
		INSERT INTO deadman_policies (tenant_id, ttl_secs, wipe_on_expiry, updated_at)
		VALUES ($1,$2,$3,now())
		ON CONFLICT (tenant_id) DO UPDATE
			SET ttl_secs = EXCLUDED.ttl_secs,
			    wipe_on_expiry = EXCLUDED.wipe_on_expiry,
			    updated_at = now()`,
		actor.TenantID, req.TTLSecs, req.WipeOnExpiry); err != nil {
		writeError(w, http.StatusInternalServerError, "upsert")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ttl_secs":       req.TTLSecs,
		"wipe_on_expiry": req.WipeOnExpiry,
	})
}

func (h *DeadmanPolicyHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var ttl int64
	var wipe bool
	err := h.Pool.QueryRow(ctx,
		`SELECT ttl_secs, wipe_on_expiry FROM deadman_policies WHERE tenant_id = $1`,
		actor.TenantID).Scan(&ttl, &wipe)
	if err != nil {
		// default
		writeJSON(w, http.StatusOK, map[string]any{
			"ttl_secs":       60 * 24 * 60 * 60,
			"wipe_on_expiry": true,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ttl_secs":       ttl,
		"wipe_on_expiry": wipe,
	})
}

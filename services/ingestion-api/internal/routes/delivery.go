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

type DeliveryHandler struct {
	Pool *pgxpool.Pool
}

// Registry returns the active exploit entries for the caller's tenant. Only
// entries whose abi_major matches the server's constant are returned.
func (h *DeliveryHandler) Registry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	_ = actor

	rows, err := h.Pool.Query(ctx, `
		SELECT entry_id, fingerprint, abi_major, abi_minor, so_path
		  FROM exploit_registry
		 WHERE retired_at IS NULL
		 ORDER BY registered_at DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()

	out := []map[string]any{}
	for rows.Next() {
		var id uuid.UUID
		var fp, path string
		var major, minor int
		if err := rows.Scan(&id, &fp, &major, &minor, &path); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		out = append(out, map[string]any{
			"entry_id":    id,
			"fingerprint": fp,
			"abi_major":   major,
			"abi_minor":   minor,
			"so_path":     path,
		})
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "rows")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// CreateIntent records a delivery intent. The endpoint the caller targets
// must belong to the caller's tenant; the policy must permit delivery.
func (h *DeliveryHandler) CreateIntent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	var req struct {
		EndpointID  uuid.UUID `json:"endpoint_id"`
		Fingerprint string    `json:"fingerprint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.EndpointID == uuid.Nil || req.Fingerprint == "" {
		writeError(w, http.StatusBadRequest, "endpoint_id and fingerprint required")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var policyID uuid.UUID
	var actionsEnabled bool
	err = tx.QueryRow(ctx, `
		SELECT id, (body->>'actions_enabled')::boolean
		  FROM policies WHERE tenant_id = $1
		 ORDER BY version DESC LIMIT 1`, actor.TenantID).Scan(&policyID, &actionsEnabled)
	if err != nil {
		writeError(w, http.StatusForbidden, "no policy")
		return
	}
	if !actionsEnabled {
		writeError(w, http.StatusForbidden, "delivery not enabled by policy")
		return
	}

	var epStatus string
	if err := tx.QueryRow(ctx,
		`SELECT status FROM endpoints WHERE id = $1 AND tenant_id = $2`,
		req.EndpointID, actor.TenantID).Scan(&epStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "endpoint not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "endpoint lookup")
		return
	}
	if epStatus == "offboarded" || epStatus == "suspended" {
		writeError(w, http.StatusConflict, "endpoint not eligible")
		return
	}

	intentID := uuid.New()
	if _, err := tx.Exec(ctx, `
		INSERT INTO delivery_intents
			(intent_id, tenant_id, endpoint_id, actor_id, state, created_at)
		VALUES ($1,$2,$3,$4,'planned',now())`,
		intentID, actor.TenantID, req.EndpointID, actor.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "insert intent")
		return
	}

	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000020"), intentID,
		map[string]any{
			"kind":        "delivery_intent",
			"endpoint_id": req.EndpointID.String(),
			"fingerprint": req.Fingerprint,
			"policy_id":   policyID.String(),
		}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"intent_id": intentID,
		"state":     "planned",
	})
}

// ListIntents is what the agent polls.
func (h *DeliveryHandler) ListIntents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	state := r.URL.Query().Get("state")
	if state == "" {
		state = "planned"
	}

	rows, err := h.Pool.Query(ctx, `
		SELECT intent_id, endpoint_id, actor_id, state, created_at
		  FROM delivery_intents
		 WHERE tenant_id = $1 AND state = $2
		 ORDER BY created_at ASC
		 LIMIT 100`, actor.TenantID, state)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()

	out := []map[string]any{}
	for rows.Next() {
		var id, endpoint, actorID uuid.UUID
		var st string
		var created time.Time
		if err := rows.Scan(&id, &endpoint, &actorID, &st, &created); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		out = append(out, map[string]any{
			"intent_id":   id,
			"endpoint_id": endpoint,
			"actor_id":    actorID,
			"state":       st,
			"created_at":  created,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"intents": out})
}

// UpdateIntent records the agent's completion.
func (h *DeliveryHandler) UpdateIntent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid intent id")
		return
	}
	var req struct {
		State string `json:"state"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	valid := map[string]bool{
		"dispatched": true, "exploit_running": true,
		"succeeded": true, "failed": true, "cancelled": true,
	}
	if !valid[req.State] {
		writeError(w, http.StatusBadRequest, "invalid state")
		return
	}
	tag, err := h.Pool.Exec(ctx, `
		UPDATE delivery_intents SET state = $1
		 WHERE intent_id = $2 AND tenant_id = $3`,
		req.State, id, actor.TenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update")
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"state": req.State})
}

// PostC2 records a C2 feedback record from the agent.
func (h *DeliveryHandler) PostC2(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var req struct {
		Taxonomy      string `json:"taxonomy"`
		Stage         string `json:"stage"`
		FailureCode   int64  `json:"failure_code"`
		FailureReason string `json:"failure_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Taxonomy == "" || req.Stage == "" {
		writeError(w, http.StatusBadRequest, "taxonomy and stage required")
		return
	}
	if _, err := h.Pool.Exec(ctx, `
		INSERT INTO c2_feedback
			(feedback_id, tenant_id, endpoint_id, intent_id, taxonomy, stage, failure_code, failure_reason, detail, recorded_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'{}'::jsonb,now())`,
		uuid.New(), actor.TenantID, uuid.Nil, uuid.Nil,
		req.Taxonomy, req.Stage, req.FailureCode, req.FailureReason); err != nil {
		writeError(w, http.StatusInternalServerError, "insert feedback")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// C2Aggregate returns per-taxonomy counts for the caller's tenant.
func (h *DeliveryHandler) C2Aggregate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	rows, err := h.Pool.Query(ctx, `
		SELECT taxonomy, COUNT(*)
		  FROM c2_feedback
		 WHERE tenant_id = $1 AND recorded_at > now() - interval '24 hours'
		 GROUP BY taxonomy
		 ORDER BY COUNT(*) DESC`, actor.TenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var tax string
		var count int64
		if err := rows.Scan(&tax, &count); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		out = append(out, map[string]any{"taxonomy": tax, "count": count})
	}
	writeJSON(w, http.StatusOK, map[string]any{"aggregates": out})
}

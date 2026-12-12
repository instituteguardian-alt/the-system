package routes

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

type ActionKind string

const (
	ActionMessageMutate ActionKind = "action_message_mutate"
	ActionFileInject    ActionKind = "action_file_inject"
	ActionTriggerSend   ActionKind = "action_trigger_send"
)

var validActionKinds = map[ActionKind]bool{
	ActionMessageMutate: true,
	ActionFileInject:    true,
	ActionTriggerSend:   true,
}

type ActionHandler struct {
	Pool *pgxpool.Pool
}

type ActionRequest struct {
	EndpointID uuid.UUID  `json:"endpoint_id"`
	Kind       ActionKind `json:"kind"`
	Payload    map[string]any `json:"payload"`
}

type ActionResponse struct {
	ActionID   uuid.UUID `json:"action_id"`
	State      string    `json:"state"`
	PolicyID   uuid.UUID `json:"policy_id"`
	RecordedAt time.Time `json:"recorded_at"`
}

func (h *ActionHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	var req ActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !validActionKinds[req.Kind] {
		writeError(w, http.StatusBadRequest, "invalid action kind")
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
		SELECT p.id, (p.body->>'actions_enabled')::boolean
		  FROM policies p
		 WHERE p.tenant_id = $1
		 ORDER BY p.version DESC LIMIT 1`, actor.TenantID).Scan(&policyID, &actionsEnabled)
	if err != nil {
		writeError(w, http.StatusForbidden, "no policy")
		return
	}
	if !actionsEnabled {
		writeError(w, http.StatusForbidden, "actions disabled by policy")
		return
	}

	var endpointTenant uuid.UUID
	if err := tx.QueryRow(ctx,
		`SELECT tenant_id FROM endpoints WHERE id = $1`, req.EndpointID).Scan(&endpointTenant); err != nil {
		writeError(w, http.StatusNotFound, "endpoint not found")
		return
	}
	if endpointTenant != actor.TenantID {
		writeError(w, http.StatusForbidden, "tenant mismatch")
		return
	}

	payloadJSON, err := json.Marshal(req.Payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "marshal")
		return
	}

	var actionID uuid.UUID
	var recorded time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO actions
			(action_id, tenant_id, endpoint_id, actor_id, policy_id, kind, payload, state, recorded_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'authorized',now())
		RETURNING action_id, recorded_at`,
		uuid.New(), actor.TenantID, req.EndpointID, actor.ID, policyID, string(req.Kind), payloadJSON).
		Scan(&actionID, &recorded)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "insert action")
		return
	}

	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000005"), actionID,
		map[string]any{"kind": string(req.Kind), "endpoint_id": req.EndpointID.String()}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}

	writeJSON(w, http.StatusCreated, ActionResponse{
		ActionID:   actionID,
		State:      "authorized",
		PolicyID:   policyID,
		RecordedAt: recorded,
	})
}

func (h *ActionHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	rows, err := h.Pool.Query(ctx, `
		SELECT action_id, endpoint_id, actor_id, policy_id, kind, state, recorded_at
		  FROM actions WHERE tenant_id = $1 ORDER BY recorded_at DESC LIMIT 100`,
		actor.TenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()

	out := []map[string]any{}
	for rows.Next() {
		var id, endpoint, actorID, policy uuid.UUID
		var kind, state string
		var recorded time.Time
		if err := rows.Scan(&id, &endpoint, &actorID, &policy, &kind, &state, &recorded); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		out = append(out, map[string]any{
			"action_id":   id,
			"endpoint_id": endpoint,
			"actor_id":    actorID,
			"policy_id":   policy,
			"kind":        kind,
			"state":       state,
			"recorded_at": recorded,
		})
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "rows")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"actions": out})
}

package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

type PolicyHandler struct {
	Pool   *pgxpool.Pool
	Signer PolicySigner
}

type PolicySigner interface {
	Sign(ctx context.Context, tenantID uuid.UUID, version int64, body []byte) (string, error)
}

type IssuePolicyRequest struct {
	Version         int64          `json:"version"`
	Budgets         map[string]any `json:"budgets"`
	Shed            map[string]any `json:"shed"`
	AllowedChannels []string       `json:"allowed_channels"`
	ActionsEnabled  bool           `json:"actions_enabled"`
	ExpiresAt       *string        `json:"expires_at"`
}

func (h *PolicyHandler) Issue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	var req IssuePolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Version <= 0 {
		writeError(w, http.StatusBadRequest, "version must be > 0")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin tx")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var current int64
	err = tx.QueryRow(ctx,
		`SELECT COALESCE(MAX(version), 0) FROM policies WHERE tenant_id = $1`,
		actor.TenantID).Scan(&current)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "policy max")
		return
	}
	if req.Version <= current {
		writeError(w, http.StatusConflict, "version must exceed current")
		return
	}

	body, err := json.Marshal(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "marshal")
		return
	}
	if h.Signer == nil {
		writeError(w, http.StatusInternalServerError, "signer not configured")
		return
	}
	sig, err := h.Signer.Sign(ctx, actor.TenantID, req.Version, body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sign")
		return
	}

	var policyID uuid.UUID
	err = tx.QueryRow(ctx, `
                INSERT INTO policies (id, tenant_id, version, body, signature_b64, issued_by)
                VALUES ($1, $2, $3, $4, $5, $6)
                RETURNING id`,
                uuid.New(), actor.TenantID, req.Version, body, sig, actor.ID).Scan(&policyID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "insert policy")
		return
	}

	// Bump epoch on every endpoint in the tenant; endpoints reconcile to it.
	if _, err := tx.Exec(ctx,
		`UPDATE endpoints SET epoch = epoch + 1, policy_version = $2, updated_at = now()
		 WHERE tenant_id = $1`,
		actor.TenantID, req.Version); err != nil {
		writeError(w, http.StatusInternalServerError, "bump epoch")
		return
	}

	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000001"), policyID,
		map[string]any{"version": req.Version, "signature": "issued"}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"policy_id": policyID,
		"version":   req.Version,
		"signature": sig,
	})
}

func (h *PolicyHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	versionStr := r.PathValue("version")
	if versionStr == "" {
		writeError(w, http.StatusBadRequest, "version required")
		return
	}
	var version int64
	if _, err := fmtSscan(versionStr, &version); err != nil {
		writeError(w, http.StatusBadRequest, "invalid version")
		return
	}

	var body []byte
	var sig string
	err := h.Pool.QueryRow(ctx,
		`SELECT body, signature_b64 FROM policies WHERE tenant_id = $1 AND version = $2`,
		actor.TenantID, version).Scan(&body, &sig)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}

	var bodyObj map[string]any
	if err := json.Unmarshal(body, &bodyObj); err != nil {
		writeError(w, http.StatusInternalServerError, "stored body corrupt")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":   version,
		"policy":    bodyObj,
		"signature": sig,
	})
}


// Latest returns the highest-version policy for the caller's tenant.
func (h *PolicyHandler) Latest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	var version int64
	var body []byte
	var sig string
	err := h.Pool.QueryRow(ctx, `
		SELECT version, body, signature
		  FROM policies
		 WHERE tenant_id = $1
		 ORDER BY version DESC
		 LIMIT 1`, actor.TenantID).Scan(&version, &body, &sig)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "no policies")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	var parsed any
	_ = json.Unmarshal(body, &parsed)
	writeJSON(w, http.StatusOK, map[string]any{
		"version":   version,
		"body":      parsed,
		"signature": sig,
	})
}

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

	"github.com/myapp/ingestion-api/internal/db"
)

// EnrollmentRequest is the body of POST /v1/enrollments.
type EnrollmentRequest struct {
	TenantID     uuid.UUID `json:"tenant_id"`
	Attestation  string    `json:"attestation"`
	PublicKeyB64 string    `json:"public_key_b64"`
	DeviceModel  string    `json:"device_model"`
	OSVersion    string    `json:"os_version"`
	// ChallengeB64 is the server-issued nonce that was passed to
	// setAttestationChallenge on the device (Base64). Optional when the
	// challenge is recoverable from the cert extension.
	ChallengeB64 string `json:"challenge_b64,omitempty"`
}

type EnrollmentResponse struct {
	EndpointID uuid.UUID `json:"endpoint_id"`
	Epoch      int64     `json:"epoch"`
	ServerTime time.Time `json:"server_time"`
}

type AttestationVerifier interface {
	Verify(ctx context.Context, tenantID uuid.UUID, attestation string) error
}

var (
	ErrAttestationInvalid = errors.New("attestation invalid")
	ErrTenantUnknown      = errors.New("tenant unknown")
)

type EnrollmentHandler struct {
	Pool     *pgxpool.Pool
	Verifier AttestationVerifier
}

func (h *EnrollmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req EnrollmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.TenantID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "tenant_id required")
		return
	}
	if req.Attestation == "" || req.PublicKeyB64 == "" {
		writeError(w, http.StatusBadRequest, "attestation and public_key_b64 required")
		return
	}

	if h.Verifier == nil {
		writeError(w, http.StatusInternalServerError, "attestation verifier not configured")
		return
	}
	if err := h.Verifier.Verify(ctx, req.TenantID, req.Attestation); err != nil {
		writeError(w, http.StatusForbidden, "attestation rejected")
		return
	}

	tx, err := h.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin tx")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Tenant must exist and be active (I19).
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, req.TenantID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "tenant not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "tenant lookup")
		return
	}
	if status != "active" {
		writeError(w, http.StatusForbidden, "tenant not active")
		return
	}

	var endpointID uuid.UUID
	var epoch int64
	err = tx.QueryRow(ctx, `
                INSERT INTO endpoints (id, tenant_id, status, epoch, policy_version, last_client_seq,
                                       device_model, os_version, public_key_b64, enrolled_at)
                VALUES ($1, $2, 'enrolled', 1, 0, 0, $3, $4, $5, now())
                RETURNING id, epoch`,
                uuid.New(), req.TenantID, req.DeviceModel, req.OSVersion, req.PublicKeyB64,
        ).Scan(&endpointID, &epoch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "insert endpoint")
		return
	}

	if err := appendAudit(ctx, tx, req.TenantID, uuid.Nil, mustUUID("00000000-0000-4000-8000-000000000010"), endpointID, map[string]any{
		"device_model": req.DeviceModel,
		"os_version":   req.OSVersion,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}

	writeJSON(w, http.StatusCreated, EnrollmentResponse{
		EndpointID: endpointID,
		Epoch:      epoch,
		ServerTime: time.Now().UTC(),
	})
}

// appendAudit writes one audit record inside the caller's tx, chaining on the
// previous record's hash. See routes/audit.go for the chain layout.
func appendAudit(ctx context.Context, tx pgx.Tx, tenantID, actorID, action uuid.UUID, subject uuid.UUID, detail map[string]any) error {
	detailJSON, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_ = db.IsWithinRLS(ctx) // documented: enrollment bypasses RLS by design (no actor yet)
	return insertAuditRecord(ctx, tx, tenantID, actorID, action, subject, detailJSON)
}

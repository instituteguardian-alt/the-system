package routes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

type ObjectStore interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Delete(ctx context.Context, key string) error
}

type ArtifactScanner interface {
	Scan(data []byte) (clean bool, reason string, err error)
}

type ArtifactHandler struct {
	Pool       *pgxpool.Pool
	Store      ObjectStore
	Scanner    ArtifactScanner
	MaxBytes   int64
	QuotaBytes int64
}

const artifactKeyPrefix = "artifacts/"

func (h *ArtifactHandler) Upload(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	maxBytes := h.MaxBytes
	if maxBytes == 0 {
		maxBytes = 64 * 1024 * 1024
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "artifact too large")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, "empty artifact")
		return
	}

	if h.Scanner != nil {
		clean, reason, err := h.Scanner.Scan(data)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		if !clean {
			writeError(w, http.StatusUnprocessableEntity, "artifact rejected: "+reason)
			return
		}
	}

	endpointIDStr := r.URL.Query().Get("endpoint_id")
	endpointID, err := uuid.Parse(endpointIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "endpoint_id required")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := checkEndpointInTenant(ctx, tx, endpointID, actor.TenantID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "endpoint not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "endpoint check")
		return
	}

	if h.QuotaBytes > 0 {
		var used int64
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(SUM(size_bytes),0) FROM artifacts WHERE tenant_id = $1`,
			actor.TenantID).Scan(&used); err != nil {
			writeError(w, http.StatusInternalServerError, "quota check")
			return
		}
		if used+int64(len(data)) > h.QuotaBytes {
			writeError(w, http.StatusInsufficientStorage, "tenant quota exceeded")
			return
		}
	}

	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])
	artifactID := uuid.New()
	objectKey := artifactKeyPrefix + actor.TenantID.String() + "/" + artifactID.String()

	if h.Store == nil {
		writeError(w, http.StatusInternalServerError, "object store not configured")
		return
	}
	if err := h.Store.Put(ctx, objectKey, data, "application/octet-stream"); err != nil {
		writeError(w, http.StatusInternalServerError, "store put")
		return
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO artifacts
			(artifact_id, tenant_id, endpoint_id, object_key, size_bytes, checksum_sha256,
			 content_type, uploaded_by, uploaded_at, state)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,now(),'active')`,
		artifactID, actor.TenantID, endpointID, objectKey, int64(len(data)), checksum,
		"application/octet-stream", actor.ID)
	if err != nil {
		_ = h.Store.Delete(ctx, objectKey)
		writeError(w, http.StatusInternalServerError, "insert artifact")
		return
	}

	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000002"), artifactID,
		map[string]any{"size_bytes": len(data), "checksum": checksum}); err != nil {
		_ = h.Store.Delete(ctx, objectKey)
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		_ = h.Store.Delete(ctx, objectKey)
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"artifact_id": artifactID,
		"checksum":    checksum,
		"size_bytes":  len(data),
	})
}

func (h *ArtifactHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	idStr := r.PathValue("id")
	artifactID, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid artifact id")
		return
	}
	var rec struct {
		ObjectKey string
		Size      int64
		Checksum  string
		State     string
	}
	err = h.Pool.QueryRow(ctx, `
		SELECT object_key, size_bytes, checksum_sha256, state
		  FROM artifacts WHERE artifact_id = $1 AND tenant_id = $2`,
		artifactID, actor.TenantID).Scan(&rec.ObjectKey, &rec.Size, &rec.Checksum, &rec.State)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	if rec.State != "active" {
		writeError(w, http.StatusGone, "artifact not available")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"artifact_id": artifactID,
		"size_bytes":  rec.Size,
		"checksum":    rec.Checksum,
		"object_key":  rec.ObjectKey,
	})
}

func (h *ArtifactHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	idStr := r.PathValue("id")
	artifactID, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid artifact id")
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "begin")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var objectKey string
	err = tx.QueryRow(ctx, `
		UPDATE artifacts SET state = 'deleted', deleted_at = now()
		 WHERE artifact_id = $1 AND tenant_id = $2 AND state = 'active'
		 RETURNING object_key`, artifactID, actor.TenantID).Scan(&objectKey)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not found or already deleted")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update")
		return
	}

	if h.Store != nil {
		if err := h.Store.Delete(ctx, objectKey); err != nil {
			writeError(w, http.StatusInternalServerError, "store delete")
			return
		}
	}

	if err := appendAudit(ctx, tx, actor.TenantID, actor.ID,
		mustUUID("00000000-0000-4000-8000-000000000003"), artifactID,
		map[string]any{"deleted": true}); err != nil {
		writeError(w, http.StatusInternalServerError, "audit")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "commit")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func checkEndpointInTenant(ctx context.Context, tx pgx.Tx, endpointID, tenantID uuid.UUID) error {
	var found uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT id FROM endpoints
		 WHERE id = $1 AND tenant_id = $2 AND status != 'deleted'`,
		endpointID, tenantID).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("endpoint not found")
	}
	return err
}

package routes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

const auditGenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

// canonicalJSON returns a compact, deterministic JSON representation.
// Both insertAuditRecord and AuditHandler.Verify hash this canonical form
// so the DB's jsonb normalization (whitespace, key ordering) doesn't
// produce different hashes on read-back.
func canonicalJSON(raw []byte) []byte {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return raw
	}
	out, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return out
}

func insertAuditRecord(
	ctx context.Context,
	tx pgx.Tx,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	action uuid.UUID,
	subject uuid.UUID,
	detail json.RawMessage,
) error {
	var prevHash string
	var prevSeq int64
	err := tx.QueryRow(ctx, `
		SELECT record_hash, seq FROM audit_logs
		 WHERE tenant_id = $1
		 ORDER BY seq DESC LIMIT 1
		 FOR UPDATE`, tenantID).Scan(&prevHash, &prevSeq)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("audit prev lookup: %w", err)
	}
	if err == pgx.ErrNoRows {
		prevHash = auditGenesisHash
		prevSeq = 0
	}

	seq := prevSeq + 1
	recorded := time.Now().UTC().Truncate(time.Microsecond)

	// The canonical hash covers the stable fields plus the detail. actor may be
	// zero (system) for enrollment; that's part of the hashed material.
	// Match Verify's formatting: NULL columns are hashed as empty strings.
	var actorStr, subjectStr string
	if actorID != uuid.Nil {
		actorStr = actorID.String()
	}
	if subject != uuid.Nil {
		subjectStr = subject.String()
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%d|%s|%s|%s|%s",
		tenantID.String(), prevHash, action.String(), seq,
		recorded.Format(time.RFC3339Nano), actorStr, subjectStr,
		string(canonicalJSON(detail)),
	)
	sum := h.Sum(nil)
	recordHash := hex.EncodeToString(sum)

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs
			(audit_id, tenant_id, seq, recorded_at, actor_id, action, subject_ref, prev_hash, record_hash, detail)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		uuid.New(), tenantID, seq, recorded, nullableUUID(actorID), action, subject, prevHash, recordHash, detail,
	)
	return err
}

func nullableUUID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}

type AuditHandler struct {
	Pool *pgxpool.Pool
}

type AuditRecord struct {
	AuditID    uuid.UUID       `json:"audit_id"`
	Seq        int64           `json:"seq"`
	RecordedAt time.Time       `json:"recorded_at"`
	ActorID    *uuid.UUID      `json:"actor_id,omitempty"`
	Action     string          `json:"action"`
	SubjectRef *uuid.UUID      `json:"subject_ref,omitempty"`
	PrevHash   string          `json:"prev_hash"`
	RecordHash string          `json:"record_hash"`
	Detail     json.RawMessage `json:"detail,omitempty"`
}

func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	limit := int64(100)
	if v := r.URL.Query().Get("limit"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil || parsed <= 0 || parsed > 1000 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = parsed
	}
	after := int64(0)
	if v := r.URL.Query().Get("after_seq"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "invalid after_seq")
			return
		}
		after = parsed
	}

	rows, err := h.Pool.Query(ctx, `
		SELECT audit_id, seq, recorded_at, actor_id, action, subject_ref, prev_hash, record_hash, detail
		  FROM audit_logs
		 WHERE tenant_id = $1 AND seq > $2
		 ORDER BY seq ASC
		 LIMIT $3`, actor.TenantID, after, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()

	out := make([]AuditRecord, 0, limit)
	for rows.Next() {
		var rec AuditRecord
		var actorPtr *uuid.UUID
		var actionStr string
		var subjectPtr *uuid.UUID
		if err := rows.Scan(&rec.AuditID, &rec.Seq, &rec.RecordedAt, &actorPtr,
			&actionStr, &subjectPtr, &rec.PrevHash, &rec.RecordHash, &rec.Detail); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		rec.ActorID = actorPtr
		rec.SubjectRef = subjectPtr
		rec.Action = actionStr
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "rows")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": out})
}

func (h *AuditHandler) Verify(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	rows, err := h.Pool.Query(ctx, `
		SELECT seq, recorded_at, actor_id, action, subject_ref, prev_hash, record_hash, detail
		  FROM audit_logs WHERE tenant_id = $1 ORDER BY seq ASC`, actor.TenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()

	expectedPrev := auditGenesisHash
	var broken []int64
	var last int64
	for rows.Next() {
		var seq int64
		var recorded time.Time
		var actorPtr *uuid.UUID
		var action uuid.UUID
		var subjectPtr *uuid.UUID
		var prevHash, recordHash string
		var detail []byte
		if err := rows.Scan(&seq, &recorded, &actorPtr, &action, &subjectPtr, &prevHash, &recordHash, &detail); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		recorded = recorded.UTC()
		if prevHash != expectedPrev {
			broken = append(broken, seq)
		}
		var actorStr, subjectStr string
		if actorPtr != nil {
			actorStr = actorPtr.String()
		}
		if subjectPtr != nil {
			subjectStr = subjectPtr.String()
		}
		hsh := sha256.New()
		fmt.Fprintf(hsh, "%s|%s|%s|%d|%s|%s|%s|%s",
			actor.TenantID.String(), prevHash, action.String(), seq,
			recorded.Format(time.RFC3339Nano), actorStr, subjectStr,
			string(canonicalJSON(detail)),
		)
		if got := hex.EncodeToString(hsh.Sum(nil)); got != recordHash {
			broken = append(broken, seq)
		}
		expectedPrev = recordHash
		last = seq
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "rows")
		return
	}
	status := http.StatusOK
	if len(broken) > 0 {
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]any{
		"records":  last,
		"broken":   broken,
		"verified": len(broken) == 0,
	})
}

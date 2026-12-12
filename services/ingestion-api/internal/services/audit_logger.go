package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const AuditGenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

type AuditLogger struct{}

func NewAuditLogger() *AuditLogger {
	return &AuditLogger{}
}

type AuditInput struct {
	TenantID   uuid.UUID
	ActorID    uuid.UUID
	Action     string
	SubjectRef uuid.UUID
	Detail     map[string]any
}

// Append inserts one audit row inside the caller's transaction, chaining on
// the tenant's previous record. Caller MUST hold the row lock via FOR UPDATE
// (performed inside this function).
func (a *AuditLogger) Append(ctx context.Context, tx pgx.Tx, in AuditInput) (uuid.UUID, error) {
	detail, err := json.Marshal(in.Detail)
	if err != nil {
		return uuid.Nil, fmt.Errorf("detail marshal: %w", err)
	}

	var prevHash string
	var prevSeq int64
	err = tx.QueryRow(ctx, `
		SELECT record_hash, seq FROM audit_logs
		 WHERE tenant_id = $1
		 ORDER BY seq DESC LIMIT 1
		 FOR UPDATE`, in.TenantID).Scan(&prevHash, &prevSeq)
	if err != nil && err != pgx.ErrNoRows {
		return uuid.Nil, fmt.Errorf("prev lookup: %w", err)
	}
	if err == pgx.ErrNoRows {
		prevHash = AuditGenesisHash
		prevSeq = 0
	}

	seq := prevSeq + 1
	recorded := time.Now().UTC()
	auditID := uuid.New()

	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%d|%s|%s|%s|%s",
		in.TenantID.String(), prevHash, in.Action, seq,
		recorded.Format(time.RFC3339Nano), uuidOrEmpty(in.ActorID),
		uuidOrEmpty(in.SubjectRef), string(detail))
	recordHash := hex.EncodeToString(h.Sum(nil))

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs
			(audit_id, tenant_id, seq, recorded_at, actor_id, action, subject_ref, prev_hash, record_hash, detail)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		auditID, in.TenantID, seq, recorded, nullable(in.ActorID), in.Action,
		nullable(in.SubjectRef), prevHash, recordHash, detail)
	if err != nil {
		return uuid.Nil, fmt.Errorf("audit insert: %w", err)
	}
	return auditID, nil
}

func nullable(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}

func uuidOrEmpty(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

package writer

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

const genesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

type AuditChain struct{}

func (a *AuditChain) Write(ctx context.Context, tx pgx.Tx, tenantID, eventID, channel string, payload json.RawMessage) error {
	var tid uuid.UUID
	if err := parseUUID(tenantID, &tid); err != nil {
		return nil
	}

	var prevHash string
	var prevSeq int64
	err := tx.QueryRow(ctx, `
		SELECT record_hash, seq FROM audit_logs
		 WHERE tenant_id = $1 ORDER BY seq DESC LIMIT 1
		 FOR UPDATE`, tid).Scan(&prevHash, &prevSeq)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("audit: prev lookup: %w", err)
	}
	if err == pgx.ErrNoRows {
		prevHash = genesisHash
		prevSeq = 0
	}

	seq := prevSeq + 1
	recorded := time.Now().UTC()
	action := "event." + channel

	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%d|%s||%s|%s",
		tid.String(), prevHash, action, seq,
		recorded.Format(time.RFC3339Nano), eventID, string(payload))
	recordHash := hex.EncodeToString(h.Sum(nil))

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs
			(audit_id, tenant_id, seq, recorded_at, actor_id, action, subject_ref, prev_hash, record_hash, detail)
		VALUES ($1,$2,$3,$4,NULL,$5,$6,$7,$8,$9)`,
		uuid.New(), tid, seq, recorded, action, eventID, prevHash, recordHash, payload)
	return err
}

func parseUUID(s string, dst *uuid.UUID) error {
	id, err := uuid.Parse(s)
	if err != nil {
		return err
	}
	*dst = id
	return nil
}

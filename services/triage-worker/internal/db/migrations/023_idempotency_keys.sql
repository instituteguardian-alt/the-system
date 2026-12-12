-- 023_idempotency_keys.sql
-- Batch idempotency (I2, ADR-2). Keys are tenant-scoped.

BEGIN;

CREATE TABLE IF NOT EXISTS idempotency_keys (
    tenant_id    UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    key          TEXT         NOT NULL,
    batch_id     UUID         NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ  NOT NULL,
    PRIMARY KEY (tenant_id, key)
);

CREATE INDEX IF NOT EXISTS idempotency_keys_expires_idx
    ON idempotency_keys (expires_at);

COMMIT;

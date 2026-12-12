BEGIN;

CREATE TABLE IF NOT EXISTS policies (
    id             UUID         PRIMARY KEY,
    tenant_id      UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    version        BIGINT       NOT NULL,
    body           JSONB        NOT NULL,
    signature_b64  TEXT         NOT NULL,
    issued_by      UUID         NOT NULL,
    issued_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT policies_version_pos CHECK (version >= 1),
    UNIQUE (tenant_id, version)
);

CREATE TABLE IF NOT EXISTS audit_logs (
    audit_id    UUID         PRIMARY KEY,
    tenant_id   UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    seq         BIGINT       NOT NULL,
    recorded_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    actor_id    UUID,
    action      TEXT         NOT NULL,
    subject_ref UUID,
    prev_hash   TEXT         NOT NULL,
    record_hash TEXT         NOT NULL,
    detail      JSONB        NOT NULL DEFAULT '{}'::jsonb,
    CONSTRAINT audit_seq_pos CHECK (seq >= 1),
    CONSTRAINT audit_prev_hash_sha CHECK (prev_hash ~ '^[0-9a-f]{64}$'),
    CONSTRAINT audit_record_hash_sha CHECK (record_hash ~ '^[0-9a-f]{64}$'),
    UNIQUE (tenant_id, seq)
);

CREATE INDEX IF NOT EXISTS audit_tenant_seq_idx ON audit_logs (tenant_id, seq);

COMMIT;

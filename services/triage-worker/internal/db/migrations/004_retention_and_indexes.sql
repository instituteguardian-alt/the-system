BEGIN;

CREATE TABLE IF NOT EXISTS event_store (
    event_id   UUID         PRIMARY KEY,
    tenant_id  UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    channel    TEXT         NOT NULL,
    payload    JSONB        NOT NULL,
    stored_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS event_store_tenant_stored_idx
    ON event_store (tenant_id, stored_at DESC);

CREATE TABLE IF NOT EXISTS artifacts (
    artifact_id     UUID         PRIMARY KEY,
    tenant_id       UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id     UUID         NOT NULL,
    object_key      TEXT         NOT NULL,
    size_bytes      BIGINT       NOT NULL,
    checksum_sha256 TEXT         NOT NULL,
    content_type    TEXT         NOT NULL DEFAULT 'application/octet-stream',
    uploaded_by     UUID         NOT NULL,
    uploaded_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    state           TEXT         NOT NULL DEFAULT 'active',
    deleted_at      TIMESTAMPTZ,
    CONSTRAINT artifacts_state_valid CHECK (state IN ('active','deleted','quarantined')),
    CONSTRAINT artifacts_size_nonneg CHECK (size_bytes >= 0)
);

CREATE INDEX IF NOT EXISTS artifacts_tenant_idx ON artifacts (tenant_id, uploaded_at DESC);

COMMIT;

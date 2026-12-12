-- 024_tenant_keys.sql
-- Per-tenant data encryption keys (I12, ADR-4).

BEGIN;

CREATE TABLE IF NOT EXISTS tenant_keys (
    tenant_id    UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    key_id       TEXT         NOT NULL,
    material     BYTEA        NOT NULL,
    active       BOOLEAN      NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, key_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS tenant_keys_one_active
    ON tenant_keys (tenant_id)
    WHERE active = true;

COMMIT;

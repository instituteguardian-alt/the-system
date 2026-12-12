BEGIN;

CREATE TABLE IF NOT EXISTS tenants (
    id          UUID         PRIMARY KEY,
    name        TEXT         NOT NULL,
    status      TEXT         NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT tenants_status_valid CHECK (status IN ('active','suspended','offboarded','deleted'))
);

CREATE TABLE IF NOT EXISTS endpoints (
    id              UUID         PRIMARY KEY,
    tenant_id       UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    status          TEXT         NOT NULL DEFAULT 'provisioned',
    epoch           BIGINT       NOT NULL DEFAULT 0,
    policy_version  BIGINT       NOT NULL DEFAULT 0,
    last_client_seq BIGINT       NOT NULL DEFAULT 0,
    device_model    TEXT         NOT NULL DEFAULT '',
    os_version      TEXT         NOT NULL DEFAULT '',
    public_key_b64  TEXT         NOT NULL DEFAULT '',
    enrolled_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    offboarded_at   TIMESTAMPTZ,
    CONSTRAINT endpoints_status_valid CHECK (status IN (
        'provisioned','enrolled','active','low_power_standby','suspended','offboarded'
    )),
    CONSTRAINT endpoints_epoch_nonneg CHECK (epoch >= 0),
    CONSTRAINT endpoints_client_seq_nonneg CHECK (last_client_seq >= 0)
);

CREATE INDEX IF NOT EXISTS endpoints_tenant_idx ON endpoints (tenant_id);
CREATE INDEX IF NOT EXISTS endpoints_status_idx ON endpoints (tenant_id, status);

COMMIT;

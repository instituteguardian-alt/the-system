-- 016_mesh_pivots.sql
-- Local mesh pivot graph (D7).

BEGIN;

CREATE TABLE IF NOT EXISTS mesh_pivots (
    pivot_id           UUID         PRIMARY KEY,
    tenant_id          UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    source_endpoint_id UUID         NOT NULL,
    target_endpoint_id UUID         NOT NULL,
    transport          TEXT         NOT NULL,
    observed_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT mesh_transport_valid CHECK (transport IN ('ble','uwb','wifi','peer','usb')),
    CONSTRAINT mesh_no_self_pivot CHECK (source_endpoint_id <> target_endpoint_id)
);

CREATE INDEX IF NOT EXISTS mesh_pivots_source_idx
    ON mesh_pivots (tenant_id, source_endpoint_id, observed_at DESC);

CREATE INDEX IF NOT EXISTS mesh_pivots_target_idx
    ON mesh_pivots (tenant_id, target_endpoint_id, observed_at DESC);

COMMIT;

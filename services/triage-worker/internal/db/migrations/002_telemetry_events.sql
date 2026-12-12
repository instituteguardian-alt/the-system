BEGIN;

CREATE TABLE IF NOT EXISTS telemetry_events (
    event_id        UUID         PRIMARY KEY,
    tenant_id       UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id     UUID         NOT NULL,
    channel         TEXT         NOT NULL,
    schema_version  INTEGER      NOT NULL,
    captured_at     TIMESTAMPTZ  NOT NULL,
    ingested_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    client_seq      BIGINT       NOT NULL DEFAULT 0,
    actor_id        UUID,
    payload         JSONB        NOT NULL,
    artifact_refs   UUID[]       NOT NULL DEFAULT '{}',
    batch_id        UUID,
    CONSTRAINT telemetry_channel_valid CHECK (channel IN (
        'session','sensor','input','storage','state','firmware'
    )),
    CONSTRAINT telemetry_schema_version_pos CHECK (schema_version >= 1)
);

CREATE INDEX IF NOT EXISTS telemetry_tenant_ingested_idx
    ON telemetry_events (tenant_id, ingested_at DESC);
CREATE INDEX IF NOT EXISTS telemetry_endpoint_ingested_idx
    ON telemetry_events (tenant_id, endpoint_id, ingested_at DESC);

COMMIT;

BEGIN;

CREATE TABLE IF NOT EXISTS c2_feedback (
    feedback_id    UUID         PRIMARY KEY,
    tenant_id      UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id    UUID         NOT NULL,
    intent_id      UUID         NOT NULL,
    taxonomy       TEXT         NOT NULL,
    stage          TEXT         NOT NULL,
    failure_code   BIGINT       NOT NULL DEFAULT 0,
    failure_reason TEXT         NOT NULL DEFAULT '',
    detail         JSONB        NOT NULL DEFAULT '{}'::jsonb,
    recorded_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS c2_feedback_tenant_idx
    ON c2_feedback (tenant_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS c2_feedback_taxonomy_idx
    ON c2_feedback (tenant_id, taxonomy, recorded_at DESC);

COMMIT;

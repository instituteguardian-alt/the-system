-- 021_budget_usage.sql
-- Server-side budget backstop (I20).

BEGIN;

CREATE TABLE IF NOT EXISTS budget_usage (
    usage_id       UUID         PRIMARY KEY,
    tenant_id      UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id    UUID         NOT NULL,
    bytes_used     BIGINT       NOT NULL DEFAULT 0,
    events_used    BIGINT       NOT NULL DEFAULT 0,
    window_start   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS budget_usage_window_idx
    ON budget_usage (tenant_id, endpoint_id, window_start DESC);

COMMIT;

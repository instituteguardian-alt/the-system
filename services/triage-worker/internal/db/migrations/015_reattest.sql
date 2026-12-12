-- 015_reattest.sql
-- Re-attestation requests are recorded so a failed attestation can be
-- correlated to the firmware_state row that preceded it.

BEGIN;

CREATE TABLE IF NOT EXISTS reattest_requests (
    request_id     UUID         PRIMARY KEY,
    tenant_id      UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id    UUID         NOT NULL,
    requested_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    completed_at   TIMESTAMPTZ,
    result         TEXT,
    CONSTRAINT reattest_result_valid CHECK (result IS NULL OR result IN ('ok','failed','quarantined'))
);

CREATE INDEX IF NOT EXISTS reattest_requests_endpoint_idx
    ON reattest_requests (tenant_id, endpoint_id, requested_at DESC);

COMMIT;

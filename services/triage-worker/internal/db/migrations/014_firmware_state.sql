-- 014_firmware_state.sql
-- Per-endpoint firmware attestation history (D5, ADR-10). Append-only.

BEGIN;

CREATE TABLE IF NOT EXISTS firmware_state (
    state_id      UUID         PRIMARY KEY,
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id   UUID         NOT NULL,
    target        TEXT         NOT NULL,
    transition    TEXT         NOT NULL,
    result        TEXT         NOT NULL,
    observed_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT firmware_state_target_valid CHECK (target IN ('T1_QUALCOMM','T2_MEDIATEK','T3_EXYNOS')),
    CONSTRAINT firmware_state_transition_valid CHECK (transition IN (
        'firmware_attest','provisioned','enrolled','rotation_applied','reattest_ok','reattest_failed'
    )),
    CONSTRAINT firmware_state_result_valid CHECK (result IN ('ok','failed','quarantined'))
);

CREATE INDEX IF NOT EXISTS firmware_state_endpoint_idx
    ON firmware_state (tenant_id, endpoint_id, observed_at DESC);

CREATE INDEX IF NOT EXISTS firmware_state_target_idx
    ON firmware_state (target, result);

COMMIT;

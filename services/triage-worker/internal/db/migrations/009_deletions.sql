BEGIN;

CREATE TABLE IF NOT EXISTS deletions (
    deletion_id   UUID         PRIMARY KEY,
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    subject_ref   UUID         NOT NULL,
    event_id      UUID         NOT NULL,
    requested_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    applied_at    TIMESTAMPTZ,
    state         TEXT         NOT NULL DEFAULT 'pending',
    CONSTRAINT deletions_state_valid CHECK (state IN ('pending','hold','applied','blocked_by_hold'))
);

CREATE INDEX IF NOT EXISTS deletions_tenant_idx ON deletions (tenant_id, requested_at DESC);

COMMIT;

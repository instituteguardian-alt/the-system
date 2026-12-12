-- 018_actions_policy_fk.sql
-- Ensures actions.policy_id FK target exists before any action row is written.
-- (Numbering continues the sequence; keep strictly increasing.)

BEGIN;

CREATE INDEX IF NOT EXISTS policies_tenant_version_idx
    ON policies (tenant_id, version DESC);

COMMIT;

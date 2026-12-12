-- 017_actions.sql
-- Action authorization trail (D8). Every action is auditable.

BEGIN;

CREATE TABLE IF NOT EXISTS actions (
    action_id    UUID         PRIMARY KEY,
    tenant_id    UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id  UUID         NOT NULL,
    actor_id     UUID         NOT NULL,
    policy_id    UUID         NOT NULL REFERENCES policies(id) ON DELETE RESTRICT,
    kind         TEXT         NOT NULL,
    payload      JSONB        NOT NULL DEFAULT '{}'::jsonb,
    state        TEXT         NOT NULL DEFAULT 'authorized',
    recorded_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT actions_kind_valid CHECK (kind IN (
        'action_message_mutate','action_file_inject','action_trigger_send'
    )),
    CONSTRAINT actions_state_valid CHECK (state IN ('authorized','applied','failed','denied'))
);

CREATE INDEX IF NOT EXISTS actions_tenant_idx
    ON actions (tenant_id, recorded_at DESC);

CREATE INDEX IF NOT EXISTS actions_endpoint_idx
    ON actions (tenant_id, endpoint_id, recorded_at DESC);

COMMIT;

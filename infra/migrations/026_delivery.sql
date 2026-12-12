BEGIN;

CREATE TABLE IF NOT EXISTS delivery_intents (
    intent_id     UUID         PRIMARY KEY,
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id   UUID         NOT NULL,
    actor_id      UUID         NOT NULL,
    state         TEXT         NOT NULL DEFAULT 'planned',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT delivery_intents_state_valid CHECK (state IN (
        'planned','dispatched','exploit_running','succeeded','failed','cancelled'
    ))
);

CREATE INDEX IF NOT EXISTS delivery_intents_tenant_idx
    ON delivery_intents (tenant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS delivery_attempts (
    attempt_id    UUID         PRIMARY KEY,
    intent_id     UUID         NOT NULL REFERENCES delivery_intents(intent_id) ON DELETE CASCADE,
    vector_kind   TEXT         NOT NULL,
    vector_url    TEXT         NOT NULL DEFAULT '',
    outcome       TEXT         NOT NULL,
    detail        TEXT         NOT NULL DEFAULT '',
    recorded_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT delivery_attempts_outcome_valid CHECK (outcome IN (
        'success','failed','unsupported','cancelled'
    ))
);

CREATE INDEX IF NOT EXISTS delivery_attempts_intent_idx
    ON delivery_attempts (intent_id, recorded_at DESC);

COMMIT;

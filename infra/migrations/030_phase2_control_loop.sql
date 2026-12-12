BEGIN;

-- Phase 2: Close the control loop — feedback consumption, policies, vector health, reliability.

-- Extend c2_feedback so the planner can mark consumption.
ALTER TABLE c2_feedback
    ADD COLUMN IF NOT EXISTS consumed_by_planner BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS consumed_at         TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS chain_id            UUID;

CREATE INDEX IF NOT EXISTS c2_feedback_unconsumed_idx
    ON c2_feedback (tenant_id, recorded_at DESC)
    WHERE consumed_by_planner = false;

-- Chain selection policy (audited writes only from planner-console)
CREATE TABLE IF NOT EXISTS chain_selection_policy (
    policy_id     UUID         PRIMARY KEY,
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    version       BIGINT       NOT NULL,
    body          JSONB        NOT NULL,  -- e.g. {"preferred_chains": [...], "min_reliability": 0.4, "exclude_vectors": []}
    issued_by     UUID         NOT NULL,
    issued_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT csp_version_pos CHECK (version >= 1),
    UNIQUE (tenant_id, version)
);

CREATE INDEX IF NOT EXISTS chain_selection_policy_tenant_idx
    ON chain_selection_policy (tenant_id, version DESC);

-- Vector health control (toggle availability)
CREATE TABLE IF NOT EXISTS vector_health (
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    vector_kind   TEXT         NOT NULL,
    enabled       BOOLEAN      NOT NULL DEFAULT true,
    success_rate  DOUBLE PRECISION NOT NULL DEFAULT 1.0,
    last_updated  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by    UUID,
    PRIMARY KEY (tenant_id, vector_kind)
);

-- Chain reliability scores updated from probe/feedback outcomes
CREATE TABLE IF NOT EXISTS chain_reliability (
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    chain_id      UUID         NOT NULL,
    successes     BIGINT       NOT NULL DEFAULT 0,
    failures      BIGINT       NOT NULL DEFAULT 0,
    score         DOUBLE PRECISION NOT NULL DEFAULT 0.5,
    last_outcome  TEXT,
    last_updated  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, chain_id)
);

COMMIT;

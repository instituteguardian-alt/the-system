BEGIN;

CREATE TABLE IF NOT EXISTS deadman_policies (
    tenant_id       UUID         PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    ttl_secs        BIGINT       NOT NULL DEFAULT 5184000, -- 60 days
    wipe_on_expiry  BOOLEAN      NOT NULL DEFAULT true,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT deadman_ttl_range CHECK (ttl_secs BETWEEN 60 AND 31536000)
);

COMMIT;
-- 4. Agent: fetch the deadman TTL from the server

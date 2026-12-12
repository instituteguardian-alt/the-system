-- 020_relay_leases.sql
-- Relay leases (ADR-5, I13).
-- Note: PostgreSQL partial indexes cannot use now() (not IMMUTABLE).
-- Uniqueness of the "active" lease is enforced in application logic /
-- via a partial index on a stable status column if added later.

BEGIN;

CREATE TABLE IF NOT EXISTS relay_leases (
    lease_id     UUID         PRIMARY KEY,
    tenant_id    UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id  UUID         NOT NULL,
    holder_id    UUID         NOT NULL,
    expires_at   TIMESTAMPTZ  NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS relay_leases_endpoint_idx
    ON relay_leases (tenant_id, endpoint_id, expires_at DESC);

-- Index to support "find non-expired leases" queries without a non-immutable predicate.
CREATE INDEX IF NOT EXISTS relay_leases_active_lookup
    ON relay_leases (tenant_id, endpoint_id, expires_at)
    WHERE expires_at IS NOT NULL;

COMMIT;

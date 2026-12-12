BEGIN;

CREATE TABLE IF NOT EXISTS outbox (
    outbox_id     UUID         PRIMARY KEY,
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    channel       TEXT         NOT NULL,
    event_id      UUID         NOT NULL,
    payload       JSONB        NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    published_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS outbox_unpublished_idx
    ON outbox (created_at) WHERE published_at IS NULL;
CREATE INDEX IF NOT EXISTS outbox_tenant_idx
    ON outbox (tenant_id, created_at DESC);

COMMIT;

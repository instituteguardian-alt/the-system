-- 022_provisioning_events.sql
-- Provisioning events (D1).

BEGIN;

CREATE TABLE IF NOT EXISTS provisioning_events (
    event_id      UUID         PRIMARY KEY,
    tenant_id     UUID         NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    endpoint_id   UUID         NOT NULL,
    channel       TEXT         NOT NULL,
    purpose       TEXT         NOT NULL,
    recorded_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT provisioning_channel_valid CHECK (channel IN ('fcm','apns','relay','baseband')),
    CONSTRAINT provisioning_purpose_valid CHECK (purpose IN ('enrollment','rotation','reattest'))
);

CREATE INDEX IF NOT EXISTS provisioning_events_endpoint_idx
    ON provisioning_events (tenant_id, endpoint_id, recorded_at DESC);

COMMIT;

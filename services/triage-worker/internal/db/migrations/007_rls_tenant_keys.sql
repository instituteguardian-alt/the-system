BEGIN;

ALTER TABLE tenants               ENABLE ROW LEVEL SECURITY;
ALTER TABLE endpoints             ENABLE ROW LEVEL SECURITY;
ALTER TABLE telemetry_events      ENABLE ROW LEVEL SECURITY;
ALTER TABLE policies              ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs            ENABLE ROW LEVEL SECURITY;
ALTER TABLE event_store           ENABLE ROW LEVEL SECURITY;
ALTER TABLE artifacts             ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox                ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation_endpoints ON endpoints;
CREATE POLICY tenant_isolation_endpoints ON endpoints
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid);

DROP POLICY IF EXISTS tenant_isolation_telemetry ON telemetry_events;
CREATE POLICY tenant_isolation_telemetry ON telemetry_events
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid);

DROP POLICY IF EXISTS tenant_isolation_policies ON policies;
CREATE POLICY tenant_isolation_policies ON policies
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid);

DROP POLICY IF EXISTS tenant_isolation_audit ON audit_logs;
CREATE POLICY tenant_isolation_audit ON audit_logs
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid);

DROP POLICY IF EXISTS tenant_isolation_event_store ON event_store;
CREATE POLICY tenant_isolation_event_store ON event_store
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid);

DROP POLICY IF EXISTS tenant_isolation_artifacts ON artifacts;
CREATE POLICY tenant_isolation_artifacts ON artifacts
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid);

DROP POLICY IF EXISTS tenant_isolation_outbox ON outbox;
CREATE POLICY tenant_isolation_outbox ON outbox
    USING (tenant_id = current_setting('app.tenant_id', true)::uuid);

COMMIT;

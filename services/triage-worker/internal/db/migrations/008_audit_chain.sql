BEGIN;

CREATE OR REPLACE FUNCTION audit_logs_no_update() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'UPDATE' OR TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'audit_logs is append-only (I5)';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS audit_logs_no_update_trg ON audit_logs;
CREATE TRIGGER audit_logs_no_update_trg
    BEFORE UPDATE OR DELETE ON audit_logs
    FOR EACH ROW EXECUTE FUNCTION audit_logs_no_update();

COMMIT;

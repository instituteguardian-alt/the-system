BEGIN;

CREATE TABLE IF NOT EXISTS schema_versions (
    version        BIGINT       PRIMARY KEY,
    name           TEXT         NOT NULL,
    checksum       TEXT         NOT NULL,
    applied_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    applied_by     TEXT         NOT NULL DEFAULT current_user,
    execution_ms   INTEGER      NOT NULL,
    CONSTRAINT schema_versions_version_positive CHECK (version > 0),
    CONSTRAINT schema_versions_checksum_sha256 CHECK (checksum ~ '^[0-9a-f]{64}$')
);

CREATE INDEX IF NOT EXISTS schema_versions_applied_at_idx
    ON schema_versions (applied_at DESC);

CREATE OR REPLACE FUNCTION schema_versions_enforce_monotonic() RETURNS trigger AS $$
DECLARE
    max_version BIGINT;
BEGIN
    SELECT COALESCE(MAX(version), 0) INTO max_version FROM schema_versions;
    IF NEW.version <= max_version AND NOT EXISTS (
        SELECT 1 FROM schema_versions WHERE version = NEW.version
    ) THEN
        RAISE EXCEPTION 'migration version % is not greater than current max %',
            NEW.version, max_version;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS schema_versions_monotonic_trg ON schema_versions;
CREATE TRIGGER schema_versions_monotonic_trg
    BEFORE INSERT ON schema_versions
    FOR EACH ROW EXECUTE FUNCTION schema_versions_enforce_monotonic();

CREATE OR REPLACE VIEW schema_versions_current AS
SELECT
    COALESCE(MAX(version), 0) AS current_version,
    COUNT(*)                  AS applied_count,
    MAX(applied_at)           AS last_applied_at
FROM schema_versions;

COMMIT;

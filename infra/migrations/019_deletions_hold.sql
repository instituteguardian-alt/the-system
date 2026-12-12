-- 019_deletions_hold.sql
-- Legal hold support for ADR-7.

BEGIN;

ALTER TABLE deletions
    ADD COLUMN IF NOT EXISTS state TEXT NOT NULL DEFAULT 'pending';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'deletions_state_valid'
    ) THEN
        ALTER TABLE deletions
            ADD CONSTRAINT deletions_state_valid
            CHECK (state IN ('pending','hold','applied','blocked_by_hold'));
    END IF;
END $$;

COMMIT;

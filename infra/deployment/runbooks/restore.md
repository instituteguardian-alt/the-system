# Runbook: Restore from backup

## Trigger
Data loss, corruption, or a failed migration in production.

## Preconditions
- Latest base backup and WAL archive are available.
- `pg_restore` and `psql` on the operator host.

## Steps
1. Announce incident in `#incidents` and freeze deploys.
2. Provision a fresh target Postgres (or a scratch cluster for validation).
3. Restore base backup:
   `pg_restore -d "$TARGET_DSN" /backups/base/latest.dump`
4. Replay WAL up to the recovery target:
   `recovery_target_time = '<T-1 minute before incident>'`
5. Verify:
   - `SELECT current_version, applied_count FROM schema_versions_current;`
   - `GET /v1/audit/verify` returns `verified: true`
   - Spot-check `SELECT COUNT(*) FROM endpoints;`
6. Point `DATABASE_URL` at the restored instance and restart ingestion-api
   and triage-worker.
7. Watch `ingestion-api` 5xx rate and `triage-worker` outbox depth for 30 min.

## Verification
- `/healthz` returns 200 on all replicas.
- `outbox` unpublished count returns to near zero within 5 min.
- `audit_logs` chain verifies.

## Rollback
If restored data is wrong, repeat with an earlier recovery target.

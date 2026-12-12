# Runbook: Incident response

## Severity levels
- **SEV1:** Data loss, audit chain broken, tenant isolation breach.
- **SEV2:** Ingestion down, dashboard down, > 5% error rate.
- **SEV3:** Degraded performance, single endpoint failures.

## Steps (all severities)
1. Acknowledge in `#incidents`; assign incident commander.
2. Open an incident doc; paste this runbook link.
3. Freeze deploys.
4. Triage:
   - `kubectl get pods -n myapp`
   - `kubectl logs -n myapp deploy/ingestion-api --tail=200`
   - `SELECT current_version FROM schema_versions_current;`
   - Check `/healthz` on all replicas.
5. Preserve evidence:
   - Snapshot the DB before any mutation.
   - Capture `audit_logs` verify output.
6. Fix or roll back (see `rollback.md` / `restore.md`).
7. Postmortem within 48h: timeline, root cause, action items, invariant impact.

## SEV1 additions
- Page security on-call.
- Notify legal/compliance per data-breach policy.
- Rotate any potentially compromised keys immediately.

# Runbook: Rollback N → N-1

## Trigger
A release is causing errors or violating invariants in production.

## Preconditions
- Previous image tags are known (recorded at deploy time).
- Schema is backward compatible (expand/contract; no column drops).

## Steps
1. Announce incident, freeze new deploys.
2. Roll back images:
   `kubectl -n myapp rollout undo deploy/ingestion-api`
   `kubectl -n myapp rollout undo deploy/triage-worker`
   `kubectl -n myapp rollout undo deploy/dashboard`
3. Do NOT roll back migrations. Expand/contract means N-1 code runs against
   N schema.
4. Verify old pods are Ready and `/healthz` is 200.
5. Watch error rate and outbox depth for 15 min.
6. If errors persist, escalate to full restore (see `restore.md`).

## Verification
- Old version reports in `/healthz` metadata.
- No new schema errors in logs.
- Invariant test suite passes against the live schema.

## Rollback of the rollback
Re-deploy the N image once the bug is fixed.

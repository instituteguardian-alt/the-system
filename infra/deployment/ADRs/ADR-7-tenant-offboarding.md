# ADR-7: Tenant offboarding

**Status:** Accepted (default)
**Blocks:** Phase 6.5
**Invariants:** I15, I19

## Context
When a tenant is offboarded, their data must be deleted, but the audit record
of the deletion must survive for compliance.

## Decision
- Offboarding is a **two-phase** operation:
  1. `status = 'offboarded'`: all API access is refused (I19 middleware).
     Telemetry ingestion stops; queued outbox items are drained, not dropped.
  2. After a 30-day cooling-off period (configurable), a background job
     deletes tenant data:
       - `telemetry_events`, `event_store`, `artifacts`, `mesh_pivots`,
         `budget_usage`, `tenant_keys`, `provisioning_events`, `policies`,
         `endpoints`, `deletions` (data, not audit)
       - The `tenants` row is retained (marked `status='deleted'`) to keep FK
         integrity for the audit chain.
  3. The `audit_logs` chain is **retained forever** per ADR-6.
- Legal hold: a row in `deletions` with `state = 'hold'` blocks the delete job
  for that subject until cleared.

## Consequences
- Recovery within 30 days is possible (nothing deleted yet).
- After deletion, only the audit trail remains.
- Deletion is audited (`deletion_requested`, `deletion_applied`,
  `deletion_blocked_by_hold`).

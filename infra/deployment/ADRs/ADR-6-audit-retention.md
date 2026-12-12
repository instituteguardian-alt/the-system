# ADR-6: Audit retention

**Status:** Accepted (default)
**Blocks:** Phase 4.3
**Invariants:** I5

## Context
Audit records must be tamper-evident and retained long enough to satisfy
compliance and forensics.

## Decision
- Audit records **never expire** by default.
- Each record is hashed with its predecessor (`prev_hash` → `record_hash`) and
  chained per tenant. Verification is a full chain scan (`/v1/audit/verify`).
- Storage is PostgreSQL with WORM semantics enforced at the application layer;
  no UPDATE or DELETE is permitted on `audit_logs` after insert (enforced by
  trigger).
- Legal hold (ADR-7) can pin specific records beyond normal retention; since
  retention is "never", hold only affects deletion windows for related data,
  not the audit record itself.

## Consequences
- Audit volume grows unbounded; this is a hard cost, accepted deliberately.
- Cold storage tiering (S3 Glacier) is an operations concern, not a schema
  change.
- Any migration that rewrites `audit_logs` must be rejected in review.

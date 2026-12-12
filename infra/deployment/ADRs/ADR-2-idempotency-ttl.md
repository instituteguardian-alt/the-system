# ADR-2: Idempotency TTL

**Status:** Accepted (default)
**Blocks:** Phase 1.1
**Invariants:** I2

## Context
Clients retry batches on network flap. The server must not double-ingest and
must not reject legitimate retries. A TTL balances memory/table growth against
replay protection.

## Decision
- **Batch-level idempotency:** 7 days. Batch IDs are random UUIDs, never
  reused; 7 days covers realistic retry windows including long offline periods.
- **Event-level idempotency:** 30 days. Events are keyed by `event_id` and
  deduped via `ON CONFLICT (event_id) DO NOTHING`. 30 days covers the retention
  of hot event storage and lets forensic replay be safe.

## Consequences
- Idempotency table must be pruned by a background job (triage-worker
  `OutboxConsumer` plus a dedicated `idempotency_evict` job).
- Clients that retry after 7 days will re-ingest; the event-level dedupe still
  prevents duplicate rows for 30 days.
- Changing the TTL requires a migration that rewrites `expires_at`; do not
  edit in place.

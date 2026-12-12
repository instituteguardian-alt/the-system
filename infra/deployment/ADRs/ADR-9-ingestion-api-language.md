# ADR-9: Ingestion API language

**Status:** Accepted (default)
**Blocks:** Phase 1.1
**Invariants:** —

## Context
The ingestion API is a small, high-throughput HTTP service that must integrate
cleanly with the Postgres outbox pattern and the Rust agent core.

## Decision
Use **Go** (1.23+).

Rationale:
- Boring, fast enough, easy to deploy as a single static binary.
- `pgx` is the most mature Postgres client in any language; transactional
  outbox patterns work well.
- The team has more Go depth than Rust for HTTP/service code.

## Consequences
- The agent core stays in Rust (performance + no GC for the
  state-machine-critical path).
- Schema types are generated into both languages from `shared-schemas`, so
  language choice per service does not create a type-skew risk.
- If we ever need Rust in the ingestion path, the shared schemas make the
  port mechanical.

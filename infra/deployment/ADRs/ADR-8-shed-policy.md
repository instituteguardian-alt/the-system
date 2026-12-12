# ADR-8: Shed thresholds

**Status:** Accepted (default)
**Blocks:** Phase 5.1
**Invariants:** I3

## Context
Under backpressure the endpoint must shed some records to keep flowing. Which
records to shed, and at what pressure, must be a policy decision, not an
implicit one.

## Decision
Per-priority thresholds (percent of local queue capacity at which shedding of
that priority begins):

| Priority  | Threshold | Never shed |
|-----------|-----------|------------|
| critical  | 100% (never) | ✓ |
| high      | 80%       |            |
| normal    | 60%       |            |
| low       | 40%       |            |

Shedding a priority also sheds all lower priorities at the same pressure.
Critical is never shed; if the queue is full of critical records, the queue
rejects new records (`QueueError::Full`) and the caller must surface that.

## Consequences
- `LocalQueue::enqueue` and `shed_for_priority` implement this exactly; the
  values come from `PolicyConfig.shed`, so a tenant can tune them.
- The server has a separate budget backstop (I20) so a misconfigured client
  cannot consume unbounded server resources.

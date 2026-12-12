# ADR-5: Relay trust and failover

**Status:** Accepted (default)
**Blocks:** Phase 6.1
**Invariants:** I13

## Context
The agent may connect through a relay (corporate proxy, ISP middlebox, or
peer mesh). The server must not require end-to-end trust in the relay, but
must be able to detect and route around a hostile relay.

## Decision
- Relays are **blind forwarders**: they see ciphertext and endpoints, never
  plaintext payloads.
- Relay trust is bounded by a **lease**: `relay_leases` table, one active
  lease per endpoint, `holder_id` is the relay, `expires_at` ≤ 60 seconds.
- Failover is **epoch-based**: if the current relay stops refreshing its
  lease for 2× TTL, any relay can claim the endpoint. Claims are monotonic
  on `epoch`; stale claims are rejected by the endpoints table guard.

## Consequences
- Relay compromise leaks metadata (who talks to whom, when, how much) but not
  content.
- A malicious relay can delay but not alter; delays are detected by client
  retry and surfaced as `Rejected` or `RateLimited`.
- Blind-forwarder mode requires endpoints to do their own authentication; the
  relay never validates payloads.

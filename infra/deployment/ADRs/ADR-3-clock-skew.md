# ADR-3: Clock-skew threshold

**Status:** Accepted (default)
**Blocks:** Phase 1.3
**Invariants:** I8

## Context
`captured_at` is client-claimed and untrusted. The server assigns `ingested_at`
and uses it for all ordering. A wildly future-dated `captured_at` would either
be rejected (noisy) or accepted and confuse dashboards (bad).

## Decision
- Reject any batch item whose `captured_at` is more than **5 minutes** in the
  future relative to server `ingested_at`. Return 400 with reason "clock skew".
- Do not reject past-skewed values; they are clamped by the retention job at
  365 days.
- The tolerance is a config knob (`MaxSkew` in `TelemetryHandler`) but the
  default is 5 minutes.

## Consequences
- Devices with badly-set clocks fail ingestion until NTP resolves; this is
  visible in the rejection reason and is actionable.
- Ordering is always by `ingested_at`, so a late-arriving but correctly-timed
  event still sorts correctly.

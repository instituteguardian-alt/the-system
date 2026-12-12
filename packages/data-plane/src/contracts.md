# Data Plane Contracts (Phase 2)

## Metric Point

```json
{
  "name": "feedback.loop.results_arrived",
  "timestamp": "2026-12-12T09:00:00Z",
  "tenant_id": "t-123",
  "labels": {
    "source": "triage-worker",
    "channel": "c2_feedback"
  },
  "value": 1.0
}
```

## Event

```json
{
  "id": "evt-...",
  "type": "c2.feedback",
  "timestamp": "2026-12-12T09:00:00Z",
  "tenant_id": "t-123",
  "actor": "system",
  "payload": {
    "endpoint_id": "ep-...",
    "probe_status": "success",
    "chain_id": null,
    "consumed_by_planner": true
  }
}
```

## Feedback Loop Specific

The feedback_loop_view queries:

- Count of `c2.feedback` / `probe.result` events in last window (arrived)
- Count of events where `consumed_by_planner == true` (consumed)
- Lag = newest arrived timestamp − newest consumed timestamp
- Status: healthy | lagging | stalled (no consumption)

Phase 2 adds:

- `planner.decision` events emitted when a plan is created
- `vector.toggle` and `policy.update` events recorded via the audit path
- Reliability score updates driven by consumed probe/feedback outcomes

## Control-plane write contracts (audited)

### chain_selection_policy

```json
{
  "preferred_chains": ["uuid-...", "..."],
  "min_reliability": 0.3,
  "exclude_vectors": ["whatsapp"]
}
```

Written only through planner.SetChainSelectionPolicy → audit_logs.

### vector_health_control

```json
{
  "vector_kind": "http",
  "enabled": true
}
```

Written only through planner.SetVectorHealth → audit_logs.

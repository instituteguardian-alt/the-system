# data-plane (Phase 2)

Provides the metrics_store (time-series) and event_store (append-only) that Layer 6 consumes.

## Design Rules (from CONSTRAINTS.md)

- Layers 1–5 emit into these stores independently of the dashboard process.
- Dashboard query layer is read-only (except the narrow audited control surface in planner-console).
- Dashboard outage must not block emitters.

## Phase 1 + 2 Scope

- Contract definitions (schemas for metrics and events).
- Feedback-loop query contract (arrived vs consumed, lag, status).
- Control-plane write contracts for chain_selection_policy and vector_health (audited).
- Emission helper interfaces for existing services to call.
- No full production time-series backend yet (can be swapped later).

## Key Metric Families

- delivery.funnel (attempt, profiled, chain_matched, executed, implanted)
- chain.reliability (success / failure counts by chain_id)
- feedback.loop (results_arrived, results_consumed, lag)
- vector.health (reachability, success_rate)
- implant.residency (persistent, lost, reinfected)

## Key Event Types

- probe.result
- chain.execution
- chain.failure
- c2.feedback
- planner.decision
- vector.toggle
- policy.update

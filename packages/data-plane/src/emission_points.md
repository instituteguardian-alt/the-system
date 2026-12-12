# Telemetry Emission Points (Phase 4)

These are the places that emit into metrics_store / event_store.
Phase 4 wires the critical path so funnel and failure analysis are accurate.

## Layer 1 — Delivery
- services/delivery-orchestrator — intent planned / authorized / dispatched / failed
- packages/agent-delivery — vector attempt, delivery result
- metrics: `delivery.funnel.attempt`

## Layer 2 — Profiling
- packages/agent-delivery `profile_builder` / `run_probes` — probe.result events
- packages/agent-android env_detect_jni / collectors — probe.result events
- services/ingestion-api — profile accepted
- metrics: `delivery.funnel.profiled`, `delivery.funnel.chain_matched`

## Layer 3 — Chain Execution
- packages/agent-delivery orchestrator / loader / `multi_stage_chain` — chain.execution, chain.failure
- packages/agent-delivery `failure_report` — structured FailureReport (patch_mismatch, panic, detection, …)
- packages/agent-delivery `reliability_guard` — gates low-score chains
- metrics: `delivery.funnel.executed`, `chain.reliability.score`

## Layer 4 — Implant
- packages/agent-android — residency status, collection health, anti-forensics events, exfil
- metrics: `delivery.funnel.implanted`, `implant.residency.persistent`, `implant.residency.lost`

## Layer 5 — C2
- services/triage-worker — c2.feedback aggregation
- services/ingestion-api — tasking, channel health
- packages/agent-core — transport / policy decisions
- metrics: `feedback.loop.results_arrived`, `feedback.loop.results_consumed`

## Feedback Loop Critical Path (closed in Phase 2, fed by real events in Phase 4)
1. probe.result / c2.feedback / chain.failure event written (arrived)
2. planner ConsumeFeedback marks consumed_by_planner = true and updates reliability
3. feedback_loop_view shows both counters and lag

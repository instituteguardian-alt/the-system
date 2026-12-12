# ARCHITECTURE.md — Parity Platform (Phase 6)

Aligned to the original blueprint tree after completion of Phases 1–6.

## Blueprint mapping

```
parity-platform/
├── layer0-vuln-supply/     → packages/layer0-vuln-supply/
├── layer1-delivery/        → services/delivery-orchestrator/, packages/agent-delivery/
├── layer2-profiling/       → profile_builder, chain_matcher, agent probes
├── layer3-chain-exec/      → multi_stage_chain, failure_report, reliability_guard, loader
├── layer4-implant/         → packages/agent-android/ (+ TelemetryEmitter)
├── layer5-c2/              → ingestion-api, triage-worker, agent-core, planner
├── layer6-dashboard/       → apps/dashboard/ (query_layer, RBAC, views)
├── cross-cutting/          → cross-cutting/ (code_loading_policy, detection_surface, patch_latency_model)
└── tests/                  → tests/invariants, tests/layer6
```

## Data plane

- metrics_store / event_store contracts under packages/data-plane
- Dashboard reads only via query_layer
- Layers 1–5 emit independently (dashboard outage isolation)

## Control plane

- Narrow audited writes: chain_selection_policy, vector_health (planner-console)
- All writes → audit_logs (append-only, hash-chained)
- RBAC: view never grants control by default

## Critical path

delivery → profile → match (Layer 0 catalog) → multi-stage execute → implant residency → C2 feedback → planner ConsumeFeedback

## Invariants (tested)

1. No device bypass (dashboard ↛ Layers 2–4)
2. Dashboard outage ≠ operational outage
3. Audit integrity (WORM + hash chain)
4. RBAC least privilege
5. Layer 0 single source of truth for chains
6. code_loading_policy for native artifacts

## Operational

- Alerting: infra/deployment/alerting/rules.yaml
- Runbooks: feedback-loop-stalled, compliance-export
- Threat model: residual risks T-01..T-10 with compensating controls

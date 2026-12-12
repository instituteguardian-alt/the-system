# LAYER_MAP.md — Current Repo → Blueprint Layer Ownership (Phase 1)

This document maps the existing `agent-tree` layout onto the parity-platform blueprint layers. It is the source of truth for ownership during the completion program.

## Blueprint Layers

```
parity-platform/
├── layer0-vuln-supply/
├── layer1-delivery/
├── layer2-profiling/
├── layer3-chain-exec/
├── layer4-implant/
├── layer5-c2/
├── layer6-dashboard/
├── cross-cutting/
└── tests/
```

## Mapping from Current Tree

| Blueprint Layer              | Current Location(s)                                      | Status (Phase 1)      | Owner Notes |
|-----------------------------|----------------------------------------------------------|-----------------------|-------------|
| layer0-vuln-supply          | packages/research-harness/, packages/agent-delivery/exploits/ | Partial / Lab only   | Research harness + exploit templates. No structured patch-diff or primitive catalog yet. |
| layer1-delivery             | services/delivery-orchestrator/, packages/agent-delivery/, apps/dashboard delivery views | Scaffolded + partial | Orchestrator + registry + intents exist. Named vectors and full telemetry missing. |
| layer2-profiling            | packages/agent-android (env_detect_jni, collectors), services/ingestion-api | Partial / probes exist | Real env probes present. profile_builder + chain_matcher not yet first-class. |
| layer3-chain-exec           | packages/agent-delivery (loader, orchestrator, registry, mock_exploit) | Mock / contract       | Functional mock path. Real multi-stage chains deferred to Phase 4. |
| layer4-implant              | packages/agent-android/ (full agent, persistence, collectors, deadman, etc.) | Strongest partial     | Many real components; some recently wired. Residency/collection/anti-forensics still incomplete relative to blueprint. |
| layer5-c2                   | services/ingestion-api/, services/triage-worker/, packages/agent-core/, C2 feedback paths | Partial / loop open   | Ingest, policy, actions, mesh, feedback sink exist. Planner consumption still the gap. |
| layer6-dashboard            | apps/dashboard/                                          | Partial UI            | Next.js console with endpoints, delivery, policies, actions, mesh, injection, audit. Missing planner-console, most specialized views, data plane separation. |
| cross-cutting/build         | CMakeLists, Cargo.toml, Go modules, infra/deployment     | Present               | Needs explicit code_loading_policy and detection_surface later. |
| data plane (new)            | (to be introduced under services or packages)            | Phase 1 target        | metrics_store + event_store. |

## Phase 1 Concrete Additions

- `CONSTRAINTS.md` — architectural invariants
- `THREAT_MODEL.md` — initial threat model
- `LAYER_MAP.md` — this file
- Dashboard route: `/planner` (feedback_loop_view)
- Data plane contracts (metrics + events) documented and stubbed
- Telemetry emission points identified in existing services

## Future Reorganization (Optional)

Later phases may introduce explicit `layerN-*` directories or keep the current packages/services layout with this map as the authority. Either approach is acceptable provided the constraints in CONSTRAINTS.md are enforced.

## Phase 2 Concrete Additions

- Migration `030_phase2_control_loop.sql` — consumption flags, chain_selection_policy, vector_health, chain_reliability
- Planner consumes feedback sink (`ConsumeFeedback`), updates reliability, respects policy + vector health
- Audited write paths: `SetChainSelectionPolicy`, `SetVectorHealth`
- Dashboard `/planner` is now the planner-console (feedback view + control surface)
- layer5-c2 status: feedback loop closed
- layer6-dashboard status: planner-console present; remaining specialized views still Phase 3

## Phase 3 Concrete Additions

- Expanded RBAC matrix (`apps/dashboard/src/lib/rbac.ts`) — least privilege, view ≠ control
- `lib/query_layer/` — dashboard read path restricted to data-plane contracts
- `lib/api-gateway.ts` — rate-limit helper
- New routes: `/exploitation`, `/implant`, `/c2`, `/operations`
- Overview upgraded with funnel summary, coverage & patch-gap stubs
- Sidebar grouped into Command / Fleet / Policy & Ops
- layer6-dashboard status: skeleton complete; specialized views present; full production stores still deferred

## Phase 4 Concrete Additions

- Layer 2: `profile_builder`, `chain_matcher` in agent-delivery
- Layer 3: `multi_stage_chain` (renderer→escape→kernel), `failure_report`, `reliability_guard`
- Layer 4: `TelemetryEmitter.kt` emission bridge
- data-plane emission_points updated for full funnel
- exploitation view: structured failure analysis + registry notes
- Critical path is no longer mock-only

## Phase 5 Concrete Additions

- `packages/layer0-vuln-supply/` — research (patch-diff-tracker, primitive-catalog), chain-development (chain_registry), broker, offline pipeline
- Layer 0 is single source of truth for viable chains
- chain_matcher catalog synced to Layer 0 export
- Overview: chain coverage + patch-gap heatmap fed from Layer 0 shapes
- Exploitation registry reflects Layer 0 chains with detection notes

## Phase 6 Concrete Additions

- cross-cutting/: code_loading_policy, detection_surface, patch_latency_model
- tests/invariants: no_device_bypass, dashboard_outage_isolation
- tests/layer6: rbac, audit_integrity, view_contracts
- Runbooks + alerting rules
- THREAT_MODEL.md residual risks T-01..T-10
- ARCHITECTURE.md final blueprint alignment
- Program complete (Phases 1–6)

## Phase 7 Concrete Additions

- Capability contract (identity, telemetry, health, control, failure taxonomy, detection)
- Primitive library (16) + heap framework (5 strategies) + 5 chain classes in Layer 0
- agent-delivery capabilities/: chain_compose, heap, reliability index
- Matcher catalog and exploitation view updated to five classes

## Phase 8 Concrete Additions

- Implant capability catalogs: collection (11), persistence (6), evasion (6), self-protection (5)
- Kotlin frameworks: CollectionFramework, PersistenceFramework, EvasionFramework, SelfProtectionFramework
- /implant view: per-capability health, per-mechanism residency, evasion, self-protect

## Phase 9 Concrete Additions

- C2 tasking catalog (9 types), exfil channel library (8), framing
- TaskingExecutor, ExfilOrchestrator, FrameCodec (Android)
- /c2 tasking queue + channel health + exfil stream

## Phase 10 Concrete Additions

- Platform profiles: android, ios, windows, linux
- iOS / Windows / Linux chain registrations
- /platforms capability matrix view
- Sidebar: Capability matrix

# CONSTRAINTS.md — Parity Platform Architectural Constraints

These constraints are non-negotiable. All new code and refactors must respect them.

## 1. Layer Boundaries

| Layer | Name                    | May call                  | Must not call             |
|-------|-------------------------|---------------------------|---------------------------|
| 0     | Vuln Supply             | —                         | Layers 1–6                |
| 1     | Delivery                | Layer 0 (read chains)     | Layers 2–6 directly       |
| 2     | Profiling               | Layer 1 telemetry         | Layers 3–6                |
| 3     | Chain Execution         | Layer 2 profiles          | Layers 4–6                |
| 4     | Implant                 | Layer 3 result            | Layers 5–6 (except via C2)|
| 5     | C2                      | Layers 1–4 (via channels) | Layer 6 (except telemetry)|
| 6     | Master Dashboard        | Layer 5 + data plane only | Layers 2–4 directly       |

## 2. Dashboard Invariants (Layer 6)

- **Read path (default)**: Dashboard consumes only from `data/metrics_store` and `data/event_store`. It never queries operational services or on-device components directly for control decisions.
- **Control path (narrow, audited)**: Writes are permitted only through `planner-console/` (vector_health_control, chain_selection_policy). Every write is append-only audited.
- **No device bypass**: Dashboard → Layer 5 C2 → device is the sole path. Integration tests must assert this.
- **Outage isolation**: Layers 0–5 emit telemetry independently. A dashboard outage must not degrade delivery, profiling, chain execution, implant residency, or C2.

## 3. Data Plane Rules

- Metrics store: time-series (success rates, latency, funnel counts).
- Event store: append-only operational events.
- Dashboard query layer is read-only.
- Telemetry emitters in Layers 1–5 must not block on dashboard availability.

## 4. Security & Audit

- RBAC with least privilege. No view grants control by default.
- Every sensitive read and every write is logged to an immutable audit log.
- Compliance export must be able to produce a complete, verifiable audit trail.

## 5. Feedback Loop

- Probe / C2 results must flow into a sink that the planner consumes.
- The planner must not be hardcoded; it must react to feedback.
- The `feedback_loop_view` must make the health of this loop visible (results arriving vs consumed).

## 6. Code Loading & Build

- Native / exploit code loading follows `code_loading_policy.md` (to be refined in later phases).
- Mock paths are explicitly marked and must not be the only production path after Phase 4.

## Enforcement

- These constraints are tested in Phase 6.
- Any PR that violates a constraint requires explicit architecture exception recorded in the audit log and CONSTRAINTS.md.

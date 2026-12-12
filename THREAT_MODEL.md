# THREAT_MODEL.md — Threat Model (Phase 6)

Status: Updated for residual risks and compensating controls after Phases 1–6.

## System Overview

Parity Platform is a multi-tenant fleet operations system:

- Layer 0 — Vuln supply & coverage intelligence
- Layer 1 — Delivery
- Layer 2 — Profiling
- Layer 3 — Chain execution
- Layer 4 — Implant
- Layer 5 — C2
- Layer 6 — Master dashboard (read + narrow audited control)

## Assets

| Asset | Sensitivity | Notes |
|-------|-------------|-------|
| Chain registry & exploits | Critical | Layer 0 source of truth |
| Device profiles & telemetry | High | Build/patch information |
| C2 tasking & exfil data | Critical | Command and collected data |
| Audit log | High | Immutable, hash-chained |
| Operator credentials / RBAC | Critical | Least-privilege matrix |
| Policy & chain-selection | High | Audited writes only |

## Key Threat Actors

1. External adversary — disrupt or take over C2/delivery
2. Malicious or compromised operator — insider with dashboard access
3. Compromised device / implant — attack C2 or poison telemetry
4. Supply-chain attacker — Layer 0 research or build pipelines

## Threats and residual risk

| ID | Threat | Impact | Mitigations | Residual |
|----|--------|--------|-------------|----------|
| T-01 | Dashboard used as pivot to devices | Fleet compromise | No device bypass invariant + tests; query_layer only; control via planner | Low |
| T-02 | Feedback loop invisible / unwired | Silent failure | ConsumeFeedback, feedback_loop_view, alerting rule | Low |
| T-03 | Unauthorized policy / vector change | Wrong delivery behavior | RBAC least privilege; audit_logs WORM; Set* only path | Low |
| T-04 | Audit log tampering | Compliance failure | prev_hash/record_hash chain; immutable trigger | Low |
| T-05 | Mock path in production | False confidence | code_loading_policy; mock marking; registry checks | Medium |
| T-06 | Detection of chains | Loss of access | detection_surface docs; reliability_guard; patch-gap model | Medium |
| T-07 | Dashboard outage blocks ops | Availability | Emitters independent of dashboard; isolation tests | Low |
| T-08 | Supply-chain poison of Layer 0 | Bad chains registered | Offline-only pipeline; experimental status; review before active | Medium |
| T-09 | Privilege escalation via view | Unauthorized control | View ≠ control in RBAC matrix; tests | Low |
| T-10 | Unsigned / wrong-ABI load | Integrity | code_loading_policy ABI gate + signatures | Medium |

## Compensating controls (summary)

- Architectural constraints in CONSTRAINTS.md enforced by Phase 6 tests
- RBAC matrix with explicit read vs control actions
- Immutable audit log with hash chaining
- Layer 0 offline registration only
- Alerting rules for stalled loop, low vector success, residency loss
- Runbooks for feedback-loop-stalled and compliance-export

## Review

Architecture review sign-off target: all T-01..T-10 residual ≤ Medium, critical path invariants tested green.

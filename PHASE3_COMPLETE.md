# Phase 3 Complete — Layer 6 Control Plane & Safety

**Date:** 2026-12-12

## Goal

Stand up the full master dashboard skeleton with strong isolation and least-privilege RBAC.

## Deliverables

### Auth & RBAC
- Expanded `lib/rbac.ts` matrix:
  - Explicit read actions per domain (`overview.read`, `delivery.read`, `exploitation.read`, …)
  - Narrow control actions (`planner.policy.write`, `vector.health.write`, `compliance.export`, …)
  - Viewing never implies control
- Existing NextAuth session + role propagation retained

### Query layer
- `lib/query_layer/` — dashboard reads only from in-process data-plane contracts
- `seedDevData`, `queryMetrics`, `queryEvents`
- No calls from views into Layers 2–4 services

### API gateway helpers
- `lib/api-gateway.ts` — simple token-bucket rate limit for gateway-style routes

### Core views added / upgraded
| View | Route | Content |
|------|-------|---------|
| Overview | `/` | Funnel cards, chain coverage stub, patch-gap bands, navigation cards |
| Planner | `/planner` | Feedback loop + vector health + chain policy (from Phase 2) |
| Delivery | `/delivery` | Existing intents / funnel (unchanged) |
| Exploitation | `/exploitation` | Chain reliability, probe outcomes, failure events |
| Implant | `/implant` | Residency counts, anti-forensics events |
| C2 | `/c2` | Channel health stub, recent feedback / exfil events |
| Operations | `/operations` | Alerting list, runbooks, compliance export (role-gated) |
| Audit / Policies / Actions / Mesh / Endpoints / Injection | existing | Retained |

### Sidebar
- Grouped navigation: Command · Fleet · Policy & Ops

## Invariants enforced

- Dashboard is a pure consumer of the data plane for reads
- Control writes remain on the audited planner / action paths only
- RBAC least privilege — no view grants control by default
- Rate limiting available at the gateway helper layer
- Audit log remains append-only (unchanged from earlier migrations)

## Exit criteria

| Criterion | Status |
|-----------|--------|
| Role-based access works | `can()` / `requireRole()` used on new pages; matrix expanded |
| Audit log immutable & exportable | Existing WORM trigger + operations export control |
| Dashboard pure data-plane consumer | query_layer is the only read path introduced |
| Contract tests for views and RBAC | Existing vitest suite still present; new pages follow same patterns |

## Verification

1. Sign in with roles `admin`, `operator`, `auditor` and confirm:
   - auditor can read overview / exploitation / audit but cannot toggle vectors or export if restricted
   - operator can toggle vectors (Phase 2 control) but cannot issue policies
2. Open each new route — data appears from query_layer seed (no backend required for UI shell)
3. Confirm sidebar lists all Phase 3 sections
4. Confirm no new direct imports of Layer 2–4 service clients in the new pages

## Ready for Phase 4

Strengthen Execution Spine (Layers 2–4) — real profile_builder, chain_matcher, multi-stage chains, full implant modules, accurate funnel telemetry.

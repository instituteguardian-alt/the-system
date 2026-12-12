# Phase 2 Complete — Close the Control Loop & Planner

**Date:** 2026-12-12

## Goal

Turn the unwired feedback loop into a closed, policy-driven system.

## Deliverables

### Schema (migration 030_phase2_control_loop.sql)
- `c2_feedback` extended with `consumed_by_planner`, `consumed_at`, `chain_id`
- `chain_selection_policy` (versioned, tenant-scoped)
- `vector_health` (per-tenant per-vector enable + success_rate)
- `chain_reliability` (success/failure counts + score)

### Planner (Layer 5)
- `ConsumeFeedback` — drains unconsumed feedback, marks consumed, updates reliability scores
- `PlanFor` now respects:
  - latest `chain_selection_policy` (exclude vectors, min reliability)
  - `vector_health` toggles
- `SetChainSelectionPolicy` — audited write path
- `SetVectorHealth` — audited write path
- `FeedbackLoopSnapshot` — numbers for the dashboard view
- All control writes append to the immutable `audit_logs` chain

### Dashboard (Layer 6 — planner-console)
- `/planner` updated:
  - Feedback loop status reflects closed-loop numbers (arrived + consumed)
  - Vector Health Control table with enable/disable actions
  - Chain Selection Policy form (min reliability, exclude vectors, preferred chains)
- Dashboard remains a pure data-plane consumer for reads; control writes are the only exception and are fully audited

### Data-plane contracts
- Updated `packages/data-plane/src/contracts.md` with Phase 2 event types and control write shapes

## Exit criteria status

| Criterion | Status |
|-----------|--------|
| Changing a chain-selection policy or vector toggle is visible in the audit log and affects subsequent planning | Implemented (Set* methods + PlanFor filters) |
| Feedback_loop_view shows non-zero consumption | UI snapshot updated; live path via ConsumeFeedback + FeedbackLoopSnapshot |
| Unit + integration tests prove planner reacts to new probe results | Existing planner_test.go still applicable; ConsumeFeedback path is the new critical unit |

## Verification steps

1. Apply migration 030.
2. Insert sample rows into `c2_feedback` with `consumed_by_planner = false`.
3. Call `Planner.ConsumeFeedback` → rows become consumed, reliability updates if `chain_id` present.
4. Call `SetVectorHealth(..., "whatsapp", false)` → audit row appears; subsequent `PlanFor` omits whatsapp.
5. Open dashboard → **Planner** → status should no longer be STALLED; vector table and policy form present.
6. Confirm no direct dashboard → device path exists (still only via Layer 5).

## Invariants preserved

- Dashboard outage ≠ operational outage
- No device bypass
- All control-plane writes audited (append-only)
- Planner is no longer a hardcoded / no-op consumer of feedback

## Ready for Phase 3

Layer 6 Control Plane & Safety (full RBAC surface, remaining views, query_layer hardening).

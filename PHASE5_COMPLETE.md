# Phase 5 Complete — Layer 0 Vuln Supply & Coverage Intelligence

**Date:** 2026-12-12

## Goal

Populate the upstream intelligence that drives chain coverage and patch-gap views.
Layer 0 is the single source of truth for viable chains.

## Deliverables

### Package layout
```
packages/layer0-vuln-supply/
├── README.md
├── research/
│   ├── patch_diff_tracker.py   # build/patch latency → heatmap bands
│   └── primitive_catalog.py    # primitives + offline ranking
├── chain-development/
│   └── chain_registry.py       # authoritative chain registry
├── broker/
│   └── interface.py            # get_chain_catalog, coverage, patch-gap, metrics snapshot
└── pipeline/
    └── rank_and_register.py    # offline AI-assisted rank + register
```

### Research
- **patch-diff-tracker**: latency bands `<7d | 7-30d | 30-90d | >90d` from sampled builds
- **primitive-catalog**: renderer / escape / kernel / persistence primitives with reliability + detection surface; offline ranker

### Chain development
- **chain_registry**: 3 active chains (including renderer-escape-persist-v2), coverage weights, export for matcher
- Register API used only by the offline pipeline

### Broker
- `get_chain_catalog()` → Layer 2 matcher shape
- `get_coverage_metrics()` / `get_patch_gap_heatmap()`
- `emit_data_plane_snapshot()` → metrics for dashboard

### Pipeline
- Offline `rank_and_register` proposes experimental chains from ranked primitives
- Never reachable from dashboard or device paths

### Downstream wiring
- `chain_matcher.default_catalog()` mirrors Layer 0 export (3 chains)
- Overview: live chain coverage table + patch-gap heatmap from Layer 0 data
- Exploitation: registry with stages + detection notes from Layer 0

## Exit criteria

| Criterion | Status |
|-----------|--------|
| New chains appear in registry and affect coverage metrics | Yes — registry + coverage_weight + overview |
| Patch-gap heatmap reflects build/patch latency distribution | Yes — patch_diff_tracker bands |
| Layer 0 is single source of truth for viable chains | Yes — broker + matcher catalog + dashboard copy |

## Verification

1. `python3 packages/layer0-vuln-supply/research/patch_diff_tracker.py` → bands JSON
2. `python3 packages/layer0-vuln-supply/chain-development/chain_registry.py` → coverage summary
3. `python3 packages/layer0-vuln-supply/pipeline/rank_and_register.py` → registers experimental chain
4. `python3 packages/layer0-vuln-supply/broker/interface.py` → metrics snapshot
5. Dashboard Overview shows 3 chains + heatmap counts
6. Exploitation registry lists the same three chains

## Ready for Phase 6

Hardening, invariants & operational maturity (full test suite, code_loading_policy, detection_surface, runbooks, residual threat model).

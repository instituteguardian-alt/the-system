# patch_latency_model.md

## Purpose
Formalize how patch latency feeds coverage and planning (Layer 0 → Layer 2/3).

## Model
- Latency = `patched_at - disclosed_at` (days)
- Bands: `<7d`, `7-30d`, `30-90d`, `>90d` (see patch_diff_tracker)
- Coverage weight adjustment:
  - Chain reliability effective = base_reliability × band_factor
  - band_factor: `<7d` 0.6 · `7-30d` 0.85 · `30-90d` 1.0 · `>90d` 1.05

## Use
- Planner / chain_matcher prefer chains whose min_patch_level matches observed target band.
- Dashboard heatmap is the operator-facing view of the same distribution.

## Source of truth
Layer 0 `patch_diff_tracker` + broker `get_patch_gap_heatmap()`.

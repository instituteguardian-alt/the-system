#!/usr/bin/env python3
"""
Minimal broker-interface (Layer 0).

Downstream consumers (chain_matcher, data-plane emitters) call these
functions. No network; pure in-process / file-backed for now.
"""

from __future__ import annotations

import json
import os
import sys
from typing import Any, Dict, List

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "chain-development"))
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "research"))

from chain_registry import coverage_summary, export_for_matcher, list_active
from patch_diff_tracker import heatmap, seed_records


def get_chain_catalog() -> List[Dict[str, Any]]:
    """Catalog shape for Layer 2 chain_matcher."""
    return export_for_matcher()


def get_coverage_metrics() -> Dict[str, Any]:
    """For dashboard chain_coverage view."""
    return coverage_summary()


def get_patch_gap_heatmap() -> Dict[str, Any]:
    """For dashboard patch_gap_heatmap view."""
    return heatmap(seed_records())


def emit_data_plane_snapshot() -> Dict[str, Any]:
    """
    Bundle that a Layer 5 / data-plane emitter would publish as metrics:
      - chain.coverage.active_count
      - chain.coverage.weight
      - patch.gap.band{band}
    """
    cov = get_coverage_metrics()
    gap = get_patch_gap_heatmap()
    metrics = [
        {"name": "chain.coverage.active_count", "value": float(cov["active_chains"])},
        {"name": "chain.coverage.weight", "value": float(cov["total_coverage_weight"])},
    ]
    for band, count in gap["bands"].items():
        metrics.append(
            {"name": "patch.gap.band", "value": float(count), "labels": {"band": band}}
        )
    return {"metrics": metrics, "coverage": cov, "patch_gap": gap}


def main() -> None:
    print(json.dumps(emit_data_plane_snapshot(), indent=2))


if __name__ == "__main__":
    main()

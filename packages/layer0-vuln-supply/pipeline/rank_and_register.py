#!/usr/bin/env python3
"""
Offline analysis pipeline — rank primitives and register chains.

AI-assisted proposals are accepted only here (offline). Nothing in this
pipeline is reachable from the dashboard or on-device paths.
"""

from __future__ import annotations

import json
import sys
import os

# Allow running from repo root or package dir
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "research"))
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "chain-development"))

from primitive_catalog import DEFAULT_PRIMITIVES, rank_for_chain, Primitive
from chain_registry import RegisteredChain, register, coverage_summary, export_for_matcher


def propose_chain_from_primitives(
    name: str,
    stage_order: list[str],
    vendors: list[str],
    arch: list[str],
    min_patch_level: str = "stale",
) -> RegisteredChain:
    ranked = rank_for_chain(stage_order, DEFAULT_PRIMITIVES)
    selected = []
    for stage in stage_order:
        for p in ranked:
            if p.stage == stage and p.primitive_id not in selected:
                selected.append(p.primitive_id)
                break
    # Reliability = geometric-ish blend of selected primitive reliabilities
    rels = [p.reliability for p in DEFAULT_PRIMITIVES if p.primitive_id in selected]
    reliability = 1.0
    for r in rels:
        reliability *= r
    reliability = round(reliability ** (1 / max(len(rels), 1)), 3)

    import uuid

    return RegisteredChain(
        chain_id=str(uuid.uuid4()),
        name=name,
        stages=stage_order,
        primitives=selected,
        target_vendors=vendors,
        required_arch=arch,
        min_patch_level=min_patch_level,
        reliability=reliability,
        detection_notes="auto-ranked offline; review before production",
        coverage_weight=round(0.5 + reliability * 0.5, 2),
        status="experimental",
    )


def run_pipeline() -> dict:
    # Example offline registration of a new experimental chain
    proposed = propose_chain_from_primitives(
        name="ai-ranked-renderer-escape-v0",
        stage_order=["renderer", "escape"],
        vendors=["google"],
        arch=["arm64"],
    )
    register(proposed)

    return {
        "registered": {
            "chain_id": proposed.chain_id,
            "name": proposed.name,
            "reliability": proposed.reliability,
            "status": proposed.status,
        },
        "coverage": coverage_summary(),
        "matcher_export": export_for_matcher(),
    }


def main() -> None:
    result = run_pipeline()
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()

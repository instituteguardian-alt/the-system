#!/usr/bin/env python3
"""
chain_registry — single source of truth for viable chains (Layer 0).

Downstream Layer 2 chain_matcher and dashboard coverage views consume this.
"""

from __future__ import annotations

import json
import uuid
from dataclasses import dataclass, asdict, field
from datetime import datetime, timezone
from typing import List, Dict, Any, Optional


@dataclass
class RegisteredChain:
    chain_id: str
    name: str
    stages: List[str]
    primitives: List[str]
    target_vendors: List[str]
    required_arch: List[str]
    min_patch_level: str
    reliability: float
    detection_notes: str
    coverage_weight: float  # contribution to coverage metric
    status: str = "active"  # active | retired | experimental
    registered_at: str = field(
        default_factory=lambda: datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")
    )


# Authoritative seed registry
REGISTRY: List[RegisteredChain] = [
    RegisteredChain(
        chain_id="aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeee1",
        name="renderer-escape-kernel-v1",
        stages=["renderer", "escape", "kernel"],
        primitives=["prim-renderer-uaf-01", "prim-escape-cve-02", "prim-kernel-rw-03"],
        target_vendors=["google", "samsung"],
        required_arch=["arm64"],
        min_patch_level="stale",
        reliability=0.72,
        detection_notes="low detection on webview path; avoid chrome 120+",
        coverage_weight=1.0,
    ),
    RegisteredChain(
        chain_id="aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeee2",
        name="renderer-only-fallback",
        stages=["renderer"],
        primitives=["prim-renderer-uaf-01"],
        target_vendors=["google", "samsung", "oem-x"],
        required_arch=["arm64", "arm"],
        min_patch_level="recent",
        reliability=0.45,
        detection_notes="no kernel; limited residency",
        coverage_weight=0.4,
    ),
    RegisteredChain(
        chain_id="aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeee3",
        name="renderer-escape-persist-v2",
        stages=["renderer", "escape", "persistence"],
        primitives=["prim-renderer-uaf-01", "prim-escape-cve-02", "prim-persist-04"],
        target_vendors=["google"],
        required_arch=["arm64"],
        min_patch_level="stale",
        reliability=0.66,
        detection_notes="persistence via native bridge; soft-reboot resilient",
        coverage_weight=0.85,
        status="active",
    ),
]


def list_active() -> List[RegisteredChain]:
    return [c for c in REGISTRY if c.status == "active"]


def get(chain_id: str) -> Optional[RegisteredChain]:
    for c in REGISTRY:
        if c.chain_id == chain_id:
            return c
    return None


def register(chain: RegisteredChain) -> None:
    """Add or replace a chain. Offline pipeline is the only writer."""
    global REGISTRY
    REGISTRY = [c for c in REGISTRY if c.chain_id != chain.chain_id] + [chain]


def coverage_summary() -> Dict[str, Any]:
    active = list_active()
    total_weight = sum(c.coverage_weight for c in active) or 1.0
    by_stage: Dict[str, int] = {}
    for c in active:
        for s in c.stages:
            by_stage[s] = by_stage.get(s, 0) + 1
    return {
        "generated_at": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "active_chains": len(active),
        "total_coverage_weight": round(total_weight, 2),
        "stage_coverage": by_stage,
        "chains": [asdict(c) for c in active],
    }


def export_for_matcher() -> List[Dict[str, Any]]:
    """Shape consumed by Layer 2 chain_matcher / dashboard."""
    out = []
    for c in list_active():
        out.append(
            {
                "chain_id": c.chain_id,
                "name": c.name,
                "stages": c.stages,
                "min_patch_level": c.min_patch_level,
                "required_arch": c.required_arch,
                "reliability_hint": c.reliability,
                "detection_notes": c.detection_notes,
            }
        )
    return out


def main() -> None:
    print(json.dumps(coverage_summary(), indent=2))


if __name__ == "__main__":
    main()

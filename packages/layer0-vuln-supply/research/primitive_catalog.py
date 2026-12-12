#!/usr/bin/env python3
"""
primitive-catalog (Layer 0 research)

Catalog of exploitation primitives. Offline AI-assisted generation may propose
new entries; they are ranked and only registered after review.
"""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from datetime import datetime, timezone
from typing import List, Dict, Any


@dataclass
class Primitive:
    primitive_id: str
    name: str
    stage: str  # renderer | escape | kernel | persistence
    arch: List[str]
    reliability: float
    detection_surface: str
    notes: str
    source: str = "manual"  # manual | ai_assisted
    created_at: str = field(default_factory=lambda: datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"))


DEFAULT_PRIMITIVES: List[Primitive] = [
    Primitive(
        primitive_id="prim-renderer-uaf-01",
        name="webview_uaf_render",
        stage="renderer",
        arch=["arm64", "arm"],
        reliability=0.78,
        detection_surface="low",
        notes="Stable on WebView < 120",
    ),
    Primitive(
        primitive_id="prim-escape-cve-02",
        name="sandbox_escape_token",
        stage="escape",
        arch=["arm64"],
        reliability=0.61,
        detection_surface="medium",
        notes="Requires prior renderer code exec",
    ),
    Primitive(
        primitive_id="prim-kernel-rw-03",
        name="kernel_rw_primitive",
        stage="kernel",
        arch=["arm64"],
        reliability=0.55,
        detection_surface="medium",
        notes="Patch window ~30d on major OEMs",
    ),
    Primitive(
        primitive_id="prim-persist-04",
        name="native_bridge_persist",
        stage="persistence",
        arch=["arm64", "arm"],
        reliability=0.70,
        detection_surface="low",
        notes="Survives soft reboot",
    ),
]


def catalog_as_dict(primitives: List[Primitive] | None = None) -> Dict[str, Any]:
    prims = primitives or DEFAULT_PRIMITIVES
    return {
        "generated_at": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "count": len(prims),
        "primitives": [asdict(p) for p in prims],
    }


def rank_for_chain(stage_order: List[str], primitives: List[Primitive] | None = None) -> List[Primitive]:
    """Offline ranking: prefer higher reliability and matching stage order."""
    prims = primitives or DEFAULT_PRIMITIVES
    stage_index = {s: i for i, s in enumerate(stage_order)}
    ranked = sorted(
        prims,
        key=lambda p: (
            stage_index.get(p.stage, 99),
            -p.reliability,
        ),
    )
    return ranked


def main() -> None:
    print(json.dumps(catalog_as_dict(), indent=2))


if __name__ == "__main__":
    main()

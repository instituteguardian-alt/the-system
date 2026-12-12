#!/usr/bin/env python3
"""Phase 10 — iOS chain class stubs (jailbroken/unlocked target)."""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List


@dataclass
class IosChain:
    capability_id: str
    name: str
    stages: List[str]
    reliability_base: float
    detection_surface: str
    notes: str
    category: str = "exploitation"
    control_surface: str = "togglable"
    failure_taxonomy: List[str] = field(default_factory=lambda: ["patch", "detected", "not_jailbroken"])


CHAINS = [
    IosChain("chain.ios_jailbreak_esc.v1", "ios-jailbreak-escalation",
             ["userland_esc", "launchd_manip"], 0.60, "medium",
             "Assumes already jailbroken or unlock path"),
    IosChain("chain.ios_launchd.v1", "ios-launchd-manipulation",
             ["launchd_job"], 0.55, "medium",
             "Persistence-adjacent elevation on jailbroken device"),
]


def export():
    return {"count": len(CHAINS), "chains": [asdict(c) for c in CHAINS]}


def main():
    print(json.dumps(export(), indent=2))


if __name__ == "__main__":
    main()

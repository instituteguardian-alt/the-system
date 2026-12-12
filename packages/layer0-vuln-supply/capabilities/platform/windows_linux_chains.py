#!/usr/bin/env python3
"""Phase 10 — Windows and Linux chain class registrations."""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List


@dataclass
class Chain:
    capability_id: str
    platform: str
    name: str
    stages: List[str]
    reliability_base: float
    detection_surface: str
    notes: str
    category: str = "exploitation"
    control_surface: str = "togglable"
    failure_taxonomy: List[str] = field(default_factory=lambda: ["patch", "detected", "mitigation"])


CHAINS = [
    # Windows
    Chain("chain.win.userland_esc.v1", "windows", "win-userland-esc",
          ["userland_primitive", "token_dup"], 0.58, "medium", "Userland escalation"),
    Chain("chain.win.uac_bypass.v1", "windows", "win-uac-bypass",
          ["uac_autoelevate", "shell"], 0.50, "high", "UAC bypass class"),
    Chain("chain.win.token_manip.v1", "windows", "win-token-manip",
          ["token_steal", "impersonate"], 0.55, "medium", "Token manipulation"),
    # Linux
    Chain("chain.linux.kernel_lpe.v1", "linux", "linux-kernel-lpe",
          ["leak", "write", "cred"], 0.48, "high", "Kernel LPE"),
    Chain("chain.linux.sudo_abuse.v1", "linux", "linux-sudo-abuse",
          ["sudoers_misconfig"], 0.70, "low", "Sudo misconfiguration abuse"),
    Chain("chain.linux.container_escape.v1", "linux", "linux-container-escape",
          ["cgroup_or_mount", "host_ns"], 0.45, "high", "Container escape"),
]


def export():
    return {"count": len(CHAINS), "chains": [asdict(c) for c in CHAINS]}


def main():
    print(json.dumps(export(), indent=2))


if __name__ == "__main__":
    main()

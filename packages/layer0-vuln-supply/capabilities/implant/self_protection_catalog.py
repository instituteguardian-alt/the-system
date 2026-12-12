#!/usr/bin/env python3
"""Phase 8 — Self-protection framework catalog (survive removal, not just detection)."""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List, Dict, Any


@dataclass
class SelfProtectCapability:
    capability_id: str
    version: str
    name: str
    technique: str
    detection_surface: str
    preconditions: List[str]
    failure_taxonomy: List[str]
    health_signal: str = "selfprotect.health"
    control_surface: str = "always-on"
    category: str = "persistence"  # operationally tied to residency
    telemetry: List[str] = field(
        default_factory=lambda: ["selfprotect.apply", "selfprotect.outcome"]
    )


CAPABILITIES: List[SelfProtectCapability] = [
    SelfProtectCapability(
        capability_id="selfprotect.process_hide.v1", version="1.0.0",
        name="process_hiding", technique="hide_from_task_managers_and_ps",
        detection_surface="medium", preconditions=[],
        failure_taxonomy=["kernel_list_strict", "hook_failed"],
    ),
    SelfProtectCapability(
        capability_id="selfprotect.file_hide.v1", version="1.0.0",
        name="file_hiding", technique="hide_from_file_managers_pm_queries",
        detection_surface="medium", preconditions=[],
        failure_taxonomy=["scan_bypass_fail"],
    ),
    SelfProtectCapability(
        capability_id="selfprotect.net_hide.v1", version="1.0.0",
        name="network_hiding", technique="blend_with_system_traffic",
        detection_surface="low", preconditions=["channel_available"],
        failure_taxonomy=["dpi_fingerprint"],
    ),
    SelfProtectCapability(
        capability_id="selfprotect.kill_resist.v1", version="1.0.0",
        name="kill_resistance", technique="watchdog_respawn_on_termination",
        detection_surface="medium", preconditions=["dual_instance_or_job"],
        failure_taxonomy=["both_killed", "force_stop"],
    ),
    SelfProtectCapability(
        capability_id="selfprotect.update_resist.v1", version="1.0.0",
        name="update_resistance", technique="survive_ota_where_mechanism_allows",
        detection_surface="high", preconditions=["system_adjacent_or_vendor"],
        failure_taxonomy=["ota_wiped", "verity"],
    ),
]


def export() -> Dict[str, Any]:
    return {"count": len(CAPABILITIES), "capabilities": [asdict(c) for c in CAPABILITIES]}


def main() -> None:
    print(json.dumps(export(), indent=2))


if __name__ == "__main__":
    main()

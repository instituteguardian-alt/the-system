#!/usr/bin/env python3
"""Phase 8 — Persistence framework catalog."""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List, Dict, Any


@dataclass
class PersistenceCapability:
    capability_id: str
    version: str
    name: str
    install_method: str
    survives_reboot: bool
    survives_update: bool
    survives_factory_reset: bool
    detection_surface: str
    removal_method: str
    preconditions: List[str]
    failure_taxonomy: List[str]
    health_signal: str = "residency.mechanism.health"
    control_surface: str = "togglable"
    category: str = "persistence"
    telemetry: List[str] = field(
        default_factory=lambda: ["persistence.install", "persistence.check", "persistence.lost"]
    )


MECHANISMS: List[PersistenceCapability] = [
    PersistenceCapability(
        capability_id="persist.boot_receiver.v1", version="1.0.0",
        name="boot_completed_receiver", install_method="manifest_receiver",
        survives_reboot=True, survives_update=False, survives_factory_reset=False,
        detection_surface="low", removal_method="disable_component",
        preconditions=["package_installed"],
        failure_taxonomy=["component_disabled", "package_removed"],
    ),
    PersistenceCapability(
        capability_id="persist.accessibility.v1", version="1.0.0",
        name="accessibility_service", install_method="accessibility_bind",
        survives_reboot=True, survives_update=False, survives_factory_reset=False,
        detection_surface="medium", removal_method="user_revoke",
        preconditions=["user_grant_once"],
        failure_taxonomy=["grant_revoked", "service_crash"],
    ),
    PersistenceCapability(
        capability_id="persist.workmanager.v1", version="1.0.0",
        name="workmanager_periodic", install_method="workmanager_enqueue",
        survives_reboot=True, survives_update=False, survives_factory_reset=False,
        detection_surface="low", removal_method="cancel_unique_work",
        preconditions=[],
        failure_taxonomy=["work_cancelled", "battery_optimization"],
    ),
    PersistenceCapability(
        capability_id="persist.jobscheduler.v1", version="1.0.0",
        name="jobscheduler", install_method="job_schedule",
        survives_reboot=True, survives_update=False, survives_factory_reset=False,
        detection_surface="low", removal_method="cancel_job",
        preconditions=[],
        failure_taxonomy=["job_cancelled", "system_restriction"],
    ),
    PersistenceCapability(
        capability_id="persist.dual_instance.v1", version="1.0.0",
        name="second_process_respawn", install_method="dual_process_watchdog",
        survives_reboot=False, survives_update=False, survives_factory_reset=False,
        detection_surface="medium", removal_method="kill_both",
        preconditions=["multiprocess_manifest"],
        failure_taxonomy=["both_killed", "sepolicy_block"],
    ),
    PersistenceCapability(
        capability_id="persist.system_adjacent.v1", version="1.0.0",
        name="system_app_adjacent", install_method="vendor_or_system_path",
        survives_reboot=True, survives_update=True, survives_factory_reset=False,
        detection_surface="high", removal_method="system_rw_remove",
        preconditions=["root_or_vendor_write"],
        failure_taxonomy=["no_privilege", "verity", "removed"],
    ),
]


def export() -> Dict[str, Any]:
    return {"count": len(MECHANISMS), "mechanisms": [asdict(m) for m in MECHANISMS]}


def main() -> None:
    print(json.dumps(export(), indent=2))


if __name__ == "__main__":
    main()

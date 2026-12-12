#!/usr/bin/env python3
"""
Phase 10 — Multi-platform capability profiles.

Each platform: probe/profile, chains, collection, persistence, evasion, C2.
Core (matcher, planner, reliability, data-plane, Layer 6) is unchanged.
"""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List, Dict, Any


@dataclass
class PlatformProfile:
    platform_id: str
    name: str
    probe_signals: List[str]
    chain_classes: List[str]
    collectors: List[str]
    persistence: List[str]
    evasion: List[str]
    tasking: List[str]
    exfil: List[str]
    c2_transports: List[str]
    notes: str = ""


PLATFORMS: List[PlatformProfile] = [
    PlatformProfile(
        platform_id="android",
        name="Android",
        probe_signals=["os_build", "arch", "vendor", "patch_level", "security_posture"],
        chain_classes=[
            "chain.renderer_escape.v1",
            "chain.uaf_root.v1",
            "chain.race_root.v1",
            "chain.type_confusion.v1",
            "chain.info_leak_only.v1",
        ],
        collectors=[
            "collect.sms.v1", "collect.call_log.v1", "collect.contacts.v1",
            "collect.location.v1", "collect.audio.v1", "collect.keylog.v1",
            "collect.clipboard.v1", "collect.apps.v1", "collect.browser.v1",
            "collect.creds.v1", "collect.device_state.v1",
        ],
        persistence=[
            "persist.boot_receiver.v1", "persist.accessibility.v1",
            "persist.workmanager.v1", "persist.jobscheduler.v1",
            "persist.dual_instance.v1", "persist.system_adjacent.v1",
        ],
        evasion=[
            "evade.root.v1", "evade.frida.v1", "evade.emulator.v1",
            "evade.debugger.v1", "evade.ssl_pinning.v1", "evade.integrity.v1",
        ],
        tasking=[
            "task.shell.v1", "task.file_download.v1", "task.file_upload.v1",
            "task.screenshot.v1", "task.live_audio.v1", "task.screen_record.v1",
            "task.proc_list.v1", "task.control.v1", "task.implant_control.v1",
        ],
        exfil=[
            "exfil.https.v1", "exfil.dns.v1", "exfil.domain_front.v1",
            "exfil.stego.v1", "exfil.cloud.v1", "exfil.icmp.v1",
        ],
        c2_transports=["HTTPS", "DNS tunnel"],
    ),
    PlatformProfile(
        platform_id="ios",
        name="iOS (jailbroken/unlocked)",
        probe_signals=["ios_version", "device_tree", "jailbreak_state", "security_posture"],
        chain_classes=["chain.ios_jailbreak_esc.v1", "chain.ios_launchd.v1"],
        collectors=[
            "collect.ios.contacts.v1", "collect.ios.sms.v1", "collect.ios.calls.v1",
            "collect.ios.photos.v1", "collect.ios.keychain.v1", "collect.ios.location.v1",
            "collect.ios.apps.v1", "collect.ios.safari.v1",
        ],
        persistence=[
            "persist.ios.launchd.v1", "persist.ios.launchagent.v1",
            "persist.ios.tweak_adjacent.v1", "persist.ios.container.v1",
        ],
        evasion=[
            "evade.ios.jailbreak.v1", "evade.ios.file_mask.v1",
            "evade.ios.ssl_pinning.v1", "evade.ios.antidebug.v1",
        ],
        tasking=[
            "task.shell.v1", "task.file_download.v1", "task.file_upload.v1",
            "task.screenshot.v1", "task.control.v1", "task.implant_control.v1",
        ],
        exfil=["exfil.https.v1", "exfil.dns.v1", "exfil.domain_front.v1"],
        c2_transports=["HTTPS", "DNS tunnel"],
        notes="Requires jailbroken or unlocked target for full surface",
    ),
    PlatformProfile(
        platform_id="windows",
        name="Windows",
        probe_signals=["os_build", "patch_level", "av_edr", "domain_membership", "privilege"],
        chain_classes=[
            "chain.win.userland_esc.v1", "chain.win.uac_bypass.v1", "chain.win.token_manip.v1",
        ],
        collectors=[
            "collect.win.dpapi.v1", "collect.win.filesystem.v1", "collect.win.registry.v1",
            "collect.win.screenshot.v1", "collect.win.keylog.v1", "collect.win.browser.v1",
        ],
        persistence=[
            "persist.win.scheduled_task.v1", "persist.win.service.v1",
            "persist.win.run_key.v1", "persist.win.wmi.v1",
            "persist.win.com_hijack.v1", "persist.win.startup.v1",
        ],
        evasion=[
            "evade.win.etw.v1", "evade.win.amsi.v1", "evade.win.edr_hooks.v1",
            "evade.win.lolbin.v1",
        ],
        tasking=[
            "task.shell.v1", "task.file_download.v1", "task.file_upload.v1",
            "task.screenshot.v1", "task.keylog_stream.v1", "task.control.v1",
            "task.implant_control.v1",
        ],
        exfil=["exfil.https.v1", "exfil.dns.v1", "exfil.smb.v1", "exfil.cloud.v1"],
        c2_transports=["HTTPS", "SMB named pipe", "DNS tunnel"],
    ),
    PlatformProfile(
        platform_id="linux",
        name="Linux",
        probe_signals=["kernel_version", "distro", "patch_level", "container", "privilege"],
        chain_classes=[
            "chain.linux.kernel_lpe.v1", "chain.linux.sudo_abuse.v1", "chain.linux.container_escape.v1",
        ],
        collectors=[
            "collect.linux.ssh_keys.v1", "collect.linux.creds_files.v1",
            "collect.linux.filesystem.v1", "collect.linux.process.v1",
            "collect.linux.network.v1",
        ],
        persistence=[
            "persist.linux.systemd_user.v1", "persist.linux.systemd_system.v1",
            "persist.linux.cron.v1", "persist.linux.shell_rc.v1",
            "persist.linux.ld_preload.v1",
        ],
        evasion=[
            "evade.linux.proc_mask.v1", "evade.linux.timestomp.v1", "evade.linux.log_bypass.v1",
        ],
        tasking=[
            "task.shell.v1", "task.file_download.v1", "task.file_upload.v1",
            "task.control.v1", "task.implant_control.v1",
        ],
        exfil=["exfil.https.v1", "exfil.dns.v1", "exfil.icmp.v1"],
        c2_transports=["HTTPS", "DNS tunnel", "ICMP"],
    ),
]


def capability_matrix() -> Dict[str, Any]:
    """Authoritative matrix: rows=families, columns=platforms."""
    families = [
        "exploitation", "collection", "persistence", "evasion",
        "tasking", "exfil", "c2_transport",
    ]
    matrix: Dict[str, Dict[str, Any]] = {}
    for fam in families:
        matrix[fam] = {}
        for p in PLATFORMS:
            if fam == "exploitation":
                matrix[fam][p.platform_id] = p.chain_classes
            elif fam == "collection":
                matrix[fam][p.platform_id] = p.collectors
            elif fam == "persistence":
                matrix[fam][p.platform_id] = p.persistence
            elif fam == "evasion":
                matrix[fam][p.platform_id] = p.evasion
            elif fam == "tasking":
                matrix[fam][p.platform_id] = p.tasking
            elif fam == "exfil":
                matrix[fam][p.platform_id] = p.exfil
            elif fam == "c2_transport":
                matrix[fam][p.platform_id] = p.c2_transports
    return {
        "platforms": [p.platform_id for p in PLATFORMS],
        "matrix": matrix,
        "profiles": [asdict(p) for p in PLATFORMS],
    }


def main() -> None:
    print(json.dumps(capability_matrix(), indent=2))


if __name__ == "__main__":
    main()

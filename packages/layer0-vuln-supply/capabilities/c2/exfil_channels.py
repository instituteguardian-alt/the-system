#!/usr/bin/env python3
"""Phase 9 — Exfil channel library with health contract and failover metadata."""

from __future__ import annotations

import json
from dataclasses import dataclass, asdict, field
from typing import List, Dict, Any


@dataclass
class ExfilChannel:
    capability_id: str
    version: str
    name: str
    carrier: str
    capacity_bytes_per_min: int
    latency_class: str  # low | medium | high
    reliability_base: float
    detection_surface: str
    preconditions: List[str]
    failure_taxonomy: List[str]
    health_signal: str = "exfil.channel.health"
    control_surface: str = "togglable"
    category: str = "exfil"
    telemetry: List[str] = field(
        default_factory=lambda: ["exfil.channel.attempt", "exfil.channel.outcome", "exfil.bytes"]
    )


CHANNELS: List[ExfilChannel] = [
    ExfilChannel("exfil.https.v1", "1.0.0", "https_beacon", "TLS fronted endpoint",
                 5_000_000, "low", 0.92, "medium",
                 ["network", "dns"], ["tls_block", "cert_pin", "timeout"]),
    ExfilChannel("exfil.dns.v1", "1.0.0", "dns_tunnel", "DNS queries to controlled zone",
                 30_000, "high", 0.70, "low",
                 ["dns_egress"], ["dns_filtered", "rate_limit"]),
    ExfilChannel("exfil.domain_front.v1", "1.0.0", "domain_fronting", "SNI vs Host via CDN",
                 2_000_000, "low", 0.80, "low",
                 ["cdn_path"], ["front_blocked", "sni_inspect"]),
    ExfilChannel("exfil.stego.v1", "1.0.0", "image_steganography", "PNG LSB via image host",
                 10_000, "high", 0.55, "low",
                 ["image_host"], ["host_down", "content_scan"]),
    ExfilChannel("exfil.cloud.v1", "1.0.0", "cloud_storage", "object-storage write/read",
                 3_000_000, "medium", 0.85, "medium",
                 ["cloud_creds"], ["auth_fail", "quota"]),
    ExfilChannel("exfil.icmp.v1", "1.0.0", "icmp_echo", "ICMP echo payload",
                 20_000, "medium", 0.50, "medium",
                 ["icmp_allowed"], ["icmp_blocked", "payload_strip"]),
    ExfilChannel("exfil.smb.v1", "1.0.0", "smb_share", "internal-share write",
                 4_000_000, "low", 0.75, "medium",
                 ["smb_reachable", "internal"], ["auth_fail", "share_missing"]),
    ExfilChannel("exfil.email.v1", "1.0.0", "email", "SMTP/API to controlled mailbox",
                 50_000, "high", 0.60, "low",
                 ["smtp_or_api"], ["auth_fail", "spam_drop"]),
]


def export() -> Dict[str, Any]:
    return {"count": len(CHANNELS), "channels": [asdict(c) for c in CHANNELS]}


def main() -> None:
    print(json.dumps(export(), indent=2))


if __name__ == "__main__":
    main()

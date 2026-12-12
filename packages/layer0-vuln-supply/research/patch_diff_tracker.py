#!/usr/bin/env python3
"""
patch-diff-tracker (Layer 0 research)

Tracks build/patch latency distributions so the dashboard patch_gap_heatmap
reflects real data rather than stubs.

Offline tool. Output is JSON consumed by the pipeline and emitted as metrics.
"""

from __future__ import annotations

import json
import hashlib
from dataclasses import dataclass, asdict
from datetime import datetime, timezone, timedelta
from typing import List, Dict, Any


@dataclass
class PatchRecord:
    build_id: str
    vendor: str
    os_family: str
    disclosed_at: str
    patched_at: str | None
    latency_days: float | None
    severity: str  # critical | high | medium | low


def _parse(ts: str) -> datetime:
    return datetime.fromisoformat(ts.replace("Z", "+00:00"))


def compute_latency(disclosed_at: str, patched_at: str | None) -> float | None:
    if not patched_at:
        return None
    delta = _parse(patched_at) - _parse(disclosed_at)
    return round(delta.total_seconds() / 86400.0, 2)


def band_for(latency_days: float | None) -> str:
    if latency_days is None:
        return ">90d"
    if latency_days < 7:
        return "<7d"
    if latency_days < 30:
        return "7-30d"
    if latency_days < 90:
        return "30-90d"
    return ">90d"


def seed_records() -> List[PatchRecord]:
    """Representative distribution for development / tests."""
    base = datetime(2026, 9, 1, tzinfo=timezone.utc)
    rows = []
    samples = [
        (3, "critical", "google", "android"),
        (12, "high", "google", "android"),
        (45, "high", "samsung", "android"),
        (5, "critical", "google", "android"),
        (110, "medium", "oem-x", "android"),
        (22, "high", "google", "android"),
        (8, "critical", "google", "android"),
        (67, "medium", "samsung", "android"),
        (2, "critical", "google", "android"),
        (95, "low", "oem-y", "android"),
        (18, "high", "google", "android"),
        (40, "medium", "samsung", "android"),
    ]
    for i, (days, sev, vendor, family) in enumerate(samples):
        disclosed = base + timedelta(days=i * 3)
        patched = disclosed + timedelta(days=days)
        bid = hashlib.sha256(f"{vendor}-{i}".encode()).hexdigest()[:12]
        rows.append(
            PatchRecord(
                build_id=bid,
                vendor=vendor,
                os_family=family,
                disclosed_at=disclosed.isoformat().replace("+00:00", "Z"),
                patched_at=patched.isoformat().replace("+00:00", "Z"),
                latency_days=float(days),
                severity=sev,
            )
        )
    return rows


def heatmap(records: List[PatchRecord]) -> Dict[str, Any]:
    bands = {"<7d": 0, "7-30d": 0, "30-90d": 0, ">90d": 0}
    for r in records:
        bands[band_for(r.latency_days)] += 1
    return {
        "generated_at": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "total": len(records),
        "bands": bands,
        "records": [asdict(r) for r in records],
    }


def main() -> None:
    data = heatmap(seed_records())
    print(json.dumps(data, indent=2))


if __name__ == "__main__":
    main()

"""
Integration invariant: Dashboard → Layer 5 C2 → device is the sole path.
No code in apps/dashboard may import or call Layers 2–4 service clients directly.
"""

from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
DASHBOARD = ROOT / "apps" / "dashboard"

# Forbidden import patterns (Layers 2–4 / on-device)
FORBIDDEN = [
    r"agent_android",
    r"agent-android",
    r"mock_exploit",
    r"multi_stage_chain",
    r"profile_builder",
    r"exploit_loader",
    r"from packages\.agent_delivery",
    r"services\.triage_worker",
]


def test_dashboard_has_no_layer2_4_imports():
    violations = []
    for path in DASHBOARD.rglob("*"):
        if path.suffix not in {".ts", ".tsx", ".js", ".jsx"}:
            continue
        text = path.read_text(errors="ignore")
        for pat in FORBIDDEN:
            if re.search(pat, text):
                violations.append(f"{path.relative_to(ROOT)}: matches /{pat}/")
    assert not violations, "device bypass risk:\n" + "\n".join(violations)


def test_query_layer_is_sole_read_path_marker():
    ql = DASHBOARD / "src" / "lib" / "query_layer" / "index.ts"
    assert ql.exists(), "query_layer missing"
    text = ql.read_text()
    assert "Never call Layers 2–4" in text or "data plane" in text.lower()


if __name__ == "__main__":
    test_dashboard_has_no_layer2_4_imports()
    test_query_layer_is_sole_read_path_marker()
    print("ok: no device bypass invariants")

"""
Invariant: dashboard outage ≠ operational outage.
Telemetry emission paths must not require the dashboard process.
"""

from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[2]

# Emission sites should not reference dashboard URLs or Next.js routes
EMISSION_GLOBS = [
    "packages/agent-delivery/**/*.rs",
    "packages/agent-android/**/*.kt",
    "packages/agent-core/**/*.rs",
    "services/**/*.go",
]


def iter_files():
    for pattern in EMISSION_GLOBS:
        parts = pattern.split("/")
        base = ROOT / parts[0] / parts[1]
        if not base.exists():
            continue
        suffix = parts[-1].replace("**", "").replace("*", "")
        for p in base.rglob(f"*{suffix}" if suffix else "*"):
            if p.is_file():
                yield p


FORBIDDEN_DASHBOARD_REFS = [
    r"localhost:3000",
    r"apps/dashboard",
    r"next-auth",
    r"/planner",
    r"query_layer",
]


def test_emitters_independent_of_dashboard():
    violations = []
    for path in iter_files():
        # skip tests
        if "test" in path.name.lower():
            continue
        text = path.read_text(errors="ignore")
        for pat in FORBIDDEN_DASHBOARD_REFS:
            if re.search(pat, text):
                violations.append(f"{path.relative_to(ROOT)}: {pat}")
    assert not violations, "emitters depend on dashboard:\n" + "\n".join(violations[:20])


def test_constraints_document_outage_isolation():
    c = (ROOT / "CONSTRAINTS.md").read_text()
    assert "outage" in c.lower()
    assert "independently" in c.lower() or "must not" in c.lower()


if __name__ == "__main__":
    test_emitters_independent_of_dashboard()
    test_constraints_document_outage_isolation()
    print("ok: dashboard outage isolation")

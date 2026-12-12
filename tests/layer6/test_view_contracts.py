"""
View contract tests — required routes and query_layer usage exist.
"""

from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
APP = ROOT / "apps" / "dashboard" / "src" / "app"

REQUIRED_ROUTES = [
    "page.tsx",  # overview
    "planner/page.tsx",
    "exploitation/page.tsx",
    "implant/page.tsx",
    "c2/page.tsx",
    "operations/page.tsx",
    "delivery/page.tsx",
    "audit/page.tsx",
]


def test_required_views_exist():
    missing = [r for r in REQUIRED_ROUTES if not (APP / r).exists()]
    assert not missing, f"missing views: {missing}"


def test_overview_mentions_layer0_coverage():
    text = (APP / "page.tsx").read_text()
    assert "coverage" in text.lower() or "Chain coverage" in text
    assert "patch" in text.lower() or "heatmap" in text.lower()


def test_planner_is_control_surface():
    text = (APP / "planner" / "page.tsx").read_text()
    assert "Vector Health" in text or "vector" in text.lower()
    assert "policy" in text.lower()


if __name__ == "__main__":
    test_required_views_exist()
    test_overview_mentions_layer0_coverage()
    test_planner_is_control_surface()
    print("ok: view contracts")

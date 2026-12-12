"""
Layer 6 RBAC contract tests — least privilege, view ≠ control.
"""

from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[2]
RBAC = ROOT / "apps" / "dashboard" / "src" / "lib" / "rbac.ts"


def load_matrix():
    text = RBAC.read_text()
    # crude extract of action -> roles lines
    actions = re.findall(r'"([\w.]+)":\s*\[([^\]]+)\]', text)
    matrix = {}
    for action, roles_raw in actions:
        roles = re.findall(r'"(\w+)"', roles_raw)
        matrix[action] = roles
    return matrix


def test_read_actions_broader_than_control():
    m = load_matrix()
    reads = [a for a in m if a.endswith(".read")]
    controls = [a for a in m if not a.endswith(".read")]
    assert reads, "no read actions"
    assert controls, "no control actions"
    # auditor should appear on some reads but not on policy.issue
    assert "auditor" in m.get("audit.read", [])
    assert "auditor" not in m.get("policy.issue", [])
    assert "admin" in m.get("policy.issue", [])


def test_view_does_not_grant_control_by_default():
    m = load_matrix()
    # planner.read must not be sufficient for planner.policy.write
    assert m.get("planner.read") != m.get("planner.policy.write")
    assert "operator" in m.get("planner.read", [])
    assert "operator" not in m.get("planner.policy.write", [])


def test_compliance_export_restricted():
    m = load_matrix()
    roles = m.get("compliance.export", [])
    assert "admin" in roles
    assert "operator" not in roles


if __name__ == "__main__":
    test_read_actions_broader_than_control()
    test_view_does_not_grant_control_by_default()
    test_compliance_export_restricted()
    print("ok: rbac contracts")

"""
Audit integrity — append-only WORM trigger present; hash chain fields required.
"""

from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def test_worm_trigger_exists():
    path = ROOT / "infra" / "migrations" / "025_audit_logs_immutable.sql"
    assert path.exists()
    text = path.read_text()
    assert "audit_logs_immutable" in text
    assert "UPDATE" in text and "DELETE" in text


def test_audit_table_has_hash_chain():
    # defined in triage-worker migrations
    path = ROOT / "services" / "triage-worker" / "internal" / "db" / "migrations" / "003_policies_and_audit.sql"
    text = path.read_text()
    assert "prev_hash" in text
    assert "record_hash" in text
    assert "seq" in text


def test_planner_writes_go_through_audit():
    planner = ROOT / "services" / "delivery-orchestrator" / "internal" / "planner" / "planner.go"
    text = planner.read_text()
    assert "appendAudit" in text
    assert "SetChainSelectionPolicy" in text
    assert "SetVectorHealth" in text


if __name__ == "__main__":
    test_worm_trigger_exists()
    test_audit_table_has_hash_chain()
    test_planner_writes_go_through_audit()
    print("ok: audit integrity")

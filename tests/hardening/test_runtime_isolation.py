"""Hardening checks: runtime isolation docs and module presence."""

from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def test_implant_runtime_exists():
    p = ROOT / "packages/agent-android/src/main/kotlin/com/myapp/agent/runtime/ImplantRuntime.kt"
    assert p.exists()
    text = p.read_text()
    assert "safe(" in text
    assert "Watchdog" in text
    assert "BeaconScheduler" in text
    assert "EvasionBootstrap" in text


def test_circuit_breaker_present():
    p = ROOT / "packages/agent-android/src/main/kotlin/com/myapp/agent/runtime/CircuitBreaker.kt"
    assert p.exists()
    assert "HALF_OPEN" in p.read_text()


def test_agent_application_uses_runtime():
    p = ROOT / "packages/agent-android/src/main/kotlin/com/myapp/agent/AgentApplication.kt"
    assert "ImplantRuntime.start" in p.read_text()


def test_nspof_doc():
    p = ROOT / "cross-cutting/hardening/NO_SINGLE_POINT_OF_FAILURE.md"
    assert p.exists()
    assert "single point" in p.read_text().lower() or "No single" in p.read_text()


if __name__ == "__main__":
    test_implant_runtime_exists()
    test_circuit_breaker_present()
    test_agent_application_uses_runtime()
    test_nspof_doc()
    print("ok: hardening isolation")

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo "== Phase 6 invariants =="
python3 tests/invariants/test_no_device_bypass.py
python3 tests/invariants/test_dashboard_outage_isolation.py
python3 tests/layer6/test_rbac.py
python3 tests/layer6/test_audit_integrity.py
python3 tests/layer6/test_view_contracts.py
echo "== Hardening =="
python3 tests/hardening/test_runtime_isolation.py
echo "== Layer 0 Python catalogs =="
python3 -m py_compile packages/layer0-vuln-supply/capabilities/c2/framing.py
python3 packages/layer0-vuln-supply/capabilities/c2/framing.py >/dev/null
python3 packages/layer0-vuln-supply/broker/interface.py >/dev/null
echo "ALL VERIFY CHECKS PASSED"

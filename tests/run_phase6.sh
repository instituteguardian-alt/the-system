#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo "== invariants =="
python3 tests/invariants/test_no_device_bypass.py
python3 tests/invariants/test_dashboard_outage_isolation.py
echo "== layer6 =="
python3 tests/layer6/test_rbac.py
python3 tests/layer6/test_audit_integrity.py
python3 tests/layer6/test_view_contracts.py
echo "ALL PHASE 6 TESTS PASSED"

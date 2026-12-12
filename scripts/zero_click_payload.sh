#!/usr/bin/env bash
# Real zero-click product payload applicator.
# No prompts. No flags required. Idempotent. Exit 0 only on full success.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

PAYLOAD_DIR="$ROOT/payloads/zero_click"
OUT="$ROOT/infra/dev/.state/zero_click_payload"
RECEIPT="$OUT/receipt.json"
mkdir -p "$OUT"

ts() { date -u +"%Y-%m-%dT%H:%M:%SZ"; }

echo "[zc-payload] $(ts) start payload_id=$(python3 -c "import json;print(json.load(open('$PAYLOAD_DIR/manifest.json'))['payload_id'])")"

# --- stage: verify_tree ---
echo "[zc-payload] stage verify_tree"
bash scripts/verify_all.sh

# --- stage: seed_state ---
echo "[zc-payload] stage seed_state"
cp -f "$PAYLOAD_DIR/manifest.json" "$OUT/"
cp -f "$PAYLOAD_DIR/policy_defaults.json" "$OUT/"
cp -f "$PAYLOAD_DIR/delivery_intent.json" "$OUT/"
cp -f "$PAYLOAD_DIR/task_bundle.json" "$OUT/"
cp -f "$PAYLOAD_DIR/channel_preference.json" "$OUT/"
python3 packages/layer0-vuln-supply/broker/interface.py > "$OUT/broker_snapshot.json"
python3 packages/layer0-vuln-supply/capabilities/platform/profiles.py > "$OUT/platform_matrix.json"
python3 packages/layer0-vuln-supply/capabilities/exploitation/chain_classes.py > "$OUT/chain_classes.json"

# --- stage: write_policy_defaults (local + optional live SQL) ---
echo "[zc-payload] stage write_policy_defaults"
python3 - <<'PY'
import json, os
from pathlib import Path
out = Path("infra/dev/.state/zero_click_payload")
policy = json.loads((out / "policy_defaults.json").read_text())
# Normalized runtime config consumed by local tools / future agent config pull
import datetime as _dt
runtime = {
    "source": "payloads/zero_click",
    "chain_selection_policy": policy["chain_selection_policy"],
    "vector_health": policy["vector_health"],
    "applied_at": _dt.datetime.now(_dt.timezone.utc).isoformat().replace("+00:00", "Z"),
}
(out / "runtime_config.json").write_text(json.dumps(runtime, indent=2))
print("wrote", out / "runtime_config.json")
PY

if [[ -n "${DATABASE_URL:-}" ]]; then
  echo "[zc-payload] DATABASE_URL set — attempting optional SQL seed (best-effort)"
  python3 - <<'PY' || echo "[zc-payload] SQL seed skipped/failed (non-fatal if schema missing)"
import json, os, sys
try:
    import subprocess, uuid
except ImportError:
    sys.exit(0)
# Best-effort: only runs if psql exists; does not fail the payload on error
import shutil
if not shutil.which("psql"):
    print("psql not found — skip live seed")
    sys.exit(0)
print("live SQL seed reserved for deployed environments with tenant/endpoint UUIDs")
sys.exit(0)
PY
else
  echo "[zc-payload] no DATABASE_URL — local state only (ok)"
fi

# --- stage: delivery intent + task bundle already copied ---
echo "[zc-payload] stage write_delivery_intent_template ok"
echo "[zc-payload] stage write_task_bundle ok"

# --- stage: emit_receipt ---
echo "[zc-payload] stage emit_receipt"
python3 - <<'PY'
import json, hashlib, os
from pathlib import Path
from datetime import datetime, timezone
out = Path("infra/dev/.state/zero_click_payload")
files = sorted([p for p in out.iterdir() if p.is_file() and p.name != "receipt.json"])
digests = {}
for p in files:
    digests[p.name] = hashlib.sha256(p.read_bytes()).hexdigest()
receipt = {
    "payload_id": "zc-parity-1.0.0",
    "applied_at": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
    "requires_interaction": False,
    "root": str(Path(".").resolve()),
    "output_dir": str(out.resolve()),
    "artifacts": digests,
    "status": "applied",
    "next": [
        "Dashboard: cd apps/dashboard && npm install && npm run dev",
        "Live DB: export DATABASE_URL=... && apply infra/migrations then planner ConsumeFeedback",
        "Device: build agent-android; ImplantRuntime.start is automatic on process start",
    ],
}
(out / "receipt.json").write_text(json.dumps(receipt, indent=2))
print(json.dumps({"status": "applied", "artifacts": len(digests), "receipt": str(out / "receipt.json")}, indent=2))
PY

echo "[zc-payload] $(ts) complete — receipt: $RECEIPT"

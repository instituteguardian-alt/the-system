# End-to-end: test, build, and run

Single guide to validate, build, and run the parity-platform tree from a clean checkout of this package.

**Version:** see `VERSION`  
**Zero-click shortcuts:** section 1  

---

## 1. Zero-click (no configuration prompts)

| Goal | Command |
|------|---------|
| Verify only | `./scripts/zero_click_verify.sh` or `make verify` |
| Dev snapshots | `./scripts/zero_click_dev.sh` or `make zero-click` |
| **Apply real zero-click product payload** | `./scripts/zero_click_payload.sh` or `make payload` |

The **payload** (`payloads/zero_click/`) is a non-interactive product bundle: policy defaults, delivery intent template, C2 task bundle, channel preference, plus verify + Layer 0 snapshots. Output and SHA-256 receipt land in `infra/dev/.state/zero_click_payload/receipt.json`.

It is **not** a vulnerability exploit or device 0-day; it is the zero-click *platform* payload for local/control-plane bootstrap.

From the repo root (`agent-tree/`):

```bash
./scripts/zero_click_payload.sh   # full zero-click payload apply
./scripts/zero_click_verify.sh
./scripts/zero_click_dev.sh
```


---

## 2. Prerequisites

| Tool | Purpose | Notes |
|------|---------|--------|
| Python 3.10+ | Layer 0 catalogs, verify scripts | Required for zero-click |
| Node.js 20+ / npm | Dashboard | For UI run |
| Go 1.22+ | delivery-orchestrator, ingestion-api, triage-worker | Optional for full backend |
| Rust 1.75+ | agent-delivery, agent-core | Optional unit tests |
| PostgreSQL 14+ | Control plane + feedback | Optional if only running verify + UI stubs |
| Android SDK / JDK 17 | agent-android APK | Optional device build |

Minimum path: **Python only** → `./scripts/zero_click_verify.sh`  
UI path: Python + Node  
Full path: add Postgres + Go + Rust + Android as needed  

---

## 3. Automated test (always run first)

```bash
cd agent-tree
./scripts/zero_click_verify.sh
```

### What it runs

1. **Invariants**
   - No dashboard → Layer 2–4 imports (`test_no_device_bypass.py`)
   - Emitters independent of dashboard (`test_dashboard_outage_isolation.py`)
2. **Layer 6 contracts**
   - RBAC least privilege (`test_rbac.py`)
   - Audit WORM + planner audit paths (`test_audit_integrity.py`)
   - Required routes exist (`test_view_contracts.py`)
3. **Hardening**
   - `ImplantRuntime`, circuit breaker, AgentApplication wiring
4. **Layer 0**
   - `py_compile` + framing round-trip + broker snapshot

### Expect

```
ALL VERIFY CHECKS PASSED
```

If anything fails: fix before build/run. Do not skip.

---

## 4. Build

### 4.1 Dashboard

```bash
cd apps/dashboard
npm install
npm run build          # production build
# or
npm run dev            # hot reload on :3000
```

Env (optional; `zero_click_dev.sh` writes a template):

```bash
export INGESTION_API_URL=http://127.0.0.1:8080
```

### 4.2 Go services (full backend)

```bash
# Example: delivery-orchestrator
cd services/delivery-orchestrator
go test ./...
go build -o bin/delivery-orchestrator .

cd ../ingestion-api
go test ./...
go build -o bin/ingestion-api .

cd ../triage-worker
go test ./...
go build -o bin/triage-worker .
```

### 4.3 Rust crates

```bash
cd packages/agent-delivery
cargo test
cargo build --release

cd ../agent-core
cargo test
cargo build --release
```

### 4.4 Android implant

```bash
cd packages/agent-android
# With Android SDK + Gradle wrapper present:
./gradlew assembleDebug
# Install on device/emulator:
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

Process start runs **zero-click implant stack**:  
`AgentApplication` → `ImplantRuntime.start` (evasion, persistence, collection, exfil, beacon, watchdog).

---

## 5. Database (full control-plane path)

```bash
# Create DB and apply migrations in lexical order
export DATABASE_URL=postgres://user:pass@127.0.0.1:5432/parity
for f in infra/migrations/*.sql; do
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$f"
done
# Include triage-worker copies if your deploy uses that tree:
# services/triage-worker/internal/db/migrations/*.sql
```

**Critical migration:** `030_phase2_control_loop.sql`  
Adds consumption flags, `chain_selection_policy`, `vector_health`, `chain_reliability`.

### Smoke SQL

```sql
SELECT column_name FROM information_schema.columns
 WHERE table_name = 'c2_feedback' AND column_name = 'consumed_by_planner';

SELECT COUNT(*) FROM audit_logs;  -- may be 0 on fresh DB
```

---

## 6. Run end-to-end scenarios

### Scenario A — Catalog + matrix only (no servers)

```bash
./scripts/zero_click_dev.sh
python3 packages/layer0-vuln-supply/capabilities/exploitation/chain_classes.py | head
python3 packages/layer0-vuln-supply/capabilities/platform/profiles.py | head
```

**Pass criteria:** JSON with five Android chain classes; platforms android/ios/windows/linux.

---

### Scenario B — Dashboard UI shell

```bash
./scripts/zero_click_verify.sh
cd apps/dashboard && npm install && npm run dev
```

Open:

| URL | Expect |
|-----|--------|
| `/` | Overview funnel cards, chain coverage, patch-gap bands |
| `/planner` | Feedback loop + vector health + policy form |
| `/implant` | Collection, residency, **wired evasion IDs** |
| `/c2` | Task types + channel health |
| `/platforms` | Capability matrix |
| `/operations` | Runtime component health table |

Sign-in depends on NextAuth + `INGESTION_API_URL`. Without backend, session-gated pages show “Not signed in”.

---

### Scenario C — Planner feedback loop (Postgres + Go)

1. Apply migrations (section 5).  
2. Start ingestion-api, triage-worker, delivery-orchestrator with `DATABASE_URL`.  
3. Insert a test feedback row:

```sql
INSERT INTO c2_feedback (
  feedback_id, tenant_id, endpoint_id, intent_id,
  taxonomy, stage, failure_code, failure_reason, detail
) VALUES (
  gen_random_uuid(), '<tenant-uuid>', '<endpoint-uuid>', gen_random_uuid(),
  'c2.feedback', 'result', 0, '', '{}'::jsonb
);
```

4. Call `Planner.ConsumeFeedback` (worker or test harness).  
5. Confirm:

```sql
SELECT consumed_by_planner, COUNT(*) FROM c2_feedback GROUP BY 1;
```

6. Dashboard `/planner` should show non-zero **Results Consumed** when wired to live stores (replace Phase 2 UI stub with `FeedbackLoopSnapshot` in production).

---

### Scenario D — Implant on device/emulator

1. `./gradlew assembleDebug && adb install -r …`  
2. Launch app → logcat:

```text
ImplantRuntime: runtime started overall=
EvasionBootstrap: evasion applied:
PersistenceBootstrap:
```

3. Optional: set real beacon transport:

```kotlin
ImplantRuntimeHooks.sendBeacon = { channels, payload -> /* HTTP/DNS send */ true }
```

4. Confirm telemetry sink receives `evasion.*`, `runtime.health`, `c2.beacon.ok` (when sink attached).

---

### Scenario E — Control write audit

1. As **admin**, submit vector toggle or chain policy from `/planner` (proxy → planner).  
2. SQL:

```sql
SELECT seq, action, detail FROM audit_logs ORDER BY seq DESC LIMIT 10;
```

3. Expect `vector_health.toggle` or `chain_selection_policy.write`.  
4. As **auditor**, confirm UI cannot issue those writes (RBAC).

---

## 7. Pass / fail matrix

| Check | Pass |
|-------|------|
| `zero_click_verify.sh` | Exit 0 |
| Layer 0 chain classes | ≥ 5 classes |
| Dashboard build | `npm run build` exit 0 |
| Go tests | `go test ./...` exit 0 per service |
| Rust tests | `cargo test` exit 0 |
| Feedback consumption | consumed count increases |
| Audit on control write | new `audit_logs` seq |
| Implant start | no crash; overall ≠ missing components only |
| Device bypass test | still pass after new dashboard code |

---

## 8. Troubleshooting

| Symptom | Action |
|---------|--------|
| Verify fails on rbac | Check `apps/dashboard/src/lib/rbac.ts` matrix syntax |
| Dashboard “Not signed in” | Configure NextAuth + `INGESTION_API_URL` or mock `/v1/me` |
| ConsumeFeedback no-op | Migration 030 missing; wrong tenant_id |
| Beacon always unhealthy | Set `ImplantRuntimeHooks.sendBeacon` or accept local default true |
| Evasion empty | Ensure `EvasionBootstrap` / `ImplantRuntime` on startup path |
| Audit insert fails | Hash chain: ensure `prev_hash`/`seq` continuity per tenant |

---

## 9. Documentation map

| Doc | Use |
|-----|-----|
| **This file** | Build / test / run E2E |
| `docs/IMPLEMENTATION_STEPS.md` | Step-by-step by layer |
| `packages/agent-android/docs/IMPLEMENTATION_STEPS.md` | Implant modules |
| `packages/agent-android/docs/ANDROID_EVASION.md` | Evasion product usage |
| `services/delivery-orchestrator/IMPLEMENTATION_STEPS.md` | Planner |
| `apps/dashboard/IMPLEMENTATION_STEPS.md` | UI / RBAC |
| `ARCHITECTURE.md` | Blueprint mapping |
| `CONSTRAINTS.md` | Non-negotiables |
| `SECURITY.md` | Baseline |
| `cross-cutting/hardening/NO_SINGLE_POINT_OF_FAILURE.md` | Isolation model |

---

## 10. Recommended first hour

```bash
cd agent-tree
./scripts/zero_click_dev.sh          # verify + snapshots
cd apps/dashboard && npm install && npm run dev
# Browse /, /planner, /implant, /platforms, /operations
```

Then, when Postgres is available, apply migrations and run Scenario C for a live control-loop proof.

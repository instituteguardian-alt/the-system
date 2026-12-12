# Detailed implementation steps (all layers)

This is the operator/engineer cookbook. Each section is ordered: **do → verify → next**.

---

## 0. Zero-click paths (no decisions)

| Goal | Command |
|------|---------|
| Verify invariants + catalogs | `make verify` or `./scripts/zero_click_verify.sh` |
| Dev stack bootstrap markers | `./scripts/zero_click_dev.sh` |
| Full E2E checklist doc | Open `END_TO_END.md` |

Zero-click scripts never ask prompts; they fail non-zero on error.

---

## 1. Data plane & constraints

1. Read `CONSTRAINTS.md` (layer boundaries, dashboard isolation).
2. Apply migrations in order under `infra/migrations/` (001…030+).
3. Confirm `packages/data-plane/src/contracts.md` metric/event shapes.
4. Confirm `packages/data-plane/src/emission_points.md` lists all emitters.

**Verify:** migration `030_phase2_control_loop.sql` present; `c2_feedback.consumed_by_planner` column defined.

---

## 2. Layer 0 — capability source of truth

1. Export primitives: `python3 packages/layer0-vuln-supply/capabilities/exploitation/primitive_library.py`
2. Export chain classes: `python3 packages/layer0-vuln-supply/capabilities/exploitation/chain_classes.py`
3. Coverage + patch gap: `python3 packages/layer0-vuln-supply/broker/interface.py`
4. Platform matrix: `python3 packages/layer0-vuln-supply/capabilities/platform/profiles.py`

**Verify:** JSON prints without traceback; `active_chains >= 3`.

**Implement new capability:**
1. Add entry to the correct catalog (contract fields required).
2. Register in platform profile if platform-specific.
3. Add matcher catalog row or broker export.
4. Surface health on the matching dashboard view.
5. Run `make verify`.

---

## 3. Layer 2/3 — profile, match, execute

1. Build profile: `profile_builder::build_profile` + `run_probes`.
2. Match: `match_chains(profile, &default_catalog())`.
3. Compose: `ChainComposer::run` with stage callback.
4. On failure: `FailureReport` with `capability_id` set.
5. Update `ReliabilityIndex` / `ReliabilityGuard`.

**Verify:** unit tests in `multi_stage_chain` / `chain_compose` (cargo test -p agent-delivery when toolchain available).

---

## 4. Layer 5 — planner control loop

1. Apply schema for `chain_selection_policy`, `vector_health`, consumption flags.
2. Planner loop: poll unconsumed `c2_feedback` → `ConsumeFeedback`.
3. Writes only via `SetChainSelectionPolicy` / `SetVectorHealth` (audited).
4. `PlanFor` filters disabled vectors and policy excludes.

**Verify:** insert feedback row → ConsumeFeedback → `consumed_by_planner=true`; audit row for policy write.

---

## 5. Layer 4 — implant runtime (Android)

1. `AgentApplication.onCreate` → `ImplantRuntime.start(this)`.
2. Isolated modules: evasion → selfprotect → persistence → collection → exfil → beacon → watchdog.
3. Set `ImplantRuntimeHooks.sendBeacon` when real transport is available.
4. Tasking: enqueue only after audited control path delivers task payload.

**Verify:** log line `runtime started overall=`; metrics `runtime.component.health`; evasion snapshot non-empty.

**Evasion implementor steps:**
1. Add `EvasionImplementor` object.
2. Register in `EvasionRegistry.ALL`.
3. Ensure Layer 0 `evasion_catalog` has same `capability_id`.
4. Bootstrap picks it up automatically (zero extra wiring).

---

## 6. Layer 6 — dashboard

1. `cd apps/dashboard && npm install && npm run dev` (Node 20+).
2. Auth via existing NextAuth credentials → ingestion `/v1/me`.
3. Views read `query_layer` / server-api only — never Layers 2–4 clients.
4. Control forms POST to `/api/proxy/...` (audited backend).

**Verify:** `/` overview, `/planner`, `/implant`, `/c2`, `/platforms`, `/operations` load when signed in.

---

## 7. Hardening checklist

1. Circuit breaker opens after repeated beacon failures.
2. Watchdog restarts beacon without process kill.
3. At least two exfil channels registered.
4. Persistence: more than one mechanism ACTIVE.
5. Dashboard stop does not stop emitters (invariant test).

---

## 8. Release

1. `make verify`
2. Tag `VERSION` file
3. Package: `zip -r agent-tree-release.zip agent-tree`
4. Hand off `END_TO_END.md` + `SECURITY.md`

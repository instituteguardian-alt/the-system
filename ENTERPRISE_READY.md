# Enterprise readiness

## Verified
- Invariant tests (device bypass, dashboard isolation)
- RBAC / audit / view contracts
- Hardening runtime isolation tests
- Layer 0 catalog syntax + framing round-trip

## Patches in this finish
1. `FailureReport.capability_id` — chain classes use string IDs, not UUIDs
2. `chain_compose` failure path sets capability_id correctly
3. Deterministic `chain_id` from capability_id (valid UUID variant bits)
4. Unified verify entrypoint `scripts/verify_all.sh` + Makefile
5. VERSION / CHANGELOG / SECURITY baseline

## Ops
- Runtime health on Operations page (per-component)
- Alert rules include beacon circuit + critical component down
- Runbooks for feedback loop and compliance export

## Known residual (acceptable)
- Dashboard query_layer still seeds dev data when stores empty
- Native multi-stage .so load path remains optional next to Rust driver
- Full E2E network transport injected via ImplantRuntimeHooks.sendBeacon

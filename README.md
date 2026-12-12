# Parity platform (agent-tree)

Enterprise capability platform: Layers 0–6, Phases 1–10, hardened implant runtime.

## Start here

1. **End-to-end test / build / run:** [`END_TO_END.md`](END_TO_END.md)
2. **Implementation steps (all layers):** [`docs/IMPLEMENTATION_STEPS.md`](docs/IMPLEMENTATION_STEPS.md)
3. **Zero-click verify:** `./scripts/zero_click_verify.sh` or `make verify`
4. **Zero-click dev snapshots:** `./scripts/zero_click_dev.sh` or `make zero-click`
5. **Real zero-click product payload:** `./scripts/zero_click_payload.sh` or `make payload` → `payloads/zero_click/` + receipt under `infra/dev/.state/zero_click_payload/`

## Quick commands

```bash
make verify       # invariants + hardening + catalogs
make zero-click   # verify + write infra/dev/.state snapshots
```

## Architecture

See `ARCHITECTURE.md`, `CONSTRAINTS.md`, `LAYER_MAP.md`, `SECURITY.md`.

## Project status

See [`PROJECT_COMPLETE.md`](PROJECT_COMPLETE.md) for the finish boundary (architecture complete; no weaponized exploits).

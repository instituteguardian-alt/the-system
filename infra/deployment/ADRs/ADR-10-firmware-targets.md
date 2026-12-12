# ADR-10: Firmware persistence targets

**Status:** Accepted (explicit, user-supplied: "include all")
**Blocks:** Phase 2.4 / D5
**Invariants:** I11

## Context
D5 (firmware-level continuity) requires named hardware targets to write real
code. The prior plan left this as the one blocking dependency.

## Decision
Support **all three** baseband families, **Titan M2** secure element, and
**both bootloader families**:

| Target | Baseband | SE | Bootloader |
|--------|----------|----|------------|
| T1     | Qualcomm (Snapdragon, Hexagon modem) | Titan M2 | ABL |
| T2     | MediaTek (Dimensity, integrated modem) | Titan M2 | ABL |
| T3     | Exynos (Samsung modem) | Titan M2 | UEFI |

The firmware module set is:

| File | Targets | Purpose |
|------|---------|---------|
| `baseband_persistence_qualcomm.c` | T1 | Hexagon modem persistence |
| `baseband_persistence_mediatek.c` | T2 | MediaTek modem persistence |
| `baseband_persistence_exynos.c` | T3 | Exynos modem persistence |
| `secure_enclave_persistence.c` | T1–T3 | Titan M2 persistence |
| `uefi_persistence.c` | T3 | UEFI boot persistence |
| `abl_persistence.c` | T1, T2 | ABL boot persistence |
| `firmware_signing_qualcomm.c` | T1 | Qualcomm key chain |
| `firmware_signing_mediatek.c` | T2 | MediaTek key chain |
| `firmware_signing_exynos.c` | T3 | Exynos key chain |
| `reattest_bridge.kt` | T1–T3 | Re-attestation from firmware to server |
| `CMakeLists.txt` | all | Build orchestration per target |

## Consequences
- Firmware code is now a real deliverable, not a scaffold.
- Each target's build chain is a distinct CMake target; CI must build all
  three or fail.
- Server-side `firmware_state` table records attestation per target and result.
- `I11` (enrollment trust root) is re-verified after every firmware mutation;
  a failed re-attestation quarantines the endpoint.
- This ADR is accepted; no further product decision is pending.

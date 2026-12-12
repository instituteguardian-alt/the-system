# Firmware module

## What works on host / CI
- File-backed persistence for ABL, UEFI, baseband, and secure-enclave slots
  under `/data/local/tmp/myapp_*.bin` or `/tmp/myapp_*.bin`
- Deterministic software signing MACs (sign/verify round-trip)
- Re-attestation collection from `build.prop` when available

## What requires device images / OEM privilege
- Real ABL misc partition writes
- Qualcomm SCM / Exynos TZ / MediaTek TrustZone signing
- Titan / Citadel secure element ioctl
- Baseband firmware region writes

Host builds compile the software paths so APIs and tests are exercisable.
Production device images must replace the file-backed path with the SoC
driver interface behind the same `fw_*` symbols.

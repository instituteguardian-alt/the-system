# Zygisk lab bridge module (P2 — research fleets only)

Injects a minimal companion SO into **selected** app processes on Magisk /
KernelSU images so a lab observer can forward observed strings into the
agent via the **encrypted** lab bridge (`ENC\tsource\tv1....`).

This module is **not** packaged into the Play/production agent APK.

## Layout
- `module/` — Magisk module metadata (`module.prop`, `zygisk/`)
- `src/main/cpp/` — Zygisk entry (`zygisk.hpp` API) + bridge client

## Build (on a Linux host with NDK)
```bash
$NDK/ndk-build -C src/main/cpp
# copy libs into module/zygisk/<abi>.so
```

## Policy
Target packages are listed in `module/packages.txt`. Empty = no injection.
Never enable on production user devices.

# Phase 10 Complete — Multi-Platform Capability Architecture

**Date:** 2026-12-12

## Deliverables

### Platform profiles
- `capabilities/platform/profiles.py` — Android, iOS, Windows, Linux
  - per-platform probe signals, chains, collectors, persistence, evasion, tasking, exfil, C2 transports
- `capabilities/platform/ios_chains.py` — jailbreak escalation, launchd
- `capabilities/platform/windows_linux_chains.py` — UAC/token/userland; kernel LPE/sudo/container escape

### Capability matrix
- Generated from registry (`capability_matrix()`)
- Dashboard `/platforms` — authoritative matrix view
- Sidebar link under Command

## Capability delta
Platform surface expands from Android-only to four targets. Core matcher/planner/data-plane/Layer 6 unchanged; platforms plug in via the capability contract.

## Program status
Phases 1–10 complete relative to the capability architecture design reference.

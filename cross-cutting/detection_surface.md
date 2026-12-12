# detection_surface.md

## Purpose
Document observable behaviors that defenders may use, and compensating controls.

## Surfaces by layer

| Layer | Surface | Notes | Compensating control |
|-------|---------|-------|----------------------|
| 1 Delivery | Unusual URL / message patterns | Vector-specific | Traffic shaping, cooloff |
| 2 Profiling | Probe timing / syscall mix | env_detect | Rate-limit probes, blend with normal |
| 3 Chain exec | Renderer crashes, sandbox escapes | High signal | Reliability guard, patch-gap awareness |
| 4 Implant | Persistence artifacts, exfil volume | Residency / anti-forensics | Wipe paths, chunked exfil |
| 5 C2 | Beacon cadence, channel switches | Channel health | Jitter, multi-channel |
| 6 Dashboard | N/A to device | Read-only + audited control | RBAC, no device bypass |

## Policy
- New primitives must declare `detection_surface` (low|medium|high) in the Layer 0 catalog.
- Chains with any high-surface primitive require explicit operator acknowledgment before activation.
- Tests assert that detection_notes are present on every active registry entry.

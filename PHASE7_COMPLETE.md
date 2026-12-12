# Phase 7 Complete — Exploitation Capability Architecture

**Date:** 2026-12-12

## Goal

Move from a single chain path to five chain classes with a reusable primitive library,
heap manipulation framework, declared chain composition, and live reliability characterization.

## Deliverables

### Capability contract
- `capabilities/contracts/capability_contract.md` — identity, category, preconditions,
  telemetry, health, control surface, failure taxonomy, detection surface

### Layer 0 — Exploitation capabilities
- `capabilities/exploitation/primitive_library.py` — 16 primitives across
  memory_safety, concurrency, logic, information, escalation
- `capabilities/exploitation/heap_framework.py` — 5 groom strategies
  (msg queue, pipe, timerfd, fd, socket spray)
- `capabilities/exploitation/chain_classes.py` — 5 chain classes:
  renderer-escape, uaf-root, race-root, type-confusion, info-leak-only

### Layer 3 — Composition runtime (agent-delivery)
- `capabilities/chain_compose.rs` — stage sequencing, symbol data-flow, abort-on-failure,
  structured FailureReport, builtin declared chains + unit tests
- `capabilities/heap.rs` — groom plan selection / execution stub for telemetry
- `capabilities/reliability.rs` — ReliabilityIndex keyed by capability × target × build × patch

### Matcher / UI
- `chain_matcher.default_catalog()` exports all five Phase 7 classes with taxonomy
- `/exploitation` view lists chain classes, reliability, detection, failure analysis

## Capability delta
| Before | After |
|--------|-------|
| One multi-stage path | Five chain classes |
| Mock-centric primitives | 16 characterized primitives by vuln class |
| No heap framework | Shared groom strategies |
| Flat reliability | Dimensioned ReliabilityIndex |

## Invariants preserved
- Control toggles only via Layer 6 audited path
- Telemetry independent of dashboard
- Layer 0 remains source of truth for registered capabilities
- No device bypass

## Ready for Phase 8
Implant Capability Architecture — collection, persistence, evasion, self-protection frameworks.

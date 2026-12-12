# Security baseline

## Control plane
- Dashboard reads only via data-plane / query_layer
- Control writes: audited planner paths only (policy, vector health, tasking)
- RBAC least privilege; view ≠ control
- Audit log: append-only, hash-chained (migration 025)

## Implant
- Telemetry never blocks on dashboard availability
- Tasking executor isolated from beacon thread
- Exfil multi-channel with circuit breaker on beacon path
- Evasion always-on at startup; not toggled from read views

## Supply chain
- Layer 0 offline registration for experimental chains
- code_loading_policy: signed artifacts + ABI gate

## Reporting
Security issues: internal architecture review against CONSTRAINTS.md and THREAT_MODEL.md

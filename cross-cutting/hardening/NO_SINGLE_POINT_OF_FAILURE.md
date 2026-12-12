# Hardening — no single point of failure

## Principles
1. **Isolated startup** — each module in `ImplantRuntime.safe`; one throw does not abort others.
2. **Layered persistence** — multiple mechanisms; loss of one ≠ loss of residency.
3. **Multi-channel exfil** — HTTPS + DNS + domain front + cloud; orchestrator failover.
4. **Circuit breakers** — C2 beacon opens after repeated failures; retries after cooloff.
5. **Watchdog** — in-process recover for beacon and other registered subsystems.
6. **Dual scheduling** — BeaconScheduler thread + WorkManager periodic sync.
7. **Health is multi-dimensional** — `HealthRegistry` per component; overall = degraded/partial/healthy.
8. **Dashboard outage isolation** — telemetry never blocks on Layer 6 (existing invariant).
9. **Task isolation** — TaskingExecutor uses a pool; hung task ≠ dead beacon.
10. **Audited control only** — policy/vector toggles cannot be silently flipped by a failed view.

## Critical vs non-critical
| Component | Critical | Failure mode |
|-----------|----------|--------------|
| evasion | yes | degraded overall; implant still runs |
| persistence | yes | degraded; watchdog + WorkManager still schedule |
| beacon | yes | recover via Watchdog restart |
| collection | no | partial; other collectors continue |
| exfil channel N | no | failover to other channels |
| selfprotect | no | reduced stealth only |

## Operator signals
- metric `runtime.component.health{component=...}`
- event `runtime.started`, `runtime.module.failed`, `runtime.watchdog.recover`
- dashboard Operations / Implant health panels consume these via data plane

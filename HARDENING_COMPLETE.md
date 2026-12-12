# Hardening complete — end-to-end wiring

## Added modules
| Module | Path | Role |
|--------|------|------|
| ImplantRuntime | runtime/ImplantRuntime.kt | Isolated ordered startup of all subsystems |
| HealthRegistry | runtime/HealthRegistry.kt | Per-component health aggregation |
| Watchdog | runtime/Watchdog.kt | Detect + recover dead subsystems |
| BeaconScheduler | runtime/BeaconScheduler.kt | Jittered multi-channel beacon |
| CircuitBreaker | runtime/CircuitBreaker.kt | Shed failing dependencies |
| CollectionBootstrap | capabilities/collection/ | Register collectors safely |
| SelfProtectionBootstrap | capabilities/selfprotect/ | Apply self-protect set |
| PersistenceBootstrap | (existing, still used) | Layered residency |
| EvasionBootstrap | (existing, still used) | Always-on evasion set |

## Failure isolation
- Module start wrapped in `safe()` — exceptions reported, not fatal
- Exfil multi-channel + orchestrator failover
- Beacon circuit breaker + watchdog restart
- WorkManager sync remains second scheduling path
- Tasking pool isolated from beacon thread

## Verify
```bash
python3 tests/hardening/test_runtime_isolation.py
```

## Product entry
`AgentApplication` → `ImplantRuntime.start(this)` only.

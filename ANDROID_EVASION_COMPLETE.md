# Android evasion — fully wired

## What was completed
- Per-family implementors for all six Layer 0 Android evasion IDs
- `EvasionRegistry` maps capability_id → implementor
- `EvasionFramework.applyRegistered` + health recheck + snapshot
- `EvasionBootstrap` from `AgentApplication.onCreate`
- Integration with `TraceHiding` and `IndicatorSuppressor`
- `PersistenceBootstrap` layered install on the same startup path
- Product doc: `packages/agent-android/docs/ANDROID_EVASION.md`
- Dashboard `/implant` shows registry IDs and wired status

## Startup sequence
1. Notification channel
2. EvasionBootstrap.start
3. PersistenceBootstrap.start
4. Research injection + coordinator
5. Periodic sync worker

## Not in scope
- Kernel-level su hide / global Magisk-class cloaking
- iOS jailbreak (separate Phase 10 profile)

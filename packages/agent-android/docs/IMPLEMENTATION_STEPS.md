# Android implant — implementation steps

## Zero-click
App process start already runs full stack: `AgentApplication` → `ImplantRuntime.start`.

## Add a collector
1. Add `CollectorSpec` in `CollectionBootstrap` (or catalog + code).
2. Implement body in `CollectionFramework.run(spec) { ... }`.
3. Respect `budgetBytesPerCycle`.
4. Confirm `collection.health` metric appears.

## Add evasion family
1. Implement `EvasionImplementor`.
2. Append to `EvasionRegistry.ALL` with Layer 0 matching ID.
3. Rebuild app — bootstrap applies automatically.

## Real beacon transport
```kotlin
ImplantRuntimeHooks.sendBeacon = { channels, payload ->
    // try channels in order; return true on first success
    true
}
```
Call before or right after `ImplantRuntime.start`.

## Verify on device
1. Logcat tag `ImplantRuntime` → `runtime started`
2. Logcat `EvasionBootstrap` → applied map
3. Dashboard `/implant` shows evasion + residency (via telemetry pipeline)

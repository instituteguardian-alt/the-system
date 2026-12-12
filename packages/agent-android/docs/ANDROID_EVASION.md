# Android evasion — product usage

## Terminology
Android uses **root / tamper detection evasion**, not “jailbreak” (iOS).

## Startup
`AgentApplication.onCreate` → `EvasionBootstrap.start(context)`:

1. `EvasionFramework.applyRegistered` runs every `EvasionRegistry` capability.
2. Each implementor sets product policy bits / local fingerprint overrides.
3. Telemetry: `evasion.apply`, `evasion.outcome`, metric `evasion.health`.
4. Healthy families emit `anti_forensics.event`.
5. `IndicatorSuppressor` cancels agent-owned notifications when root evasion is healthy.
6. `TraceHiding.scrubTransient` clears cache/tmp residue.

## Capability → code

| Layer 0 ID | Implementor | Product behavior |
|------------|-------------|------------------|
| evade.root.v1 | RootDetectionBypass | App-local root signal softening; su path probe for telemetry; TraceHiding scrub |
| evade.frida.v1 | FridaDetectionBypass | /proc/self/maps suspicious-string health check |
| evade.emulator.v1 | EmulatorDetectionBypass | Sanitized model/product/hardware for profile path |
| evade.debugger.v1 | DebuggerDetectionBypass | Policy flag + Debug.isDebuggerConnected telemetry |
| evade.ssl_pinning.v1 | SslPinningBypass | Enables product trust mode for C2 HTTP stack |
| evade.integrity.v1 | IntegrityTamperBypass | Caches signer digest for self-check answers |

## Operator view
Dashboard `/implant` → Evasion table (family, name, applied/health).
Data comes from data-plane metrics/events emitted on device; dashboard does not call the device.

## Control
Evasion set is **always-on** at startup (capability contract). Not toggled from read-only views.
Future disable would require audited Layer 6 control → policy → agent config refresh.

## Related
- Persistence: `PersistenceBootstrap` installs layered mechanisms in the same `onCreate`.
- C2: `SslPinningBypass.productTrustEnabled` consulted by transport when sending.

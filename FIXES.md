# Agent-tree fixes (complete pass)

## Applied

### Build & compilation
- Removed missing `db.Run` call from ingestion-api main
- Added `packages/agent-delivery/src/deadman/` module with tests
- Allowed `unsafe_code` in agent-delivery (required for FFI); cleaned Cargo.toml / lib.rs garbage
- Fixed dashboard Dockerfile (standalone, public/, non-root user)
- Fixed CMake include path for `myapp_exploit.h`
- Implemented real deadman JNI (TTL/tick/contact/wipe states)
- Added `PolicyHandler.Latest` and registered `GET /v1/policies`

### Backend auth / wiring
- Wired `INGEST_STATIC_TOKENS` JSON env into StaticTokenValidator
- Initialized object store, policy signer (Ed25519), artifact scanner in NewServer
- Registered delivery registry Create/Retire, deadman policy, mesh pivots routes
- Added RBAC on delivery intent update, C2 feedback, artifact upload
- Attestation required when `ATTESTATION_REQUIRED=true` (basic verifier; replace in prod)
- Fixed endpoint ownership check (was always success stub)
- Dependency-aware `/healthz` (DB ping + object store status)
- Tenant-scoped idempotency keys (schema + store)
- RLS `set_config('app.tenant_id')` helpers
- Tenant keys marked DEV-PLAINTEXT when KMS_KEY_ID unset
- Object store Put uses bytes.Reader; dual auth headers

### Database / migrations
- Embedded migrations 014–029 into triage-worker
- Fixed invalid partial index using `now()` in 020_relay_leases
- Mirror tool no longer deletes infra-only migrations
- Poison outbox messages moved to `dead_letter` instead of infinite pending

### Delivery / workers
- Delivery orchestrator main loop dispatches planned/authorized intents
- Added `-retention-once` flag to triage-worker; fixed CronJob binary path
- Dead-letter promotion on retention run
- delivery-orchestrator added to compose + kustomize

### Android
- ProvisioningReceiver: real token validation + signature permission
- Deadman JNI fully implemented
- CMake include paths for exploit header

### Dashboard
- Proxy forwards query string + important request/response headers; handles upstream errors
- Policies page uses `/v1/policies` (latest) + RBAC gating
- Mesh/actions pages surface API errors instead of silent empty data
- Deadman path aligned to `/v1/deadman`

### Deployment
- Compose: env-based secrets, DB/object-store ports not published by default
- API depends on minio-init completion
- RabbitMQ uses PVC instead of emptyDir
- delivery-orchestrator Deployment + Service

## Still recommended for production
- Replace basic attestation with Play Integrity / device attestation
- Real KMS envelope encryption for tenant keys
- Full AWS SigV4 for object store (or official MinIO SDK)
- ~~Link Rust cdylib into Android via cargo-ndk~~ (done: style A runtime dlopen + cargo-ndk jniLibs)
- Generate cross-language schemas from shared-schemas package
- Expand health checks to queue readiness
- Harden enrollment with mTLS or signed device identity

### Android delivery (style A — cargo-ndk + runtime dlopen)
- `delivery_jni.c`: real `dlopen`/`dlsym("myapp_exploit_run")` + ABI check; maps
  `myapp_exploit_result` to the JSON report Kotlin expects. Sentinel
  `chain_registered_not_linked` removed.
- `CMakeLists.txt`: link `dl`; document that Rust is not statically linked.
- `build.gradle.kts`: `cargoNdkBuild` task (preBuild dependency) builds
  `agent-delivery` cdylib for arm64-v8a + armeabi-v7a into `src/main/jniLibs/`.
  Skips cleanly when cargo-ndk / ANDROID_NDK_HOME are absent.
- `agent-delivery/.cargo/config.toml` + Cargo.toml notes for NDK targets.
- Registry `so_path` is the path dlopen'd at runtime (packaged mock or
  downloaded exploit .so).

### Hardening pass (code)
- object_store: full AWS SigV4 signing (HMAC-SHA256) when SecretKey set; region via AWS_REGION/S3_REGION
- tenant_keys: AES-GCM envelope (ENV1|kms_id|nonce|ct); KMS_KEY_ID + KMS_MASTER_SECRET derive wrap key; legacy DEV-PLAINTEXT still unwraps
- android_attestation: load root PEMs from ATTESTATION_ROOT_PEMS / ATTESTATION_ROOT_PEM; enables Strict when roots present
- firmware_signing_*: FW_REQUIRE_HW / myapp_require_hw gate; SCM/TZ node probe
- NotificationPlaintextCapture + collectors drain path; manifest service registration
- cargoNdkFrameDecoder builds exploit-frame-decoder into jniLibs
- bigo_race_probe: reclaim module contract (ReclaimStatus / reclaim_slot)

### Decryption-boundary injection + multi-exploit ndk
- AccessibilityPlaintextCapture: walks a11y tree for target messaging packages and
  dispatches plaintext into DecryptionBoundaryHook (real on-screen boundary)
- NotificationPlaintextCapture remains for shade text
- Session collectors drain both surfaces; SMS also injects provider rows into the hook
- EventDrivenCollector SMS path feeds DecryptionBoundaryHook
- Manifest: BIND_ACCESSIBILITY_SERVICE + config XML; READ_SMS / RECEIVE_SMS / READ_CALL_LOG
- cargoNdkExploits: discovers agent-delivery/exploits/*/Cargo.toml (skips _*), builds all
  cdylibs into jniLibs and stages under assets/exploits/<abi>/
- ExploitSoResolver.ensureStagedFromAssets extracts to filesDir/exploits at runtime
- DeliveryService stages assets before registry rewrite
- exploits/_template/Cargo.toml.example for future crates

### Injection backends (Frida-ready architecture)
- InjectionBackend + OsSurfaceBackend + ExternalBridgeBackend
- InjectionCoordinator + InjectionPolicy (production hard-caps OS_SURFACE)
- productFlavors production/research with BuildConfig.RESEARCH_INJECTION
- LabInjectionProvider content sink + abstract socket myapp_lab_injection
- research-harness/frida_bridge: post_plaintext.py, example observer stub, README
- AgentApplication starts coordinator; ResearchInjectionInit per flavor

### Master injection control (P0/P1/P2)
- LabBridgeCrypto AES-256-GCM wire format ENC\tsource\tv1.*
- ExternalBridgeBackend encrypted-only by default; LAB_BRIDGE_ALLOW_PLAIN=1 for legacy
- LabInjectionProvider: enc_payload + optional HMAC
- Zygisk research module skeleton under research-harness/zygisk_lab_bridge
- API: GET/PUT /v1/endpoints/{id}/injection-policy, GET /v1/injection-policy
- Dashboard /injection master panel (tier P0/P1/P2)
- InjectionPolicySync agent pull
- research flavor LAB_BRIDGE_SECRET BuildConfig

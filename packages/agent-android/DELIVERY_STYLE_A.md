# Android delivery — style A (runtime dlopen)

## Flow
1. `cargoNdkBuild` (Gradle preBuild) builds `agent-delivery` as a cdylib for
   `arm64-v8a` and `armeabi-v7a` into `src/main/jniLibs/<abi>/libagent_delivery.so`.
2. On device, `ExploitSoResolver` rewrites registry/intent `so_path` to an
   absolute path (`nativeLibraryDir` for the packaged mock, or
   `filesDir/exploits/` for downloaded exploits).
3. `delivery_jni.c` `dlopen`s that path, resolves `myapp_exploit_run` (and
   optional `myapp_exploit_abi_version`), invokes it, returns JSON report.

## Requirements
- `cargo install cargo-ndk`
- `ANDROID_NDK_HOME` set (or NDK via Android SDK)
- ABI filters: arm64-v8a, armeabi-v7a (see `build.gradle.kts`)

## Manual build of the mock/exploit cdylib
```bash
cd packages/agent-delivery
cargo ndk -t arm64-v8a -t armeabi-v7a \
  -o ../agent-android/src/main/jniLibs \
  build --release
```

## Registry contract
Each registry entry should include `so_path`. If empty, the agent falls back
to the packaged `libagent_delivery.so` (mock). Real exploits should be staged
under `context.filesDir/exploits/` and referenced by name or absolute path.

# code_loading_policy.md

## Purpose
Defines how native / exploit code is loaded across Layers 1–4. Enforced by tests in Phase 6.

## Rules

1. **Signed artifacts only**  
   Production loaders accept only artifacts whose signature verifies against the tenant's pinned keys (`tenant_keys`).

2. **ABI gate**  
   `check_abi` must pass before `Exploit::load`. Major mismatch → hard fail; minor mismatch → warn + allow only if policy permits.

3. **No dashboard path**  
   Layer 6 never loads or transfers native code. Loading is Layer 1/3 only, after audited authorization.

4. **Explicit mock marking**  
   Mock / lab binaries must set `MYAPP_MOCK_MODE` or live under `exploits/*_mock*`. CI fails if a mock path is the sole registered chain for a production fingerprint.

5. **Stage isolation**  
   Multi-stage chains load stage modules sequentially; failure at stage N does not leave stage N+1 mapped.

6. **Audit**  
   Every successful and failed load emits `chain.execution` / `chain.failure` with artifact hash and ABI version.

## Enforcement
- Unit: `tests/invariants/code_loading_test`
- Integration: delivery path rejects unsigned / wrong-ABI artifacts

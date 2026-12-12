# ADR-4: Credential rotation

**Status:** Accepted (default)
**Blocks:** Phase 2.2
**Invariants:** I12

## Context
Per-tenant data encryption keys and per-endpoint signing keys must rotate
without breaking in-flight data.

## Decision
- **Tenant DEKs:** rotate every **90 days**.
- **Endpoint signing keys:** rotate every **90 days** with a **7-day overlap**
  during which both keys verify. New key signs; old key still verifies.
- Rotation is atomic: within one transaction, mark the old key inactive and
  insert the new key. `tenant_keys` has a partial unique index on
  `(tenant_id) WHERE active = true` to enforce single-active-key.
- Ciphertexts are tagged with the key id used; decryption looks up by key id,
  not by "active". That lets old keys stay decryptable until re-encrypt pass
  completes.

## Consequences
- A re-encrypt pass runs in triage-worker after each rotation; until it
  completes, both keys remain in `tenant_keys` (old inactive, still fetchable
  by id).
- Deletion of retired keys is a separate, audited step (see ADR-7).

# Runbook: Credential rotation

## Trigger
Scheduled (every 90 days per ADR-4), or suspected compromise.

## Steps
1. For tenant DEK rotation:
   - `POST /internal/rotate-tenant-key` (admin only, via VPN).
   - This is atomic: old key deactivated, new key active.
   - Old key remains fetchable by `key_id` for re-encrypt.
2. For endpoint signing key:
   - Trigger re-enrollment: `POST /v1/endpoints/{id}/rotate`.
   - 7-day overlap window begins.
   - After 7 days, old key is removed.
3. Monitor:
   - `tenant_keys` active count == tenants count (one active per tenant).
   - No `decrypt` failures in logs.
4. After re-encrypt pass completes, delete inactive keys older than 90 days.

## Verification
- `SELECT tenant_id, COUNT(*) FROM tenant_keys WHERE active = true GROUP BY 1;`
  returns exactly one row per tenant.
- No 5xx in ingestion-api for 30 min.

## Emergency
If compromise is confirmed, run rotation immediately, then audit logs for
exfiltration window.

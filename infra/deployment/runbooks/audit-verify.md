# Runbook: Verify audit chain

## Trigger
Scheduled (daily), or after any suspected tamper.

## Steps
1. For each active tenant, call `GET /v1/audit/verify` with a role that has
   `auditor` (or `admin`).
2. Expected response: `{"verified": true, "broken": []}`.
3. If `broken` is non-empty:
   - Isolate the affected `seq` range.
   - Cross-reference `recorded_at` against application logs (never trust the
     audit row alone).
   - Page security on-call.
4. Store the verification report in the incident system; do not attach
   `record_hash` values to tickets (they are forensic material).

## Verification
- Daily job: `audit-verify.yml` in CI, which runs against a read-only replica.
- Any 409 from `/v1/audit/verify` is an incident.

## Escalation
Security on-call, then engineering lead. Preserve DB snapshots.

# Runbook: Compliance export

## Who
Roles: admin, auditor (`compliance.export`)

## Steps
1. Open Operations → Compliance export.
2. Submit export (audited write).
3. Verify audit_logs gains a new seq with action `compliance.export`.
4. Deliver the export artifact via the approved channel.

## Notes
- Export is read of the immutable audit chain only.
- Dashboard outage does not block ongoing operational audit emission.

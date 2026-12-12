# Runbook: Firmware provisioning (ADR-10)

## Trigger
Enrollment of a device whose firmware target is T1 (Qualcomm), T2 (MediaTek),
or T3 (Exynos).

## Targets
| Target | Baseband | Bootloader |
|--------|----------|------------|
| T1     | Qualcomm | ABL |
| T2     | MediaTek | ABL |
| T3     | Exynos   | UEFI |

## Steps
1. Device side: firmware modules run post-enrollment to install persistence
   hooks in the target's storage partition:
   - T1/T2: ABL slot A/B
   - T3: UEFI variable store + EFI partition
2. Device posts a `firmware_attest` event to the server with the target id and
   result.
3. Server-side `FirmwareStateWriter` records the transition in
   `firmware_state`.
4. Re-attestation: the `reattest_bridge.kt` calls
   `POST /v1/endpoints/{id}/reattest` after any firmware update. A failed
   re-attestation quarantines the endpoint:
   - `status = 'suspended'`
   - All ingestion rejected until manual review.
5. To clear quarantine: `PATCH /v1/endpoints/{id}/status {"status":"active"}`
   after re-running attestation successfully.

## Verification
- `SELECT target, result, COUNT(*) FROM firmware_state GROUP BY 1,2;`
- Every enrolled endpoint has at least one `firmware_attest` row.

## Emergency de-provision
If a firmware module is compromised:
1. Push a policy with `allowed_channels` excluding `firmware`.
2. Mass-suspend affected endpoints.
3. Re-enroll with a new firmware build.

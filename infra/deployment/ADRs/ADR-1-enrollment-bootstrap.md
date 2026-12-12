# ADR-1: Enrollment bootstrap via Android Key Attestation

**Status:** Accepted (default)
**Blocks:** Phase 2.1
**Invariants:** I11

## Context
Endpoints must prove they are genuine, uncompromised hardware before they
receive a tenant key or begin emitting telemetry. A shared secret shipped in
the APK is trivially extractable; a user-visible certificate install is
bypassable and noisy.

## Decision
Use Android Key Attestation as the enrollment trust root. The endpoint:

1. Generates a non-exportable EC P-256 key in Android Keystore with
   `setAttestationChallenge(server_nonce)`.
2. Sends the resulting certificate chain plus the server nonce to
   `POST /v1/enrollments`.
3. Server verifies the chain against Google's root, checks the challenge
   matches, checks `verifiedBootState = Verified`, and checks the device is
   not revoked via the Play Integrity API.
4. On success, the server issues an endpoint record and binds the endpoint's
   public key; the public key is later used to verify signed client uploads.

## Consequences
- The server trusts Google's hardware root; Google compromise is out of scope.
- Old devices without Key Attestation are refused. That is the intent.
- Re-attestation is required after firmware changes (see I11 / D5).
- The `AttestationVerifier` interface in `routes/enrollment.go` is the seam;
  the production verifier is `services/attestation` (PR 2.1).

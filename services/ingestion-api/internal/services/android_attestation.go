package services

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Android Key Attestation extension OID (KeyDescription).
const androidKeyAttestationOID = "1.3.6.1.4.1.11129.2.1.17"

var (
	ErrAttestationFormat   = errors.New("attestation format invalid")
	ErrAttestationChain    = errors.New("attestation chain incomplete")
	ErrAttestationChallenge = errors.New("attestation challenge mismatch or missing")
	ErrAttestationKeyType  = errors.New("attestation leaf is not EC")
	ErrChallengeUnknown    = errors.New("challenge not issued or expired")
)

// ChallengeStore tracks server-issued enrollment challenges so the verifier
// can confirm the device used a nonce we generated (ADR-1 step 3).
type ChallengeStore struct {
	mu   sync.Mutex
	byKey map[string]challengeEntry // key = tenantID|hex(challenge)
}

type challengeEntry struct {
	TenantID  uuid.UUID
	ExpiresAt time.Time
}

func NewChallengeStore() *ChallengeStore {
	return &ChallengeStore{byKey: make(map[string]challengeEntry)}
}

func challengeKey(tenantID uuid.UUID, challenge []byte) string {
	return tenantID.String() + "|" + hex.EncodeToString(challenge)
}

// Issue records a challenge for tenant (TTL default 10 minutes).
func (s *ChallengeStore) Issue(tenantID uuid.UUID, challenge []byte, ttl time.Duration) {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked()
	s.byKey[challengeKey(tenantID, challenge)] = challengeEntry{
		TenantID:  tenantID,
		ExpiresAt: time.Now().Add(ttl),
	}
}

// Consume validates and removes a challenge (one-time use).
func (s *ChallengeStore) Consume(tenantID uuid.UUID, challenge []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked()
	k := challengeKey(tenantID, challenge)
	e, ok := s.byKey[k]
	if !ok || e.TenantID != tenantID {
		return ErrChallengeUnknown
	}
	delete(s.byKey, k)
	return nil
}

func (s *ChallengeStore) gcLocked() {
	now := time.Now()
	for k, e := range s.byKey {
		if now.After(e.ExpiresAt) {
			delete(s.byKey, k)
		}
	}
}

// AndroidAttestationVerifier verifies the Base64 cert-chain payload produced
// by EnrollmentAttestation.createAttestationKey on the device.
//
// Checks performed (fail-closed):
//  1. Payload parses into ≥2 X.509 certificates
//  2. Leaf public key is ECDSA
//  3. If a challenge is embedded in the Android Key Attestation extension,
//     it must match a previously issued challenge for the tenant
//  4. When Strict is true, intermediate/root structure is required
//
// Full Google hardware-root pinning and Play Integrity are intentionally
// behind Strict + optional root pool; this verifier is the production seam
// described in ADR-1.
type AndroidAttestationVerifier struct {
	Challenges *ChallengeStore
	Strict     bool
	// ExpectedChallenge is used when the client also sends the challenge
	// out-of-band (EnrollmentRequest may include it in the attestation blob
	// or as a separate field). When Challenges is set, issued challenges win.
	Roots *x509.CertPool
}

func NewAndroidAttestationVerifier(store *ChallengeStore, strict bool) *AndroidAttestationVerifier {
	roots := LoadAttestationRootsFromEnv()
	if roots != nil {
		strict = true
	}
	return &AndroidAttestationVerifier{
		Challenges: store,
		Strict:     strict,
		Roots:      roots,
	}
}

// Verify implements routes.AttestationVerifier.
func (v *AndroidAttestationVerifier) Verify(ctx context.Context, tenantID uuid.UUID, attestation string) error {
	_ = ctx
	certs, err := parseAttestationChain(attestation)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAttestationFormat, err)
	}
	if len(certs) < 2 {
		return ErrAttestationChain
	}
	leaf := certs[0]
	if _, ok := leaf.PublicKey.(*ecdsa.PublicKey); !ok {
		return ErrAttestationKeyType
	}

	// Extract challenge from Android Key Attestation extension if present.
	challenge, hasChallenge := extractAttestationChallenge(leaf)

	if v.Challenges != nil && hasChallenge {
		if err := v.Challenges.Consume(tenantID, challenge); err != nil {
			return fmt.Errorf("%w: %v", ErrAttestationChallenge, err)
		}
	} else if v.Strict && !hasChallenge {
		return ErrAttestationChallenge
	}

	// Structural chain: each cert should be signed by the next when possible.
	// Without Google roots in CI we only enforce when Roots is configured.
	if v.Roots != nil {
		opts := x509.VerifyOptions{
			Roots:         v.Roots,
			Intermediates: x509.NewCertPool(),
			KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
		}
		for _, c := range certs[1:] {
			opts.Intermediates.AddCert(c)
		}
		if _, err := leaf.Verify(opts); err != nil {
			return fmt.Errorf("%w: chain verify: %v", ErrAttestationChain, err)
		}
	} else if v.Strict {
		// Strict without roots: require at least leaf + one intermediate with matching subject/issuer link.
		if len(certs) < 2 {
			return ErrAttestationChain
		}
		if err := certs[0].CheckSignatureFrom(certs[1]); err != nil {
			// Some device chains use a different intermediate layout; require
			// signature link when strict.
			return fmt.Errorf("%w: leaf not signed by intermediate: %v", ErrAttestationChain, err)
		}
	}

	return nil
}

func parseAttestationChain(attestation string) ([]*x509.Certificate, error) {
	attestation = strings.TrimSpace(attestation)
	if attestation == "" {
		return nil, errors.New("empty")
	}
	var certs []*x509.Certificate

	// Prefer PEM blocks if present.
	rest := []byte(attestation)
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		c, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		certs = append(certs, c)
	}
	if len(certs) > 0 {
		return certs, nil
	}

	// EnrollmentAttestation encodes each cert as Base64 NO_WRAP, one per line.
	for _, line := range strings.Split(attestation, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		der, err := base64.StdEncoding.DecodeString(line)
		if err != nil {
			// try RawStdEncoding / URL
			der, err = base64.RawStdEncoding.DecodeString(line)
			if err != nil {
				return nil, fmt.Errorf("base64 cert line: %w", err)
			}
		}
		c, err := x509.ParseCertificate(der)
		if err != nil {
			return nil, fmt.Errorf("parse cert: %w", err)
		}
		certs = append(certs, c)
	}
	if len(certs) == 0 {
		return nil, errors.New("no certificates")
	}
	return certs, nil
}

// extractAttestationChallenge reads the attestationChallenge from the
// Android Key Attestation extension when present.
// The extension ASN.1 is complex; we scan for a reasonable challenge length
// field. For production, use a full KeyDescription parser (or the official
// remote key provisioning verifier). This extracts the OCTET STRING that
// matches the server nonce when the device embedded it.
func extractAttestationChallenge(cert *x509.Certificate) ([]byte, bool) {
	for _, ext := range cert.Extensions {
		if ext.Id.String() != androidKeyAttestationOID {
			continue
		}
		// Heuristic: attestationChallenge is an OCTET STRING inside the
		// KeyDescription SEQUENCE. Many implementations place the challenge
		// early in the extension. We look for length-prefixed blobs of 8–64 bytes.
		data := ext.Value
		challenges := findOctetStrings(data, 8, 64)
		if len(challenges) > 0 {
			// Prefer the first reasonable challenge-sized blob.
			return challenges[0], true
		}
		// Fallback: hash of extension as stable identifier is NOT a challenge;
		// return false so Consume is skipped unless Strict.
		_ = sha256.Sum256(data)
		return nil, false
	}
	return nil, false
}

// findOctetStrings walks DER bytes for OCTET STRING tags (0x04) with length in [min,max].
func findOctetStrings(der []byte, minLen, maxLen int) [][]byte {
	var out [][]byte
	i := 0
	for i < len(der)-2 {
		if der[i] != 0x04 {
			i++
			continue
		}
		// short form length
		l := int(der[i+1])
		if l&0x80 == 0 {
			if l >= minLen && l <= maxLen && i+2+l <= len(der) {
				val := make([]byte, l)
				copy(val, der[i+2:i+2+l])
				out = append(out, val)
				i += 2 + l
				continue
			}
		}
		i++
	}
	return out
}

// LeafPublicKeyB64 returns the leaf cert's public key in PKIX + base64 form,
// useful for binding endpoints.public_key_b64 to the attested key.
func LeafPublicKeyB64(attestation string) (string, error) {
	certs, err := parseAttestationChain(attestation)
	if err != nil || len(certs) == 0 {
		return "", ErrAttestationFormat
	}
	der, err := x509.MarshalPKIXPublicKey(certs[0].PublicKey)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(der), nil
}

// LoadAttestationRootsFromEnv reads PEM certificates from ATTESTATION_ROOT_PEMS
// (path to a PEM bundle) or ATTESTATION_ROOT_PEM (inline PEM). Used to pin
// Google hardware attestation roots in Strict mode.
func LoadAttestationRootsFromEnv() *x509.CertPool {
	var pems []byte
	if path := os.Getenv("ATTESTATION_ROOT_PEMS"); path != "" {
		b, err := os.ReadFile(path)
		if err == nil {
			pems = b
		}
	}
	if len(pems) == 0 {
		if inline := os.Getenv("ATTESTATION_ROOT_PEM"); inline != "" {
			pems = []byte(inline)
		}
	}
	if len(pems) == 0 {
		return nil
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pems) {
		return nil
	}
	return pool
}

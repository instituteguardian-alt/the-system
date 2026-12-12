package services

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TenantKey wraps a per-tenant data-encryption key (DEK).
// Material stored in DB is always an envelope blob, never a raw DEK in prod:
//
//	ENV1 | kms_key_id | nonce(12) | aes-gcm(ciphertext||tag)
//
// When KMS_KEY_ID is set, the wrapping key is derived from
// KMS_MASTER_SECRET (or KMS_KEY_ID itself hashed) so the on-disk format
// matches production envelope layout. Wire a real cloud KMS by replacing
// deriveWrapKey / wrapDEK / unwrapDEK.
type TenantKey struct {
	TenantID uuid.UUID
	KeyID    string
	Material []byte // unwrapped DEK (32 bytes) for use by callers
}

type TenantKeyStore struct {
	Pool *pgxpool.Pool
}

func NewTenantKeyStore(pool *pgxpool.Pool) *TenantKeyStore {
	return &TenantKeyStore{Pool: pool}
}

const envelopeMagic = "ENV1"

// GetOrCreate returns the tenant's active DEK, creating + enveloping one on first use.
func (s *TenantKeyStore) GetOrCreate(ctx context.Context, tenantID uuid.UUID) (*TenantKey, error) {
	var keyID string
	var stored []byte
	err := s.Pool.QueryRow(ctx,
		`SELECT key_id, material FROM tenant_keys
		  WHERE tenant_id = $1 AND active = true
		  ORDER BY created_at DESC LIMIT 1`, tenantID).Scan(&keyID, &stored)
	if err == nil {
		dek, err := unwrapDEK(stored)
		if err != nil {
			return nil, fmt.Errorf("unwrap: %w", err)
		}
		return &TenantKey{TenantID: tenantID, KeyID: keyID, Material: dek}, nil
	}

	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return nil, fmt.Errorf("rand: %w", err)
	}
	envelope, err := wrapDEK(dek)
	if err != nil {
		return nil, fmt.Errorf("wrap: %w", err)
	}
	keyID = "k-" + fingerprint(dek)[:16]
	if _, err := s.Pool.Exec(ctx,
		`INSERT INTO tenant_keys (tenant_id, key_id, material, active, created_at)
		 VALUES ($1,$2,$3,true,now())`, tenantID, keyID, envelope); err != nil {
		return nil, fmt.Errorf("insert key: %w", err)
	}
	return &TenantKey{TenantID: tenantID, KeyID: keyID, Material: dek}, nil
}

func (s *TenantKeyStore) Rotate(ctx context.Context, tenantID uuid.UUID) (*TenantKey, error) {
	if _, err := s.Pool.Exec(ctx,
		`UPDATE tenant_keys SET active = false WHERE tenant_id = $1`, tenantID); err != nil {
		return nil, fmt.Errorf("deactivate: %w", err)
	}
	return s.GetOrCreate(ctx, tenantID)
}

func wrapDEK(dek []byte) ([]byte, error) {
	kmsID := os.Getenv("KMS_KEY_ID")
	if kmsID == "" {
		// Dev marker envelope so ops can detect accidental prod use of
		// non-KMS-wrapped material, while still using AES-GCM (not raw DEK).
		kmsID = "DEV-LOCAL"
	}
	wrapKey := deriveWrapKey(kmsID)
	block, err := aes.NewCipher(wrapKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ct := gcm.Seal(nil, nonce, dek, []byte(kmsID))
	// ENV1 | kmsID | 0x00 | nonce | ct
	out := make([]byte, 0, 4+len(kmsID)+1+len(nonce)+len(ct))
	out = append(out, envelopeMagic...)
	out = append(out, []byte(kmsID)...)
	out = append(out, 0)
	out = append(out, nonce...)
	out = append(out, ct...)
	return out, nil
}

func unwrapDEK(stored []byte) ([]byte, error) {
	if len(stored) < 4 {
		return nil, errors.New("envelope too short")
	}
	// Backward compat: legacy DEV-PLAINTEXT: prefix or raw 32-byte DEK
	if strings.HasPrefix(string(stored), "DEV-PLAINTEXT:") {
		return stored[len("DEV-PLAINTEXT:"):], nil
	}
	if len(stored) == 32 && string(stored[:4]) != envelopeMagic {
		return stored, nil
	}
	if string(stored[:4]) != envelopeMagic {
		return nil, errors.New("unknown envelope magic")
	}
	rest := stored[4:]
	z := -1
	for i, b := range rest {
		if b == 0 {
			z = i
			break
		}
	}
	if z < 0 {
		return nil, errors.New("malformed envelope: no kms id terminator")
	}
	kmsID := string(rest[:z])
	rest = rest[z+1:]
	wrapKey := deriveWrapKey(kmsID)
	block, err := aes.NewCipher(wrapKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(rest) < ns {
		return nil, errors.New("envelope truncated")
	}
	nonce, ct := rest[:ns], rest[ns:]
	return gcm.Open(nil, nonce, ct, []byte(kmsID))
}

// deriveWrapKey produces a 32-byte AES key from KMS_KEY_ID and optional
// KMS_MASTER_SECRET. Replace with a real KMS Decrypt call for cloud KMS.
func deriveWrapKey(kmsID string) []byte {
	master := os.Getenv("KMS_MASTER_SECRET")
	if master == "" {
		master = kmsID
	}
	sum := sha256.Sum256([]byte("myapp-tenant-wrap-v1|" + kmsID + "|" + master))
	return sum[:]
}

func fingerprint(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

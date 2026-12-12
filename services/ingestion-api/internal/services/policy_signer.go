package services

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/google/uuid"
)

// Ed25519Signer signs policy bodies. The private key is held by the server and
// never leaves the process; public keys are distributed to endpoints.
type Ed25519Signer struct {
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
}

func NewEd25519Signer(priv ed25519.PrivateKey) *Ed25519Signer {
	pub := priv.Public().(ed25519.PublicKey)
	return &Ed25519Signer{priv: priv, pub: pub}
}

func GenerateEd25519Signer() (*Ed25519Signer, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate: %w", err)
	}
	return NewEd25519Signer(priv), nil
}

func (s *Ed25519Signer) PublicKeyB64() string {
	return base64.StdEncoding.EncodeToString(s.pub)
}

// Sign signs the canonical body bytes. The version/tenant are already part of
// the body (see routes.PolicyHandler.Issue); they are passed for logging
// context only.
func (s *Ed25519Signer) Sign(_ context.Context, _ uuid.UUID, _ int64, body []byte) (string, error) {
	sig := ed25519.Sign(s.priv, body)
	return base64.StdEncoding.EncodeToString(sig), nil
}

func (s *Ed25519Signer) Verify(body []byte, sigB64 string) error {
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	if !ed25519.Verify(s.pub, body, sig) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}

package services

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestParseAttestationChain_Base64Lines(t *testing.T) {
	leaf, intermediate := testCertChain(t)
	payload := base64.StdEncoding.EncodeToString(leaf) + "\n" + base64.StdEncoding.EncodeToString(intermediate) + "\n"
	certs, err := parseAttestationChain(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(certs) != 2 {
		t.Fatalf("want 2 certs, got %d", len(certs))
	}
}

func TestVerifier_RejectsEmpty(t *testing.T) {
	v := NewAndroidAttestationVerifier(NewChallengeStore(), false)
	err := v.Verify(context.Background(), uuid.New(), "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestVerifier_AcceptsStructuralChain(t *testing.T) {
	store := NewChallengeStore()
	v := NewAndroidAttestationVerifier(store, false)
	leaf, intermediate := testCertChain(t)
	payload := base64.StdEncoding.EncodeToString(leaf) + "\n" + base64.StdEncoding.EncodeToString(intermediate)
	if err := v.Verify(context.Background(), uuid.New(), payload); err != nil {
		t.Fatal(err)
	}
}

func TestChallengeStore_ConsumeOnce(t *testing.T) {
	s := NewChallengeStore()
	tid := uuid.New()
	ch := []byte("0123456789abcdef0123456789abcdef")
	s.Issue(tid, ch, time.Minute)
	if err := s.Consume(tid, ch); err != nil {
		t.Fatal(err)
	}
	if err := s.Consume(tid, ch); err == nil {
		t.Fatal("expected second consume to fail")
	}
}

func testCertChain(t *testing.T) (leafDER, intermediateDER []byte) {
	t.Helper()
	// Intermediate
	interKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	interTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test-intermediate"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageCertSign,
		IsCA:         true,
		BasicConstraintsValid: true,
	}
	interDER, err := x509.CreateCertificate(rand.Reader, interTmpl, interTmpl, &interKey.PublicKey, interKey)
	if err != nil {
		t.Fatal(err)
	}
	interCert, err := x509.ParseCertificate(interDER)
	if err != nil {
		t.Fatal(err)
	}

	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leafTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "test-leaf"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	leafDER, err = x509.CreateCertificate(rand.Reader, leafTmpl, interCert, &leafKey.PublicKey, interKey)
	if err != nil {
		t.Fatal(err)
	}
	_ = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	return leafDER, interDER
}

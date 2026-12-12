package services

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"github.com/google/uuid"
)

func TestEd25519SignerRoundTrip(t *testing.T) {
	signer, err := GenerateEd25519Signer()
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	body := []byte(`{"version":1}`)
	sig, err := signer.Sign(context.Background(), uuid.New(), 1, body)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := signer.Verify(body, sig); err != nil {
		t.Fatalf("verify: %v", err)
	}
	body[0] ^= 0xff
	if err := signer.Verify(body, sig); err == nil {
		t.Fatalf("expected tamper failure")
	}
}

func TestEd25519SignerRejectsWrongKey(t *testing.T) {
	_, priv1, _ := ed25519.GenerateKey(rand.Reader)
	_, priv2, _ := ed25519.GenerateKey(rand.Reader)
	s1 := NewEd25519Signer(priv1)
	s2 := NewEd25519Signer(priv2)
	body := []byte("x")
	sig, _ := s1.Sign(context.Background(), uuid.Nil, 1, body)
	if err := s2.Verify(body, sig); err == nil {
		t.Fatal("expected verify failure")
	}
}

func TestScannerRejectsExecutables(t *testing.T) {
	s := NewScanner()
	cases := [][]byte{
		[]byte("MZhello"),
		{0x7f, 'E', 'L', 'F', 0, 0},
		{0xcf, 0xfa, 0xed, 0xfe},
	}
	for i, c := range cases {
		ok, _, err := s.Scan(c)
		if err != nil || ok {
			t.Fatalf("case %d should reject, ok=%v err=%v", i, ok, err)
		}
	}
	if ok, _, _ := s.Scan([]byte("hello world")); !ok {
		t.Fatal("plain text should pass")
	}
}

func TestValueClassifierPrioritizesCriticalSources(t *testing.T) {
	v := NewValueClassifier()
	p := v.Classify([]byte(`{"source":"signal","kind":"message"}`), "session")
	if p != PriorityCritical {
		t.Fatalf("signal should be critical, got %v", p)
	}
	p = v.Classify([]byte(`{"source":"email","kind":"message"}`), "session")
	if p != PriorityNormal {
		t.Fatalf("email message should be normal, got %v", p)
	}
	p = v.Classify([]byte(`{"kind":"credential"}`), "input")
	if p != PriorityHigh {
		t.Fatalf("credential should be high, got %v", p)
	}
}

func TestTenantKeyStoreCreatesAndRotates(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	ctx := context.Background()
	s := NewTenantKeyStore(pool)

	k1, err := s.GetOrCreate(ctx, tenant)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(k1.Material) != 32 {
		t.Fatalf("key len: %d", len(k1.Material))
	}
	again, err := s.GetOrCreate(ctx, tenant)
	if err != nil || again.KeyID != k1.KeyID {
		t.Fatalf("idempotent: %v %s vs %s", err, again.KeyID, k1.KeyID)
	}
	k2, err := s.Rotate(ctx, tenant)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if k2.KeyID == k1.KeyID {
		t.Fatalf("rotation returned same key")
	}
}

func TestMeshPivotRecorderRoundTrip(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	src := seedEndpointFull(t, pool, tenant)
	tgt := seedEndpointFull(t, pool, tenant)
	r := NewMeshPivotRecorder(pool)
	id, err := r.Record(context.Background(), tenant, src, tgt, "ble")
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	got, err := r.ListForEndpoint(context.Background(), tenant, src)
	if err != nil || len(got) != 1 || got[0].PivotID != id {
		t.Fatalf("list: %v got=%+v", err, got)
	}
}

func seedEndpointFull(t *testing.T, pool interface {
	QueryRow(ctx context.Context, sql string, args ...any) interface {
		Scan(dest ...any) error
	}
}, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	// Use concrete pool below via type assertion.
	type scanner interface{ Scan(dest ...any) error }
	type poolLike interface {
		QueryRow(ctx context.Context, sql string, args ...any) scanner
	}
	pl, ok := pool.(poolLike)
	if !ok {
		t.Fatalf("need pool-like, got %T", pool)
	}
	var id uuid.UUID
	row := pl.QueryRow(context.Background(), `
		INSERT INTO endpoints (tenant_id, status, epoch, policy_version, last_client_seq,
		                       device_model, os_version, public_key_b64, enrolled_at)
		VALUES ($1,'active',1,0,0,'T','1','x',now()) RETURNING id`, tenant)
	if err := row.Scan(&id); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return id
}

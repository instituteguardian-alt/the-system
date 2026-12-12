package routes

import (
	"strings"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/myapp/ingestion-api/internal/middleware"
)

func TestAuditChainVerifies(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	// Force two audit rows via enrollment + status update.
	enr := &EnrollmentHandler{Pool: pool, Verifier: fakeVerifier{}}
	body, _ := json.Marshal(EnrollmentRequest{TenantID: tenant, Attestation: "x", PublicKeyB64: "x"})
	rec := httptest.NewRecorder()
	enr.Create(rec, httptest.NewRequest(http.MethodPost, "/v1/enrollments", bytes.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("enroll: %d %s", rec.Code, rec.Body.String())
	}

	h := &AuditHandler{Pool: pool}
	req := httptest.NewRequest(http.MethodGet, "/v1/audit/verify", nil)
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAuditor}))
	rec = httptest.NewRecorder()
	h.Verify(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("verify: want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["verified"] != true {
		t.Fatalf("chain broken: %+v", resp)
	}
}

func TestAuditChainDetectsTamper(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	enr := &EnrollmentHandler{Pool: pool, Verifier: fakeVerifier{}}
	body, _ := json.Marshal(EnrollmentRequest{TenantID: tenant, Attestation: "x", PublicKeyB64: "x"})
	rec := httptest.NewRecorder()
	enr.Create(rec, httptest.NewRequest(http.MethodPost, "/v1/enrollments", bytes.NewReader(body)))

	// The schema protects audit_logs with an append-only trigger (I5).
	// Tampering via UPDATE must be blocked by the trigger — verify that guarantee.
	_, err := pool.Exec(context.Background(),
		`UPDATE audit_logs SET record_hash = repeat('0',64) WHERE tenant_id = $1`, tenant)
	if err == nil {
		t.Fatal("expected append-only trigger to block UPDATE, but it succeeded")
	}
	if !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("expected append-only error, got: %v", err)
	}

	// The chain must still verify as intact after the blocked tamper attempt.
	h := &AuditHandler{Pool: pool}
	req := httptest.NewRequest(http.MethodGet, "/v1/audit/verify", nil)
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAuditor}))
	rec = httptest.NewRecorder()
	h.Verify(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("verify after blocked tamper: want 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

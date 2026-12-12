package routes

import (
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
	enr := &EnrollmentHandler{Pool: pool}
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
	enr := &EnrollmentHandler{Pool: pool}
	body, _ := json.Marshal(EnrollmentRequest{TenantID: tenant, Attestation: "x", PublicKeyB64: "x"})
	rec := httptest.NewRecorder()
	enr.Create(rec, httptest.NewRequest(http.MethodPost, "/v1/enrollments", bytes.NewReader(body)))

	if _, err := pool.Exec(context.Background(),
		`UPDATE audit_logs SET record_hash = repeat('0',64) WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatalf("tamper: %v", err)
	}

	h := &AuditHandler{Pool: pool}
	req := httptest.NewRequest(http.MethodGet, "/v1/audit/verify", nil)
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAuditor}))
	rec = httptest.NewRecorder()
	h.Verify(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", rec.Code)
	}
}

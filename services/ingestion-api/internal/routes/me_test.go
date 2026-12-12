package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/myapp/ingestion-api/internal/middleware"
)

func TestMeReturnsActor(t *testing.T) {
	tenant := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()

	(&MeHandler{}).Get(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		ID       string   `json:"id"`
		TenantID string   `json:"tenant_id"`
		Roles    []string `json:"roles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.TenantID != tenant.String() {
		t.Fatalf("tenant mismatch: %s vs %s", body.TenantID, tenant)
	}
	if len(body.Roles) != 1 || body.Roles[0] != middleware.RoleAdmin {
		t.Fatalf("roles: %v", body.Roles)
	}
	if body.ID == "" {
		t.Fatal("id empty")
	}
}

func TestMeRejectsAnonymous(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	rec := httptest.NewRecorder()
	(&MeHandler{}).Get(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

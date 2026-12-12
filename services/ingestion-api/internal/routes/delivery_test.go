package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/myapp/ingestion-api/internal/middleware"
)

func TestCreateIntentRequiresPolicy(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	h := &DeliveryHandler{Pool: pool}
	body, _ := json.Marshal(map[string]any{"endpoint_id": endpoint, "fingerprint": "A|1|arm64-v8a|qualcomm"})
	req := httptest.NewRequest(http.MethodPost, "/v1/delivery/intents", bytes.NewReader(body))
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.CreateIntent(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403 (no policy), got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateIntentHappyPath(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	seedPolicy(t, pool, tenant, true)

	h := &DeliveryHandler{Pool: pool}
	body, _ := json.Marshal(map[string]any{"endpoint_id": endpoint, "fingerprint": "A|1|arm64-v8a|qualcomm"})
	req := httptest.NewRequest(http.MethodPost, "/v1/delivery/intents", bytes.NewReader(body))
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.CreateIntent(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["intent_id"] == nil {
		t.Fatal("no intent_id in response")
	}
}

func TestCreateIntentRejectsSuspendedEndpoint(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	// mark suspended
	if _, err := pool.Exec(req(t, tenant).Context(),
		`UPDATE endpoints SET status = 'suspended' WHERE id = $1`, endpoint); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	seedPolicy(t, pool, tenant, true)
	h := &DeliveryHandler{Pool: pool}
	body, _ := json.Marshal(map[string]any{"endpoint_id": endpoint, "fingerprint": "A"})
	req := httptest.NewRequest(http.MethodPost, "/v1/delivery/intents", bytes.NewReader(body))
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.CreateIntent(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", rec.Code)
	}
}

func TestListIntentsReturnsPlanned(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	seedPolicy(t, pool, tenant, true)

	h := &DeliveryHandler{Pool: pool}
	body, _ := json.Marshal(map[string]any{"endpoint_id": endpoint, "fingerprint": "A"})
	req := httptest.NewRequest(http.MethodPost, "/v1/delivery/intents", bytes.NewReader(body))
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.CreateIntent(rec, req)

	req = httptest.NewRequest(http.MethodGet, "/v1/delivery/intents?state=planned", nil)
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec = httptest.NewRecorder()
	h.ListIntents(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d", rec.Code)
	}
	var resp struct {
		Intents []map[string]any `json:"intents"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Intents) != 1 {
		t.Fatalf("want 1, got %d", len(resp.Intents))
	}
}

func TestPostC2StoresFeedback(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	h := &DeliveryHandler{Pool: pool}
	body, _ := json.Marshal(map[string]any{
		"taxonomy": "rce_stage_failed", "stage": "rce",
		"failure_code": 3, "failure_reason": "x",
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/delivery/c2", bytes.NewReader(body))
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.PostC2(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d: %s", rec.Code, rec.Body.String())
	}
}

func req(t *testing.T, tenant uuid.UUID) *httptest.Request {
	t.Helper()
	_ = tenant
	return httptest.NewRequest(http.MethodGet, "/", nil)
}

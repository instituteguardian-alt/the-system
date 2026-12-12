package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/myapp/ingestion-api/internal/middleware"
)

func TestEndpointEventsRequiresTenantMatch(t *testing.T) {
	pool := poolOrSkip(t)
	tenantA := seedTenant(t, pool)
	tenantB := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenantA)

	h := &EndpointEventsHandler{Pool: pool}
	req := httptest.NewRequest(http.MethodGet, "/v1/endpoints/"+endpoint.String()+"/events", nil)
	req.SetPathValue("id", endpoint.String())
	req = req.WithContext(middleware.WithActorForTestContext(tenantB, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant: want 404, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestEndpointEventsListsTenantScoped(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := pool.Exec(ctx, `
			INSERT INTO telemetry_events
				(event_id, tenant_id, endpoint_id, channel, schema_version,
				 captured_at, ingested_at, client_seq, payload, batch_id)
			VALUES ($1,$2,$3,'session',1,now(),now(),$4,'{}',$5)`,
			uuid.New(), tenant, endpoint, int64(i+1), uuid.New()); err != nil {
			t.Fatalf("seed event %d: %v", i, err)
		}
	}

	h := &EndpointEventsHandler{Pool: pool}
	req := httptest.NewRequest(http.MethodGet, "/v1/endpoints/"+endpoint.String()+"/events?limit=10", nil)
	req.SetPathValue("id", endpoint.String())
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Events []endpointEvent `json:"events"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body.Events) != 3 {
		t.Fatalf("want 3 events, got %d", len(body.Events))
	}
}

func TestEndpointEventsRejectsInvalidLimit(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	h := &EndpointEventsHandler{Pool: pool}
	req := httptest.NewRequest(http.MethodGet, "/v1/endpoints/"+endpoint.String()+"/events?limit=9999", nil)
	req.SetPathValue("id", endpoint.String())
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

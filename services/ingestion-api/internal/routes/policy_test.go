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

type fakeSigner struct{}

func (fakeSigner) Sign(_ interface{ Done() <-chan struct{} }, _ uuid.UUID, _ int64, _ []byte) (string, error) {
	return "sig", nil
}

func TestPolicyIssueBumpsEndpointEpoch(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant)
	h := &PolicyHandler{Pool: pool, Signer: fakeSigner{}}

	body, _ := json.Marshal(IssuePolicyRequest{
		Version:         1,
		Budgets:         map[string]any{"bytes_per_day": 1000, "events_per_hour": 100},
		Shed:            map[string]any{"critical": 0, "high": 80, "normal": 60, "low": 40},
		AllowedChannels: []string{"session"},
		ActionsEnabled:  true,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/policies", bytes.NewReader(body))
	req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.Issue(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var epoch int64
	if err := pool.QueryRow(req.Context(),
		`SELECT epoch FROM endpoints WHERE id = $1`, endpoint).Scan(&epoch); err != nil {
		t.Fatalf("epoch query: %v", err)
	}
	if epoch < 2 {
		t.Fatalf("expected epoch bump, got %d", epoch)
	}
}

func TestPolicyRejectsStaleVersion(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	h := &PolicyHandler{Pool: pool, Signer: fakeSigner{}}

	issue := func(version int64) int {
		body, _ := json.Marshal(IssuePolicyRequest{
			Version: version,
			Budgets: map[string]any{"bytes_per_day": 1, "events_per_hour": 1},
			Shed:    map[string]any{"critical": 0, "high": 80, "normal": 60, "low": 40},
		})
		req := httptest.NewRequest(http.MethodPost, "/v1/policies", bytes.NewReader(body))
		req = req.WithContext(middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin}))
		rec := httptest.NewRecorder()
		h.Issue(rec, req)
		return rec.Code
	}

	if code := issue(1); code != http.StatusCreated {
		t.Fatalf("first issue: %d", code)
	}
	if code := issue(1); code != http.StatusConflict {
		t.Fatalf("stale issue: want 409, got %d", code)
	}
}

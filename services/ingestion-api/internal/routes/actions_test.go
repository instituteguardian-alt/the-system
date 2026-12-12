package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/myapp/ingestion-api/internal/middleware"
)

func TestActionRequiresPolicyWithActionsEnabled(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	actorCtx := middleware.WithActorForTestContext(tenant, []string{middleware.RoleAdmin})
	h := &ActionHandler{Pool: pool}

	body, _ := json.Marshal(ActionRequest{EndpointID: newUUID(), Kind: ActionTriggerSend, Payload: map[string]any{}})
	req := httptest.NewRequest(http.MethodPost, "/v1/actions", bytes.NewReader(body))
	req = req.WithContext(actorCtx)
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403 (no policy), got %d: %s", rec.Code, rec.Body.String())
	}
}

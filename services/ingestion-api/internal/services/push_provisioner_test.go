package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPushProvisionerRetriesOn503(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p := NewPushProvisioner("fcm", srv.URL)
	err := p.Send(context.Background(), ProvisionRequest{
		TenantID: uuid.New(), EndpointID: uuid.New(), Purpose: "enroll",
		Token: "t", IssuedAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if atomic.LoadInt32(&calls) < 2 {
		t.Fatalf("expected retry, got %d calls", calls)
	}
}

func TestPushProvisionerNoRetryOn400(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	p := NewPushProvisioner("fcm", srv.URL)
	err := p.Send(context.Background(), ProvisionRequest{TenantID: uuid.New(), EndpointID: uuid.New()})
	if err == nil {
		t.Fatal("expected error")
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("400 must not retry, got %d calls", calls)
	}
}

func TestPushProvisionerEncodesBody(t *testing.T) {
	var got ProvisionRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	p := NewPushProvisioner("fcm", srv.URL)
	tenant, endpoint := uuid.New(), uuid.New()
	if err := p.Send(context.Background(), ProvisionRequest{
		TenantID: tenant, EndpointID: endpoint, Purpose: "p", Token: "t", IssuedAt: time.Now(),
	}); err != nil {
		t.Fatalf("send: %v", err)
	}
	if got.TenantID != tenant || got.EndpointID != endpoint {
		t.Fatalf("body mismatch: %+v", got)
	}
}

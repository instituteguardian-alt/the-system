package middleware

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestWithActorForTestContextSetsActor(t *testing.T) {
	tenant := uuid.New()
	ctx := WithActorForTestContext(tenant, []string{RoleAdmin})
	a, ok := ActorFromContext(ctx)
	if !ok {
		t.Fatal("no actor in context")
	}
	if a.TenantID != tenant {
		t.Fatalf("tenant mismatch: %v vs %v", a.TenantID, tenant)
	}
	if !a.HasRole(RoleAdmin) {
		t.Fatal("expected admin role")
	}
}

func TestActorContextRoundTrip(t *testing.T) {
	tenant := uuid.New()
	actor := Actor{ID: uuid.New(), TenantID: tenant, Roles: []string{RoleOperator}}
	ctx := context.Background()
	ctx = withActor(ctx, actor)
	got, ok := ActorFromContext(ctx)
	if !ok || got.ID != actor.ID || got.TenantID != tenant {
		t.Fatalf("round trip failed: %+v", got)
	}
	tid, ok := TenantFromContext(ctx)
	if !ok || tid != tenant {
		t.Fatalf("tenant from ctx failed")
	}
}

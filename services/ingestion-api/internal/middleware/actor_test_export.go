package middleware

import (
	"context"

	"github.com/google/uuid"
)

// WithActorForTestContext is a helper used by route tests to build a context
// carrying a synthetic Actor without a real token validator.
func WithActorForTestContext(tenant uuid.UUID, roles []string) context.Context {
	actor := Actor{ID: uuid.New(), TenantID: tenant, Roles: roles}
	return withActor(context.Background(), actor)
}

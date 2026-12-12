package middleware

import (
	"net/http"

	"github.com/google/uuid"
)

// TenantScope rejects requests whose path or header tenant does not match the
// authenticated actor's tenant. The tenant id source is, in order:
//   1. path parameter via TenantPathParam (set per-route)
//   2. X-Tenant-Id header
// If neither is present, the request proceeds with the actor's tenant only.
//
// I4: tenant isolation is enforced below the app layer by RLS; this middleware
// is the app-layer guard that prevents a caller from even reaching the DB with
// a foreign tenant, giving a clean 403 rather than an empty result set.
func TenantScope(pathParam string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := ActorFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}

			var requested uuid.UUID
			haveRequested := false

			if pathParam != "" {
				if v := r.PathValue(pathParam); v != "" {
					id, err := uuid.Parse(v)
					if err != nil {
						http.Error(w, "invalid tenant id in path", http.StatusBadRequest)
						return
					}
					requested = id
					haveRequested = true
				}
			}
			if !haveRequested {
				if h := r.Header.Get("X-Tenant-Id"); h != "" {
					id, err := uuid.Parse(h)
					if err != nil {
						http.Error(w, "invalid X-Tenant-Id", http.StatusBadRequest)
						return
					}
					requested = id
					haveRequested = true
				}
			}

			if haveRequested && requested != actor.TenantID {
				http.Error(w, "tenant scope violation", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

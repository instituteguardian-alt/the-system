package middleware

import "net/http"

// Role names. Kept as constants so RBAC matrices in docs and code cannot drift.
const (
	RoleOperator = "operator"
	RoleAdmin    = "admin"
	RoleAuditor  = "auditor"
	RoleIngest   = "ingest"
)

// RBACPolicy maps HTTP method to required roles. An empty role list means the
// route requires authentication but no specific role.
type RBACPolicy map[string][]string

// RBAC enforces a per-method role policy. Actors with any one of the listed
// roles are allowed. A missing method entry means method not allowed.
func RBAC(policy RBACPolicy) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			roles, ok := policy[r.Method]
			if !ok {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if len(roles) == 0 {
				next.ServeHTTP(w, r)
				return
			}
			a, ok := ActorFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			for _, want := range roles {
				if a.HasRole(want) {
					next.ServeHTTP(w, r)
					return
				}
			}
			http.Error(w, "forbidden", http.StatusForbidden)
		})
	}
}

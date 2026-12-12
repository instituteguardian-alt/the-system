package routes

import (
	"net/http"

	"github.com/myapp/ingestion-api/internal/middleware"
)

// MeHandler returns the authenticated actor. Used by the dashboard's
// CredentialsProvider to exchange a bearer token for actor identity.
type MeHandler struct{}

func (h *MeHandler) Get(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":        actor.ID,
		"tenant_id": actor.TenantID,
		"roles":     actor.Roles,
	})
}

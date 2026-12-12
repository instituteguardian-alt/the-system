package routes

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/ingestion-api/internal/middleware"
)

// EndpointEventsHandler serves the recent telemetry list for one endpoint.
// Backs the dashboard's EventTimeline. Ordering is by ingested_at DESC (I8).
type EndpointEventsHandler struct {
	Pool *pgxpool.Pool
}

type endpointEvent struct {
	EventID    uuid.UUID `json:"event_id"`
	Channel    string    `json:"channel"`
	CapturedAt time.Time `json:"captured_at"`
	IngestedAt time.Time `json:"ingested_at"`
}

func (h *EndpointEventsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	actor, ok := middleware.ActorFromContext(ctx)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	endpointID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid endpoint id")
		return
	}

	limit := int64(50)
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 || n > 500 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = n
	}

	// Confirm the endpoint belongs to the caller's tenant before listing.
	var exists bool
	err = h.Pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM endpoints WHERE id = $1 AND tenant_id = $2)`,
		endpointID, actor.TenantID).Scan(&exists)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "endpoint lookup")
		return
	}
	if !exists {
		writeError(w, http.StatusNotFound, "endpoint not found")
		return
	}

	rows, err := h.Pool.Query(ctx, `
		SELECT event_id, channel, captured_at, ingested_at
		  FROM telemetry_events
		 WHERE tenant_id = $1 AND endpoint_id = $2
		 ORDER BY ingested_at DESC
		 LIMIT $3`,
		actor.TenantID, endpointID, limit)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusOK, map[string]any{"events": []endpointEvent{}})
			return
		}
		writeError(w, http.StatusInternalServerError, "query")
		return
	}
	defer rows.Close()

	out := make([]endpointEvent, 0, limit)
	for rows.Next() {
		var e endpointEvent
		if err := rows.Scan(&e.EventID, &e.Channel, &e.CapturedAt, &e.IngestedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "scan")
			return
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "rows")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": out})
}

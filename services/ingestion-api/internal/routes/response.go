package routes

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func mustUUID(s string) uuid.UUID {
	return uuid.MustParse(s)
}

func fmtSscan(s string, dst *int64) (int, error) {
	var n int64
	if _, err := fmt.Sscan(s, &n); err != nil {
		return 0, err
	}
	*dst = n
	return 1, nil
}

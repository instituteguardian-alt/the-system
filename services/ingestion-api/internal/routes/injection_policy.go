package routes

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

// InjectionPolicy is the server-side desired state for an endpoint's
// plaintext injection tier. Agents poll or receive via policy channel.
type InjectionPolicy struct {
	EndpointID   uuid.UUID `json:"endpoint_id"`
	Mode         string    `json:"mode"` // OS_SURFACE | OS_SURFACE_PLUS_LAB | LAB_ONLY
	Tier         string    `json:"tier"` // P0 | P1 | P2
	LabBridgeKey string    `json:"lab_bridge_key,omitempty"` // rotated secret for research
	Enabled      bool      `json:"enabled"`
}

type InjectionPolicyHandler struct {
	mu   sync.RWMutex
	byEP map[uuid.UUID]InjectionPolicy
}

func NewInjectionPolicyHandler() *InjectionPolicyHandler {
	return &InjectionPolicyHandler{byEP: make(map[uuid.UUID]InjectionPolicy)}
}

// GET /v1/endpoints/{id}/injection-policy
func (h *InjectionPolicyHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"bad endpoint id"}`, http.StatusBadRequest)
		return
	}
	h.mu.RLock()
	p, ok := h.byEP[id]
	h.mu.RUnlock()
	if !ok {
		p = InjectionPolicy{
			EndpointID: id,
			Mode:       "OS_SURFACE",
			Tier:       "P0",
			Enabled:    true,
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(p)
}

// PUT /v1/endpoints/{id}/injection-policy
func (h *InjectionPolicyHandler) Put(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"bad endpoint id"}`, http.StatusBadRequest)
		return
	}
	var body InjectionPolicy
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"bad json"}`, http.StatusBadRequest)
		return
	}
	switch body.Mode {
	case "OS_SURFACE", "OS_SURFACE_PLUS_LAB", "LAB_ONLY":
	default:
		http.Error(w, `{"error":"invalid mode"}`, http.StatusBadRequest)
		return
	}
	switch body.Tier {
	case "P0", "P1", "P2":
	default:
		body.Tier = "P0"
	}
	// Production safety: P1/P2 require explicit mode
	if body.Tier == "P0" {
		body.Mode = "OS_SURFACE"
		body.LabBridgeKey = ""
	}
	body.EndpointID = id
	h.mu.Lock()
	h.byEP[id] = body
	h.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

// GET /v1/injection-policy (fleet list)
func (h *InjectionPolicyHandler) List(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]InjectionPolicy, 0, len(h.byEP))
	for _, p := range h.byEP {
		out = append(out, p)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

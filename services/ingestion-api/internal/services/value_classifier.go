package services

import (
	"encoding/json"
	"strings"
)

type Priority int

const (
	PriorityCritical Priority = iota
	PriorityHigh
	PriorityNormal
	PriorityLow
)

func (p Priority) String() string {
	switch p {
	case PriorityCritical:
		return "critical"
	case PriorityHigh:
		return "high"
	case PriorityNormal:
		return "normal"
	default:
		return "low"
	}
}

// ValueClassifier scores an event for shedding priority. Deterministic,
// dependency-free, and auditable: given the same payload it always yields the
// same priority.
type ValueClassifier struct {
	criticalSources map[string]struct{}
	highKinds       map[string]struct{}
}

func NewValueClassifier() *ValueClassifier {
	return &ValueClassifier{
		criticalSources: map[string]struct{}{
			"protonmail": {}, "signal": {},
		},
		highKinds: map[string]struct{}{
			"credential": {}, "two_factor_code": {}, "keychain_item": {},
		},
	}
}

func (v *ValueClassifier) Classify(eventPayload []byte, channel string) Priority {
	var probe struct {
		Source string `json:"source"`
		Kind   string `json:"kind"`
	}
	_ = json.Unmarshal(eventPayload, &probe)

	if _, ok := v.criticalSources[probe.Source]; ok {
		return PriorityCritical
	}
	if _, ok := v.highKinds[probe.Kind]; ok {
		return PriorityHigh
	}
	switch channel {
	case "sensor", "storage":
		return PriorityHigh
	case "input":
		return PriorityHigh
	case "state":
		return PriorityCritical
	}
	if strings.EqualFold(probe.Kind, "message") {
		return PriorityNormal
	}
	return PriorityLow
}

// Code generated from https://myapp.local/schemas/payload-sensor.schema.json; DO NOT EDIT.
package schemas

type SensorPayload struct {
	Sensor string `json:"sensor"`
	Kind string `json:"kind"`
	Latitude float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	AccuracyM float64 `json:"accuracy_m,omitempty"`
	DurationMs int64 `json:"duration_ms,omitempty"`
	IndicatorSuppressed bool `json:"indicator_suppressed,omitempty"`
}

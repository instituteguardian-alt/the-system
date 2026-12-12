// Code generated from https://myapp.local/schemas/traffic-blend.schema.json; DO NOT EDIT.
package schemas

type TrafficBlendPolicy struct {
	TenantId string `json:"tenant_id"`
	Version int64 `json:"version"`
	BaselineProfile string `json:"baseline_profile"`
	MaxBlendRatio float64 `json:"max_blend_ratio"`
	PadBytesMax int64 `json:"pad_bytes_max,omitempty"`
	JitterMsMax int64 `json:"jitter_ms_max,omitempty"`
}

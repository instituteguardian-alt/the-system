// Code generated from https://myapp.local/schemas/payload-input.schema.json; DO NOT EDIT.
package schemas

type InputPayload struct {
	Kind string `json:"kind"`
	Label string `json:"label,omitempty"`
	Redacted bool `json:"redacted,omitempty"`
	Count int64 `json:"count,omitempty"`
	ValueRef string `json:"value_ref,omitempty"`
}

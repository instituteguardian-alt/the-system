// Code generated from https://myapp.local/schemas/payload-state.schema.json; DO NOT EDIT.
package schemas

type StatePayload struct {
	Transition string `json:"transition"`
	EndpointId string `json:"endpoint_id,omitempty"`
	ActionId string `json:"action_id,omitempty"`
	PolicyId string `json:"policy_id,omitempty"`
	SubjectRef string `json:"subject_ref,omitempty"`
	Result string `json:"result,omitempty"`
}

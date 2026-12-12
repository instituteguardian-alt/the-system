// Code generated from https://myapp.local/schemas/payload-session.schema.json; DO NOT EDIT.
package schemas

type SessionPayload struct {
	Source string `json:"source"`
	Kind string `json:"kind"`
	Content string `json:"content"`
	Direction string `json:"direction,omitempty"`
	PeerId string `json:"peer_id,omitempty"`
	ThreadId string `json:"thread_id,omitempty"`
	MutationOp string `json:"mutation_op,omitempty"`
}

// Code generated from https://myapp.local/schemas/endpoint-state.schema.json; DO NOT EDIT.
package schemas

import "time"

type EndpointState struct {
	EndpointId string `json:"endpoint_id"`
	TenantId string `json:"tenant_id"`
	Epoch int64 `json:"epoch"`
	Status string `json:"status"`
	PolicyVersion int64 `json:"policy_version,omitempty"`
	LastClientSeq int64 `json:"last_client_seq,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

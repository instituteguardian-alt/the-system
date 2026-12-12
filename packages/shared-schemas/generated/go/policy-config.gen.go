// Code generated from https://myapp.local/schemas/policy-config.schema.json; DO NOT EDIT.
package schemas

import "time"

type PolicyConfig struct {
	PolicyId string `json:"policy_id"`
	TenantId string `json:"tenant_id"`
	Version int64 `json:"version"`
	IssuedAt time.Time `json:"issued_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Budgets map[string]any `json:"budgets"`
	Shed map[string]any `json:"shed"`
	AllowedChannels []string `json:"allowed_channels,omitempty"`
	ActionsEnabled bool `json:"actions_enabled,omitempty"`
}

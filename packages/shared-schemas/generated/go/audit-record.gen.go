// Code generated from https://myapp.local/schemas/audit-record.schema.json; DO NOT EDIT.
package schemas

import "time"

type AuditRecord struct {
	AuditId string `json:"audit_id"`
	TenantId string `json:"tenant_id"`
	Seq int64 `json:"seq"`
	RecordedAt time.Time `json:"recorded_at"`
	ActorId string `json:"actor_id"`
	Action string `json:"action"`
	SubjectRef string `json:"subject_ref,omitempty"`
	PrevHash string `json:"prev_hash"`
	RecordHash string `json:"record_hash"`
}

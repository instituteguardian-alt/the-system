// Code generated from https://myapp.local/schemas/telemetry-event.schema.json; DO NOT EDIT.
package schemas

import "time"

type TelemetryEvent struct {
	EventId string `json:"event_id"`
	TenantId string `json:"tenant_id"`
	EndpointId string `json:"endpoint_id"`
	Channel string `json:"channel"`
	SchemaVersion int64 `json:"schema_version"`
	CapturedAt time.Time `json:"captured_at"`
	IngestedAt time.Time `json:"ingested_at"`
	ClientSeq int64 `json:"client_seq"`
	BatchId string `json:"batch_id,omitempty"`
	ActorId string `json:"actor_id,omitempty"`
	Payload Payload `json:"payload"`
	ArtifactRefs []string `json:"artifact_refs,omitempty"`
}

type Payload struct {
}

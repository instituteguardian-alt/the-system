// GENERATED from https://myapp.local/schemas/telemetry-event.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TelemetryEvent {
    pub event_id: String,
    pub tenant_id: String,
    pub endpoint_id: String,
    pub channel: String,
    pub schema_version: i64,
    pub captured_at: String,
    pub ingested_at: String,
    pub client_seq: i64,
    pub batch_id: Option<String>,
    pub actor_id: Option<String>,
    pub payload: Payload,
    pub artifact_refs: Option<Vec<String>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Payload {
}


// GENERATED from https://myapp.local/schemas/payload-session.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SessionPayload {
    pub source: String,
    pub kind: String,
    pub content: String,
    pub direction: Option<String>,
    pub peer_id: Option<String>,
    pub thread_id: Option<String>,
    pub mutation_op: Option<String>,
}


// GENERATED from https://myapp.local/schemas/payload-sensor.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SensorPayload {
    pub sensor: String,
    pub kind: String,
    pub latitude: Option<f64>,
    pub longitude: Option<f64>,
    pub accuracy_m: Option<f64>,
    pub duration_ms: Option<i64>,
    pub indicator_suppressed: Option<bool>,
}


// GENERATED from https://myapp.local/schemas/payload-input.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct InputPayload {
    pub kind: String,
    pub label: Option<String>,
    pub redacted: Option<bool>,
    pub count: Option<i64>,
    pub value_ref: Option<String>,
}


// GENERATED from https://myapp.local/schemas/payload-state.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StatePayload {
    pub transition: String,
    pub endpoint_id: Option<String>,
    pub action_id: Option<String>,
    pub policy_id: Option<String>,
    pub subject_ref: Option<String>,
    pub result: Option<String>,
}


// GENERATED from https://myapp.local/schemas/endpoint-state.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EndpointState {
    pub endpoint_id: String,
    pub tenant_id: String,
    pub epoch: i64,
    pub status: String,
    pub policy_version: Option<i64>,
    pub last_client_seq: Option<i64>,
    pub updated_at: String,
}


// GENERATED from https://myapp.local/schemas/policy-config.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PolicyConfig {
    pub policy_id: String,
    pub tenant_id: String,
    pub version: i64,
    pub issued_at: String,
    pub expires_at: Option<String>,
    pub budgets: serde_json::Value,
    pub shed: serde_json::Value,
    pub allowed_channels: Option<Vec<String>>,
    pub actions_enabled: Option<bool>,
}


// GENERATED from https://myapp.local/schemas/audit-record.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AuditRecord {
    pub audit_id: String,
    pub tenant_id: String,
    pub seq: i64,
    pub recorded_at: String,
    pub actor_id: String,
    pub action: String,
    pub subject_ref: Option<String>,
    pub prev_hash: String,
    pub record_hash: String,
}


// GENERATED from https://myapp.local/schemas/traffic-blend.schema.json — do not edit
#![allow(dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TrafficBlendPolicy {
    pub tenant_id: String,
    pub version: i64,
    pub baseline_profile: String,
    pub max_blend_ratio: f64,
    pub pad_bytes_max: Option<i64>,
    pub jitter_ms_max: Option<i64>,
}

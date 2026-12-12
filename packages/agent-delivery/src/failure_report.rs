//! Structured failure_report for Layer 3.
//! Makes the dashboard failure-analysis view useful (patch mismatch, panic, detection, …).

use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::exploit_contract::{Stage, Status};

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum FailureClass {
    PatchMismatch,
    Panic,
    Detection,
    Unsupported,
    Cancelled,
    RceFailed,
    Internal,
    Unknown,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FailureReport {
    pub report_id: Uuid,
    pub intent_id: Uuid,
    pub chain_id: Option<Uuid>,
    /// Stable capability id (e.g. chain.renderer_escape.v1) — preferred over UUID for Phase 7+.
    #[serde(default)]
    pub capability_id: Option<String>,
    pub status: String,
    pub reached_stage: String,
    pub class: FailureClass,
    pub code: u32,
    pub reason: String,
    pub detail: serde_json::Value,
}

impl FailureReport {
    pub fn from_status(
        intent_id: Uuid,
        chain_id: Option<Uuid>,
        status: Status,
        stage: Stage,
        code: u32,
        reason: &str,
    ) -> Self {
        let class = match status {
            Status::TargetMismatch => FailureClass::PatchMismatch,
            Status::Unsupported => FailureClass::Unsupported,
            Status::Cancelled => FailureClass::Cancelled,
            Status::RceFailed => FailureClass::RceFailed,
            Status::InternalError => FailureClass::Internal,
            _ => {
                if reason.contains("detect") {
                    FailureClass::Detection
                } else if reason.contains("panic") {
                    FailureClass::Panic
                } else {
                    FailureClass::Unknown
                }
            }
        };
        Self {
            report_id: Uuid::new_v4(),
            intent_id,
            chain_id,
            capability_id: None,
            status: format!("{:?}", status),
            reached_stage: format!("{:?}", stage),
            class,
            code,
            reason: reason.to_string(),
            detail: serde_json::json!({}),
        }
    }

    pub fn with_capability(mut self, capability_id: impl Into<String>) -> Self {
        self.capability_id = Some(capability_id.into());
        self
    }
}

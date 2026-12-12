//! C2 feedback loop. Every failure is tagged with a taxonomy code so the
//! server can aggregate by failure mode and drive iteration.
//!
//! The taxonomy is deliberately coarse: the point is to group signals across
//! the fleet, not to carry exploit-specific detail.

use serde::{Deserialize, Serialize};

use crate::exploit_contract::{ExploitReport, Stage, Status};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum FailureTaxonomy {
    NoChainForFingerprint,
    TargetMismatch,
    DeliveryStageFailed,
    RceStageFailed,
    LpeStageFailed,
    ImplantStageFailed,
    Cancelled,
    Internal,
}

impl FailureTaxonomy {
    pub fn as_str(self) -> &'static str {
        match self {
            FailureTaxonomy::NoChainForFingerprint => "no_chain_for_fingerprint",
            FailureTaxonomy::TargetMismatch => "target_mismatch",
            FailureTaxonomy::DeliveryStageFailed => "delivery_stage_failed",
            FailureTaxonomy::RceStageFailed => "rce_stage_failed",
            FailureTaxonomy::LpeStageFailed => "lpe_stage_failed",
            FailureTaxonomy::ImplantStageFailed => "implant_stage_failed",
            FailureTaxonomy::Cancelled => "cancelled",
            FailureTaxonomy::Internal => "internal",
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct C2Feedback {
    pub taxonomy: FailureTaxonomy,
    pub stage: String,
    pub failure_code: u32,
    pub failure_reason: String,
}

impl C2Feedback {
    pub fn from_report(r: &ExploitReport) -> Option<Self> {
        if r.status == Status::Ok {
            return None;
        }
        let taxonomy = match r.status {
            Status::Unsupported => FailureTaxonomy::NoChainForFingerprint,
            Status::TargetMismatch => FailureTaxonomy::TargetMismatch,
            Status::DeliveryFailed => FailureTaxonomy::DeliveryStageFailed,
            Status::RceFailed => FailureTaxonomy::RceStageFailed,
            Status::LpeFailed => FailureTaxonomy::LpeStageFailed,
            Status::ImplantFailed => FailureTaxonomy::ImplantStageFailed,
            Status::Cancelled => FailureTaxonomy::Cancelled,
            Status::InternalError => FailureTaxonomy::Internal,
            Status::Ok => return None,
        };
        Some(Self {
            taxonomy,
            stage: format_stage(r.reached_stage),
            failure_code: r.failure_code,
            failure_reason: r.failure_reason.clone(),
        })
    }
}

fn format_stage(s: Stage) -> String {
    match s {
        Stage::Delivery => "delivery".into(),
        Stage::Rce => "rce".into(),
        Stage::Lpe => "lpe".into(),
        Stage::Implant => "implant".into(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn rep(status: Status, stage: Stage) -> ExploitReport {
        ExploitReport {
            status,
            reached_stage: stage,
            failure_code: 7,
            failure_reason: "x".into(),
        }
    }

    #[test]
    fn ok_produces_no_feedback() {
        assert!(C2Feedback::from_report(&rep(Status::Ok, Stage::Implant)).is_none());
    }

    #[test]
    fn unsupported_maps_to_no_chain() {
        let f = C2Feedback::from_report(&rep(Status::Unsupported, Stage::Delivery)).unwrap();
        assert_eq!(f.taxonomy, FailureTaxonomy::NoChainForFingerprint);
        assert_eq!(f.taxonomy.as_str(), "no_chain_for_fingerprint");
    }

    #[test]
    fn rce_failed_maps_correctly() {
        let f = C2Feedback::from_report(&rep(Status::RceFailed, Stage::Rce)).unwrap();
        assert_eq!(f.taxonomy, FailureTaxonomy::RceStageFailed);
        assert_eq!(f.stage, "rce");
    }

    #[test]
    fn cancelled_preserved() {
        let f = C2Feedback::from_report(&rep(Status::Cancelled, Stage::Delivery)).unwrap();
        assert_eq!(f.taxonomy, FailureTaxonomy::Cancelled);
    }

    #[test]
    fn serializes_stable_json() {
        let f = C2Feedback {
            taxonomy: FailureTaxonomy::TargetMismatch,
            stage: "delivery".into(),
            failure_code: 1,
            failure_reason: "fp".into(),
        };
        let s = serde_json::to_string(&f).unwrap();
        assert!(s.contains("\"taxonomy\":\"TargetMismatch\""));
    }
}

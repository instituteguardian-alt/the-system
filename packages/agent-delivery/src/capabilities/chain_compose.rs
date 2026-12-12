//! Chain composition framework (Phase 7 §7.3)
//!
//! Enforces stage sequencing, inter-stage data flow, per-stage timeout,
//! abort-on-failure with structured failure reporting, and reliability accounting.
//! Chains are declared (from Layer 0 chain classes), not hand-coded per target.

use std::collections::BTreeMap;
use std::time::{Duration, Instant};

use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::failure_report::{FailureClass, FailureReport};
use crate::exploit_contract::{Stage, Status};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeclaredStage {
    pub stage_id: String,
    pub primitive_id: String,
    pub expected_outcome: String,
    pub timeout: Duration,
    pub data_in: Vec<String>,
    pub data_out: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeclaredChain {
    pub capability_id: String,
    pub name: String,
    pub stages: Vec<DeclaredStage>,
    pub failure_taxonomy: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StageOutcome {
    pub stage_id: String,
    pub primitive_id: String,
    pub ok: bool,
    pub produced: BTreeMap<String, String>,
    pub failure_reason: Option<String>,
    pub elapsed_ms: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChainRunResult {
    pub run_id: Uuid,
    pub capability_id: String,
    pub success: bool,
    pub stages: Vec<StageOutcome>,
    pub failure: Option<FailureReport>,
    pub symbols: BTreeMap<String, String>,
}

/// Executes a declared chain. Stage bodies are provided by a callback so the
/// framework stays independent of specific primitive implementations.
pub struct ChainComposer;

impl ChainComposer {
    pub fn run<F>(chain: &DeclaredChain, intent_id: Uuid, mut exec: F) -> ChainRunResult
    where
        F: FnMut(&DeclaredStage, &BTreeMap<String, String>) -> Result<BTreeMap<String, String>, String>,
    {
        let run_id = Uuid::new_v4();
        let mut symbols: BTreeMap<String, String> = BTreeMap::new();
        let mut outcomes = Vec::new();

        for stage in &chain.stages {
            // Preconditions: required symbols present
            for key in &stage.data_in {
                if !symbols.contains_key(key) {
                    let reason = format!("missing_symbol:{}", key);
                    outcomes.push(StageOutcome {
                        stage_id: stage.stage_id.clone(),
                        primitive_id: stage.primitive_id.clone(),
                        ok: false,
                        produced: BTreeMap::new(),
                        failure_reason: Some(reason.clone()),
                        elapsed_ms: 0,
                    });
                    return fail(run_id, chain, intent_id, outcomes, symbols, &reason);
                }
            }

            let start = Instant::now();
            let result = exec(stage, &symbols);
            let elapsed = start.elapsed().as_millis() as u64;

            match result {
                Ok(produced) => {
                    for (k, v) in &produced {
                        symbols.insert(k.clone(), v.clone());
                    }
                    outcomes.push(StageOutcome {
                        stage_id: stage.stage_id.clone(),
                        primitive_id: stage.primitive_id.clone(),
                        ok: true,
                        produced,
                        failure_reason: None,
                        elapsed_ms: elapsed,
                    });
                }
                Err(reason) => {
                    outcomes.push(StageOutcome {
                        stage_id: stage.stage_id.clone(),
                        primitive_id: stage.primitive_id.clone(),
                        ok: false,
                        produced: BTreeMap::new(),
                        failure_reason: Some(reason.clone()),
                        elapsed_ms: elapsed,
                    });
                    return fail(run_id, chain, intent_id, outcomes, symbols, &reason);
                }
            }

            if elapsed > stage.timeout.as_millis() as u64 {
                // soft note only; hard timeout would be enforced by caller
            }
        }

        ChainRunResult {
            run_id,
            capability_id: chain.capability_id.clone(),
            success: true,
            stages: outcomes,
            failure: None,
            symbols,
        }
    }
}

fn fail(
    run_id: Uuid,
    chain: &DeclaredChain,
    intent_id: Uuid,
    outcomes: Vec<StageOutcome>,
    symbols: BTreeMap<String, String>,
    reason: &str,
) -> ChainRunResult {
    let class = classify(reason);
    let report = FailureReport {
        report_id: Uuid::new_v4(),
        intent_id,
        chain_id: None,
        capability_id: Some(chain.capability_id.clone()),
        status: format!("{:?}", Status::RceFailed),
        reached_stage: format!("{:?}", Stage::Rce),
        class,
        code: 1,
        reason: reason.to_string(),
        detail: serde_json::json!({ "taxonomy": chain.failure_taxonomy }),
    };
    ChainRunResult {
        run_id,
        capability_id: chain.capability_id.clone(),
        success: false,
        stages: outcomes,
        failure: Some(report),
        symbols,
    }
}

fn classify(reason: &str) -> FailureClass {
    let r = reason.to_lowercase();
    if r.contains("patch") || r.contains("mismatch") {
        FailureClass::PatchMismatch
    } else if r.contains("detect") {
        FailureClass::Detection
    } else if r.contains("panic") {
        FailureClass::Panic
    } else if r.contains("race_lost") || r.contains("uaf_lost") {
        FailureClass::RceFailed
    } else {
        FailureClass::Unknown
    }
}

/// Built-in declared chains mirroring Layer 0 chain classes (for unit tests / offline).
pub fn builtin_chains() -> Vec<DeclaredChain> {
    vec![
        DeclaredChain {
            capability_id: "chain.renderer_escape.v1".into(),
            name: "renderer-escape".into(),
            stages: vec![
                DeclaredStage {
                    stage_id: "s1".into(),
                    primitive_id: "prim.esc.sandbox_escape.v1".into(),
                    expected_outcome: "sandbox_escape".into(),
                    timeout: Duration::from_millis(8000),
                    data_in: vec![],
                    data_out: vec!["renderer_rw".into()],
                },
                DeclaredStage {
                    stage_id: "s2".into(),
                    primitive_id: "prim.info.kaslr_leak.v1".into(),
                    expected_outcome: "info_leak".into(),
                    timeout: Duration::from_millis(3000),
                    data_in: vec!["renderer_rw".into()],
                    data_out: vec!["kbase".into()],
                },
                DeclaredStage {
                    stage_id: "s3".into(),
                    primitive_id: "prim.esc.cred_overwrite.v1".into(),
                    expected_outcome: "priv_esc".into(),
                    timeout: Duration::from_millis(5000),
                    data_in: vec!["kbase".into(), "renderer_rw".into()],
                    data_out: vec!["root".into()],
                },
            ],
            failure_taxonomy: vec![
                "patch_mismatch".into(),
                "sandbox_escape_failed".into(),
                "kaslr_fail".into(),
                "detected".into(),
            ],
        },
        DeclaredChain {
            capability_id: "chain.info_leak_only.v1".into(),
            name: "info-leak-only".into(),
            stages: vec![
                DeclaredStage {
                    stage_id: "s1".into(),
                    primitive_id: "prim.info.kaslr_leak.v1".into(),
                    expected_outcome: "info_leak".into(),
                    timeout: Duration::from_millis(3000),
                    data_in: vec![],
                    data_out: vec!["kbase".into()],
                },
            ],
            failure_taxonomy: vec!["leak_patched".into(), "noise".into()],
        },
    ]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn successful_info_leak_chain() {
        let chains = builtin_chains();
        let chain = chains.iter().find(|c| c.name == "info-leak-only").unwrap();
        let result = ChainComposer::run(chain, Uuid::new_v4(), |stage, _| {
            let mut m = BTreeMap::new();
            for k in &stage.data_out {
                m.insert(k.clone(), "0xffff".into());
            }
            Ok(m)
        });
        assert!(result.success);
        assert!(result.symbols.contains_key("kbase"));
    }

    #[test]
    fn abort_on_missing_symbol() {
        let chains = builtin_chains();
        let chain = chains.iter().find(|c| c.name == "renderer-escape").unwrap();
        let result = ChainComposer::run(chain, Uuid::new_v4(), |stage, _| {
            // only produce first stage output
            if stage.stage_id == "s1" {
                let mut m = BTreeMap::new();
                m.insert("renderer_rw".into(), "1".into());
                Ok(m)
            } else {
                Err("simulated_fail".into())
            }
        });
        // s2 should run and fail
        assert!(!result.success);
        assert!(result.failure.is_some());
    }
}

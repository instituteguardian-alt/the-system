//! Agent delivery crate: exploit loading, orchestration, evasion, and deadman.
//! Phase 4: profile_builder, chain_matcher, multi-stage, reliability_guard, failure_report.
//! Phase 7: capability surface — primitives, heap framework, chain composition, reliability index.

pub mod capabilities;
pub mod chain_matcher;
pub mod deadman;
pub mod error;
pub mod exploit_contract;
pub mod exploit_loader;
pub mod evasion;
pub mod failure_report;
pub mod mock_exploit;
pub mod multi_stage_chain;
pub mod orchestrator;
pub mod profile_builder;
pub mod registry;
pub mod reliability_guard;

pub use capabilities::{ChainComposer, ChainRunResult, ReliabilityIndex, ReliabilityKey, StageOutcome};
pub use chain_matcher::{default_catalog, match_chains, ChainDescriptor, MatchResult};
pub use deadman::{Deadman, DeadmanAction, DeadmanConfig, DeadmanState, WipeTarget};
pub use error::DeliveryError;
pub use exploit_contract::{
    check_abi, ExploitReport, RawResult, Stage, Status, ABI_MAJOR, ABI_MINOR,
};
pub use exploit_loader::{Exploit, ExploitCtx};
pub use failure_report::{FailureClass, FailureReport};
pub use orchestrator::{
    DeliveryIntent, DeliverySink, DeliveryVector, ExploitRegistry, Orchestrator, TargetFingerprint,
};
pub use profile_builder::{build_profile, run_probes, ProbeResult, TargetProfile};
pub use reliability_guard::ReliabilityGuard;

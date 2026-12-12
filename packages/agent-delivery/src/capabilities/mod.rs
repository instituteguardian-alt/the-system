//! Phase 7 — Exploitation capability surface
//!
//! Primitive library bindings, heap framework hooks, and chain composition
//! framework. Capabilities conform to the Layer 0 capability contract.

pub mod chain_compose;
pub mod heap;
pub mod reliability;

pub use chain_compose::{ChainComposer, ChainRunResult, StageOutcome};
pub use reliability::{ReliabilityIndex, ReliabilityKey};

//! Controlled reclaim of the freed `shared_job` slot (stage after race win).
//!
//! These APIs define the research contract. Defaults are conservative no-ops
//! that report [ReclaimStatus::NotResearched] until a target-specific
//! implementation is filled in for a given kernel/slab layout.

use serde::{Deserialize, Serialize};
use std::io;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum ReclaimStatus {
    /// Race was not won; nothing to reclaim.
    RaceNotWon,
    /// Slot reclaimed with attacker-controlled contents.
    Reclaimed,
    /// Reclaim attempted but slab freelist did not yield the target object.
    Missed,
    /// Target-specific reclaim not implemented for this build.
    NotResearched,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReclaimConfig {
    /// Size of the original shared_job object (bytes). Research fills this.
    pub object_size: usize,
    /// Number of spray allocations to attempt.
    pub spray_count: usize,
    /// Optional path used for spray backing (e.g. memfd / dma-buf). Empty = in-process only.
    pub spray_backend: String,
}

impl Default for ReclaimConfig {
    fn default() -> Self {
        Self {
            object_size: 0,
            spray_count: 0,
            spray_backend: String::new(),
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReclaimReport {
    pub status: ReclaimStatus,
    pub sprays_done: usize,
    pub detail: String,
}

/// Attempt to reclaim the dangling `shared_job` with controlled data.
///
/// Default implementation returns [ReclaimStatus::NotResearched]. Target
/// teams replace the body after characterizing the slab cache and
/// allocation primitives available in the process context that won the race.
pub fn reclaim_slot(_cfg: &ReclaimConfig) -> io::Result<ReclaimReport> {
    Ok(ReclaimReport {
        status: ReclaimStatus::NotResearched,
        sprays_done: 0,
        detail: "reclaim requires target-specific slab spray; not implemented in tree".into(),
    })
}

/// Turn a reclaimed slot into a controlled read/write primitive.
/// Default: not researched.
pub fn controlled_rw(_reclaimed: &ReclaimReport) -> io::Result<ReclaimStatus> {
    Ok(ReclaimStatus::NotResearched)
}

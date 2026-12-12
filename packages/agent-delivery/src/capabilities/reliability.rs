//! Reliability characterization (Phase 7 §7.5)
//!
//! Scores dimensioned per target class, build, and patch level.
//! Planner policy floor respects the live index.

use std::collections::HashMap;

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Hash, Eq, PartialEq, Serialize, Deserialize)]
pub struct ReliabilityKey {
    pub capability_id: String,
    pub target_class: String,
    pub build: String,
    pub patch_level: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReliabilitySample {
    pub successes: u64,
    pub failures: u64,
}

impl ReliabilitySample {
    pub fn score(&self) -> f64 {
        let t = self.successes + self.failures;
        if t == 0 {
            0.5
        } else {
            self.successes as f64 / t as f64
        }
    }
}

#[derive(Debug, Default)]
pub struct ReliabilityIndex {
    samples: HashMap<ReliabilityKey, ReliabilitySample>,
}

impl ReliabilityIndex {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn record(&mut self, key: ReliabilityKey, success: bool) {
        let s = self.samples.entry(key).or_insert(ReliabilitySample {
            successes: 0,
            failures: 0,
        });
        if success {
            s.successes += 1;
        } else {
            s.failures += 1;
        }
    }

    pub fn score(&self, key: &ReliabilityKey) -> Option<f64> {
        self.samples.get(key).map(|s| s.score())
    }

    pub fn score_or_base(&self, key: &ReliabilityKey, base: f64) -> f64 {
        self.score(key).unwrap_or(base)
    }
}

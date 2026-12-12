//! reliability_guard — blocks chains whose live score has fallen below threshold.

use uuid::Uuid;

use crate::chain_matcher::ChainDescriptor;

#[derive(Debug, Clone)]
pub struct ReliabilityGuard {
    pub min_score: f64,
}

impl Default for ReliabilityGuard {
    fn default() -> Self {
        Self { min_score: 0.35 }
    }
}

impl ReliabilityGuard {
    pub fn new(min_score: f64) -> Self {
        Self { min_score }
    }

    /// Returns true if the chain is still eligible given the latest score.
    pub fn allow(&self, chain: &ChainDescriptor, live_score: Option<f64>) -> bool {
        let score = live_score.unwrap_or(chain.reliability_hint);
        score >= self.min_score
    }

    pub fn filter<'a>(
        &self,
        chains: impl IntoIterator<Item = &'a ChainDescriptor>,
        scores: &[(Uuid, f64)],
    ) -> Vec<&'a ChainDescriptor> {
        chains
            .into_iter()
            .filter(|c| {
                let live = scores.iter().find(|(id, _)| *id == c.chain_id).map(|(_, s)| *s);
                self.allow(c, live)
            })
            .collect()
    }
}

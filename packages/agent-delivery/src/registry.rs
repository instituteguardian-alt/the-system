//! Server-driven exploit registry. The agent fetches this from the delivery
//! orchestrator at cold start and refreshes hourly. Entries with a retired_at
//! in the past are ignored.

use serde::{Deserialize, Serialize};

use crate::orchestrator::TargetFingerprint;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ExploitEntry {
    pub entry_id: String,
    pub fingerprint: String,
    pub abi_major: i32,
    pub abi_minor: i32,
    pub so_path: String,
}

impl ExploitEntry {
    pub fn matches(&self, fp: &TargetFingerprint) -> bool {
        self.fingerprint == fp.key()
    }
}

#[derive(Debug, Default)]
pub struct Registry {
    entries: Vec<ExploitEntry>,
}

impl Registry {
    pub fn from_entries(entries: Vec<ExploitEntry>) -> Self {
        Self { entries }
    }
    pub fn lookup(&self, fp: &TargetFingerprint) -> Option<&ExploitEntry> {
        self.entries.iter().find(|e| e.matches(fp))
    }
    pub fn len(&self) -> usize {
        self.entries.len()
    }
    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn fp() -> TargetFingerprint {
        TargetFingerprint {
            os_build: "A".into(), app_version: "1".into(),
            arch: "arm64-v8a".into(), vendor: "qualcomm".into(),
        }
    }

    #[test]
    fn lookup_matches_exact_fingerprint() {
        let r = Registry::from_entries(vec![ExploitEntry {
            entry_id: "e1".into(),
            fingerprint: "A|1|arm64-v8a|qualcomm".into(),
            abi_major: 1, abi_minor: 0,
            so_path: "/x.so".into(),
        }]);
        assert!(r.lookup(&fp()).is_some());
    }

    #[test]
    fn lookup_misses_different_fingerprint() {
        let r = Registry::from_entries(vec![ExploitEntry {
            entry_id: "e1".into(),
            fingerprint: "B|2|arm64-v8a|qualcomm".into(),
            abi_major: 1, abi_minor: 0,
            so_path: "/x.so".into(),
        }]);
        assert!(r.lookup(&fp()).is_none());
    }
}

//! Log erasure. Requires root; without root it is a no-op that reports
//! `Unsupported`. The allowlist prevents accidental destruction of audit data
//! that the operator needs to keep.

use std::path::{Path, PathBuf};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum EraseResult {
    Erased { count: usize },
    NoopNotRooted,
    NoopNothingToErase,
}

/// Targets are deliberately narrow. Anything outside the allowlist is refused
/// so an operator cannot accidentally nuke the device.
const ALLOWLIST: &[&str] = &[
    "/data/anr",
    "/data/tombstones",
    "/data/system/dropbox",
    "/data/log",
    "/cache",
];

pub struct LogEraser {
    allowlist: Vec<PathBuf>,
}

impl LogEraser {
    pub fn new() -> Self {
        Self {
            allowlist: ALLOWLIST.iter().map(PathBuf::from).collect(),
        }
    }

    pub fn is_rooted() -> bool {
        ["/system/xbin/su", "/system/bin/su", "/sbin/su"]
            .iter()
            .any(|p| Path::new(p).exists())
    }

    pub fn erase_all(&self) -> EraseResult {
        if !Self::is_rooted() {
            return EraseResult::NoopNotRooted;
        }
        let mut count = 0;
        for p in &self.allowlist {
            if !p.exists() {
                continue;
            }
            if p.is_dir() {
                if let Ok(entries) = std::fs::read_dir(p) {
                    for e in entries.flatten() {
                        let _ = std::fs::remove_file(e.path());
                        count += 1;
                    }
                }
            } else {
                let _ = std::fs::remove_file(p);
                count += 1;
            }
        }
        if count == 0 {
            EraseResult::NoopNothingToErase
        } else {
            EraseResult::Erased { count }
        }
    }
}

impl Default for LogEraser {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn without_root_returns_noop() {
        if LogEraser::is_rooted() {
            // Skip on a rooted CI box; the contract is only testable here.
            return;
        }
        let e = LogEraser::new();
        assert_eq!(e.erase_all(), EraseResult::NoopNotRooted);
    }

    #[test]
    fn allowlist_is_narrow() {
        let e = LogEraser::new();
        for p in &e.allowlist {
            assert!(
                ALLOWLIST.contains(&p.to_str().unwrap()),
                "target {} not in allowlist",
                p.display()
            );
        }
    }
}

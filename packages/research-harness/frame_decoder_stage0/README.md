//! Dead-man's switch. If the agent cannot reach C2 for `ttl`, it wipes its
//! local state and idles. The TTL is server-configurable and defaults to 60
//! days, matching the published Pegasus behavior the brief cites.
//!
//! This is distinct from `KillSwitch` (operator- or environment-triggered).
//! The dead-man's switch is *connectivity*-triggered and requires no operator
//! action.

use std::sync::atomic::{AtomicBool, AtomicI64, AtomicU64, Ordering};
use std::sync::Arc;
use std::time::{Duration, SystemTime, UNIX_EPOCH};

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum DeadmanState {
    Armed,
    Warned,
    Expired,
    Disarmed,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeadmanConfig {
    /// Time after last successful C2 contact before the agent wipes and idles.
    pub ttl_secs: u64,
    /// Fraction of TTL at which the agent emits a warning (so the operator
    /// can re-establish contact before the wipe).
    pub warn_fraction: f64,
    /// If true, expiry wipes local state. If false, expiry only disarms.
    pub wipe_on_expiry: bool,
}

impl Default for DeadmanConfig {
    fn default() -> Self {
        Self {
            ttl_secs: 60 * 24 * 60 * 60, // 60 days
            warn_fraction: 0.8,
            wipe_on_expiry: true,
        }
    }
}

#[derive(Debug)]
pub struct Deadman {
    cfg: DeadmanConfig,
    last_contact: Arc<AtomicI64>,
    armed: Arc<AtomicBool>,
    fired: Arc<AtomicBool>,
    clock: Arc<dyn Fn() -> u64 + Send + Sync>,
}

impl Deadman {
    pub fn new(cfg: DeadmanConfig) -> Self {
        let now = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_secs())
            .unwrap_or(0);
        Self {
            cfg,
            last_contact: Arc::new(AtomicI64::new(now as i64)),
            armed: Arc::new(AtomicBool::new(true)),
            fired: Arc::new(AtomicBool::new(false)),
            clock: Arc::new(|| {
                SystemTime::now()
                    .duration_since(UNIX_EPOCH)
                    .map(|d| d.as_secs())
                    .unwrap_or(0)
            }),
        }
    }

    #[cfg(test)]
    pub fn with_clock(mut self, clock: Arc<dyn Fn() -> u64 + Send + Sync>) -> Self {
        self.clock = clock;
        self
    }

    pub fn arm(&self) {
        self.armed.store(true, Ordering::SeqCst);
        self.fired.store(false, Ordering::SeqCst);
        let now = (self.clock)() as i64;
        self.last_contact.store(now, Ordering::SeqCst);
    }

    pub fn disarm(&self) {
        self.armed.store(false, Ordering::SeqCst);
    }

    /// Called by the C2 client on every successful contact.
    pub fn record_contact(&self) {
        let now = (self.clock)() as i64;
        self.last_contact.store(now, Ordering::SeqCst);
    }

    /// True if the dead-man's switch has fired and the agent should have
    /// already wiped. Idempotent; safe to poll.
    pub fn has_fired(&self) -> bool {
        self.fired.load(Ordering::SeqCst)
    }

    pub fn state(&self) -> DeadmanState {
        if !self.armed.load(Ordering::SeqCst) {
            return DeadmanState::Disarmed;
        }
        if self.fired.load(Ordering::SeqCst) {
            return DeadmanState::Expired;
        }
        let now = (self.clock)() as u64;
        let last = self.last_contact.load(Ordering::SeqCst) as u64;
        let elapsed = now.saturating_sub(last);
        let warn_at = (self.cfg.ttl_secs as f64 * self.cfg.warn_fraction) as u64;
        if elapsed >= self.cfg.ttl_secs {
            DeadmanState::Expired
        } else if elapsed >= warn_at {
            DeadmanState::Warned
        } else {
            DeadmanState::Armed
        }
    }

    /// Check and transition. Returns an action for the caller to perform:
    ///   - None: no action needed
    ///   - Some(Wipe): caller must wipe local state
    ///   - Some(Warn): caller should emit a warning to C2 (if reachable)
    pub fn tick(&self) -> Option<DeadmanAction> {
        match self.state() {
            DeadmanState::Armed | DeadmanState::Disarmed => None,
            DeadmanState::Warned => Some(DeadmanAction::Warn),
            DeadmanState::Expired => {
                if self.fired.swap(true, Ordering::SeqCst) {
                    None
                } else if self.cfg.wipe_on_expiry {
                    Some(DeadmanAction::Wipe)
                } else {
                    Some(DeadmanAction::Disarm)
                }
            }
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DeadmanAction {
    Warn,
    Wipe,
    Disarm,
}

/// What a Wipe action must do. Wired into `SelfCleanup` + `LocalVaultStorage`
/// + `TraceHiding` by the agent host.
pub trait WipeTarget {
    fn wipe(&self) -> Result<(), String>;
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::AtomicU64;

    fn clocked(start: u64) -> (Arc<AtomicU64>, Arc<dyn Fn() -> u64 + Send + Sync>) {
        let t = Arc::new(AtomicU64::new(start));
        let t2 = Arc::clone(&t);
        let f: Arc<dyn Fn() -> u64 + Send + Sync> = Arc::new(move || t2.load(Ordering::SeqCst));
        (t, f)
    }

    #[test]
    fn armed_immediately_after_new() {
        let (_t, c) = clocked(1_000_000);
        let d = Deadman::new(DeadmanConfig::default()).with_clock(c);
        assert_eq!(d.state(), DeadmanState::Armed);
    }

    #[test]
    fn warns_at_threshold() {
        let (t, c) = clocked(1_000_000);
        let cfg = DeadmanConfig { ttl_secs: 100, warn_fraction: 0.8, wipe_on_expiry: true };
        let d = Deadman::new(cfg).with_clock(c);
        t.store(1_000_080, Ordering::SeqCst);
        assert_eq!(d.state(), DeadmanState::Warned);
        assert_eq!(d.tick(), Some(DeadmanAction::Warn));
    }

    #[test]
    fn expires_at_ttl() {
        let (t, c) = clocked(1_000_000);
        let cfg = DeadmanConfig { ttl_secs: 100, warn_fraction: 0.8, wipe_on_expiry: true };
        let d = Deadman::new(cfg).with_clock(c);
        t.store(1_000_100, Ordering::SeqCst);
        assert_eq!(d.state(), DeadmanState::Expired);
        assert_eq!(d.tick(), Some(DeadmanAction::Wipe));
        assert!(d.has_fired());
    }

    #[test]
    fn tick_is_idempotent_after_fire() {
        let (t, c) = clocked(1_000_000);
        let cfg = DeadmanConfig { ttl_secs: 10, warn_fraction: 0.8, wipe_on_expiry: true };
        let d = Deadman::new(cfg).with_clock(c);
        t.store(1_001_000, Ordering::SeqCst);
        assert_eq!(d.tick(), Some(DeadmanAction::Wipe));
        assert_eq!(d.tick(), None);
    }

    #[test]
    fn record_contact_resets_timer() {
        let (t, c) = clocked(1_000_000);
        let cfg = DeadmanConfig { ttl_secs: 10, warn_fraction: 0.8, wipe_on_expiry: true };
        let d = Deadman::new(cfg).with_clock(c);
        t.store(1_000_005, Ordering::SeqCst);
        d.record_contact();
        t.store(1_000_010, Ordering::SeqCst);
        assert_eq!(d.state(), DeadmanState::Armed);
    }

    #[test]
    fn disarm_prevents_firing() {
        let (t, c) = clocked(1_000_000);
        let cfg = DeadmanConfig { ttl_secs: 10, warn_fraction: 0.8, wipe_on_expiry: true };
        let d = Deadman::new(cfg).with_clock(c);
        d.disarm();
        t.store(1_001_000, Ordering::SeqCst);
        assert_eq!(d.tick(), None);
        assert_eq!(d.state(), DeadmanState::Disarmed);
    }

    #[test]
    fn no_wipe_config_disarms_instead() {
        let (t, c) = clocked(1_000_000);
        let cfg = DeadmanConfig { ttl_secs: 10, warn_fraction: 0.8, wipe_on_expiry: false };
        let d = Deadman::new(cfg).with_clock(c);
        t.store(1_001_000, Ordering::SeqCst);
        assert_eq!(d.tick(), Some(DeadmanAction::Disarm));
    }
}

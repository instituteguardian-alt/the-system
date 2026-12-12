//! Deadman timer for agent-side policy enforcement.
//! When contact is lost beyond TTL, configured wipe actions fire.

use std::time::{Duration, Instant};

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum DeadmanState {
    Armed,
    Contacted,
    Expired,
    Wiped,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum WipeTarget {
    Artifacts,
    Credentials,
    Full,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum DeadmanAction {
    None,
    Wipe(WipeTarget),
    SelfDestruct,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DeadmanConfig {
    pub ttl: Duration,
    pub action: DeadmanAction,
    pub wipe_on_expiry: bool,
}

impl Default for DeadmanConfig {
    fn default() -> Self {
        Self {
            ttl: Duration::from_secs(24 * 3600),
            action: DeadmanAction::None,
            wipe_on_expiry: false,
        }
    }
}

#[derive(Debug)]
pub struct Deadman {
    config: DeadmanConfig,
    state: DeadmanState,
    last_contact: Instant,
    armed_at: Instant,
}

impl Deadman {
    pub fn new(config: DeadmanConfig) -> Self {
        let now = Instant::now();
        Self {
            config,
            state: DeadmanState::Armed,
            last_contact: now,
            armed_at: now,
        }
    }

    pub fn record_contact(&mut self) {
        self.last_contact = Instant::now();
        if self.state == DeadmanState::Armed || self.state == DeadmanState::Contacted {
            self.state = DeadmanState::Contacted;
        }
    }

    /// Advance the timer. Returns the action to take if any.
    pub fn tick(&mut self) -> DeadmanAction {
        if self.state == DeadmanState::Wiped || self.state == DeadmanState::Expired {
            return DeadmanAction::None;
        }
        if self.last_contact.elapsed() >= self.config.ttl {
            self.state = DeadmanState::Expired;
            if self.config.wipe_on_expiry {
                self.state = DeadmanState::Wiped;
                return self.config.action.clone();
            }
            return DeadmanAction::None;
        }
        DeadmanAction::None
    }

    pub fn state(&self) -> DeadmanState {
        self.state
    }

    pub fn config(&self) -> &DeadmanConfig {
        &self.config
    }

    pub fn time_remaining(&self) -> Option<Duration> {
        self.config.ttl.checked_sub(self.last_contact.elapsed())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::thread;

    #[test]
    fn expires_after_ttl() {
        let mut d = Deadman::new(DeadmanConfig {
            ttl: Duration::from_millis(50),
            action: DeadmanAction::Wipe(WipeTarget::Artifacts),
            wipe_on_expiry: true,
        });
        assert_eq!(d.tick(), DeadmanAction::None);
        thread::sleep(Duration::from_millis(60));
        assert_eq!(d.tick(), DeadmanAction::Wipe(WipeTarget::Artifacts));
        assert_eq!(d.state(), DeadmanState::Wiped);
    }

    #[test]
    fn contact_resets_timer() {
        let mut d = Deadman::new(DeadmanConfig {
            ttl: Duration::from_millis(80),
            action: DeadmanAction::None,
            wipe_on_expiry: false,
        });
        thread::sleep(Duration::from_millis(40));
        d.record_contact();
        thread::sleep(Duration::from_millis(40));
        assert_eq!(d.tick(), DeadmanAction::None);
        assert_ne!(d.state(), DeadmanState::Expired);
    }
}

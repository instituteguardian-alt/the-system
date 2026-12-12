//! Kill switch. When environment detection or operator order fires, the agent
//! wipes its in-memory state, cancels any in-flight delivery, and reports the
//! reason to C2. It does not uninstall — uninstall is a separate, audited
//! operator action.

use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Arc;

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum KillReason {
    Debugger,
    Proxy,
    Rooted,
    Emulator,
    AnalysisSandbox,
    OperatorCommand,
    Cancel,
}

impl KillReason {
    pub fn as_str(self) -> &'static str {
        match self {
            KillReason::Debugger => "debugger",
            KillReason::Proxy => "proxy",
            KillReason::Rooted => "rooted",
            KillReason::Emulator => "emulator",
            KillReason::AnalysisSandbox => "analysis_sandbox",
            KillReason::OperatorCommand => "operator_command",
            KillReason::Cancel => "cancel",
        }
    }
}

/// Shared kill state. Everything that can run delivery holds a reference;
/// flipping `fired` cancels all of them at the next checkpoint.
#[derive(Debug, Clone)]
pub struct KillSwitch {
    fired: Arc<AtomicBool>,
    reason: Arc<std::sync::Mutex<Option<KillReason>>>,
}

impl KillSwitch {
    pub fn new() -> Self {
        Self {
            fired: Arc::new(AtomicBool::new(false)),
            reason: Arc::new(std::sync::Mutex::new(None)),
        }
    }

    pub fn trigger(&self, reason: KillReason) {
        *self.reason.lock().unwrap() = Some(reason);
        self.fired.store(true, Ordering::SeqCst);
    }

    pub fn is_fired(&self) -> bool {
        self.fired.load(Ordering::SeqCst)
    }

    pub fn reason(&self) -> Option<KillReason> {
        *self.reason.lock().unwrap()
    }

    pub fn cancel_flag(&self) -> Arc<AtomicBool> {
        // The orchestrator's cancel flag is a separate AtomicBool that mirrors
        // this switch; callers poll both.
        Arc::clone(&self.fired)
    }

    pub fn reset(&self) {
        *self.reason.lock().unwrap() = None;
        self.fired.store(false, Ordering::SeqCst);
    }
}

impl Default for KillSwitch {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn starts_unfired() {
        let k = KillSwitch::new();
        assert!(!k.is_fired());
        assert_eq!(k.reason(), None);
    }

    #[test]
    fn trigger_sets_reason() {
        let k = KillSwitch::new();
        k.trigger(KillReason::Rooted);
        assert!(k.is_fired());
        assert_eq!(k.reason(), Some(KillReason::Rooted));
    }

    #[test]
    fn reset_clears() {
        let k = KillSwitch::new();
        k.trigger(KillReason::Debugger);
        k.reset();
        assert!(!k.is_fired());
        assert_eq!(k.reason(), None);
    }

    #[test]
    fn cancel_flag_mirrors_state() {
        let k = KillSwitch::new();
        let flag = k.cancel_flag();
        assert!(!flag.load(Ordering::SeqCst));
        k.trigger(KillReason::OperatorCommand);
        assert!(flag.load(Ordering::SeqCst));
    }

    #[test]
    fn reason_strings_are_stable() {
        for (r, s) in [
            (KillReason::Debugger, "debugger"),
            (KillReason::Proxy, "proxy"),
            (KillReason::Rooted, "rooted"),
            (KillReason::Emulator, "emulator"),
            (KillReason::AnalysisSandbox, "analysis_sandbox"),
            (KillReason::OperatorCommand, "operator_command"),
            (KillReason::Cancel, "cancel"),
        ] {
            assert_eq!(r.as_str(), s);
        }
    }
}
